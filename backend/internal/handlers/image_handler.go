package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/audit"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/middleware"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
	"github.com/paroquia/agenda-paroquial/internal/uploads"
)

type ImageHandler struct {
	imageRepo     *repository.ImageRepository
	uploadService *uploads.UploadService
	auditLogger   *audit.Logger
}

func NewImageHandler(
	imageRepo *repository.ImageRepository,
	uploadService *uploads.UploadService,
	auditLogger *audit.Logger,
) *ImageHandler {
	return &ImageHandler{
		imageRepo:     imageRepo,
		uploadService: uploadService,
		auditLogger:   auditLogger,
	}
}

// UploadImage handles file upload and registers gallery item
func (h *ImageHandler) UploadImage(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	entityType := c.PostForm("entity_type")
	entityIDStr := c.PostForm("entity_id")
	isMain := c.PostForm("is_main") == "true"
	orderStr := c.PostForm("display_order")

	entityID, err := uuid.Parse(entityIDStr)
	if err != nil || !validImageEntity(entityType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "entity_id inválido"})
		return
	}

	displayOrder := 0
	if orderStr != "" {
		displayOrder, _ = strconv.Atoi(orderStr)
	}

	fileHeader, err := c.FormFile("file")
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Arquivo não enviado ou acima do limite"})
		return
	}

	filePath, mimeType, size, err := h.uploadService.SaveFile(c.Request.Context(), fileHeader, c.GetHeader("Authorization"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Falha na validação do arquivo: " + err.Error()})
		return
	}

	img := models.Image{
		ID:           uuid.New(),
		EntityType:   entityType,
		EntityID:     entityID,
		FilePath:     filePath,
		FileName:     fileHeader.Filename,
		FileSize:     size,
		MimeType:     mimeType,
		DisplayOrder: displayOrder,
		IsMain:       isMain,
	}

	ctx := c.Request.Context()
	if err := h.imageRepo.AddImage(ctx, &img); err != nil {
		_ = h.uploadService.Delete(ctx, filePath, c.GetHeader("Authorization"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao salvar metadados da imagem"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionInsert,
		EntityName: "images",
		EntityID:   img.ID.String(),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Upload de imagem para %s (%s). Arquivo: %s", entityType, entityIDStr, fileHeader.Filename),
	})

	c.JSON(http.StatusCreated, img)
}

// ListImages returns images for an entity
func (h *ImageHandler) ListImages(c *gin.Context) {
	entityType := c.Query("entity_type")
	entityIDStr := c.Query("entity_id")
	entityID, err := uuid.Parse(entityIDStr)
	if err != nil || !validImageEntity(entityType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "entity_id inválido"})
		return
	}

	images, err := h.imageRepo.ListImages(c.Request.Context(), entityType, entityID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao consultar imagens"})
		return
	}
	c.JSON(http.StatusOK, images)
}

// SetMainImage sets image as primary
func (h *ImageHandler) SetMainImage(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	imageID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de imagem inválido"})
		return
	}

	var req struct {
		EntityType string    `json:"entity_type"`
		EntityID   uuid.UUID `json:"entity_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.imageRepo.SetMainImage(ctx, imageID, req.EntityType, req.EntityID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao definir imagem principal"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionUpdate,
		EntityName: "images",
		EntityID:   imageID.String(),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Imagem definida como foto principal.",
	})

	c.JSON(http.StatusOK, gin.H{"message": "Imagem definida como principal com sucesso"})
}

// DeleteImage deletes image
func (h *ImageHandler) DeleteImage(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	imageID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de imagem inválido"})
		return
	}

	ctx := c.Request.Context()
	authorization := c.GetHeader("Authorization")
	filePath, err := h.imageRepo.DeleteImage(ctx, imageID, func(ctx context.Context, path string) error {
		return h.uploadService.Delete(ctx, path, authorization)
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao excluir imagem"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionDelete,
		EntityName: "images",
		EntityID:   imageID.String(),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Imagem excluída: " + filePath,
	})

	c.JSON(http.StatusOK, gin.H{"message": "Imagem excluída com sucesso"})
}

func validImageEntity(kind string) bool {
	switch kind {
	case "parish", "community", "pastoral", "event", "space":
		return true
	default:
		return false
	}
}

func (h *ImageHandler) GetImageFile(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	ctx := c.Request.Context()
	path, mime, err := h.imageRepo.GetFile(ctx, id)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	switch mime {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
	default:
		c.Status(http.StatusNotFound)
		return
	}
	file, err := h.uploadService.Open(ctx, path, c.GetHeader("Authorization"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer file.Close()
	c.Header("Content-Type", mime)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	_, _ = io.Copy(c.Writer, io.LimitReader(file, uploads.MaxSize))
}
