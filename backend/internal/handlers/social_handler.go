package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/audit"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/middleware"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
	"github.com/paroquia/agenda-paroquial/internal/services"
)

type SocialHandler struct {
	socialRepo    *repository.SocialRepository
	socialService *services.SocialService
	auditLogger   *audit.Logger
}

func NewSocialHandler(
	socialRepo *repository.SocialRepository,
	socialService *services.SocialService,
	auditLogger *audit.Logger,
) *SocialHandler {
	return &SocialHandler{
		socialRepo:    socialRepo,
		socialService: socialService,
		auditLogger:   auditLogger,
	}
}

// ListAccounts lists social media accounts
func (h *SocialHandler) ListAccounts(c *gin.Context) {
	entityType := c.Query("entity_type")
	var entityID *uuid.UUID
	if v := c.Query("entity_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			entityID = &id
		}
	}

	accounts, err := h.socialRepo.ListAccounts(c.Request.Context(), entityType, entityID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, accounts)
}

// CreateAccount registers a social account
func (h *SocialHandler) CreateAccount(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var a models.SocialAccount
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.socialRepo.CreateAccount(ctx, &a); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao vincular rede social"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionConfigChange,
		EntityName: "social_accounts",
		EntityID:   a.ID.String(),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Conta de rede social vinculada: %s (%s)", a.AccountName, a.Platform),
	})

	c.JSON(http.StatusCreated, a)
}

// PublishEvent publishes event to Instagram/Facebook via official Meta API
func (h *SocialHandler) PublishEvent(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var req struct {
		EventID         uuid.UUID `json:"event_id"`
		SocialAccountID uuid.UUID `json:"social_account_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	pub, err := h.socialService.PublishEvent(ctx, req.EventID, req.SocialAccountID, claims.UserID)
	if pub == nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Não foi possível publicar o evento"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionSocialPublish,
		EntityName: "social_publications",
		EntityID:   req.EventID.String(),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Publicação solicitada para o evento %s na conta %s. Resultado: %s", req.EventID.String(), req.SocialAccountID.String(), pub.Status),
	})

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error":       "Não foi possível publicar o evento",
			"publication": pub,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Evento publicado com sucesso na rede social!",
		"publication": pub,
	})
}

// ListPublications returns publication history for an event
func (h *SocialHandler) ListPublications(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("event_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de evento inválido"})
		return
	}

	pubs, err := h.socialRepo.ListEventPublications(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, pubs)
}
