package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type SocialRepository struct {
	db *sql.DB
}

func NewSocialRepository(db *sql.DB) *SocialRepository {
	return &SocialRepository{db: db}
}

// ListAccounts returns connected Facebook/Instagram accounts for communities or parish
func (r *SocialRepository) ListAccounts(ctx context.Context, entityType string, entityID *uuid.UUID) ([]models.SocialAccount, error) {
	query := `
		SELECT id, entity_type, entity_id, platform, account_name,
		       page_id_or_ig_id, status, created_at, updated_at
		FROM social_accounts
		WHERE 1=1
	`
	var args []interface{}
	idx := 1

	if entityType != "" {
		query += fmt.Sprintf(" AND entity_type = $%d", idx)
		args = append(args, entityType)
		idx++
	}
	if entityID != nil && *entityID != uuid.Nil {
		query += fmt.Sprintf(" AND entity_id = $%d", idx)
		args = append(args, *entityID)
		idx++
	}

	query += " ORDER BY platform ASC, account_name ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar contas de redes sociais: %w", err)
	}
	defer rows.Close()

	list := []models.SocialAccount{}
	for rows.Next() {
		var a models.SocialAccount
		if err := rows.Scan(
			&a.ID, &a.EntityType, &a.EntityID, &a.Platform, &a.AccountName,
			&a.PageIDOrIGID, &a.Status, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}

// CreateAccount saves a social media link/token
func (r *SocialRepository) CreateAccount(ctx context.Context, a *models.SocialAccount) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	query := `
		INSERT INTO social_accounts (
			id, entity_type, entity_id, platform, account_name,
			page_id_or_ig_id, access_token, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
	`
	_, err := r.db.ExecContext(ctx, query,
		a.ID, a.EntityType, a.EntityID, a.Platform, a.AccountName,
		a.PageIDOrIGID, a.AccessToken, a.Status,
	)
	return err
}

// RecordPublication stores a publication attempt and its result
func (r *SocialRepository) RecordPublication(ctx context.Context, pub *models.SocialPublication) error {
	if pub.ID == uuid.Nil {
		pub.ID = uuid.New()
	}
	query := `
		INSERT INTO social_publications (
			id, event_id, social_account_id, platform, post_id, post_url,
			status, error_message, published_by_user_id, published_at, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, CURRENT_TIMESTAMP
		)
	`
	_, err := r.db.ExecContext(ctx, query,
		pub.ID, pub.EventID, pub.SocialAccountID, pub.Platform,
		pub.PostID, pub.PostURL, pub.Status, pub.ErrorMessage,
		pub.PublishedByUserID, pub.PublishedAt,
	)
	return err
}

// ListEventPublications returns publication history for an event
func (r *SocialRepository) ListEventPublications(ctx context.Context, eventID uuid.UUID) ([]models.SocialPublication, error) {
	query := `
		SELECT id, event_id, social_account_id, platform, COALESCE(post_id, ''), COALESCE(post_url, ''),
		       status, COALESCE(error_message, ''), published_by_user_id, published_at, created_at
		FROM social_publications
		WHERE event_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.SocialPublication{}
	for rows.Next() {
		var p models.SocialPublication
		if err := rows.Scan(
			&p.ID, &p.EventID, &p.SocialAccountID, &p.Platform,
			&p.PostID, &p.PostURL, &p.Status, &p.ErrorMessage,
			&p.PublishedByUserID, &p.PublishedAt, &p.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}
