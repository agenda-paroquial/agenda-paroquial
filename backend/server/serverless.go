package server

import (
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/paroquia/agenda-paroquial/internal/config"
)

type Handler struct {
	mu          sync.Mutex
	router      http.Handler
	lastAttempt time.Time
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	if h.router == nil && time.Since(h.lastAttempt) >= 5*time.Second {
		h.lastAttempt = time.Now()
		if os.Getenv("ENVIRONMENT") == "production" && os.Getenv("DATABASE_URL") != "" && os.Getenv("SUPABASE_URL") != "" {
			router, err := New(config.LoadConfig(), false)
			if err != nil {
				log.Print(err)
			} else {
				h.router = router
			}
		}
	}
	router := h.router
	h.mu.Unlock()
	if router == nil {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "Serviço temporariamente indisponível", http.StatusServiceUnavailable)
		return
	}
	router.ServeHTTP(w, r)
}
