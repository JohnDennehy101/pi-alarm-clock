package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/app"
)

func newCalendarTestAPI(t *testing.T) (http.Handler, string) {
	t.Helper()

	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images", "advent_calendar")

	for _, name := range []string{"a.jpg", "b.jpg"} {
		img := make([]byte, 64)
		for i := range img {
			img[i] = byte(i)
		}

		if err := os.MkdirAll(imagesDir, 0o755); err != nil {
			t.Fatalf("images dir: %v", err)
		}

		if err := os.WriteFile(filepath.Join(imagesDir, name), img, 0o644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}

	board := app.NewBoardService(
		filepath.Join(dataDir, "boards"),
		nil,
		nil,
		app.BoardTimelineConfig{TimelinePath: filepath.Join(dataDir, "board-timeline.yml")},
	)

	calendar := app.NewCalendarService(dataDir)
	board.SetCalendar(calendar)

	a := &API{services: &app.Services{Board: board, Calendar: calendar}}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/calendar/config", a.getCalendarConfig)
	mux.HandleFunc("PUT /api/v1/calendar/config/images", a.updateCalendarImages)
	mux.HandleFunc("GET /api/v1/calendar/day", a.calendarDay)
	mux.HandleFunc("POST /api/v1/calendar/entries/{date}", a.putCalendarEntry)
	mux.HandleFunc("DELETE /api/v1/calendar/entries/{date}", a.deleteCalendarEntry)
	mux.HandleFunc("GET /api/v1/calendar/advent/assignments", a.listAdventAssignments)
	mux.HandleFunc("PUT /api/v1/calendar/advent/assignments/{date}", a.putAdventAssignment)
	mux.HandleFunc("POST /api/v1/calendar/video/render", a.renderCalendarVideo)
	mux.HandleFunc("GET /api/v1/calendar/video/status", a.calendarVideoStatus)

	return mux, dataDir
}

func calendarRequest(
	t *testing.T,
	handler http.Handler,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestCalendarConfigAPI(t *testing.T) {
	handler, _ := newCalendarTestAPI(t)

	rec := calendarRequest(t, handler, http.MethodGet, "/api/v1/calendar/config", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("config = %d: %s", rec.Code, rec.Body)
	}

	var config struct {
		Grid    string               `json:"grid"`
		Advent  string               `json:"adventImages"`
		Entries *[]app.CalendarEntry `json:"entries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &config); err != nil {
		t.Fatalf("config parse: %v", err)
	}

	if config.Grid != "doors" {
		t.Errorf("grid = %q, want doors", config.Grid)
	}

	if config.Entries == nil {
		t.Error("entries = null, want an empty list")
	}
}

func TestCalendarEntryLifecycleAPI(t *testing.T) {
	handler, dataDir := newCalendarTestAPI(t)

	rec := calendarRequest(
		t,
		handler,
		http.MethodPost,
		"/api/v1/calendar/entries/2025-12-24",
		`{"image":"a.jpg","message":"christmas eve"}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("put entry = %d: %s", rec.Code, rec.Body)
	}

	data, err := os.ReadFile(
		filepath.Join(dataDir, "calendar", "calendar.yml"),
	)
	if err != nil {
		t.Fatalf("config file: %v", err)
	}

	if !strings.Contains(string(data), "christmas eve") {
		t.Fatalf("config file does not persist the entry: %s", data)
	}

	rec = calendarRequest(
		t,
		handler,
		http.MethodGet,
		"/api/v1/calendar/day?date=2025-12-24",
		"",
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("day = %d: %s", rec.Code, rec.Body)
	}

	var day struct {
		Pinned bool   `json:"pinned"`
		Image  string `json:"image"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &day); err != nil {
		t.Fatalf("day parse: %v", err)
	}

	if !day.Pinned || day.Image != "a.jpg" {
		t.Fatalf("day = %+v, want a pinned a.jpg", day)
	}

	rec = calendarRequest(
		t,
		handler,
		http.MethodDelete,
		"/api/v1/calendar/entries/2025-12-24",
		"",
	)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete entry = %d: %s", rec.Code, rec.Body)
	}
}

func TestCalendarVideoStatusAPI(t *testing.T) {
	handler, _ := newCalendarTestAPI(t)

	rec := calendarRequest(
		t,
		handler,
		http.MethodGet,
		"/api/v1/calendar/video/status?panel=calendar.reveal&date=2025-12-14",
		"",
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}

	var status struct {
		State string `json:"state"`
		URL   string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("status parse: %v", err)
	}

	if status.State != "missing" || !strings.Contains(status.URL, "/videos/") {
		t.Fatalf("status = %+v, want a missing clip with a video URL", status)
	}
}

func TestCalendarAPIValidation(t *testing.T) {
	handler, _ := newCalendarTestAPI(t)

	tests := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/calendar/day?date=2025-13-01", ""},
		{http.MethodPost, "/api/v1/calendar/entries/not-a-date", `{}`},
		{http.MethodPut, "/api/v1/calendar/advent/assignments/2025-12-14", `{"image":"missing.jpg"}`},
		{http.MethodGet, "/api/v1/calendar/video/status?panel=bogus", ""},
	}

	for _, test := range tests {
		rec := calendarRequest(t, handler, test.method, test.path, test.body)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s = %d, want 400", test.method, test.path, rec.Code)
		}
	}
}

func TestCalendarAPIInvalidJSON(t *testing.T) {
	handler, _ := newCalendarTestAPI(t)

	tests := []struct {
		method string
		path   string
	}{
		{http.MethodPut, "/api/v1/calendar/config/images"},
		{http.MethodPost, "/api/v1/calendar/entries/2025-01-01"},
		{http.MethodPut, "/api/v1/calendar/advent/assignments/2025-12-01"},
	}

	for _, test := range tests {
		rec := calendarRequest(t, handler, test.method, test.path, "{")

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s %s = %d, want 400", test.method, test.path, rec.Code)
		}

		var payload struct {
			Error string `json:"error"`
		}

		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s %s body parse: %v", test.method, test.path, err)
		}

		if payload.Error == "" {
			t.Errorf("%s %s error field is empty, want a message", test.method, test.path)
		}
	}
}
