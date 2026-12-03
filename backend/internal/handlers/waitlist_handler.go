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
)

type WaitlistHandler struct {
	waitlistRepo *repository.WaitlistRepository
	auditLogger  *audit.Logger
}

func NewWaitlistHandler(waitlistRepo *repository.WaitlistRepository, auditLogger *audit.Logger) *WaitlistHandler {
	return &WaitlistHandler{
		waitlistRepo: waitlistRepo,
		auditLogger:  auditLogger,
	}
}

// AddToWaitlist enters a user into the waitlist queue for a space
func (h *WaitlistHandler) AddToWaitlist(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)

	var w models.SpaceWaitlist
	if err := c.ShouldBindJSON(&w); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	w.RequestedByUserID = claims.UserID
	ctx := c.Request.Context()

	if err := h.waitlistRepo.AddToWaitlist(ctx, &w); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao ingressar na fila"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionReserveSpace,
		EntityName: "space_waitlist",
		EntityID:   w.ID.String(),
		NewValues:  audit.ToJSONRaw(w),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Entrada na fila de espera registrada.",
	})

	c.JSON(http.StatusCreated, w)
}

// ListWaitlist lists waitlist items
func (h *WaitlistHandler) ListWaitlist(c *gin.Context) {
	var spaceID, userID *uuid.UUID
	if v := c.Query("space_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			spaceID = &id
		}
	}
	if v := c.Query("user_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			userID = &id
		}
	}

	list, err := h.waitlistRepo.ListWaitlist(c.Request.Context(), spaceID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// ConfirmWaitlistSlot confirms reservation when a user accepts their notified slot
func (h *WaitlistHandler) ConfirmWaitlistSlot(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de fila inválido"})
		return
	}

	ctx := c.Request.Context()
	reservation, err := h.waitlistRepo.ConfirmWaitlistSlot(ctx, id, claims.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionReserveSpace,
		EntityName: "space_waitlist",
		EntityID:   id.String(),
		NewValues:  audit.ToJSONRaw(reservation),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Fila de espera confirmada e convertida na reserva %s.", reservation.ID.String()),
	})

	c.JSON(http.StatusOK, gin.H{
		"message":     "Horário aceito com sucesso! Reserva confirmada.",
		"reservation": reservation,
	})
}
