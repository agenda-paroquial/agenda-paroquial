package handlers

import (
	"github.com/paroquia/agenda-paroquial/internal/models"
	"testing"
)

func TestPublicEventVisibility(t *testing.T) {
	for _, status := range []string{models.EventStatusApproved, models.EventStatusDraft, models.EventStatusPendingApproval, models.EventStatusCancelled, models.EventStatusRejected, models.EventStatusCorrectionRequested} {
		for _, public := range []bool{true, false} {
			e := &models.Event{Status: status, IsPublic: public}
			if publiclyVisible(e) != (public && status == models.EventStatusApproved) {
				t.Fatalf("status %s public %v", status, public)
			}
		}
	}
	if publiclyVisible(nil) {
		t.Fatal("nil event visible")
	}
}
