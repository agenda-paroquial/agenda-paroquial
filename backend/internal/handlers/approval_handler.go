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

type ApprovalHandler struct {
	approvalRepo *repository.ApprovalRepository
	auditLogger  *audit.Logger
}

func NewApprovalHandler(approvalRepo *repository.ApprovalRepository, auditLogger *audit.Logger) *ApprovalHandler {
	return &ApprovalHandler{
		approvalRepo: approvalRepo,
		auditLogger:  auditLogger,
	}
}

// ListPendingApprovals lists all events awaiting admin review
func (h *ApprovalHandler) ListPendingApprovals(c *gin.Context) {
	events, err := h.approvalRepo.ListPendingApprovals(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, events)
}

// ProcessApproval handles approve, reject, or request correction actions
func (h *ApprovalHandler) ProcessApproval(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de evento inválido"})
		return
	}

	var req struct {
		Decision string `json:"decision"` // approved, rejected, correction_requested
		Notes    string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.approvalRepo.ProcessApproval(ctx, eventID, claims.UserID, req.Decision, req.Notes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao processar aprovação"})
		return
	}

	var action string
	switch req.Decision {
	case models.EventStatusApproved:
		action = audit.ActionApproveEvent
	case models.EventStatusRejected:
		action = audit.ActionRejectEvent
	default:
		action = audit.ActionRequestCorrection
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     action,
		EntityName: "events",
		EntityID:   eventID.String(),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Despacho administrativo: %s. Observações: %s", req.Decision, req.Notes),
	})

	c.JSON(http.StatusOK, gin.H{
		"message":  "Aprovação processada com sucesso",
		"decision": req.Decision,
	})
}

// GetApprovalHistory returns review trail for an event
func (h *ApprovalHandler) GetApprovalHistory(c *gin.Context) {
	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de evento inválido"})
		return
	}

	history, err := h.approvalRepo.GetApprovalHistory(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, history)
}
