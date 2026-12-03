package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/audit"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/middleware"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
)

type SpaceHandler struct {
	spaceRepo   *repository.SpaceRepository
	auditLogger *audit.Logger
}

func NewSpaceHandler(spaceRepo *repository.SpaceRepository, auditLogger *audit.Logger) *SpaceHandler {
	return &SpaceHandler{
		spaceRepo:   spaceRepo,
		auditLogger: auditLogger,
	}
}

// ListSpaces returns physical spaces
func (h *SpaceHandler) ListSpaces(c *gin.Context) {
	var commID *uuid.UUID
	if commIDStr := c.Query("community_id"); commIDStr != "" {
		if id, err := uuid.Parse(commIDStr); err == nil {
			commID = &id
		}
	}
	onlyReservable := c.Query("reservable_only") == "true"

	spaces, err := h.spaceRepo.ListSpaces(c.Request.Context(), commID, onlyReservable)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, spaces)
}

// GetSpace returns single space
func (h *SpaceHandler) GetSpace(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	space, err := h.spaceRepo.GetSpaceByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	if space == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Espaço não encontrado"})
		return
	}
	c.JSON(http.StatusOK, space)
}

// CreateSpace creates a space (Admin only)
func (h *SpaceHandler) CreateSpace(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var s models.Space
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.spaceRepo.CreateSpace(ctx, &s); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar espaço"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionInsert,
		EntityName: "spaces",
		EntityID:   s.ID.String(),
		NewValues:  audit.ToJSONRaw(s),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Novo espaço cadastrado: " + s.Name,
	})

	c.JSON(http.StatusCreated, s)
}

// UpdateSpace updates a space (Admin only)
func (h *SpaceHandler) UpdateSpace(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var s models.Space
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}
	s.ID = id

	ctx := c.Request.Context()
	old, _ := h.spaceRepo.GetSpaceByID(ctx, id)

	if err := h.spaceRepo.UpdateSpace(ctx, &s); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar espaço"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionUpdate,
		EntityName: "spaces",
		EntityID:   s.ID.String(),
		OldValues:  audit.ToJSONRaw(old),
		NewValues:  audit.ToJSONRaw(s),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Espaço atualizado: " + s.Name,
	})

	c.JSON(http.StatusOK, s)
}
