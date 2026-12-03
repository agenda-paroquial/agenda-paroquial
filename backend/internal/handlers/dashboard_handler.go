package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	db *sql.DB
}

func NewDashboardHandler(db *sql.DB) *DashboardHandler {
	return &DashboardHandler{db: db}
}

type DashboardMetrics struct {
	UpcomingEventsCount    int `json:"upcoming_events_count"`
	PendingApprovalsCount  int `json:"pending_approvals_count"`
	PendingReservations    int `json:"pending_reservations_count"`
	ActivePastoralsCount   int `json:"active_pastorals_count"`
	TotalParticipantsCount int `json:"total_participants_count"`
	WaitlistCount          int `json:"waitlist_count"`
}

// GetMetrics returns dashboard statistics
func (h *DashboardHandler) GetMetrics(c *gin.Context) {
	ctx := c.Request.Context()
	metrics := DashboardMetrics{}

	_ = h.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM events WHERE end_date >= CURRENT_TIMESTAMP AND status = 'approved'
	`).Scan(&metrics.UpcomingEventsCount)

	_ = h.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM events WHERE status = 'pending_approval'
	`).Scan(&metrics.PendingApprovalsCount)

	_ = h.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM space_reservations WHERE status = 'pending_approval'
	`).Scan(&metrics.PendingReservations)

	_ = h.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM pastorals WHERE status = 'active'
	`).Scan(&metrics.ActivePastoralsCount)

	_ = h.db.QueryRowContext(ctx, `
		SELECT COUNT(DISTINCT person_id) FROM pastoral_members WHERE status = 'active'
	`).Scan(&metrics.TotalParticipantsCount)

	_ = h.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM space_waitlist WHERE status IN ('waiting', 'notified')
	`).Scan(&metrics.WaitlistCount)

	c.JSON(http.StatusOK, metrics)
}
