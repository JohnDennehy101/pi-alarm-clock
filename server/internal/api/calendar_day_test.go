package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
)

// TestCalendarDayWithFakeService demonstrates the calendar day handler
// against a fake CalendarService — no concrete service needed.
func TestCalendarDayWithFakeService(t *testing.T) {
	fake := &fakeCalendarService{
		dayViewResult: &calendar.DayResult{
			CalendarID: "cal-1",
			Date:       "2025-12-14",
			StartDate:  "2025-12-01",
			EndDate:    "2025-12-24",
			Entry: &calendar.DayEntry{
				MediaID: "media-1",
				Message: "Pinned entry",
			},
		},
	}

	a := &API{
		services: &Services{Calendar: fake},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/calendars/{id}/day", a.calendarDay)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet,
		"/api/v1/calendars/cal-1/day?date=2025-12-14", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	var view calendarDayView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if !view.Available {
		t.Error("available = false, want true")
	}

	if view.Entry == nil || view.Entry.MediaID != "media-1" {
		t.Errorf("entry = %+v, want media-1", view.Entry)
	}

	if view.Entry.Message != "Pinned entry" {
		t.Errorf("entry message = %q, want %q", view.Entry.Message, "Pinned entry")
	}
}

// TestCalendarDayWithFakeServiceWouldDraw demonstrates the would-draw
// projection through the port interface.
func TestCalendarDayWithFakeServiceWouldDraw(t *testing.T) {
	fake := &fakeCalendarService{
		dayViewResult: &calendar.DayResult{
			CalendarID: "cal-1",
			Date:       "2025-12-14",
			StartDate:  "2025-12-01",
			EndDate:    "2025-12-24",
			WouldDraw: &calendar.DayAssignment{
				MediaID: "media-pool-1",
			},
		},
	}

	a := &API{services: &Services{Calendar: fake}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/calendars/{id}/day", a.calendarDay)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet,
		"/api/v1/calendars/cal-1/day?date=2025-12-14", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	var view calendarDayView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if view.WouldDraw == nil || view.WouldDraw.MediaID != "media-pool-1" {
		t.Errorf("wouldDraw = %+v, want media-pool-1", view.WouldDraw)
	}
}

// TestCalendarDayWithFakeServiceError demonstrates error propagation
// through the port interface.
func TestCalendarDayWithFakeServiceError(t *testing.T) {
	fake := &fakeCalendarService{
		dayViewErr: errors.New("calendar store unavailable"),
	}

	a := &API{services: &Services{Calendar: fake}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/calendars/{id}/day", a.calendarDay)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet,
		"/api/v1/calendars/cal-1/day?date=2025-12-14", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code == http.StatusOK {
		t.Error("expected a non-200 status for a fake error")
	}

	if !strings.Contains(rec.Body.String(), "error") {
		t.Errorf("body = %q, want an error response", rec.Body.String())
	}
}

// TestCalendarDayWithFakeServiceOutOfRange demonstrates the available
// flag projection for an out-of-range date.
func TestCalendarDayWithFakeServiceOutOfRange(t *testing.T) {
	fake := &fakeCalendarService{
		dayViewResult: &calendar.DayResult{
			CalendarID: "cal-1",
			Date:       "2026-01-15",
			StartDate:  "2025-12-01",
			EndDate:    "2025-12-24",
		},
	}

	a := &API{services: &Services{Calendar: fake}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/calendars/{id}/day", a.calendarDay)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet,
		"/api/v1/calendars/cal-1/day?date=2026-01-15", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	var view calendarDayView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if view.Available {
		t.Error("available = true, want false for out-of-range date")
	}
}
