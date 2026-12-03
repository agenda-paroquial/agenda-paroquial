package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type EventTypeRepository struct {
	db *sql.DB
}

func NewEventTypeRepository(db *sql.DB) *EventTypeRepository {
	return &EventTypeRepository{db: db}
}

// ListEventTypes lists all event types
func (r *EventTypeRepository) ListEventTypes(ctx context.Context, onlyActive bool) ([]models.EventType, error) {
	query := `
		SELECT id, name, COALESCE(description, ''), requires_approval, status, created_at, updated_at
		FROM event_types
	`
	if onlyActive {
		query += " WHERE status = 'active'"
	}
	query += " ORDER BY name ASC"

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar tipos de evento: %w", err)
	}
	defer rows.Close()

	types := []models.EventType{}
	for rows.Next() {
		var t models.EventType
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Description, &t.RequiresApproval,
			&t.Status, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		types = append(types, t)
	}
	return types, nil
}

// GetEventTypeByID retrieves an event type by ID
func (r *EventTypeRepository) GetEventTypeByID(ctx context.Context, id uuid.UUID) (*models.EventType, error) {
	query := `
		SELECT id, name, COALESCE(description, ''), requires_approval, status, created_at, updated_at
		FROM event_types
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	var t models.EventType
	err := row.Scan(
		&t.ID, &t.Name, &t.Description, &t.RequiresApproval,
		&t.Status, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

// UpdateEventType updates requires_approval and description (admin-only operation)
func (r *EventTypeRepository) UpdateEventType(ctx context.Context, t *models.EventType) error {
	query := `
		UPDATE event_types
		SET name = $1, description = $2, requires_approval = $3,
		    status = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
	`
	_, err := r.db.ExecContext(ctx, query,
		t.Name, t.Description, t.RequiresApproval, t.Status, t.ID,
	)
	return err
}
