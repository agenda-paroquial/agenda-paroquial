package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/paroquia/agenda-paroquial/internal/config"
)

func TestProtectedRouteInventory(t *testing.T) {
	if os.Getenv("AGENDA_ROUTE_TEST") != "true" {
		t.Skip("set AGENDA_ROUTE_TEST=true with a disposable PostgreSQL database")
	}
	handler, err := New(config.LoadConfig(), false)
	if err != nil {
		t.Fatal(err)
	}
	router := handler.(*gin.Engine)
	public := map[string]bool{
		"GET /health":                       true,
		"POST /api/v1/auth/dev-login":       true,
		"POST /api/v1/auth/login":           true,
		"POST /api/v1/auth/recuperar-senha": true,
		"POST /api/v1/auth/definir-senha":   true,
	}
	count := 0
	for _, route := range router.Routes() {
		name := route.Method + " " + route.Path
		if public[name] || (route.Method == http.MethodGet && strings.HasPrefix(route.Path, "/api/v1/public/")) {
			continue
		}
		count++
		t.Run(name, func(t *testing.T) {
			parts := strings.Split(route.Path, "/")
			for i, part := range parts {
				if strings.HasPrefix(part, ":") {
					parts[i] = "00000000-0000-4000-8000-000000000001"
				}
			}
			path := strings.Join(parts, "/")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(route.Method, path, nil))
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("anonymous request received %d, want 401", response.Code)
			}
		})
	}
	if count == 0 {
		t.Fatal("no protected routes in inventory")
	}
	t.Logf("protected routes checked: %d", count)
}
