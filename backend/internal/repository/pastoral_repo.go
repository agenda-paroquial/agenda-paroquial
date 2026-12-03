package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type PastoralRepository struct {
	db *sql.DB
}

func NewPastoralRepository(db *sql.DB) *PastoralRepository {
	return &PastoralRepository{db: db}
}

// ListPastorals lists all pastorals with coordinator and substitute names and member counts
func (r *PastoralRepository) ListPastorals(ctx context.Context, onlyActive bool) ([]models.Pastoral, error) {
	query := `
		SELECT p.id, p.name, COALESCE(p.description, ''), p.coordinator_person_id, p.substitute_person_id,
		       COALESCE(coord.full_name, '') as coordinator_name,
		       COALESCE(subst.full_name, '') as substitute_name,
		       COALESCE(p.main_photo_url, ''), p.status,
		       (SELECT COUNT(*) FROM pastoral_members pm WHERE pm.pastoral_id = p.id AND pm.status = 'active') as member_count,
		       p.created_at, p.updated_at
		FROM pastorals p
		LEFT JOIN people coord ON coord.id = p.coordinator_person_id
		LEFT JOIN people subst ON subst.id = p.substitute_person_id
	`
	if onlyActive {
		query += " WHERE p.status = 'active'"
	}
	query += " ORDER BY p.name ASC"

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar pastorais: %w", err)
	}
	defer rows.Close()

	list := []models.Pastoral{}
	for rows.Next() {
		var p models.Pastoral
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.CoordinatorPersonID, &p.SubstitutePersonID,
			&p.CoordinatorName, &p.SubstituteName, &p.MainPhotoURL, &p.Status,
			&p.MemberCount, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}

		// Fetch community IDs
		p.CommunityIDs, _ = r.getPastoralCommunityIDs(ctx, p.ID)
		list = append(list, p)
	}
	return list, nil
}

func (r *PastoralRepository) getPastoralCommunityIDs(ctx context.Context, pastoralID uuid.UUID) ([]uuid.UUID, error) {
	query := `SELECT community_id FROM pastoral_communities WHERE pastoral_id = $1`
	rows, err := r.db.QueryContext(ctx, query, pastoralID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// GetPastoralByID retrieves a single pastoral
func (r *PastoralRepository) GetPastoralByID(ctx context.Context, id uuid.UUID) (*models.Pastoral, error) {
	query := `
		SELECT p.id, p.name, COALESCE(p.description, ''), p.coordinator_person_id, p.substitute_person_id,
		       COALESCE(coord.full_name, '') as coordinator_name,
		       COALESCE(subst.full_name, '') as substitute_name,
		       COALESCE(p.main_photo_url, ''), p.status,
		       (SELECT COUNT(*) FROM pastoral_members pm WHERE pm.pastoral_id = p.id AND pm.status = 'active') as member_count,
		       p.created_at, p.updated_at
		FROM pastorals p
		LEFT JOIN people coord ON coord.id = p.coordinator_person_id
		LEFT JOIN people subst ON subst.id = p.substitute_person_id
		WHERE p.id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	var p models.Pastoral
	err := row.Scan(
		&p.ID, &p.Name, &p.Description, &p.CoordinatorPersonID, &p.SubstitutePersonID,
		&p.CoordinatorName, &p.SubstituteName, &p.MainPhotoURL, &p.Status,
		&p.MemberCount, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	p.CommunityIDs, _ = r.getPastoralCommunityIDs(ctx, p.ID)
	return &p, nil
}

// CreatePastoral creates a pastoral and links communities
func (r *PastoralRepository) CreatePastoral(ctx context.Context, p *models.Pastoral) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO pastorals (
			id, name, description, coordinator_person_id, substitute_person_id,
			main_photo_url, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`
	_, err = tx.ExecContext(ctx, query,
		p.ID, p.Name, p.Description, p.CoordinatorPersonID, p.SubstitutePersonID,
		p.MainPhotoURL, p.Status,
	)
	if err != nil {
		return err
	}

	for _, commID := range p.CommunityIDs {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO pastoral_communities (pastoral_id, community_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			p.ID, commID,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// UpdatePastoral updates pastoral and syncs community links
func (r *PastoralRepository) UpdatePastoral(ctx context.Context, p *models.Pastoral) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE pastorals
		SET name = $1, description = $2, coordinator_person_id = $3,
		    substitute_person_id = $4, main_photo_url = $5, status = $6,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
	`
	_, err = tx.ExecContext(ctx, query,
		p.Name, p.Description, p.CoordinatorPersonID, p.SubstitutePersonID,
		p.MainPhotoURL, p.Status, p.ID,
	)
	if err != nil {
		return err
	}

	// Sync community IDs
	_, _ = tx.ExecContext(ctx, `DELETE FROM pastoral_communities WHERE pastoral_id = $1`, p.ID)
	for _, commID := range p.CommunityIDs {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO pastoral_communities (pastoral_id, community_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			p.ID, commID,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// HasPastoralAssignment checks the active assignment associated with the user's role.
func (r *PastoralRepository) HasPastoralAssignment(ctx context.Context, pastoralID, personID uuid.UUID, role string) (bool, error) {
	var allowed bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pastorals WHERE id = $1 AND status = 'active'
			AND (($3 = 'coordinator' AND coordinator_person_id = $2)
				OR ($3 = 'substitute' AND substitute_person_id = $2))
		)`, pastoralID, personID, role).Scan(&allowed)
	return allowed, err
}

// AddMember adds or reactivates a person in the pastoral
func (r *PastoralRepository) AddMember(ctx context.Context, pastoralID, personID uuid.UUID, role, notes string, actor *uuid.UUID, actorRole string) error {
	query := `
		INSERT INTO pastoral_members (
			id, pastoral_id, person_id, role, joined_at, status, notes, created_at, updated_at
		)
		SELECT uuid_generate_v4(), $1, $2, $3, CURRENT_TIMESTAMP, 'active', $4,
		       CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		WHERE $5::uuid IS NULL OR EXISTS (
			SELECT 1 FROM pastorals WHERE id = $1 AND status = 'active'
			AND (($6 = 'coordinator' AND coordinator_person_id = $5)
				OR ($6 = 'substitute' AND substitute_person_id = $5))
			FOR SHARE
		)
	`
	result, err := r.db.ExecContext(ctx, query, pastoralID, personID, role, notes, actor, actorRole)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return sql.ErrNoRows
	}
	return err
}

// RemoveMember marks a member as inactive and records left_at
func (r *PastoralRepository) RemoveMember(ctx context.Context, pastoralID, personID uuid.UUID, actor *uuid.UUID, actorRole string) error {
	query := `
		UPDATE pastoral_members
		SET status = 'inactive', left_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE pastoral_id = $1 AND person_id = $2 AND status = 'active'
		AND ($3::uuid IS NULL OR (role = 'member' AND EXISTS (
			SELECT 1 FROM pastorals WHERE id = $1 AND status = 'active'
			AND (($4 = 'coordinator' AND coordinator_person_id = $3)
				OR ($4 = 'substitute' AND substitute_person_id = $3))
			FOR SHARE
		)))
	`
	_, err := r.db.ExecContext(ctx, query, pastoralID, personID, actor, actorRole)
	return err
}

// ListMembers returns all current and past members of a pastoral
func (r *PastoralRepository) ListMembers(ctx context.Context, pastoralID uuid.UUID, actor *uuid.UUID, actorRole string) ([]models.PastoralMember, error) {
	query := `
		SELECT pm.id, pm.pastoral_id, pm.person_id, p.full_name as person_name,
		       pm.role, pm.joined_at, pm.left_at, pm.status, COALESCE(pm.notes, ''),
		       pm.created_at, pm.updated_at
		FROM pastoral_members pm
		JOIN people p ON p.id = pm.person_id
		WHERE pm.pastoral_id = $1
		AND ($2::uuid IS NULL OR EXISTS (
			SELECT 1 FROM pastorals WHERE id = $1 AND status = 'active'
			AND (($3 = 'coordinator' AND coordinator_person_id = $2)
				OR ($3 = 'substitute' AND substitute_person_id = $2))
		))
		ORDER BY pm.status ASC, pm.joined_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, pastoralID, actor, actorRole)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []models.PastoralMember{}
	for rows.Next() {
		var m models.PastoralMember
		if err := rows.Scan(
			&m.ID, &m.PastoralID, &m.PersonID, &m.PersonName,
			&m.Role, &m.JoinedAt, &m.LeftAt, &m.Status, &m.Notes,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, nil
}

// PastoralReportSummary provides reporting statistics required by Section 5
type PastoralReportSummary struct {
	TotalParticipants  int            `json:"total_participants"`
	ActiveParticipants int            `json:"active_participants"`
	MembersByPastoral  map[string]int `json:"members_by_pastoral"`
	MembersByCommunity map[string]int `json:"members_by_community"`
	AgeDemographics    map[string]int `json:"age_demographics"`
}

func (r *PastoralRepository) GetReportSummary(ctx context.Context) (*PastoralReportSummary, error) {
	summary := &PastoralReportSummary{
		MembersByPastoral:  make(map[string]int),
		MembersByCommunity: make(map[string]int),
		AgeDemographics:    make(map[string]int),
	}

	// Total and active
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT person_id) FROM pastoral_members`).Scan(&summary.TotalParticipants)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT person_id) FROM pastoral_members WHERE status = 'active'`).Scan(&summary.ActiveParticipants)

	// By pastoral
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.name, COUNT(pm.id)
		FROM pastorals p
		LEFT JOIN pastoral_members pm ON pm.pastoral_id = p.id AND pm.status = 'active'
		GROUP BY p.name
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var name string
			var count int
			if err := rows.Scan(&name, &count); err == nil {
				summary.MembersByPastoral[name] = count
			}
		}
	}

	// Age distribution
	ageRows, err := r.db.QueryContext(ctx, `
		SELECT 
			CASE 
				WHEN birth_date IS NULL THEN 'Não informada'
				WHEN EXTRACT(YEAR FROM age(CURRENT_DATE, birth_date)) < 18 THEN 'Menor de 18 anos'
				WHEN EXTRACT(YEAR FROM age(CURRENT_DATE, birth_date)) BETWEEN 18 AND 29 THEN '18 a 29 anos (Jovens)'
				WHEN EXTRACT(YEAR FROM age(CURRENT_DATE, birth_date)) BETWEEN 30 AND 59 THEN '30 a 59 anos (Adultos)'
				ELSE '60+ anos (Idosos)'
			END as age_group,
			COUNT(*)
		FROM people p
		JOIN pastoral_members pm ON pm.person_id = p.id AND pm.status = 'active'
		GROUP BY age_group
	`)
	if err == nil {
		defer ageRows.Close()
		for ageRows.Next() {
			var group string
			var count int
			if err := ageRows.Scan(&group, &count); err == nil {
				summary.AgeDemographics[group] = count
			}
		}
	}

	return summary, nil
}
