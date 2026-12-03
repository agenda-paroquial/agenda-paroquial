package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/models"
)

const (
	ContextClaimsKey = "user_claims"
)

// CORSMiddleware sets safe CORS headers for frontend integration
func CORSMiddleware(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		c.Header("Vary", "Origin")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Cache-Control", "no-store")
		if origin != "" && origin == allowedOrigin {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")
		}
		if c.Request.Method == "OPTIONS" {
			if origin != allowedOrigin {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// RequestLogger logs incoming HTTP requests with latency and client IP
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath()
		if path == "" {
			path = "rota não encontrada"
		}

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		log.Printf("[HTTP] %d | %13v | %15s | %-7s %s",
			statusCode, latency, clientIP, method, path,
		)
	}
}

// RequireAuth validates the Bearer JWT token
type UserLookup interface {
	GetUserByID(context.Context, uuid.UUID) (*models.User, error)
	GetUserBySupabaseID(context.Context, uuid.UUID) (*models.User, error)
}

type supabaseSessionLookup interface {
	IsSupabaseSessionLive(context.Context, uuid.UUID, uuid.UUID) (bool, error)
}

func RequireAuth(tokenService *auth.TokenService, supabase *auth.SupabaseAuth, users UserLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Cabeçalho de autorização não fornecido"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Formato de token inválido. Use 'Bearer <token>'"})
			c.Abort()
			return
		}

		var claims *auth.Claims
		var user *models.User
		var err error
		if supabase != nil {
			identity, verifyErr := supabase.Verify(c.Request.Context(), parts[1])
			if verifyErr == nil {
				sessions, ok := users.(supabaseSessionLookup)
				if !ok {
					c.AbortWithStatus(http.StatusServiceUnavailable)
					return
				}
				live, sessionErr := sessions.IsSupabaseSessionLive(c.Request.Context(), identity.SessionID, identity.ID)
				if sessionErr != nil {
					c.AbortWithStatus(http.StatusServiceUnavailable)
					return
				}
				if !live {
					c.AbortWithStatus(http.StatusUnauthorized)
					return
				}
				user, err = users.GetUserBySupabaseID(c.Request.Context(), identity.ID)
				if user != nil && !strings.EqualFold(user.Email, identity.Email) {
					user = nil
				}
			} else {
				err = verifyErr
			}
		} else if tokenService != nil {
			claims, err = tokenService.ValidateToken(parts[1])
			if err == nil {
				user, err = users.GetUserByID(c.Request.Context(), claims.UserID)
			}
		}
		if err != nil || user == nil || user.Status != "active" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Sessão inválida"})
			return
		}
		claims = &auth.Claims{UserID: user.ID, Role: user.Role, Email: user.Email, Name: user.Name, PersonID: user.PersonID}

		c.Set(ContextClaimsKey, claims)
		c.Next()
	}
}

// RequireRole checks if user has one of the required roles
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claimsVal, exists := c.Get(ContextClaimsKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Não autenticado"})
			c.Abort()
			return
		}

		claims, ok := claimsVal.(*auth.Claims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Dados de autenticação inválidos"})
			c.Abort()
			return
		}

		// Admins always have access
		if claims.Role == models.RoleAdmin {
			c.Next()
			return
		}

		for _, r := range roles {
			if claims.Role == r {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error": "Permissão negada. Você não possui autorização para esta operação.",
		})
		c.Abort()
	}
}

// RequireAdmin restricts route strictly to administrators
func RequireAdmin() gin.HandlerFunc {
	return RequireRole(models.RoleAdmin)
}
