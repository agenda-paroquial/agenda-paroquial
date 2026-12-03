package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetUserByEmail finds user by email
func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, email, name, person_id, google_id, COALESCE(avatar_url, ''), role,
		       status, last_login_at, created_at, updated_at
		FROM users
		WHERE lower(email) = lower($1)
	`
	row := r.db.QueryRowContext(ctx, query, strings.TrimSpace(email))
	var u models.User
	err := row.Scan(
		&u.ID, &u.Email, &u.Name, &u.PersonID, &u.GoogleID, &u.AvatarURL,
		&u.Role, &u.Status, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

// GetUserByID finds user by UUID
func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, email, name, person_id, google_id, COALESCE(avatar_url, ''), role,
		       status, last_login_at, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	var u models.User
	err := row.Scan(
		&u.ID, &u.Email, &u.Name, &u.PersonID, &u.GoogleID, &u.AvatarURL,
		&u.Role, &u.Status, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

// ListUsers returns all registered users
func (r *UserRepository) ListUsers(ctx context.Context) ([]models.User, error) {
	query := `
		SELECT id, email, name, person_id, google_id, COALESCE(avatar_url, ''), role,
		       status, last_login_at, created_at, updated_at
		FROM users
		ORDER BY role ASC, name ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar usuários: %w", err)
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.Name, &u.PersonID, &u.GoogleID, &u.AvatarURL,
			&u.Role, &u.Status, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// CreateUser inserts a user
func (r *UserRepository) CreateUser(ctx context.Context, u *models.User) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	query := `
		INSERT INTO users (
			id, email, name, person_id, google_id, avatar_url, role, status,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`
	_, err := r.db.ExecContext(ctx, query,
		u.ID, u.Email, u.Name, u.PersonID, u.GoogleID, u.AvatarURL, u.Role, u.Status,
	)
	return err
}

// UpdateUserRole updates user role enforcing max_admins rule
func (r *UserRepository) UpdateUserRole(ctx context.Context, userID uuid.UUID, newRole string) error {
	if newRole != models.RoleAdmin && newRole != models.RoleCoordinator &&
		newRole != models.RoleSubstitute && newRole != models.RoleCommonUser {
		return errors.New("perfil inválido")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// If promoting to admin, verify max_admins setting
	if newRole == models.RoleAdmin {
		var maxAdminsStr string
		err := tx.QueryRowContext(ctx, `SELECT value::text FROM system_settings WHERE key = 'max_admins'`).Scan(&maxAdminsStr)
		maxAdmins := 2
		if err == nil {
			cleaned := strings.Trim(maxAdminsStr, "\"")
			if val, err := strconv.Atoi(cleaned); err == nil && val > 0 {
				maxAdmins = val
			}
		}

		var currentAdminCount int
		err = tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM users WHERE role = 'admin' AND status = 'active' AND id != $1
		`, userID).Scan(&currentAdminCount)
		if err != nil {
			return err
		}

		if currentAdminCount >= maxAdmins {
			return fmt.Errorf("limite de administradores gerais atingido (%d permitidos). Aumente o limite nas configurações antes de promover.", maxAdmins)
		}
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE users
		SET role = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`, newRole, userID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// UpdateLastLogin updates login timestamp
func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
	query := `UPDATE users SET last_login_at = CURRENT_TIMESTAMP WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}

// GetUserBySupabaseID requires a provisioned identity link; email alone never grants a role.
func (r *UserRepository) GetUserBySupabaseID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var localID uuid.UUID
	err := r.db.QueryRowContext(ctx, "SELECT id FROM users WHERE supabase_user_id = $1", id).Scan(&localID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.GetUserByID(ctx, localID)
}

func (r *UserRepository) IsSupabaseSessionLive(ctx context.Context, sessionID, identityID uuid.UUID) (bool, error) {
	var live bool
	err := r.db.QueryRowContext(ctx, "SELECT agenda_private.session_is_live($1, $2)", sessionID, identityID).Scan(&live)
	return live, err
}
