package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/paroquia/agenda-paroquial/internal/audit"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/middleware"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
)

type SettingsHandler struct {
	settingsRepo *repository.SettingsRepository
	auditLogger  *audit.Logger
}

func NewSettingsHandler(settingsRepo *repository.SettingsRepository, auditLogger *audit.Logger) *SettingsHandler {
	return &SettingsHandler{
		settingsRepo: settingsRepo,
		auditLogger:  auditLogger,
	}
}

// GetAllSettings returns all configurations
func (h *SettingsHandler) GetAllSettings(c *gin.Context) {
	settings, err := h.settingsRepo.GetAllSettings(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Não foi possível concluir a operação"})
		return
	}
	c.JSON(http.StatusOK, settings)
}

// UpdateSetting updates a configuration parameter (Admin only)
func (h *SettingsHandler) UpdateSetting(c *gin.Context) {
	claims := c.MustGet(middleware.ContextClaimsKey).(*auth.Claims)
	key := c.Param("key")

	var req struct {
		Value json.RawMessage `json:"value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload inválido: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.settingsRepo.UpdateSetting(ctx, key, req.Value, claims.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar configuração"})
		return
	}

	_ = h.auditLogger.Log(ctx, nil, &models.AuditLog{
		UserID:     &claims.UserID,
		UserEmail:  claims.Email,
		Action:     audit.ActionConfigChange,
		EntityName: "system_settings",
		EntityID:   key,
		NewValues:  req.Value,
		IPAddress:  c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Details:    "Configuração global atualizada: " + key,
	})

	c.JSON(http.StatusOK, gin.H{"message": "Configuração atualizada com sucesso"})
}
