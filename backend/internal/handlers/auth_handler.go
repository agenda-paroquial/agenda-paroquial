package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/paroquia/agenda-paroquial/internal/audit"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/middleware"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/repository"
)

type AuthHandler struct {
	userRepo     *repository.UserRepository
	tokenService *auth.TokenService
	auditLogger  *audit.Logger
	supabase     *auth.SupabaseAuth
}

func NewAuthHandler(
	userRepo *repository.UserRepository,
	tokenService *auth.TokenService,
	auditLogger *audit.Logger,
	supabase *auth.SupabaseAuth,
) *AuthHandler {
	return &AuthHandler{
		userRepo:     userRepo,
		tokenService: tokenService,
		auditLogger:  auditLogger,
		supabase:     supabase,
	}
}

// DevLogin allows quick switching between seeded accounts in development / testing
func (h *AuthHandler) DevLogin(c *gin.Context) {
	var req struct {
		Role string `json:"role"` // admin, coordinator, substitute, common_user
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Role necessária"})
		return
	}

	var email string
	switch req.Role {
	case models.RoleAdmin:
		email = "padre.roberto@gmail.com"
	case models.RoleCoordinator:
		email = "carlos.pastoral@gmail.com"
	case models.RoleSubstitute:
		email = "anapaula.suplente@gmail.com"
	default:
		email = "joao.participante@gmail.com"
	}

	ctx := c.Request.Context()
	user, err := h.userRepo.GetUserByEmail(ctx, email)
	if err != nil || user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário de teste não encontrado"})
		return
	}

	token, err := h.tokenService.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao gerar token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user,
	})
}

// GetMe returns authenticated user info
func (h *AuthHandler) GetMe(c *gin.Context) {
	claimsVal, exists := c.Get(middleware.ContextClaimsKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Não autenticado"})
		return
	}
	claims := claimsVal.(*auth.Claims)

	user, err := h.userRepo.GetUserByID(c.Request.Context(), claims.UserID)
	if err != nil || user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) LoginPassword(c *gin.Context) {
	if h.supabase == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Autenticação indisponível"})
		return
	}
	var req struct {
		Email    string `json:"email" binding:"required,email,max=150"`
		Password string `json:"password" binding:"required,max=1024"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Credenciais inválidas"})
		return
	}
	ctx := c.Request.Context()
	token, err := h.supabase.SignIn(ctx, strings.TrimSpace(req.Email), req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Não foi possível entrar"})
		return
	}
	identity, err := h.supabase.Verify(ctx, token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Não foi possível entrar"})
		return
	}
	user, err := h.userRepo.GetUserBySupabaseID(ctx, identity.ID)
	if err != nil || user == nil || user.Status != "active" || !strings.EqualFold(user.Email, identity.Email) {
		_ = h.supabase.SignOut(ctx, token)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Não foi possível entrar"})
		return
	}
	_ = h.userRepo.UpdateLastLogin(ctx, user.ID)
	c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	if h.supabase != nil {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) == 2 {
			if err := h.supabase.SignOut(c.Request.Context(), parts[1]); err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"error": "Não foi possível encerrar a sessão no servidor"})
				return
			}
		}
	}
	c.Status(http.StatusNoContent)
}

// RequestPasswordRecovery responds uniformly for unknown and inactive identities.
func (h *AuthHandler) RequestPasswordRecovery(c *gin.Context) {
	if h.supabase == nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	var req struct {
		Email string `json:"email" binding:"required,email,max=150"`
	}
	if c.ShouldBindJSON(&req) != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	// Supabase handles issuance throttling and returns the same response for unknown addresses.
	_ = h.supabase.SendRecovery(c.Request.Context(), strings.TrimSpace(req.Email))
	c.Status(http.StatusAccepted)
}

func (h *AuthHandler) SetPassword(c *gin.Context) {
	if h.supabase == nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	var req struct {
		Kind     string `json:"type" binding:"required,oneof=invite recovery"`
		Hash     string `json:"token_hash" binding:"required,min=20,max=256,alphanum"`
		Password string `json:"password" binding:"required,min=12,max=72"`
	}
	if c.ShouldBindJSON(&req) != nil || len(req.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Link ou senha inválidos"})
		return
	}
	ctx := c.Request.Context()
	token, err := h.supabase.VerifyPasswordLink(ctx, req.Kind, req.Hash)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Link inválido ou expirado"})
		return
	}
	defer h.supabase.SignOut(ctx, token)
	identity, err := h.supabase.Verify(ctx, token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Link inválido ou expirado"})
		return
	}
	user, err := h.userRepo.GetUserBySupabaseID(ctx, identity.ID)
	if err != nil || user == nil || user.Status != "active" || !strings.EqualFold(user.Email, identity.Email) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Link inválido ou expirado"})
		return
	}
	if err := h.supabase.SetPassword(ctx, token, req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Não foi possível definir a senha. Solicite um novo link."})
		return
	}
	c.Status(http.StatusNoContent)
}
