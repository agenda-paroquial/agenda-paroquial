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

type EventTypeHandler struct {
	eventTypeRepo *repository.EventTypeRepository
	auditLogger   *audit.Logger
}

func NewEventTypeHandler(eventTypeRepo *repository.EventTypeRepository, auditLogger *audit.Logger) *EventTypeHandler {
	return &EventTypeHandler{
		eventTypeRepo: eventTypeRepo,
		auditLogger:   auditLogger,
	}
}

// ListEventTypes lists event types
func (h *EventTypeHandler) ListEventTypes(c *gin.Context) {
	onlyActive := c.Query("all") != "true"
	types, err := h.eventTypeRepo.ListEventTypes(c.Request.Context(), onlyActive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, types)
}

// UpdateEventType updates approval requirement or description (Admin only)
func (h *EventTypeHandler) UpdateEventType(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var t models.EventType
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}
	t.ID = id

	ctx := c.Request.Context()
	old, _ := h.eventTypeRepo.GetEventTypeByID(ctx, id)

	if err := h.eventTypeRepo.UpdateEventType(ctx, &t); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar tipo de evento"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionConfigChange,
		EntityName: "event_types",
		EntityID:   t.ID.String(),
		OldValues:  audit.ToJSONRaw(old),
		NewValues:  audit.ToJSONRaw(t),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Configuração de tipo de evento alterada. Exige aprovação: " + map[bool]string{true: "SIM", false: "NÃO"}[t.RequiresApproval],
	})

	c.JSON(http.StatusOK, t)
}
