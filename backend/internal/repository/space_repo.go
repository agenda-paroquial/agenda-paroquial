package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type SpaceRepository struct {
	db *sql.DB
}

func NewSpaceRepository(db *sql.DB) *SpaceRepository {
	return &SpaceRepository{db: db}
}

// ListSpaces returns physical spaces optionally filtered by community
func (r *SpaceRepository) ListSpaces(ctx context.Context, communityID *uuid.UUID, onlyReservable bool) ([]models.Space, error) {
	query := `
		SELECT s.id, s.community_id, c.name as community_name, s.name, COALESCE(s.description, ''),
		       s.capacity, COALESCE(s.main_photo_url, ''), s.allows_reservation, s.allows_waitlist,
		       s.status, s.created_at, s.updated_at
		FROM spaces s
		JOIN communities c ON c.id = s.community_id
		WHERE s.status = 'active' AND c.status = 'active'
	`
	var args []interface{}
	idx := 1

	if communityID != nil && *communityID != uuid.Nil {
		query += fmt.Sprintf(" AND s.community_id = $%d", idx)
		args = append(args, *communityID)
		idx++
	}

	if onlyReservable {
		query += fmt.Sprintf(" AND s.allows_reservation = TRUE")
	}

	query += " ORDER BY c.name ASC, s.name ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar espaços físicos: %w", err)
	}
	defer rows.Close()

	spaces := []models.Space{}
	for rows.Next() {
		var s models.Space
		if err := rows.Scan(
			&s.ID, &s.CommunityID, &s.CommunityName, &s.Name, &s.Description,
			&s.Capacity, &s.MainPhotoURL, &s.AllowsReservation, &s.AllowsWaitlist,
			&s.Status, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		spaces = append(spaces, s)
	}
	return spaces, nil
}

// GetSpaceByID returns a single space
func (r *SpaceRepository) GetSpaceByID(ctx context.Context, id uuid.UUID) (*models.Space, error) {
	query := `
		SELECT s.id, s.community_id, c.name as community_name, s.name, COALESCE(s.description, ''),
		       s.capacity, COALESCE(s.main_photo_url, ''), s.allows_reservation, s.allows_waitlist,
		       s.status, s.created_at, s.updated_at
		FROM spaces s
		JOIN communities c ON c.id = s.community_id
		WHERE s.id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	var s models.Space
	err := row.Scan(
		&s.ID, &s.CommunityID, &s.CommunityName, &s.Name, &s.Description,
		&s.Capacity, &s.MainPhotoURL, &s.AllowsReservation, &s.AllowsWaitlist,
		&s.Status, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

// CreateSpace inserts a new physical space
func (r *SpaceRepository) CreateSpace(ctx context.Context, s *models.Space) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	query := `
		INSERT INTO spaces (
			id, community_id, name, description, capacity, main_photo_url,
			allows_reservation, allows_waitlist, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`
	_, err := r.db.ExecContext(ctx, query,
		s.ID, s.CommunityID, s.Name, s.Description, s.Capacity,
		s.MainPhotoURL, s.AllowsReservation, s.AllowsWaitlist, s.Status,
	)
	return err
}

// UpdateSpace updates an existing space
func (r *SpaceRepository) UpdateSpace(ctx context.Context, s *models.Space) error {
	query := `
		UPDATE spaces
		SET community_id = $1, name = $2, description = $3, capacity = $4,
		    main_photo_url = $5, allows_reservation = $6, allows_waitlist = $7,
		    status = $8, updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
	`
	_, err := r.db.ExecContext(ctx, query,
		s.CommunityID, s.Name, s.Description, s.Capacity,
		s.MainPhotoURL, s.AllowsReservation, s.AllowsWaitlist,
		s.Status, s.ID,
	)
	return err
}
