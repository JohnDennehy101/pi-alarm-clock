package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/app"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

func newBoardTimelineTestAPI(t *testing.T) (http.Handler, *database.Database) {
	t.Helper()

	dataDir := t.TempDir()

	db, err := database.New(context.Background(), dataDir)
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}

	t.Cleanup(func() { db.Close() })

	boardSvc := board.NewBoardService(
		"",
		nil,
		nil,
		board.BoardTimelineConfig{
			Timeline:     nil,
			Catalog:      nil,
			TimelinePath: filepath.Join(dataDir, "board-timeline.yml"),
			Presets:      db.BoardPresetRepository,
		},
	)

	a := &API{services: &app.Services{Board: boardSvc}}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/board/timeline", a.getBoardTimeline)
	mux.HandleFunc("PUT /api/v1/board/timeline/views/{view}", a.updateBoardTimelineView)
	mux.HandleFunc("PUT /api/v1/board/timeline/order", a.setBoardTimelineOrder)
	mux.HandleFunc("PUT /api/v1/board/timeline/intro", a.setBoardTimelineIntro)
	mux.HandleFunc("GET /api/v1/board/timeline/presets", a.listBoardTimelinePresets)
	mux.HandleFunc("POST /api/v1/board/timeline/presets", a.createBoardTimelinePreset)
	mux.HandleFunc("GET /api/v1/board/timeline/presets/{name}", a.getBoardTimelinePreset)
	mux.HandleFunc("PUT /api/v1/board/timeline/presets/{name}", a.updateBoardTimelinePreset)
	mux.HandleFunc("DELETE /api/v1/board/timeline/presets/{name}", a.deleteBoardTimelinePreset)

	return mux, db
}

func performBoardRequest(
	t *testing.T,
	handler http.Handler,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()

	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestBoardTimelineAPIGetAndUpdateView(t *testing.T) {
	handler, _ := newBoardTimelineTestAPI(t)

	rec := performBoardRequest(t, handler, http.MethodGet, "/api/v1/board/timeline", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET timeline status = %d, body %s", rec.Code, rec.Body)
	}

	var settings board.BoardTimelineSettings
	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil {
		t.Fatalf("decode settings: %v", err)
	}

	if len(settings.Views) == 0 || len(settings.AvailableViews) == 0 {
		t.Fatalf("settings missing views or availableViews: %+v", settings)
	}

	// This service has no media base URL recorded, so the response
	// still succeeds with an empty viewPreviews map.
	if len(settings.ViewPreviews) != 0 {
		t.Fatalf("viewPreviews without a media base URL = %v, want empty", settings.ViewPreviews)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/views/weather",
		`{"durationSeconds":75,"refreshSeconds":20}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT view status = %d, body %s", rec.Code, rec.Body)
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil {
		t.Fatalf("decode updated settings: %v", err)
	}

	if settings.Views["weather"].DurationSeconds != 75 {
		t.Fatalf("weather duration = %d, want 75", settings.Views["weather"].DurationSeconds)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/views/weather",
		`{"durationSeconds":0}`,
	)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT invalid view status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestBoardTimelineAPIOrder(t *testing.T) {
	handler, _ := newBoardTimelineTestAPI(t)

	rec := performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/order",
		`{"order":["bus","progress"]}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT order array status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/order",
		`{"order":"bus-focus"}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT order preset status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/order",
		`{"order":"no-such-preset"}`,
	)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT unknown order status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/order",
		`{"order":[]}`,
	)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT empty order status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestBoardTimelineAPIPresets(t *testing.T) {
	handler, _ := newBoardTimelineTestAPI(t)

	rec := performBoardRequest(
		t,
		handler,
		http.MethodPost,
		"/api/v1/board/timeline/presets",
		`{"name":"morning","order":["weather","bus.map"]}`,
	)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST preset status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPost,
		"/api/v1/board/timeline/presets",
		`{"name":"morning","order":["weather"]}`,
	)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate POST preset status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(t, handler, http.MethodGet, "/api/v1/board/timeline/presets/morning", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET preset status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(t, handler, http.MethodGet, "/api/v1/board/timeline/presets/missing", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET missing preset status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/presets/morning",
		`{"order":["bus.progress"]}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT preset status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(t, handler, http.MethodDelete, "/api/v1/board/timeline/presets/morning", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE preset status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(t, handler, http.MethodDelete, "/api/v1/board/timeline/presets/default", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("DELETE builtin preset status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(t, handler, http.MethodDelete, "/api/v1/board/timeline/presets/missing", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE missing preset status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestBoardTimelineAPIDeletePresetReferencedByAlarm(t *testing.T) {
	handler, db := newBoardTimelineTestAPI(t)
	ctx := context.Background()

	rec := performBoardRequest(
		t, handler, http.MethodPost,
		"/api/v1/board/timeline/presets",
		`{"name":"morning","order":["weather","bus.map"]}`,
	)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST preset status = %d, body %s", rec.Code, rec.Body)
	}

	kitchen := newPresetAlarm(t, db, "kitchen", "morning")
	office := newPresetAlarm(t, db, "office", "morning")

	// The RESTRICT reference refuses the delete: the handler answers 409
	// naming both referencing alarms, and the preset remains.
	rec = performBoardRequest(t, handler, http.MethodDelete, "/api/v1/board/timeline/presets/morning", "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("DELETE referenced preset status = %d, body %s", rec.Code, rec.Body)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "kitchen") || !strings.Contains(body, "office") {
		t.Errorf("DELETE referenced preset body = %s, want alarms %q and %q named", body, "kitchen", "office")
	}

	rec = performBoardRequest(t, handler, http.MethodGet, "/api/v1/board/timeline/presets/morning", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET preset after refused delete status = %d, body %s", rec.Code, rec.Body)
	}

	// Removing one alarm still leaves the other blocking the delete.
	if err := db.AlarmRepository.Delete(ctx, kitchen.ID); err != nil {
		t.Fatalf("deleting kitchen alarm: %v", err)
	}

	rec = performBoardRequest(t, handler, http.MethodDelete, "/api/v1/board/timeline/presets/morning", "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("DELETE preset with one alarm left status = %d, body %s", rec.Code, rec.Body)
	}

	if body := rec.Body.String(); strings.Contains(body, "kitchen") {
		t.Errorf("DELETE preset body = %s, want removed alarm %q not named", body, "kitchen")
	}

	// Repointing the last alarm to another preset unblocks the delete.
	officeStored, err := db.AlarmRepository.Get(ctx, office.ID)
	if err != nil {
		t.Fatalf("getting office alarm: %v", err)
	}

	officeStored.Chromecast.BoardTimelinePreset = "bus-focus"
	if err := db.AlarmRepository.Update(ctx, officeStored); err != nil {
		t.Fatalf("repointing office alarm: %v", err)
	}

	rec = performBoardRequest(t, handler, http.MethodDelete, "/api/v1/board/timeline/presets/morning", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE preset after alarm repointed status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(t, handler, http.MethodGet, "/api/v1/board/timeline/presets/morning", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET deleted preset status = %d, body %s", rec.Code, rec.Body)
	}

	// The built-in and unknown presets keep their existing behavior.
	rec = performBoardRequest(t, handler, http.MethodDelete, "/api/v1/board/timeline/presets/default", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("DELETE builtin preset status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(t, handler, http.MethodDelete, "/api/v1/board/timeline/presets/missing", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE missing preset status = %d, body %s", rec.Code, rec.Body)
	}
}

func newPresetAlarm(t *testing.T, db *database.Database, name, preset string) *alarm.Alarm {
	t.Helper()

	a := &alarm.Alarm{
		Name:    name,
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:             true,
			DeviceID:            "cast-uuid",
			BoardTimelinePreset: preset,
		},
	}

	if err := db.AlarmRepository.Create(context.Background(), a); err != nil {
		t.Fatalf("creating alarm %q: %v", name, err)
	}

	return a
}

func TestBoardTimelineAPIIntro(t *testing.T) {
	handler, _ := newBoardTimelineTestAPI(t)

	var settings board.BoardTimelineSettings

	rec := performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/intro",
		`{"intro":["weather"]}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT intro status = %d, body %s", rec.Code, rec.Body)
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil {
		t.Fatalf("decode settings: %v", err)
	}

	if len(settings.Intro) != 1 || settings.Intro[0] != "weather" {
		t.Fatalf("intro = %v, want [weather]", settings.Intro)
	}

	if len(settings.Order) == 0 {
		t.Fatalf("intro update should not clear order: %+v", settings)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/intro",
		`{"intro":["weather","mup"]}`,
	)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT intro unknown view status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/intro",
		`{}`,
	)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT intro missing field status = %d, body %s", rec.Code, rec.Body)
	}

	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/intro",
		`{"intro":null}`,
	)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT intro null status = %d, body %s", rec.Code, rec.Body)
	}

	// An empty list is the explicit "no intro" form.
	rec = performBoardRequest(
		t,
		handler,
		http.MethodPut,
		"/api/v1/board/timeline/intro",
		`{"intro":[]}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT intro clear status = %d, body %s", rec.Code, rec.Body)
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil {
		t.Fatalf("decode cleared settings: %v", err)
	}

	if len(settings.Intro) != 0 {
		t.Fatalf("intro after clear = %v, want empty", settings.Intro)
	}

	rec = performBoardRequest(t, handler, http.MethodGet, "/api/v1/board/timeline", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET timeline status = %d, body %s", rec.Code, rec.Body)
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil {
		t.Fatalf("decode reloaded settings: %v", err)
	}

	if len(settings.Intro) != 0 {
		t.Fatalf("intro after reload = %v, want empty", settings.Intro)
	}
}
