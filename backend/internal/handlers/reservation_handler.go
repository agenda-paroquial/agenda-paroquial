package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/audit"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/middleware"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
)

type ReservationHandler struct {
	reservationRepo *repository.ReservationRepository
	auditLogger     *audit.Logger
}

func NewReservationHandler(
	reservationRepo *repository.ReservationRepository,
	auditLogger *audit.Logger,
) *ReservationHandler {
	return &ReservationHandler{
		reservationRepo: reservationRepo,
		auditLogger:     auditLogger,
	}
}

// ListReservations returns reservations with optional filters
func (h *ReservationHandler) ListReservations(c *gin.Context) {
	var spaceID *uuid.UUID
	if v := c.Query("space_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			spaceID = &id
		}
	}
	status := c.Query("status")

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

	list, err := h.reservationRepo.ListReservations(c.Request.Context(), spaceID, status, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// CreateReservation reserves a space
func (h *ReservationHandler) CreateReservation(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var res models.SpaceReservation
	if err := c.ShouldBindJSON(&res); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	if res.SpaceID == uuid.Nil || res.Purpose == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Espaço e finalidade são obrigatórios"})
		return
	}

	if res.EndTime.Before(res.StartTime) || res.EndTime.Equal(res.StartTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Horário final deve ser posterior ao horário inicial"})
		return
	}

	res.RequestedByUserID = claims.UserID
	ctx := c.Request.Context()

	if err := h.reservationRepo.CreateReservation(ctx, &res); err != nil {
		if strings.Contains(err.Error(), "CONFLITO_HORARIO") {
			c.JSON(http.StatusConflict, gin.H{
				"error":           err.Error(),
				"allows_waitlist": strings.Contains(err.Error(), "fila de espera"),
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionReserveSpace,
		EntityName: "space_reservations",
		EntityID:   res.ID.String(),
		NewValues:  audit.ToJSONRaw(res),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Solicitação de reserva de espaço. Status: %s. Finalidade: %s", res.Status, res.Purpose),
	})

	c.JSON(http.StatusCreated, res)
}

// CancelReservation cancels a reservation and triggers waitlist promotion
func (h *ReservationHandler) CancelReservation(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de reserva inválido"})
		return
	}

	ctx := c.Request.Context()
	promotedWaitlist, err := h.reservationRepo.CancelReservation(ctx, id, 24)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao cancelar reserva"})
		return
	}

	details := "Reserva cancelada."
	if promotedWaitlist != nil {
		details += fmt.Sprintf(" Notificado próximo interessado na fila de espera (%s).", promotedWaitlist.ID.String())
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionCancelReservation,
		EntityName: "space_reservations",
		EntityID:   id.String(),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    details,
	})

	c.JSON(http.StatusOK, gin.H{
		"message":           "Reserva cancelada com sucesso",
		"promoted_waitlist": promotedWaitlist,
	})
}
