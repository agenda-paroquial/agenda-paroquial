package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type EventRepository struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

// ListPublicEvents returns events visible to the public.
// Rule: Event must have is_public = TRUE AND
// (status = 'approved' OR (et.requires_approval = FALSE AND status != 'cancelled'))
func (r *EventRepository) ListPublicEvents(
	ctx context.Context,
	communityID *uuid.UUID,
	pastoralID *uuid.UUID,
	eventTypeID *uuid.UUID,
	search string,
	startDate, endDate *time.Time,
) ([]models.Event, error) {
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
		WHERE e.is_public = TRUE
		  AND e.status = 'approved'
	`
	var args []interface{}
	idx := 1

	if communityID != nil && *communityID != uuid.Nil {
		query += fmt.Sprintf(" AND e.community_id = $%d", idx)
		args = append(args, *communityID)
		idx++
	}
	if pastoralID != nil && *pastoralID != uuid.Nil {
		query += fmt.Sprintf(" AND (e.organizing_pastoral_id = $%d OR EXISTS (SELECT 1 FROM event_collaborators ec WHERE ec.event_id = e.id AND ec.pastoral_id = $%d))", idx, idx)
		args = append(args, *pastoralID)
		idx++
	}
	if eventTypeID != nil && *eventTypeID != uuid.Nil {
		query += fmt.Sprintf(" AND e.event_type_id = $%d", idx)
		args = append(args, *eventTypeID)
		idx++
	}
	if search != "" {
		query += fmt.Sprintf(" AND (e.title ILIKE $%d OR e.description ILIKE $%d)", idx, idx)
		args = append(args, "%"+search+"%")
		idx++
	}
	if startDate != nil {
		query += fmt.Sprintf(" AND e.end_date >= $%d", idx)
		args = append(args, *startDate)
		idx++
	}
	if endDate != nil {
		query += fmt.Sprintf(" AND e.start_date <= $%d", idx)
		args = append(args, *endDate)
		idx++
	}

	query += " ORDER BY e.start_date ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar eventos públicos: %w", err)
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
		e.CreatedByUserID = nil
		e.CreatedByUserName = ""
		events = append(events, e)
	}
	return events, nil
}

// ListAdminEvents returns all events with optional status filtering
func (r *EventRepository) ListAdminEvents(
	ctx context.Context,
	status string,
	communityID *uuid.UUID,
	pastoralID *uuid.UUID,
	startDate, endDate *time.Time,
) ([]models.Event, error) {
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
		WHERE 1=1
	`
	var args []interface{}
	idx := 1

	if status != "" {
		query += fmt.Sprintf(" AND e.status = $%d", idx)
		args = append(args, status)
		idx++
	}
	if communityID != nil && *communityID != uuid.Nil {
		query += fmt.Sprintf(" AND e.community_id = $%d", idx)
		args = append(args, *communityID)
		idx++
	}
	if pastoralID != nil && *pastoralID != uuid.Nil {
		query += fmt.Sprintf(" AND e.organizing_pastoral_id = $%d", idx)
		args = append(args, *pastoralID)
		idx++
	}
	if startDate != nil {
		query += fmt.Sprintf(" AND e.end_date >= $%d", idx)
		args = append(args, *startDate)
		idx++
	}
	if endDate != nil {
		query += fmt.Sprintf(" AND e.start_date <= $%d", idx)
		args = append(args, *endDate)
		idx++
	}

	query += " ORDER BY e.start_date DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar eventos administrativos: %w", err)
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
		if len(prevJSON) > 0 {
			e.PreviousVersionData = json.RawMessage(prevJSON)
		}
		events = append(events, e)
	}
	return events, nil
}

// GetEventByID retrieves event details and collaborating pastoral IDs
func (r *EventRepository) GetEventByID(ctx context.Context, id uuid.UUID) (*models.Event, error) {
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
		WHERE e.id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	var e models.Event
	var prevJSON []byte
	err := row.Scan(
		&e.ID, &e.Title, &e.Description, &e.EventTypeID, &e.EventTypeName,
		&e.EventTypeRequiresAppr, &e.CommunityID, &e.CommunityName,
		&e.OrganizingPastoralID, &e.OrganizingPastoralName,
		&e.StartDate, &e.EndDate, &e.Address, &e.LocationDetails,
		&e.MainPosterURL, &e.InstagramURL, &e.FacebookURL,
		&e.CreatedByUserID, &e.CreatedByUserName,
		&e.Status, &e.IsPublic, &e.RecurrenceID, &prevJSON,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if len(prevJSON) > 0 {
		e.PreviousVersionData = json.RawMessage(prevJSON)
	}

	// Collaborators
	collabRows, err := r.db.QueryContext(ctx, `SELECT pastoral_id FROM event_collaborators WHERE event_id = $1`, id)
	if err == nil {
		defer collabRows.Close()
		for collabRows.Next() {
			var pid uuid.UUID
			if err := collabRows.Scan(&pid); err == nil {
				e.CollaboratingIDs = append(e.CollaboratingIDs, pid)
			}
		}
	}

	return &e, nil
}

// CreateEvent inserts a new event and collaborators
func (r *EventRepository) CreateEvent(ctx context.Context, e *models.Event) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}

	// Fetch event type to check if it requires approval
	var requiresApproval bool
	err := r.db.QueryRowContext(ctx, `SELECT requires_approval FROM event_types WHERE id = $1`, e.EventTypeID).Scan(&requiresApproval)
	if err != nil {
		return fmt.Errorf("tipo de evento inválido: %w", err)
	}

	// Business rule: If event type does NOT require approval (e.g. Reunião), it can be approved immediately.
	// If it DOES require approval, it must be pending_approval (unless explicitly draft).
	if !requiresApproval && e.Status != models.EventStatusDraft {
		e.Status = models.EventStatusApproved
	} else if requiresApproval && e.Status != models.EventStatusDraft {
		e.Status = models.EventStatusPendingApproval
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO events (
			id, title, description, event_type_id, community_id, organizing_pastoral_id,
			start_date, end_date, address, location_details, main_poster_url,
			instagram_url, facebook_url, created_by_user_id, status, is_public,
			recurrence_id, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
			$17, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`
	_, err = tx.ExecContext(ctx, query,
		e.ID, e.Title, e.Description, e.EventTypeID, e.CommunityID, e.OrganizingPastoralID,
		e.StartDate, e.EndDate, e.Address, e.LocationDetails, e.MainPosterURL,
		e.InstagramURL, e.FacebookURL, e.CreatedByUserID, e.Status, e.IsPublic,
		e.RecurrenceID,
	)
	if err != nil {
		return err
	}

	for _, pid := range e.CollaboratingIDs {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO event_collaborators (event_id, pastoral_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			e.ID, pid,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// UpdateEvent handles updates and version preservation for approved events
func (r *EventRepository) UpdateEvent(ctx context.Context, e *models.Event) error {
	// Fetch existing event
	current, err := r.GetEventByID(ctx, e.ID)
	if err != nil {
		return err
	}
	if current == nil {
		return errors.New("evento não encontrado")
	}

	// Check if event type requires approval
	var requiresApproval bool
	if err := r.db.QueryRowContext(ctx, `SELECT requires_approval FROM event_types WHERE id = $1`, e.EventTypeID).Scan(&requiresApproval); err != nil {
		return err
	}

	// Business rule: If event was already approved, and significant fields changed,
	// and event type requires approval:
	// preserve previous approved state in previous_version_data and set status to pending_approval!
	var previousJSON []byte
	newStatus := models.EventStatusPendingApproval
	if e.Status == models.EventStatusDraft || e.Status == models.EventStatusCancelled {
		newStatus = e.Status
	} else if !requiresApproval {
		newStatus = models.EventStatusApproved
	}
	// Never let a client supply an approval decision on an update.

	if current.Status == models.EventStatusApproved && requiresApproval && newStatus != models.EventStatusCancelled && newStatus != models.EventStatusDraft {
		// Check if significant fields changed
		if current.Title != e.Title || !current.StartDate.Equal(e.StartDate) ||
			!current.EndDate.Equal(e.EndDate) || current.CommunityID != e.CommunityID ||
			current.EventTypeID != e.EventTypeID {
			// Serialize current approved version
			previousJSON, _ = json.Marshal(current)
			newStatus = models.EventStatusPendingApproval
		}
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE events
		SET title = $1, description = $2, event_type_id = $3, community_id = $4,
		    organizing_pastoral_id = $5, start_date = $6, end_date = $7,
		    address = $8, location_details = $9, main_poster_url = $10,
		    instagram_url = $11, facebook_url = $12, status = $13,
		    is_public = $14, previous_version_data = COALESCE($15, previous_version_data),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $16
	`
	_, err = tx.ExecContext(ctx, query,
		e.Title, e.Description, e.EventTypeID, e.CommunityID,
		e.OrganizingPastoralID, e.StartDate, e.EndDate,
		e.Address, e.LocationDetails, e.MainPosterURL,
		e.InstagramURL, e.FacebookURL, newStatus,
		e.IsPublic, previousJSON, e.ID,
	)
	if err != nil {
		return err
	}

	// Sync collaborators
	if _, err := tx.ExecContext(ctx, `DELETE FROM event_collaborators WHERE event_id = $1`, e.ID); err != nil {
		return err
	}
	for _, pid := range e.CollaboratingIDs {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO event_collaborators (event_id, pastoral_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			e.ID, pid,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// DuplicateForNextYear duplicates an event for the following year
func (r *EventRepository) DuplicateForNextYear(ctx context.Context, eventID uuid.UUID, createdByUserID uuid.UUID) (*models.Event, error) {
	current, err := r.GetEventByID(ctx, eventID)
	if err != nil || current == nil {
		return nil, errors.New("evento de origem não encontrado")
	}

	newEvent := *current
	newEvent.ID = uuid.New()
	newEvent.Title = fmt.Sprintf("%s (Cópia %d)", current.Title, current.StartDate.Year()+1)
	newEvent.StartDate = current.StartDate.AddDate(1, 0, 0)
	newEvent.EndDate = current.EndDate.AddDate(1, 0, 0)
	newEvent.Status = models.EventStatusDraft
	newEvent.PreviousVersionData = nil
	newEvent.CreatedByUserID = &createdByUserID

	if err := r.CreateEvent(ctx, &newEvent); err != nil {
		return nil, err
	}
	return &newEvent, nil
}
