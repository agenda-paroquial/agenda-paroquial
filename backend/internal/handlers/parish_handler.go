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

type ParishHandler struct {
	parishRepo  *repository.ParishRepository
	auditLogger *audit.Logger
}

func NewParishHandler(parishRepo *repository.ParishRepository, auditLogger *audit.Logger) *ParishHandler {
	return &ParishHandler{
		parishRepo:  parishRepo,
		auditLogger: auditLogger,
	}
}

// GetParish returns parish details
func (h *ParishHandler) GetParish(c *gin.Context) {
	p, err := h.parishRepo.GetParish(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	if p == nil || !p.IsActive {
		c.JSON(http.StatusNotFound, gin.H{"error": "Paróquia não configurada"})
		return
	}
	c.JSON(http.StatusOK, p)
}

// UpdateParish updates parish profile (Admin only)
func (h *ParishHandler) UpdateParish(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var p models.Parish
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	old, _ := h.parishRepo.GetParish(ctx)

	if err := h.parishRepo.UpdateParish(ctx, &p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar dados da paróquia"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionUpdate,
		EntityName: "parishes",
		EntityID:   p.ID.String(),
		OldValues:  audit.ToJSONRaw(old),
		NewValues:  audit.ToJSONRaw(p),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Atualização cadastral da Paróquia pelo Administrador.",
	})

	c.JSON(http.StatusOK, p)
}

// ListCommunities returns all communities
func (h *ParishHandler) ListCommunities(c *gin.Context) {
	onlyActive := true
	list, err := h.parishRepo.ListCommunities(c.Request.Context(), onlyActive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// GetCommunity returns single community
func (h *ParishHandler) GetCommunity(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	comm, err := h.parishRepo.GetCommunityByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	if comm == nil || comm.Status != "active" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Comunidade não encontrada"})
		return
	}
	c.JSON(http.StatusOK, comm)
}

// CreateCommunity creates community (Admin only)
func (h *ParishHandler) CreateCommunity(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var comm models.Community
	if err := c.ShouldBindJSON(&comm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.parishRepo.CreateCommunity(ctx, &comm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar comunidade"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionInsert,
		EntityName: "communities",
		EntityID:   comm.ID.String(),
		NewValues:  audit.ToJSONRaw(comm),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Nova comunidade cadastrada: " + comm.Name,
	})

	c.JSON(http.StatusCreated, comm)
}

// UpdateCommunity updates community (Admin only)
func (h *ParishHandler) UpdateCommunity(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var comm models.Community
	if err := c.ShouldBindJSON(&comm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}
	comm.ID = id

	ctx := c.Request.Context()
	old, _ := h.parishRepo.GetCommunityByID(ctx, id)

	if err := h.parishRepo.UpdateCommunity(ctx, &comm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar comunidade"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionUpdate,
		EntityName: "communities",
		EntityID:   comm.ID.String(),
		OldValues:  audit.ToJSONRaw(old),
		NewValues:  audit.ToJSONRaw(comm),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Comunidade atualizada: " + comm.Name,
	})

	c.JSON(http.StatusOK, comm)
}
