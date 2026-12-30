package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
)

// newCalendarVideoCastTestAPI builds the calendar video cast route over
// fakes: a calendar service returning one calendar, a board controller
// returning the configured clip status, and a chromecast controller
// recording cast targets.
func newCalendarVideoCastTestAPI(
	calSvc *fakeCalendarService,
	boardSvc *fakeBoardController,
	castSvc *fakeChromecastController,
) http.Handler {
	a := &API{services: &Services{
		Calendar:   calSvc,
		Board:      boardSvc,
		Chromecast: castSvc,
	}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/calendars", a.listCalendars)
	mux.HandleFunc("GET /api/v1/calendars/{id}/video/status", a.calendarVideoStatus)
	mux.HandleFunc("POST /api/v1/calendars/{id}/video/cast", a.castCalendarVideo)

	return mux
}

// errCastUnavailable stands in for a Chromecast that cannot be reached.
var errCastUnavailable = errors.New("no paired Chromecast device")

// A cast requested while the addressed clip is missing — no encode has
// ever run for the target — answers 409 naming the missing state, so
// the app never attempts to cast a clip that does not exist.
func TestCalendarVideoCastMissingClipAnswersConflict(t *testing.T) {
	calSvc := &fakeCalendarService{
		listResult: []calendar.Calendar{
			{ID: "cal-1", Name: "Advent", Type: "advent"},
		},
		getResult: calendar.Calendar{ID: "cal-1", Name: "Advent", Type: "advent"},
	}
	boardSvc := &fakeBoardController{
		videoStatusResult: board.VideoClipStatus{State: "missing"},
	}
	castSvc := &fakeChromecastController{}

	handler := newCalendarVideoCastTestAPI(calSvc, boardSvc, castSvc)

	// Confirm the status reports missing before any render.
	statusPath := "/api/v1/calendars/cal-1/video/status?panel=calendar.reveal&date=2025-12-14"

	rec := calendarRequest(t, handler, http.MethodGet, statusPath, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}

	var status struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("status parse: %v", err)
	}

	if status.State != "missing" {
		t.Fatalf("status state = %q, want missing", status.State)
	}

	castPath := "/api/v1/calendars/cal-1/video/cast?panel=calendar.reveal&date=2025-12-14"

	rec = calendarRequest(t, handler, http.MethodPost, castPath, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("cast = %d, want 409: %s", rec.Code, rec.Body)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("cast body parse: %v", err)
	}

	if !strings.Contains(body.Error, "missing") {
		t.Errorf("cast error = %q, want the missing state named", body.Error)
	}
}

// A cast requested when the Chromecast service cannot reach a device
// answers 503 with the service's error, distinct from the 409 that a
// non-ready clip state produces.
func TestCalendarVideoCastUnavailableChromecastAnswersServiceUnavailable(t *testing.T) {
	calSvc := &fakeCalendarService{
		getResult: calendar.Calendar{ID: "cal-1", Name: "Advent", Type: "advent"},
	}
	boardSvc := &fakeBoardController{
		videoStatusResult: board.VideoClipStatus{
			State: "ready",
			URL:   "/videos/preview-cal-1-calendar.reveal-2025-12-14.mp4",
		},
	}
	castSvc := &fakeChromecastController{
		castVideoErr: errCastUnavailable,
	}

	handler := newCalendarVideoCastTestAPI(calSvc, boardSvc, castSvc)

	castPath := "/api/v1/calendars/cal-1/video/cast?panel=calendar.reveal&date=2025-12-14"

	rec := calendarRequest(t, handler, http.MethodPost, castPath, "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("cast = %d, want 503: %s", rec.Code, rec.Body)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("cast body parse: %v", err)
	}

	if !strings.Contains(body.Error, "Chromecast") {
		t.Errorf("cast error = %q, want the Chromecast failure named", body.Error)
	}
}

// A cast of a ready clip succeeds and returns the targeted device ID.
func TestCalendarVideoCastReadyClipAnswersOK(t *testing.T) {
	calSvc := &fakeCalendarService{
		getResult: calendar.Calendar{ID: "cal-1", Name: "Advent", Type: "advent"},
	}
	boardSvc := &fakeBoardController{
		videoStatusResult: board.VideoClipStatus{
			State: "ready",
			URL:   "/videos/preview-cal-1-calendar.reveal-2025-12-14.mp4",
		},
	}
	castSvc := &fakeChromecastController{
		castVideoResult: "device-1",
	}

	handler := newCalendarVideoCastTestAPI(calSvc, boardSvc, castSvc)

	castPath := "/api/v1/calendars/cal-1/video/cast?panel=calendar.reveal&date=2025-12-14"

	rec := calendarRequest(t, handler, http.MethodPost, castPath, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("cast = %d, want 200: %s", rec.Code, rec.Body)
	}

	var body struct {
		Message  string `json:"message"`
		DeviceID string `json:"deviceId"`
		URL      string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("cast body parse: %v", err)
	}

	if body.DeviceID != "device-1" {
		t.Errorf("deviceId = %q, want device-1", body.DeviceID)
	}

	if !strings.Contains(body.URL, "preview-cal-1") {
		t.Errorf("url = %q, want the clip URL", body.URL)
	}
}

// An unknown calendar answers 404 before any board or cast call.
func TestCalendarVideoCastUnknownCalendarAnswersNotFound(t *testing.T) {
	calSvc := &fakeCalendarService{
		getErr: calendar.ErrNotFound,
	}
	boardSvc := &fakeBoardController{}
	castSvc := &fakeChromecastController{}

	handler := newCalendarVideoCastTestAPI(calSvc, boardSvc, castSvc)

	castPath := "/api/v1/calendars/no-such/video/cast?panel=calendar.reveal&date=2025-12-14"

	rec := calendarRequest(t, handler, http.MethodPost, castPath, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cast = %d, want 404: %s", rec.Code, rec.Body)
	}
}

// A bad panel parameter answers 400 before any service call.
func TestCalendarVideoCastBadPanelAnswersBadRequest(t *testing.T) {
	calSvc := &fakeCalendarService{}
	boardSvc := &fakeBoardController{}
	castSvc := &fakeChromecastController{}

	handler := newCalendarVideoCastTestAPI(calSvc, boardSvc, castSvc)

	castPath := "/api/v1/calendars/cal-1/video/cast?panel=invalid.panel&date=2025-12-14"

	rec := calendarRequest(t, handler, http.MethodPost, castPath, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("cast = %d, want 400: %s", rec.Code, rec.Body)
	}
}
