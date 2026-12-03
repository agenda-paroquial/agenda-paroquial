package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type PeopleRepository struct {
	db *sql.DB
}

func NewPeopleRepository(db *sql.DB) *PeopleRepository {
	return &PeopleRepository{db: db}
}

// SearchPeople searches people by name or birth date to prevent duplicate registry
func (r *PeopleRepository) SearchPeople(ctx context.Context, nameQuery string, limit int) ([]models.Person, error) {
	if limit <= 0 {
		limit = 20
	}
	query := `
		SELECT id, full_name, TO_CHAR(birth_date, 'YYYY-MM-DD') as birth_date,
		       COALESCE(gender, ''), COALESCE(profile_photo_url, ''), status, created_at, updated_at
		FROM people
		WHERE full_name ILIKE $1
		ORDER BY full_name ASC
		LIMIT $2
	`
	rows, err := r.db.QueryContext(ctx, query, "%"+nameQuery+"%", limit)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar pessoas: %w", err)
	}
	defer rows.Close()

	people := []models.Person{}
	for rows.Next() {
		var p models.Person
		if err := rows.Scan(
			&p.ID, &p.FullName, &p.BirthDate, &p.Gender,
			&p.ProfilePhotoURL, &p.Status, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		people = append(people, p)
	}
	return people, nil
}

// GetPersonByID retrieves a person by ID
func (r *PeopleRepository) GetPersonByID(ctx context.Context, id uuid.UUID) (*models.Person, error) {
	query := `
		SELECT id, full_name, TO_CHAR(birth_date, 'YYYY-MM-DD') as birth_date,
		       COALESCE(gender, ''), COALESCE(profile_photo_url, ''), status, created_at, updated_at
		FROM people
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	var p models.Person
	err := row.Scan(
		&p.ID, &p.FullName, &p.BirthDate, &p.Gender,
		&p.ProfilePhotoURL, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

// CreatePerson inserts a new unique person record
func (r *PeopleRepository) CreatePerson(ctx context.Context, p *models.Person) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	query := `
		INSERT INTO people (
			id, full_name, birth_date, gender, profile_photo_url, status,
			created_at, updated_at
		) VALUES (
			$1, $2, $3::date, $4, $5, $6, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`
	_, err := r.db.ExecContext(ctx, query,
		p.ID, p.FullName, p.BirthDate, p.Gender, p.ProfilePhotoURL, p.Status,
	)
	return err
}

// UpdatePerson updates person details
func (r *PeopleRepository) UpdatePerson(ctx context.Context, p *models.Person) error {
	query := `
		UPDATE people
		SET full_name = $1, birth_date = $2::date, gender = $3,
		    profile_photo_url = $4, status = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $6
	`
	_, err := r.db.ExecContext(ctx, query,
		p.FullName, p.BirthDate, p.Gender, p.ProfilePhotoURL, p.Status, p.ID,
	)
	return err
}

// ListPersonPastoralHistory retrieves pastoral participation history (entries and exits)
func (r *PeopleRepository) ListPersonPastoralHistory(ctx context.Context, personID uuid.UUID) ([]models.PastoralMember, error) {
	query := `
		SELECT pm.id, pm.pastoral_id, p.name as pastoral_name, pm.person_id,
		       pm.role, pm.joined_at, pm.left_at, pm.status, COALESCE(pm.notes, ''),
		       pm.created_at, pm.updated_at
		FROM pastoral_members pm
		JOIN pastorals p ON p.id = pm.pastoral_id
		WHERE pm.person_id = $1
		ORDER BY pm.joined_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar histórico pastoral: %w", err)
	}
	defer rows.Close()

	history := []models.PastoralMember{}
	for rows.Next() {
		var m models.PastoralMember
		var pName string
		if err := rows.Scan(
			&m.ID, &m.PastoralID, &pName, &m.PersonID, &m.Role,
			&m.JoinedAt, &m.LeftAt, &m.Status, &m.Notes,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		m.PersonName = pName // Storing pastoral name in DTO
		history = append(history, m)
	}
	return history, nil
}
