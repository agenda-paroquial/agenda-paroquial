package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

type ImageRepository struct {
	db *sql.DB
}

func NewImageRepository(db *sql.DB) *ImageRepository {
	return &ImageRepository{db: db}
}

// ListImages returns gallery images for an entity
func (r *ImageRepository) ListImages(ctx context.Context, entityType string, entityID uuid.UUID) ([]models.Image, error) {
	query := `
		SELECT id, entity_type, entity_id, file_path, file_name,
		       file_size, mime_type, display_order, is_main, created_at
		FROM images
		WHERE entity_type = $1 AND entity_id = $2
		ORDER BY is_main DESC, display_order ASC, created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar imagens: %w", err)
	}
	defer rows.Close()

	images := []models.Image{}
	for rows.Next() {
		var img models.Image
		if err := rows.Scan(
			&img.ID, &img.EntityType, &img.EntityID, &img.FilePath, &img.FileName,
			&img.FileSize, &img.MimeType, &img.DisplayOrder, &img.IsMain, &img.CreatedAt,
		); err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, rows.Err()
}

// AddImage saves an image metadata record
func (r *ImageRepository) AddImage(ctx context.Context, img *models.Image) error {
	if img.ID == uuid.Nil {
		img.ID = uuid.New()
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if img.IsMain {
		// Demote other main images for this entity
		if _, err = tx.ExecContext(ctx, `UPDATE images SET is_main = FALSE WHERE entity_type = $1 AND entity_id = $2`, img.EntityType, img.EntityID); err != nil {
			return err
		}
	}

	query := `
		INSERT INTO images (
			id, entity_type, entity_id, file_path, file_name,
			file_size, mime_type, display_order, is_main, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP
		)
	`
	_, err = tx.ExecContext(ctx, query,
		img.ID, img.EntityType, img.EntityID, img.FilePath, img.FileName,
		img.FileSize, img.MimeType, img.DisplayOrder, img.IsMain,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// SetMainImage sets an image as primary and removes primary flag from others
func (r *ImageRepository) SetMainImage(ctx context.Context, imageID uuid.UUID, entityType string, entityID uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var id uuid.UUID
	if err := tx.QueryRowContext(ctx, `SELECT id FROM images WHERE id=$1 AND entity_type=$2 AND entity_id=$3 FOR UPDATE`, imageID, entityType, entityID).Scan(&id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE images SET is_main = (id=$1) WHERE entity_type=$2 AND entity_id=$3`, id, entityType, entityID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *ImageRepository) GetFile(ctx context.Context, id uuid.UUID) (path string, mime string, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT file_path, mime_type FROM images WHERE id=$1`, id).Scan(&path, &mime)
	return
}

func (r *ImageRepository) DeleteImage(ctx context.Context, id uuid.UUID, remove func(context.Context, string) error) (string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var path string
	if err := tx.QueryRowContext(ctx, `DELETE FROM images WHERE id=$1 RETURNING file_path`, id).Scan(&path); err != nil {
		return "", err
	}
	if err := remove(ctx, path); err != nil {
		return "", err
	}
	return path, tx.Commit()
}
