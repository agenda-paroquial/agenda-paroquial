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

type UserHandler struct {
	userRepo    *repository.UserRepository
	auditLogger *audit.Logger
}

func NewUserHandler(userRepo *repository.UserRepository, auditLogger *audit.Logger) *UserHandler {
	return &UserHandler{
		userRepo:    userRepo,
		auditLogger: auditLogger,
	}
}

// ListUsers lists all registered users (Admin only)
func (h *UserHandler) ListUsers(c *gin.Context) {
	users, err := h.userRepo.ListUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, users)
}

// UpdateUserRole promotes or demotes a user role enforcing max_admins rule
func (h *UserHandler) UpdateUserRole(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de usuário inválido"})
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	oldUser, err := h.userRepo.GetUserByID(ctx, userID)
	if err != nil || oldUser == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}

	if err := h.userRepo.UpdateUserRole(ctx, userID, req.Role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var action string
	if req.Role == models.RoleAdmin {
		action = audit.ActionPromoteUser
	} else {
		action = audit.ActionDemoteUser
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     action,
		EntityName: "users",
		EntityID:   userID.String(),
		OldValues:  audit.ToJSONRaw(oldUser),
		NewValues:  audit.ToJSONRaw(gin.H{"role": req.Role}),
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    fmt.Sprintf("Alteração de perfil do usuário %s (%s) de '%s' para '%s'.", oldUser.Name, oldUser.Email, oldUser.Role, req.Role),
	})

	c.JSON(http.StatusOK, gin.H{
		"message":  "Perfil atualizado com sucesso",
		"new_role": req.Role,
	})
}
