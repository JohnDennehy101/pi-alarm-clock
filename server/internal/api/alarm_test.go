package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/app"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

func newAlarmTestAPI(t *testing.T) http.Handler {
	t.Helper()

	db, err := database.New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}

	t.Cleanup(func() { db.Close() })

	if err := db.BoardPresetRepository.Create("morning", "weather,bus.map"); err != nil {
		t.Fatalf("creating preset: %v", err)
	}

	a := &API{
		services: &app.Services{
			Alarm: app.NewAlarmService(db.AlarmRepository, db.BoardPresetRepository),
		},
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/alarms", a.createAlarm)
	mux.HandleFunc("GET /api/v1/alarms/{id}", a.getAlarm)
	mux.HandleFunc("PUT /api/v1/alarms/{id}", a.updateAlarm)

	return mux
}

// boardAlarmBody builds an alarm payload whose Chromecast settings
// carry the given board timeline preset and custom-order expression.
func boardAlarmBody(preset, order string) string {
	return `{"name":"board alarm","time":"07:00","days":["monday"],` +
		`"chromecast":{"enabled":true,"deviceId":"cast-uuid",` +
		`"boardTimelinePreset":` + jsonQuote(preset) +
		`,"boardTimeline":` + jsonQuote(order) + `}}`
}

func jsonQuote(s string) string {
	encoded, _ := json.Marshal(s)
	return string(encoded)
}

func TestAlarmAPIBoardTimelinePresetRoundTrip(t *testing.T) {
	handler := newAlarmTestAPI(t)

	created := performBoardRequest(
		t, handler, "POST", "/api/v1/alarms",
		boardAlarmBody("morning", ""),
	)

	if created.Code != http.StatusCreated {
		t.Fatalf("create = %d, want 201: %s", created.Code, created.Body)
	}

	var createResponse struct {
		Alarm map[string]any `json:"alarm"`
	}

	if err := json.Unmarshal(created.Body.Bytes(), &createResponse); err != nil {
		t.Fatalf("decoding create response: %v", err)
	}

	id, _ := createResponse.Alarm["id"].(string)

	fetched := performBoardRequest(t, handler, "GET", "/api/v1/alarms/"+id, "")

	if fetched.Code != http.StatusOK {
		t.Fatalf("get = %d, want 200: %s", fetched.Code, fetched.Body)
	}

	var getResponse struct {
		Alarm struct {
			Chromecast struct {
				BoardTimeline       string `json:"boardTimeline"`
				BoardTimelinePreset string `json:"boardTimelinePreset"`
			} `json:"chromecast"`
		} `json:"alarm"`
	}

	if err := json.Unmarshal(fetched.Body.Bytes(), &getResponse); err != nil {
		t.Fatalf("decoding get response: %v", err)
	}

	if getResponse.Alarm.Chromecast.BoardTimelinePreset != "morning" {
		t.Errorf("boardTimelinePreset = %q, want %q", getResponse.Alarm.Chromecast.BoardTimelinePreset, "morning")
	}

	if getResponse.Alarm.Chromecast.BoardTimeline != "" {
		t.Errorf("boardTimeline = %q, want empty", getResponse.Alarm.Chromecast.BoardTimeline)
	}
}

func TestAlarmAPIBoardTimelineCustomOrderRoundTrip(t *testing.T) {
	handler := newAlarmTestAPI(t)

	created := performBoardRequest(
		t, handler, "POST", "/api/v1/alarms",
		boardAlarmBody("", "weather:30s,bus.map"),
	)

	if created.Code != http.StatusCreated {
		t.Fatalf("create = %d, want 201: %s", created.Code, created.Body)
	}

	var createResponse struct {
		Alarm map[string]any `json:"alarm"`
	}

	if err := json.Unmarshal(created.Body.Bytes(), &createResponse); err != nil {
		t.Fatalf("decoding create response: %v", err)
	}

	id, _ := createResponse.Alarm["id"].(string)

	fetched := performBoardRequest(t, handler, "GET", "/api/v1/alarms/"+id, "")

	if fetched.Code != http.StatusOK {
		t.Fatalf("get = %d, want 200: %s", fetched.Code, fetched.Body)
	}

	var getResponse struct {
		Alarm struct {
			Chromecast struct {
				BoardTimeline       string `json:"boardTimeline"`
				BoardTimelinePreset string `json:"boardTimelinePreset"`
			} `json:"chromecast"`
		} `json:"alarm"`
	}

	if err := json.Unmarshal(fetched.Body.Bytes(), &getResponse); err != nil {
		t.Fatalf("decoding get response: %v", err)
	}

	if getResponse.Alarm.Chromecast.BoardTimeline != "weather:30s,bus.map" {
		t.Errorf("boardTimeline = %q, want %q", getResponse.Alarm.Chromecast.BoardTimeline, "weather:30s,bus.map")
	}

	if getResponse.Alarm.Chromecast.BoardTimelinePreset != "" {
		t.Errorf("boardTimelinePreset = %q, want empty", getResponse.Alarm.Chromecast.BoardTimelinePreset)
	}
}

func TestAlarmAPIBoardTimelineValidation(t *testing.T) {
	handler := newAlarmTestAPI(t)

	tests := []struct {
		name    string
		preset  string
		order   string
		wantErr string
	}{
		{
			name:    "both set is rejected",
			preset:  "morning",
			order:   "weather,bus.map",
			wantErr: "both",
		},
		{
			name:    "unknown preset is rejected naming the field",
			preset:  "no-such-preset",
			wantErr: "board timeline preset \"no-such-preset\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := performBoardRequest(
				t, handler, "POST", "/api/v1/alarms",
				boardAlarmBody(tt.preset, tt.order),
			)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("create = %d, want 400: %s", rec.Code, rec.Body)
			}

			var errResponse struct {
				Error string `json:"error"`
			}

			if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
				t.Fatalf("decoding error response: %v", err)
			}

			if !strings.Contains(errResponse.Error, tt.wantErr) {
				t.Fatalf("create error = %q, want containing %q", errResponse.Error, tt.wantErr)
			}
		})
	}
}
