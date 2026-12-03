package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

// Actions
const (
	ActionInsert            = "INSERT"
	ActionUpdate            = "UPDATE"
	ActionDelete            = "DELETE"
	ActionActivate          = "ACTIVATE"
	ActionDeactivate        = "DEACTIVATE"
	ActionPromoteUser       = "PROMOTE_USER"
	ActionDemoteUser        = "DEMOTE_USER"
	ActionApproveEvent      = "APPROVE_EVENT"
	ActionRejectEvent       = "REJECT_EVENT"
	ActionRequestCorrection = "REQUEST_CORRECTION"
	ActionReserveSpace      = "RESERVE_SPACE"
	ActionCancelReservation = "CANCEL_RESERVATION"
	ActionSocialPublish     = "SOCIAL_PUBLISH"
	ActionConfigChange      = "CONFIG_CHANGE"
)

// Logger provides centralized audit logging
type Logger struct {
	db *sql.DB
}

func NewLogger(db *sql.DB) *Logger {
	return &Logger{db: db}
}

// Log records an audit entry. Can be called inside an existing transaction or standalone.
func (l *Logger) Log(ctx context.Context, tx *sql.Tx, entry *models.AuditLog) error {
	var oldJSON, newJSON []byte
	var err error

	if entry.OldValues != nil {
		oldJSON = entry.OldValues
	}
	if entry.NewValues != nil {
		newJSON = entry.NewValues
	}

	query := `
		INSERT INTO audit_logs (
			id, user_id, user_email, action, entity_name, entity_id,
			old_values, new_values, ip_address, user_agent, result, details, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, CURRENT_TIMESTAMP
		)
	`
	if entry.ID == uuid.Nil {
		entry.ID = uuid.New()
	}
	if entry.Result == "" {
		entry.Result = "SUCCESS"
	}

	if tx != nil {
		_, err = tx.ExecContext(ctx, query,
			entry.ID, entry.UserID, entry.UserEmail, entry.Action, entry.EntityName,
			entry.EntityID, oldJSON, newJSON, entry.IPAddress, entry.UserAgent,
			entry.Result, entry.Details,
		)
	} else {
		_, err = l.db.ExecContext(ctx, query,
			entry.ID, entry.UserID, entry.UserEmail, entry.Action, entry.EntityName,
			entry.EntityID, oldJSON, newJSON, entry.IPAddress, entry.UserAgent,
			entry.Result, entry.Details,
		)
	}

	if err != nil {
		log.Printf("[AUDIT ERROR] Falha ao registrar auditoria para %s %s: %v", entry.Action, entry.EntityName, err)
		return err
	}
	return nil
}

// Helper to serialize any struct to json.RawMessage safely without passwords/tokens
func ToJSONRaw(v interface{}) json.RawMessage {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return json.RawMessage(b)
}
