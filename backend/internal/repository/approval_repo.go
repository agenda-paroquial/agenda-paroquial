package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type ApprovalRepository struct {
	db *sql.DB
}

func NewApprovalRepository(db *sql.DB) *ApprovalRepository {
	return &ApprovalRepository{db: db}
}

// ListPendingApprovals lists all events requiring administrator review
func (r *ApprovalRepository) ListPendingApprovals(ctx context.Context) ([]models.Event, error) {
	query := `
		SELECT e.id, e.title, COALESCE(e.description, ''), e.event_type_id, et.name as event_type_name,
		       et.requires_approval as event_type_requires_approval,
		       e.community_id, c.name as community_name,
		       e.organizing_pastoral_id, COALESCE(p.name, '') as organizing_pastoral_name,
		       e.start_date, e.end_date, COALESCE(e.address, ''), COALESCE(e.location_details, ''),
		       COALESCE(e.main_poster_url, ''), COALESCE(e.instagram_url, ''), COALESCE(e.facebook_url, ''),
		       e.created_by_user_id, COALESCE(u.name, '') as created_by_user_name,
		       e.status, e.is_public, e.recurrence_id, e.previous_version_data,
		       e.created_at, e.updated_at
		FROM events e
		JOIN event_types et ON et.id = e.event_type_id
		JOIN communities c ON c.id = e.community_id
		LEFT JOIN pastorals p ON p.id = e.organizing_pastoral_id
		LEFT JOIN users u ON u.id = e.created_by_user_id
		WHERE e.status = 'pending_approval'
		ORDER BY e.created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar aprovações pendentes: %w", err)
	}
	defer rows.Close()

	events := []models.Event{}
	for rows.Next() {
		var e models.Event
		var prevJSON []byte
		if err := rows.Scan(
			&e.ID, &e.Title, &e.Description, &e.EventTypeID, &e.EventTypeName,
			&e.EventTypeRequiresAppr, &e.CommunityID, &e.CommunityName,
			&e.OrganizingPastoralID, &e.OrganizingPastoralName,
			&e.StartDate, &e.EndDate, &e.Address, &e.LocationDetails,
			&e.MainPosterURL, &e.InstagramURL, &e.FacebookURL,
			&e.CreatedByUserID, &e.CreatedByUserName,
			&e.Status, &e.IsPublic, &e.RecurrenceID, &prevJSON,
			&e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

// ProcessApproval reviews an event (approve, reject, correction_requested)
func (r *ApprovalRepository) ProcessApproval(
	ctx context.Context,
	eventID uuid.UUID,
	reviewerUserID uuid.UUID,
	decision string, // approved, rejected, correction_requested
	notes string,
) error {
	if decision != models.EventStatusApproved &&
		decision != models.EventStatusRejected &&
		decision != models.EventStatusCorrectionRequested {
		return errors.New("decisão de aprovação inválida")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM events WHERE id = $1 FOR UPDATE`, eventID).Scan(&currentStatus); err != nil {
		return err
	}
	if currentStatus != models.EventStatusPendingApproval {
		return errors.New("evento não está aguardando aprovação")
	}
	// 1. Insert approval history log
	queryLog := `
		INSERT INTO event_approvals (
			id, event_id, reviewed_by_user_id, status, notes, created_at
		) VALUES (
			uuid_generate_v4(), $1, $2, $3, $4, CURRENT_TIMESTAMP
		)
	`
	_, err = tx.ExecContext(ctx, queryLog, eventID, reviewerUserID, decision, notes)
	if err != nil {
		return err
	}

	// 2. Update event status. If approved, previous_version_data is cleared.
	var queryEvent string
	if decision == models.EventStatusApproved {
		queryEvent = `
			UPDATE events
			SET status = $1, previous_version_data = NULL, updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`
	} else {
		queryEvent = `
			UPDATE events
			SET status = $1, updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
		`
	}
	_, err = tx.ExecContext(ctx, queryEvent, decision, eventID)
	if err != nil {
		return err
	}

	// 3. Handle linked space reservation
	if decision == models.EventStatusApproved {
		// Confirm linked space reservation if pending
		_, err = tx.ExecContext(ctx, `
			UPDATE space_reservations
			SET status = 'confirmed', updated_at = CURRENT_TIMESTAMP
			WHERE event_id = $1 AND status = 'pending_approval'
		`, eventID)
		if err != nil {
			return err
		}
	} else if decision == models.EventStatusRejected {
		// Reject linked space reservation
		_, err = tx.ExecContext(ctx, `
			UPDATE space_reservations
			SET status = 'rejected', rejection_reason = $2, updated_at = CURRENT_TIMESTAMP
			WHERE event_id = $1 AND status = 'pending_approval'
		`, eventID, "Evento reprovado pela administração: "+notes)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetApprovalHistory retrieves all review steps for an event
func (r *ApprovalRepository) GetApprovalHistory(ctx context.Context, eventID uuid.UUID) ([]models.EventApproval, error) {
	query := `
		SELECT ea.id, ea.event_id, ea.reviewed_by_user_id, u.name as reviewer_name,
		       ea.status, COALESCE(ea.notes, ''), ea.created_at
		FROM event_approvals ea
		JOIN users u ON u.id = ea.reviewed_by_user_id
		WHERE ea.event_id = $1
		ORDER BY ea.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.EventApproval{}
	for rows.Next() {
		var a models.EventApproval
		if err := rows.Scan(
			&a.ID, &a.EventID, &a.ReviewedByUserID, &a.ReviewerName,
			&a.Status, &a.Notes, &a.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}
