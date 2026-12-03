package services

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/paroquia/agenda-paroquial/internal/models"
)

type CalendarService struct{}

func NewCalendarService() *CalendarService {
	return &CalendarService{}
}

// GenerateGoogleCalendarURL builds a web link to add event directly into Google Calendar
func (s *CalendarService) GenerateGoogleCalendarURL(event *models.Event) string {
	// Format: YYYYMMDDTHHMMSSZ in UTC
	startUTC := event.StartDate.UTC().Format("20060102T150405Z")
	endUTC := event.EndDate.UTC().Format("20060102T150405Z")

	location := event.Address
	if event.LocationDetails != "" {
		if location != "" {
			location += " (" + event.LocationDetails + ")"
		} else {
			location = event.LocationDetails
		}
	}

	details := event.Description
	if event.OrganizingPastoralName != "" {
		details += fmt.Sprintf("\n\nOrganização: %s", event.OrganizingPastoralName)
	}

	baseURL := "https://calendar.google.com/calendar/render"
	params := url.Values{}
	params.Add("action", "TEMPLATE")
	params.Add("text", event.Title)
	params.Add("dates", fmt.Sprintf("%s/%s", startUTC, endUTC))
	params.Add("details", details)
	params.Add("location", location)

	return baseURL + "?" + params.Encode()
}

// GenerateICS builds standard RFC 5545 iCalendar content with 2, 7 and 15-day reminders
func (s *CalendarService) GenerateICS(event *models.Event, parishName string) string {
	startUTC := event.StartDate.UTC().Format("20060102T150405Z")
	endUTC := event.EndDate.UTC().Format("20060102T150405Z")
	nowUTC := time.Now().UTC().Format("20060102T150405Z")

	location := event.Address
	if event.LocationDetails != "" {
		if location != "" {
			location += " (" + event.LocationDetails + ")"
		} else {
			location = event.LocationDetails
		}
	}

	description := strings.ReplaceAll(event.Description, "\n", "\\n")
	if event.OrganizingPastoralName != "" {
		description += fmt.Sprintf("\\n\\nOrganização: %s", event.OrganizingPastoralName)
	}

	var sb strings.Builder
	sb.WriteString("BEGIN:VCALENDAR\r\n")
	sb.WriteString("VERSION:2.0\r\n")
	sb.WriteString("PRODID:-//Paroquia//Agenda Paroquial v1.0//PT\r\n")
	sb.WriteString("CALSCALE:GREGORIAN\r\n")
	sb.WriteString("METHOD:PUBLISH\r\n")
	sb.WriteString("BEGIN:VEVENT\r\n")
	sb.WriteString(fmt.Sprintf("UID:%s@agenda-paroquial\r\n", event.ID.String()))
	sb.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", nowUTC))
	sb.WriteString(fmt.Sprintf("DTSTART:%s\r\n", startUTC))
	sb.WriteString(fmt.Sprintf("DTEND:%s\r\n", endUTC))
	sb.WriteString(fmt.Sprintf("SUMMARY:%s\r\n", event.Title))
	sb.WriteString(fmt.Sprintf("DESCRIPTION:%s\r\n", description))
	sb.WriteString(fmt.Sprintf("LOCATION:%s\r\n", location))
	sb.WriteString("STATUS:CONFIRMED\r\n")

	// Lembrete: 15 dias antes (-P15D)
	sb.WriteString("BEGIN:VALARM\r\n")
	sb.WriteString("TRIGGER:-P15D\r\n")
	sb.WriteString("ACTION:DISPLAY\r\n")
	sb.WriteString(fmt.Sprintf("DESCRIPTION:Lembrete de 15 dias: %s\r\n", event.Title))
	sb.WriteString("END:VALARM\r\n")

	// Lembrete: 7 dias antes (-P7D)
	sb.WriteString("BEGIN:VALARM\r\n")
	sb.WriteString("TRIGGER:-P7D\r\n")
	sb.WriteString("ACTION:DISPLAY\r\n")
	sb.WriteString(fmt.Sprintf("DESCRIPTION:Lembrete de 7 dias: %s\r\n", event.Title))
	sb.WriteString("END:VALARM\r\n")

	// Lembrete: 2 dias antes (-P2D)
	sb.WriteString("BEGIN:VALARM\r\n")
	sb.WriteString("TRIGGER:-P2D\r\n")
	sb.WriteString("ACTION:DISPLAY\r\n")
	sb.WriteString(fmt.Sprintf("DESCRIPTION:Lembrete de 2 dias: %s\r\n", event.Title))
	sb.WriteString("END:VALARM\r\n")

	sb.WriteString("END:VEVENT\r\n")
	sb.WriteString("END:VCALENDAR\r\n")

	return sb.String()
}
