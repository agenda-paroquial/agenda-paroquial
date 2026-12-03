package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type AuditRepository struct {
	db *sql.DB
}

func NewAuditRepository(db *sql.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

// ListLogs retrieves audit logs with filters. No Update or Delete operations are implemented.
func (r *AuditRepository) ListLogs(
	ctx context.Context,
	userID *uuid.UUID,
	entityName string,
	action string,
	startDate, endDate *time.Time,
	limit, offset int,
) ([]models.AuditLog, int, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	whereClause := "WHERE 1=1"
	var args []interface{}
	idx := 1

	if userID != nil && *userID != uuid.Nil {
		whereClause += fmt.Sprintf(" AND user_id = $%d", idx)
		args = append(args, *userID)
		idx++
	}
	if entityName != "" {
		whereClause += fmt.Sprintf(" AND entity_name = $%d", idx)
		args = append(args, entityName)
		idx++
	}
	if action != "" {
		whereClause += fmt.Sprintf(" AND action = $%d", idx)
		args = append(args, action)
		idx++
	}
	if startDate != nil {
		whereClause += fmt.Sprintf(" AND created_at >= $%d", idx)
		args = append(args, *startDate)
		idx++
	}
	if endDate != nil {
		whereClause += fmt.Sprintf(" AND created_at <= $%d", idx)
		args = append(args, *endDate)
		idx++
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM audit_logs " + whereClause
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Query rows
	query := fmt.Sprintf(`
		SELECT id, user_id, COALESCE(user_email, ''), action, entity_name, COALESCE(entity_id, ''),
		       old_values, new_values, COALESCE(ip_address, ''), COALESCE(user_agent, ''), result, COALESCE(details, ''), created_at
		FROM audit_logs
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("erro ao consultar logs de auditoria: %w", err)
	}
	defer rows.Close()

	logs := []models.AuditLog{}
	for rows.Next() {
		var l models.AuditLog
		var oldRaw, newRaw []byte
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.UserEmail, &l.Action, &l.EntityName, &l.EntityID,
			&oldRaw, &newRaw, &l.IPAddress, &l.UserAgent, &l.Result, &l.Details, &l.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		if len(oldRaw) > 0 {
			l.OldValues = json.RawMessage(oldRaw)
		}
		if len(newRaw) > 0 {
			l.NewValues = json.RawMessage(newRaw)
		}
		logs = append(logs, l)
	}

	return logs, total, nil
}
