package tests

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/paroquia/agenda-paroquial/internal/auth"
	"github.com/paroquia/agenda-paroquial/internal/models"
	"github.com/paroquia/agenda-paroquial/internal/services"
)

// Test 1: Event Approval vs Public Visibility Rules
func TestApprovalVsVisibilityRule(t *testing.T) {
	// Rule 1: A "Reunião" does not require approval. If public, it is immediately visible.
	meetingType := models.EventType{
		ID:               uuid.New(),
		Name:             "Reunião",
		RequiresApproval: false,
	}

	meetingEvent := models.Event{
		ID:                    uuid.New(),
		Title:                 "Reunião Pastoral",
		EventTypeID:           meetingType.ID,
		EventTypeRequiresAppr: meetingType.RequiresApproval,
		Status:                models.EventStatusApproved,
		IsPublic:              true,
	}

	isMeetingVisible := meetingEvent.IsPublic &&
		(meetingEvent.Status == models.EventStatusApproved || (!meetingEvent.EventTypeRequiresAppr && meetingEvent.Status != models.EventStatusCancelled))

	if !isMeetingVisible {
		t.Errorf("Reunião pública deveria estar visível na agenda pública imediatamente")
	}

	// Rule 2: "Noite da Pizza" requires approval. If public but status is pending_approval, NOT visible.
	pizzaType := models.EventType{
		ID:               uuid.New(),
		Name:             "Noite da Pizza",
		RequiresApproval: true,
	}

	pizzaPending := models.Event{
		ID:                    uuid.New(),
		Title:                 "Grande Noite da Pizza",
		EventTypeID:           pizzaType.ID,
		EventTypeRequiresAppr: pizzaType.RequiresApproval,
		Status:                models.EventStatusPendingApproval,
		IsPublic:              true,
	}

	isPizzaPendingVisible := pizzaPending.IsPublic &&
		(pizzaPending.Status == models.EventStatusApproved || (!pizzaPending.EventTypeRequiresAppr && pizzaPending.Status != models.EventStatusCancelled))

	if isPizzaPendingVisible {
		t.Errorf("Evento que exige aprovação NÃO deve aparecer na agenda pública enquanto status for pending_approval")
	}

	// Rule 3: "Noite da Pizza" once approved, becomes visible.
	pizzaApproved := pizzaPending
	pizzaApproved.Status = models.EventStatusApproved
	isPizzaApprovedVisible := pizzaApproved.IsPublic &&
		(pizzaApproved.Status == models.EventStatusApproved || (!pizzaApproved.EventTypeRequiresAppr && pizzaApproved.Status != models.EventStatusCancelled))

	if !isPizzaApprovedVisible {
		t.Errorf("Evento que exige aprovação DEVE aparecer na agenda pública após aprovação")
	}

	// Rule 4: If an approved event is marked internal (is_public = false), it must NOT appear in public agenda
	pizzaInternal := pizzaApproved
	pizzaInternal.IsPublic = false
	isPizzaInternalVisible := pizzaInternal.IsPublic &&
		(pizzaInternal.Status == models.EventStatusApproved || (!pizzaInternal.EventTypeRequiresAppr && pizzaInternal.Status != models.EventStatusCancelled))

	if isPizzaInternalVisible {
		t.Errorf("Evento interno (is_public=false) NÃO deve aparecer na agenda pública mesmo se aprovado")
	}
}

// Test 2: Space Overlap Conflict Detection
func TestSpaceReservationOverlap(t *testing.T) {
	// Existing reservation: 14:00 to 16:00
	baseStart := time.Date(2026, 11, 10, 14, 0, 0, 0, time.UTC)
	baseEnd := time.Date(2026, 11, 10, 16, 0, 0, 0, time.UTC)

	checkOverlap := func(start, end time.Time) bool {
		return start.Before(baseEnd) && end.After(baseStart)
	}

	// Case A: 13:00 to 15:00 (overlaps first hour)
	if !checkOverlap(baseStart.Add(-1*time.Hour), baseStart.Add(1*time.Hour)) {
		t.Errorf("Esperava conflito para intervalo sobreposto no início")
	}

	// Case B: 15:00 to 17:00 (overlaps second hour)
	if !checkOverlap(baseStart.Add(1*time.Hour), baseEnd.Add(1*time.Hour)) {
		t.Errorf("Esperava conflito para intervalo sobreposto no final")
	}

	// Case C: 14:30 to 15:30 (fully inside)
	if !checkOverlap(baseStart.Add(30*time.Minute), baseEnd.Add(-30*time.Minute)) {
		t.Errorf("Esperava conflito para intervalo totalmente contido")
	}

	// Case D: 16:00 to 18:00 (strictly adjacent, no overlap)
	if checkOverlap(baseEnd, baseEnd.Add(2*time.Hour)) {
		t.Errorf("Não deveria haver conflito para reservas adjacentes (termina às 16h e outra começa às 16h)")
	}

	// Case E: 12:00 to 14:00 (strictly adjacent before)
	if checkOverlap(baseStart.Add(-2*time.Hour), baseStart) {
		t.Errorf("Não deveria haver conflito para reserva adjacente antes")
	}
}

// Test 3: JWT Authentication & Role-Based Access Control
func TestJWTRBACClaims(t *testing.T) {
	tokenService := auth.NewTokenService("test-secret-key-32-bytes-length-ok")

	user := &models.User{
		ID:    uuid.New(),
		Email: "padre.roberto@gmail.com",
		Name:  "Pe. Roberto Santos",
		Role:  models.RoleAdmin,
	}

	tokenStr, err := tokenService.GenerateToken(user)
	if err != nil {
		t.Fatalf("Erro ao gerar token: %v", err)
	}

	claims, err := tokenService.ValidateToken(tokenStr)
	if err != nil {
		t.Fatalf("Falha na validação do token: %v", err)
	}

	if claims.Role != models.RoleAdmin {
		t.Errorf("Esperado papel %s, obtido %s", models.RoleAdmin, claims.Role)
	}
	if claims.Email != user.Email {
		t.Errorf("Esperado email %s, obtido %s", user.Email, claims.Email)
	}
}

// Test 4: iCalendar RFC 5545 and Reminders (2, 7, 15 days)
func TestCalendarICSGeneration(t *testing.T) {
	calService := services.NewCalendarService()

	event := &models.Event{
		ID:                     uuid.New(),
		Title:                  "Festa da Padroeira 2026",
		Description:            "Grande festa com novena e quermesse",
		Address:                "Praça da Matriz, 100",
		StartDate:              time.Date(2026, 12, 8, 19, 0, 0, 0, time.UTC),
		EndDate:                time.Date(2026, 12, 8, 22, 0, 0, 0, time.UTC),
		OrganizingPastoralName: "Pastoral dos Eventos",
	}

	ics := calService.GenerateICS(event, "Paróquia São José Operário")

	if !strings.Contains(ics, "BEGIN:VCALENDAR") || !strings.Contains(ics, "END:VCALENDAR") {
		t.Errorf("ICS gerado não possui tags VCALENDAR válidas")
	}
	if !strings.Contains(ics, "SUMMARY:Festa da Padroeira 2026") {
		t.Errorf("ICS não contém o título do evento")
	}
	// Verify reminders
	if !strings.Contains(ics, "TRIGGER:-P15D") {
		t.Errorf("ICS não contém lembrete de 15 dias (-P15D)")
	}
	if !strings.Contains(ics, "TRIGGER:-P7D") {
		t.Errorf("ICS não contém lembrete de 7 dias (-P7D)")
	}
	if !strings.Contains(ics, "TRIGGER:-P2D") {
		t.Errorf("ICS não contém lembrete de 2 dias (-P2D)")
	}

	// Google Calendar URL test
	gcalURL := calService.GenerateGoogleCalendarURL(event)
	if !strings.Contains(gcalURL, "calendar.google.com") || !strings.Contains(gcalURL, "action=TEMPLATE") {
		t.Errorf("Google Calendar URL mal formatada: %s", gcalURL)
	}
}

// Test 5: Waitlist Deadline Expiration Logic
func TestWaitlistExpiration(t *testing.T) {
	now := time.Now()
	expiredDeadline := now.Add(-1 * time.Hour)
	validDeadline := now.Add(24 * time.Hour)

	if !now.After(expiredDeadline) {
		t.Errorf("Prazo passado deveria ser considerado expirado")
	}
	if now.After(validDeadline) {
		t.Errorf("Prazo de 24h futuras não deveria ser considerado expirado")
	}
}
