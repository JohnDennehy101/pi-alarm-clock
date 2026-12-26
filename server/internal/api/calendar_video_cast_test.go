package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
)

// errCastUnavailable stands in for a Chromecast that cannot be reached.
var errCastUnavailable = errors.New("no paired Chromecast device")

// A cast requested while the addressed clip is missing — no encode has
// ever run for the target — answers 409 naming the missing state, so
// the app never attempts to cast a clip that does not exist.
func TestCalendarVideoCastMissingClipAnswersConflict(t *testing.T) {
	recorder := &calendarCastRecorder{deviceID: "device-1"}
	handler, _, _ := newCalendarTestAPIWithChromecast(
		t, chromecastapp.NewChromecastServiceWithClipCast("", recorder),
	)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	// Confirm the status reports missing before any render.
	statusPath := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/status?panel=calendar.reveal&date=2025-12-14"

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

	castPath := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/cast?panel=calendar.reveal&date=2025-12-14"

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

	if len(recorder.castedURLs) != 0 {
		t.Errorf("cast targets = %v, want none for a missing clip", recorder.castedURLs)
	}
}

// A cast requested when the Chromecast service cannot reach a device
// answers 503 with the service's error, distinct from the 409 that a
// non-ready clip state produces.
func TestCalendarVideoCastUnavailableChromecastAnswersServiceUnavailable(t *testing.T) {
	recorder := &calendarCastRecorder{err: errCastUnavailable}
	handler, _, dataDir := newCalendarTestAPIWithChromecast(
		t, chromecastapp.NewChromecastServiceWithClipCast("", recorder),
	)

	listing := calendarListGET(t, handler)
	if len(listing.Items) == 0 {
		t.Fatal("listing is empty, want the imported Advent calendar")
	}

	// Seed a ready clip so the cast proceeds to the device call.
	statusPath := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/status?panel=calendar.reveal&date=2025-12-14"

	rec := calendarRequest(t, handler, http.MethodGet, statusPath, "")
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

	key := strings.TrimSuffix(strings.TrimPrefix(status.URL, "/videos/"), ".mp4")
	castKey := strings.TrimPrefix(key, "preview-")

	videoDir := filepath.Join(dataDir, "boards", "videos")
	if err := os.MkdirAll(videoDir, 0o755); err != nil {
		t.Fatalf("video dir: %v", err)
	}

	if err := os.WriteFile(
		filepath.Join(videoDir, castKey+".mp4"), []byte("fake mp4"), 0o644,
	); err != nil {
		t.Fatalf("seeding clip: %v", err)
	}

	castPath := "/api/v1/calendars/" + listing.Items[0].ID +
		"/video/cast?panel=calendar.reveal&date=2025-12-14"

	rec = calendarRequest(t, handler, http.MethodPost, castPath, "")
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
