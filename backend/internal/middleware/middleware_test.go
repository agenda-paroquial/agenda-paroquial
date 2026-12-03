package middleware

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testUsers struct{ user *models.User }

func (u testUsers) GetUserByID(context.Context, uuid.UUID) (*models.User, error) { return u.user, nil }
func (u testUsers) GetUserBySupabaseID(context.Context, uuid.UUID) (*models.User, error) {
	return u.user, nil
}
func TestAdminAccess(t *testing.T) {
	svc := auth.NewTokenService("test-only-key-012345678901234567890123456789")
	user := &models.User{ID: uuid.New(), Email: "test@example.invalid", Role: models.RoleAdmin, Status: "active"}
	token, err := svc.GenerateToken(user)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, token, role, status string
		want                      int
	}{
		{"anonymous", "", models.RoleAdmin, "active", 401}, {"invalid", "invalid", models.RoleAdmin, "active", 401},
		{"revoked", token, models.RoleAdmin, "inactive", 401}, {"demoted", token, models.RoleCoordinator, "active", 403}, {"authorized", token, models.RoleAdmin, "active", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			current := *user
			current.Role = tc.role
			current.Status = tc.status
			r := gin.New()
			r.GET("/private", RequireAuth(svc, nil, testUsers{&current}), RequireAdmin(), func(c *gin.Context) { c.Status(200) })
			req := httptest.NewRequest(http.MethodGet, "/private", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("got %d want %d", w.Code, tc.want)
			}
		})
	}
}
func TestCORS(t *testing.T) {
	r := gin.New()
	r.Use(CORSMiddleware("https://agenda.example"))
	r.GET("/", func(c *gin.Context) { c.Status(200) })
	for _, origin := range []string{"https://agenda.example", "https://other.example"} {
		req := httptest.NewRequest(http.MethodOptions, "/", nil)
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if origin == "https://agenda.example" && (w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != origin) {
			t.Fatal("allowed origin rejected")
		}
		if origin != "https://agenda.example" && (w.Code != 403 || w.Header().Get("Access-Control-Allow-Origin") != "") {
			t.Fatal("foreign origin allowed")
		}
	}
}
