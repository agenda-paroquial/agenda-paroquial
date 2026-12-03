package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type ReservationRepository struct {
	db *sql.DB
}

func NewReservationRepository(db *sql.DB) *ReservationRepository {
	return &ReservationRepository{db: db}
}

// CheckConflict verifies if a space has overlapping confirmed reservations.
// Uses SELECT FOR UPDATE to lock rows during transaction.
func (r *ReservationRepository) CheckConflict(ctx context.Context, tx *sql.Tx, spaceID uuid.UUID, start, end time.Time, excludeID *uuid.UUID) (bool, error) {
	query := `
		SELECT COUNT(*)
		FROM space_reservations
		WHERE space_id = $1
		  AND status = 'confirmed'
		  AND (start_time < $3 AND end_time > $2)
	`
	var args = []interface{}{spaceID, start, end}
	if excludeID != nil && *excludeID != uuid.Nil {
		query += " AND id != $4"
		args = append(args, *excludeID)
	}

	var count int
	var err error
	if tx != nil {
		err = tx.QueryRowContext(ctx, query, args...).Scan(&count)
	} else {
		err = r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	}

	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateReservation creates a space reservation with transactional lock and conflict check
func (r *ReservationRepository) CreateReservation(ctx context.Context, res *models.SpaceReservation) error {
	if res.ID == uuid.Nil {
		res.ID = uuid.New()
	}

	// 1. Verify space exists and allows reservations
	var allowsReservation, allowsWaitlist bool
	err := r.db.QueryRowContext(ctx, `SELECT allows_reservation, allows_waitlist FROM spaces WHERE id = $1`, res.SpaceID).
		Scan(&allowsReservation, &allowsWaitlist)
	if err != nil {
		return fmt.Errorf("espaço não encontrado: %w", err)
	}
	if !allowsReservation {
		return errors.New("este espaço é de uso exclusivo e não permite reservas livres")
	}

	// 2. Check if linked event requires approval
	var requiresApproval bool = false
	if res.EventID != nil && *res.EventID != uuid.Nil {
		if err := r.db.QueryRowContext(ctx, `
			SELECT et.requires_approval
			FROM events e
			JOIN event_types et ON et.id = e.event_type_id
			WHERE e.id = $1
		`, *res.EventID).Scan(&requiresApproval); err != nil {
			return err
		}
	}

	// 3. Begin Transaction with Strict Conflict Lock
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Lock the parent space even when no reservation exists yet.
	var lockedSpace uuid.UUID
	if err := tx.QueryRowContext(ctx, `SELECT id FROM spaces WHERE id = $1 AND allows_reservation = true FOR UPDATE`, res.SpaceID).Scan(&lockedSpace); err != nil {
		return err
	}
	// Check conflict inside transaction
	hasConflict, err := r.CheckConflict(ctx, tx, res.SpaceID, res.StartTime, res.EndTime, nil)
	if err != nil {
		return fmt.Errorf("erro ao verificar conflitos: %w", err)
	}
	if hasConflict {
		if allowsWaitlist {
			return errors.New("CONFLITO_HORARIO: Espaço já reservado no horário selecionado. Você pode entrar na fila de espera.")
		}
		return errors.New("CONFLITO_HORARIO: Espaço já reservado no horário selecionado.")
	}

	// Determine reservation status:
	// If it requires approval (e.g. Festa/Quermesse/etc.), it MUST wait for administrative approval.
	// If it does NOT require approval (e.g. Reunião), it is auto-confirmed immediately!
	if requiresApproval {
		res.Status = models.ReservationPendingApproval
	} else {
		res.Status = models.ReservationConfirmed
	}

	query := `
		INSERT INTO space_reservations (
			id, space_id, start_time, end_time, requested_by_user_id,
			pastoral_id, purpose, event_id, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`
	_, err = tx.ExecContext(ctx, query,
		res.ID, res.SpaceID, res.StartTime, res.EndTime, res.RequestedByUserID,
		res.PastoralID, res.Purpose, res.EventID, res.Status,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// CancelReservation cancels a confirmed or pending reservation and notifies the waitlist
func (r *ReservationRepository) CancelReservation(ctx context.Context, reservationID uuid.UUID, waitlistHours int) (*models.SpaceWaitlist, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 1. Get reservation details
	var res models.SpaceReservation
	err = tx.QueryRowContext(ctx, `
		SELECT id, space_id, start_time, end_time, status
		FROM space_reservations
		WHERE id = $1
		FOR UPDATE
	`, reservationID).Scan(&res.ID, &res.SpaceID, &res.StartTime, &res.EndTime, &res.Status)
	if err != nil {
		return nil, fmt.Errorf("reserva não encontrada: %w", err)
	}

	// 2. Mark as cancelled
	_, err = tx.ExecContext(ctx, `
		UPDATE space_reservations
		SET status = 'cancelled', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, reservationID)
	if err != nil {
		return nil, err
	}

	// 3. Check waitlist for first in line for this space overlapping this period
	var firstInLine models.SpaceWaitlist
	err = tx.QueryRowContext(ctx, `
		SELECT id, space_id, start_time, end_time, requested_by_user_id, pastoral_id, purpose, event_id
		FROM space_waitlist
		WHERE space_id = $1
		  AND status = 'waiting'
		  AND (start_time < $3 AND end_time > $2)
		ORDER BY created_at ASC
		LIMIT 1
		FOR UPDATE
	`, res.SpaceID, res.StartTime, res.EndTime).Scan(
		&firstInLine.ID, &firstInLine.SpaceID, &firstInLine.StartTime, &firstInLine.EndTime,
		&firstInLine.RequestedByUserID, &firstInLine.PastoralID, &firstInLine.Purpose, &firstInLine.EventID,
	)

	var promoted *models.SpaceWaitlist
	if err == nil {
		// Update waitlist entry to notified with expiration
		expiresAt := time.Now().Add(time.Duration(waitlistHours) * time.Hour)
		_, err = tx.ExecContext(ctx, `
			UPDATE space_waitlist
			SET status = 'notified', notified_at = CURRENT_TIMESTAMP,
			    expires_at = $1, updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`, expiresAt, firstInLine.ID)
		if err == nil {
			firstInLine.Status = models.WaitlistNotified
			firstInLine.ExpiresAt = &expiresAt
			promoted = &firstInLine
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return promoted, nil
}

// ListReservations lists reservations with optional filters
func (r *ReservationRepository) ListReservations(
	ctx context.Context,
	spaceID *uuid.UUID,
	status string,
	startDate, endDate *time.Time,
) ([]models.SpaceReservation, error) {
	query := `
		SELECT r.id, r.space_id, s.name as space_name, r.start_time, r.end_time,
		       r.requested_by_user_id, u.name as requester_name,
		       r.pastoral_id, COALESCE(p.name, '') as pastoral_name,
		       r.purpose, r.event_id, COALESCE(e.title, '') as event_title,
		       r.status, COALESCE(r.rejection_reason, ''), r.created_at, r.updated_at
		FROM space_reservations r
		JOIN spaces s ON s.id = r.space_id
		JOIN users u ON u.id = r.requested_by_user_id
		LEFT JOIN pastorals p ON p.id = r.pastoral_id
		LEFT JOIN events e ON e.id = r.event_id
		WHERE 1=1
	`
	var args []interface{}
	idx := 1

	if spaceID != nil && *spaceID != uuid.Nil {
		query += fmt.Sprintf(" AND r.space_id = $%d", idx)
		args = append(args, *spaceID)
		idx++
	}
	if status != "" {
		query += fmt.Sprintf(" AND r.status = $%d", idx)
		args = append(args, status)
		idx++
	}
	if startDate != nil {
		query += fmt.Sprintf(" AND r.end_time >= $%d", idx)
		args = append(args, *startDate)
		idx++
	}
	if endDate != nil {
		query += fmt.Sprintf(" AND r.start_time <= $%d", idx)
		args = append(args, *endDate)
		idx++
	}

	query += " ORDER BY r.start_time ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar reservas: %w", err)
	}
	defer rows.Close()

	list := []models.SpaceReservation{}
	for rows.Next() {
		var res models.SpaceReservation
		if err := rows.Scan(
			&res.ID, &res.SpaceID, &res.SpaceName, &res.StartTime, &res.EndTime,
			&res.RequestedByUserID, &res.RequesterName,
			&res.PastoralID, &res.PastoralName,
			&res.Purpose, &res.EventID, &res.EventTitle,
			&res.Status, &res.RejectionReason, &res.CreatedAt, &res.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, res)
	}
	return list, nil
}
