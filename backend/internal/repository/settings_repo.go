package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type SettingsRepository struct {
	db *sql.DB
}

func NewSettingsRepository(db *sql.DB) *SettingsRepository {
	return &SettingsRepository{db: db}
}

// GetAllSettings returns all key-value configurations
func (r *SettingsRepository) GetAllSettings(ctx context.Context) ([]models.SystemSetting, error) {
	query := `SELECT key, value, COALESCE(description, ''), updated_at, updated_by_user_id FROM system_settings ORDER BY key ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar configurações: %w", err)
	}
	defer rows.Close()

	list := []models.SystemSetting{}
	for rows.Next() {
		var s models.SystemSetting
		var rawVal []byte
		if err := rows.Scan(&s.Key, &rawVal, &s.Description, &s.UpdatedAt, &s.UpdatedByUserID); err != nil {
			return nil, err
		}
		s.Value = json.RawMessage(rawVal)
		list = append(list, s)
	}
	return list, nil
}

// UpdateSetting updates a configuration key
func (r *SettingsRepository) UpdateSetting(ctx context.Context, key string, value json.RawMessage, updatedByUserID uuid.UUID) error {
	query := `
		INSERT INTO system_settings (key, value, updated_at, updated_by_user_id)
		VALUES ($1, $2, CURRENT_TIMESTAMP, $3)
		ON CONFLICT (key) DO UPDATE
		SET value = EXCLUDED.value, updated_at = CURRENT_TIMESTAMP, updated_by_user_id = EXCLUDED.updated_by_user_id
	`
	_, err := r.db.ExecContext(ctx, query, key, []byte(value), updatedByUserID)
	return err
}
