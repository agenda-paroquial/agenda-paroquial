package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type ParishRepository struct {
	db *sql.DB
}

func NewParishRepository(db *sql.DB) *ParishRepository {
	return &ParishRepository{db: db}
}

// GetParish returns the parish details
func (r *ParishRepository) GetParish(ctx context.Context) (*models.Parish, error) {
	query := `
		SELECT id, name, pastor_name, address, city, state, zip_code, COALESCE(phone, ''), COALESCE(email, ''),
		       COALESCE(description, ''), COALESCE(website, ''), COALESCE(instagram, ''), COALESCE(facebook, ''), latitude, longitude,
		       COALESCE(google_maps_url, ''), COALESCE(main_photo_url, ''), is_active, created_at, updated_at
		FROM parishes
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query)
	var p models.Parish
	err := row.Scan(
		&p.ID, &p.Name, &p.PastorName, &p.Address, &p.City, &p.State, &p.ZipCode,
		&p.Phone, &p.Email, &p.Description, &p.Website, &p.Instagram, &p.Facebook,
		&p.Latitude, &p.Longitude, &p.GoogleMapsURL, &p.MainPhotoURL, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("erro ao buscar dados da paróquia: %w", err)
	}
	return &p, nil
}

// UpdateParish updates parish profile
func (r *ParishRepository) UpdateParish(ctx context.Context, p *models.Parish) error {
	query := `
		UPDATE parishes
		SET name = $1, pastor_name = $2, address = $3, city = $4, state = $5,
		    zip_code = $6, phone = $7, email = $8, description = $9, website = $10,
		    instagram = $11, facebook = $12, latitude = $13, longitude = $14,
		    google_maps_url = $15, main_photo_url = $16, is_active = $17,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $18
	`
	_, err := r.db.ExecContext(ctx, query,
		p.Name, p.PastorName, p.Address, p.City, p.State,
		p.ZipCode, p.Phone, p.Email, p.Description, p.Website,
		p.Instagram, p.Facebook, p.Latitude, p.Longitude,
		p.GoogleMapsURL, p.MainPhotoURL, p.IsActive, p.ID,
	)
	if err != nil {
		return fmt.Errorf("erro ao atualizar paróquia: %w", err)
	}
	return nil
}

// ListCommunities returns all communities/churches
func (r *ParishRepository) ListCommunities(ctx context.Context, onlyActive bool) ([]models.Community, error) {
	query := `
		SELECT id, parish_id, name, patron_saint, address, COALESCE(phone, ''), COALESCE(email, ''),
		       COALESCE(description, ''), COALESCE(instagram, ''), COALESCE(facebook, ''), latitude, longitude,
		       COALESCE(google_maps_url, ''), COALESCE(main_photo_url, ''), status, created_at, updated_at
		FROM communities
	`
	if onlyActive {
		query += " WHERE status = 'active'"
	}
	query += " ORDER BY name ASC"

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar comunidades: %w", err)
	}
	defer rows.Close()

	list := []models.Community{}
	for rows.Next() {
		var c models.Community
		if err := rows.Scan(
			&c.ID, &c.ParishID, &c.Name, &c.PatronSaint, &c.Address, &c.Phone, &c.Email,
			&c.Description, &c.Instagram, &c.Facebook, &c.Latitude, &c.Longitude,
			&c.GoogleMapsURL, &c.MainPhotoURL, &c.Status, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

// GetCommunityByID retrieves a specific community
func (r *ParishRepository) GetCommunityByID(ctx context.Context, id uuid.UUID) (*models.Community, error) {
	query := `
		SELECT id, parish_id, name, patron_saint, address, COALESCE(phone, ''), COALESCE(email, ''),
		       COALESCE(description, ''), COALESCE(instagram, ''), COALESCE(facebook, ''), latitude, longitude,
		       COALESCE(google_maps_url, ''), COALESCE(main_photo_url, ''), status, created_at, updated_at
		FROM communities
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	var c models.Community
	err := row.Scan(
		&c.ID, &c.ParishID, &c.Name, &c.PatronSaint, &c.Address, &c.Phone, &c.Email,
		&c.Description, &c.Instagram, &c.Facebook, &c.Latitude, &c.Longitude,
		&c.GoogleMapsURL, &c.MainPhotoURL, &c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

// CreateCommunity creates a new community
func (r *ParishRepository) CreateCommunity(ctx context.Context, c *models.Community) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	query := `
		INSERT INTO communities (
			id, parish_id, name, patron_saint, address, phone, email,
			description, instagram, facebook, latitude, longitude,
			google_maps_url, main_photo_url, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`
	_, err := r.db.ExecContext(ctx, query,
		c.ID, c.ParishID, c.Name, c.PatronSaint, c.Address, c.Phone, c.Email,
		c.Description, c.Instagram, c.Facebook, c.Latitude, c.Longitude,
		c.GoogleMapsURL, c.MainPhotoURL, c.Status,
	)
	return err
}

// UpdateCommunity updates an existing community
func (r *ParishRepository) UpdateCommunity(ctx context.Context, c *models.Community) error {
	query := `
		UPDATE communities
		SET name = $1, patron_saint = $2, address = $3, phone = $4, email = $5,
		    description = $6, instagram = $7, facebook = $8, latitude = $9,
		    longitude = $10, google_maps_url = $11, main_photo_url = $12,
		    status = $13, updated_at = CURRENT_TIMESTAMP
		WHERE id = $14
	`
	_, err := r.db.ExecContext(ctx, query,
		c.Name, c.PatronSaint, c.Address, c.Phone, c.Email,
		c.Description, c.Instagram, c.Facebook, c.Latitude,
		c.Longitude, c.GoogleMapsURL, c.MainPhotoURL, c.Status, c.ID,
	)
	return err
}
