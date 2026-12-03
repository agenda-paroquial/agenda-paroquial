package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/audit"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/middleware"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
	"github.com/paroquia/agenda-paroquial/internal/services"
)

type EventHandler struct {
	eventRepo       *repository.EventRepository
	calendarService *services.CalendarService
	auditLogger     *audit.Logger
}

func NewEventHandler(
	eventRepo *repository.EventRepository,
	calendarService *services.CalendarService,
	auditLogger *audit.Logger,
) *EventHandler {
	return &EventHandler{
		eventRepo:       eventRepo,
		calendarService: calendarService,
		auditLogger:     auditLogger,
	}
}

// ListPublicEvents returns approved and non-approval public events for calendar
func (h *EventHandler) ListPublicEvents(c *gin.Context) {
	var commID, pastID, typeID *uuid.UUID

	if v := c.Query("community_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			commID = &id
		}
	}
	if v := c.Query("pastoral_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			pastID = &id
		}
	}
	if v := c.Query("event_type_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			typeID = &id
		}
	}

	search := c.Query("search")

	var startDate, endDate *time.Time
	if v := c.Query("start_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			startDate = &t
		}
	}
	if v := c.Query("end_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			endDate = &t
		}
	}

	events, err := h.eventRepo.ListPublicEvents(c.Request.Context(), commID, pastID, typeID, search, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, events)
}

// ListAdminEvents returns events for administrative panel
func (h *EventHandler) ListAdminEvents(c *gin.Context) {
	status := c.Query("status")
	var commID, pastID *uuid.UUID

	if v := c.Query("community_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			commID = &id
		}
	}
	if v := c.Query("pastoral_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			pastID = &id
		}
	}

	var startDate, endDate *time.Time
	if v := c.Query("start_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			startDate = &t
		}
	}
	if v := c.Query("end_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			endDate = &t
		}
	}

	events, err := h.eventRepo.ListAdminEvents(c.Request.Context(), status, commID, pastID, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, events)
}

// GetEventByID returns full details of an event
func (h *EventHandler) GetEventByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	event, err := h.eventRepo.GetEventByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	if !publiclyVisible(event) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Evento não encontrado"})
		return
	}
	event.PreviousVersionData = nil
	event.CreatedByUserID = nil
	event.CreatedByUserName = ""
	c.JSON(http.StatusOK, event)
}

// CreateEvent creates an event with approval and visibility business logic
func (h *EventHandler) CreateEvent(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var event models.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	if event.Title == "" || event.CommunityID == uuid.Nil || event.EventTypeID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Título, comunidade e tipo de evento são obrigatórios"})
		return
	}

	if event.StartDate.IsZero() || !event.EndDate.After(event.StartDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "A data/hora de término deve ser posterior ao início"})
		return
	}

	event.CreatedByUserID = &claims.UserID
	ctx := c.Request.Context()

	if err := h.eventRepo.CreateEvent(ctx, &event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar evento"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionInsert,
		EntityName: "events",
		EntityID:   event.ID.String(),
		NewValues:  audit.ToJSONRaw(event),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Evento '%s' cadastrado com status inicial '%s'.", event.Title, event.Status),
	})

	c.JSON(http.StatusCreated, event)
}

// UpdateEvent updates an event, triggering re-approval if necessary
func (h *EventHandler) UpdateEvent(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var event models.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}
	event.ID = id

	if event.StartDate.IsZero() || !event.EndDate.After(event.StartDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "A data/hora de término deve ser posterior ao início"})
		return
	}

	ctx := c.Request.Context()
	old, _ := h.eventRepo.GetEventByID(ctx, id)

	if err := h.eventRepo.UpdateEvent(ctx, &event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar evento"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionUpdate,
		EntityName: "events",
		EntityID:   event.ID.String(),
		OldValues:  audit.ToJSONRaw(old),
		NewValues:  audit.ToJSONRaw(event),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Evento '%s' atualizado. Reavaliação de aprovação acionada se aplicável.", event.Title),
	})

	c.JSON(http.StatusOK, event)
}

// DuplicateForNextYear duplicates event for next year
func (h *EventHandler) DuplicateForNextYear(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	ctx := c.Request.Context()
	newEvent, err := h.eventRepo.DuplicateForNextYear(ctx, id, claims.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao duplicar evento"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionInsert,
		EntityName: "events",
		EntityID:   newEvent.ID.String(),
		NewValues:  audit.ToJSONRaw(newEvent),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Evento duplicado para o próximo ano a partir de %s", id.String()),
	})

	c.JSON(http.StatusCreated, newEvent)
}

// GetGoogleCalendarURL returns Google Calendar redirect link
func (h *EventHandler) GetGoogleCalendarURL(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	event, err := h.eventRepo.GetEventByID(c.Request.Context(), id)
	if err != nil || !publiclyVisible(event) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Evento não encontrado"})
		return
	}

	url := h.calendarService.GenerateGoogleCalendarURL(event)
	c.JSON(http.StatusOK, gin.H{"google_calendar_url": url})
}

// DownloadICS exports standard .ics file with 2, 7, 15 day reminders
func (h *EventHandler) DownloadICS(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	event, err := h.eventRepo.GetEventByID(c.Request.Context(), id)
	if err != nil || !publiclyVisible(event) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Evento não encontrado"})
		return
	}

	icsContent := h.calendarService.GenerateICS(event, "Paróquia São José Operário")

	filename := fmt.Sprintf("evento_%s.ics", event.ID.String())
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(http.StatusOK, "text/calendar; charset=utf-8", []byte(icsContent))
}

// Public detail and calendar exports use the same conservative publication rule.
func publiclyVisible(e *models.Event) bool {
	return e != nil && e.IsPublic && e.Status == models.EventStatusApproved
}
