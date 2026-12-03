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

type WaitlistRepository struct {
	db *sql.DB
}

func NewWaitlistRepository(db *sql.DB) *WaitlistRepository {
	return &WaitlistRepository{db: db}
}

// AddToWaitlist adds a user request to the space waitlist queue
func (r *WaitlistRepository) AddToWaitlist(ctx context.Context, w *models.SpaceWaitlist) error {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	w.Status = models.WaitlistWaiting

	query := `
		INSERT INTO space_waitlist (
			id, space_id, start_time, end_time, requested_by_user_id,
			pastoral_id, purpose, event_id, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`
	_, err := r.db.ExecContext(ctx, query,
		w.ID, w.SpaceID, w.StartTime, w.EndTime, w.RequestedByUserID,
		w.PastoralID, w.Purpose, w.EventID, w.Status,
	)
	return err
}

// ListWaitlist returns waitlist entries for a space or user
func (r *WaitlistRepository) ListWaitlist(ctx context.Context, spaceID *uuid.UUID, userID *uuid.UUID) ([]models.SpaceWaitlist, error) {
	query := `
		SELECT w.id, w.space_id, s.name as space_name, w.start_time, w.end_time,
		       w.requested_by_user_id, u.name as requester_name,
		       w.pastoral_id, w.purpose, w.event_id, w.status,
		       w.notified_at, w.expires_at, w.created_at, w.updated_at
		FROM space_waitlist w
		JOIN spaces s ON s.id = w.space_id
		JOIN users u ON u.id = w.requested_by_user_id
		WHERE 1=1
	`
	var args []interface{}
	idx := 1

	if spaceID != nil && *spaceID != uuid.Nil {
		query += fmt.Sprintf(" AND w.space_id = $%d", idx)
		args = append(args, *spaceID)
		idx++
	}
	if userID != nil && *userID != uuid.Nil {
		query += fmt.Sprintf(" AND w.requested_by_user_id = $%d", idx)
		args = append(args, *userID)
		idx++
	}

	query += " ORDER BY w.created_at ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar fila de espera: %w", err)
	}
	defer rows.Close()

	list := []models.SpaceWaitlist{}
	for rows.Next() {
		var w models.SpaceWaitlist
		if err := rows.Scan(
			&w.ID, &w.SpaceID, &w.SpaceName, &w.StartTime, &w.EndTime,
			&w.RequestedByUserID, &w.RequesterName,
			&w.PastoralID, &w.Purpose, &w.EventID, &w.Status,
			&w.NotifiedAt, &w.ExpiresAt, &w.CreatedAt, &w.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, w)
	}
	return list, nil
}

// ConfirmWaitlistSlot confirms reservation when a notified user accepts their slot before deadline
func (r *WaitlistRepository) ConfirmWaitlistSlot(ctx context.Context, waitlistID uuid.UUID, userID uuid.UUID) (*models.SpaceReservation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 1. Fetch waitlist item
	var w models.SpaceWaitlist
	err = tx.QueryRowContext(ctx, `
		SELECT id, space_id, start_time, end_time, requested_by_user_id,
		       pastoral_id, purpose, event_id, status, expires_at
		FROM space_waitlist
		WHERE id = $1 AND requested_by_user_id = $2
		FOR UPDATE
	`, waitlistID, userID).Scan(
		&w.ID, &w.SpaceID, &w.StartTime, &w.EndTime, &w.RequestedByUserID,
		&w.PastoralID, &w.Purpose, &w.EventID, &w.Status, &w.ExpiresAt,
	)
	if err != nil {
		return nil, errors.New("registro na fila de espera não encontrado ou não pertence a este usuário")
	}

	if w.Status != models.WaitlistNotified {
		return nil, errors.New("este registro não está aguardando confirmação (status atual: " + w.Status + ")")
	}

	if w.ExpiresAt != nil && time.Now().After(*w.ExpiresAt) {
		// Mark as expired
		_, _ = tx.ExecContext(ctx, `UPDATE space_waitlist SET status = 'expired' WHERE id = $1`, waitlistID)
		_ = tx.Commit()
		return nil, errors.New("o prazo para confirmação do horário expirou")
	}

	// 2. Mark waitlist entry accepted
	_, err = tx.ExecContext(ctx, `
		UPDATE space_waitlist
		SET status = 'accepted', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, waitlistID)
	if err != nil {
		return nil, err
	}

	// 3. Create confirmed reservation
	resID := uuid.New()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO space_reservations (
			id, space_id, start_time, end_time, requested_by_user_id,
			pastoral_id, purpose, event_id, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, 'confirmed', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`, resID, w.SpaceID, w.StartTime, w.EndTime, w.RequestedByUserID, w.PastoralID, w.Purpose, w.EventID)
	if err != nil {
		return nil, fmt.Errorf("erro ao converter fila em reserva confirmada: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &models.SpaceReservation{
		ID:                resID,
		SpaceID:           w.SpaceID,
		StartTime:         w.StartTime,
		EndTime:           w.EndTime,
		RequestedByUserID: w.RequestedByUserID,
		PastoralID:        w.PastoralID,
		Purpose:           w.Purpose,
		EventID:           w.EventID,
		Status:            models.ReservationConfirmed,
	}, nil
}
