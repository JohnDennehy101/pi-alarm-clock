package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/app"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecast"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
)

func TestParseBoardSessionStart(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Time
		wantErr bool
	}{
		{name: "empty means now", value: "", want: time.Time{}},
		{
			name:  "clock time today",
			value: "07:00",
			want:  todayAt(7, 0, 0),
		},
		{
			name:  "clock time with seconds",
			value: "07:02:30",
			want:  todayAt(7, 2, 30),
		},
		{
			name:  "date and time",
			value: "2026-12-14 07:00",
			want: time.Date(
				2026, 12, 14, 7, 0, 0, 0, time.Local,
			),
		},
		{
			name:  "date and time with seconds",
			value: "2026-12-14 07:00:15",
			want: time.Date(
				2026, 12, 14, 7, 0, 15, 0, time.Local,
			),
		},
		{
			name:  "RFC3339",
			value: "2026-12-14T07:00:00Z",
			want: time.Date(
				2026, 12, 14, 7, 0, 0, 0, time.UTC,
			),
		},
		{name: "invalid", value: "yesterday", wantErr: true},
		{name: "date only rejected", value: "2026-12-14", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseBoardSessionStart(tt.value)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseBoardSessionStart(%q) = %v, want error", tt.value, got)
				}

				return
			}

			if err != nil {
				t.Fatalf("parseBoardSessionStart(%q) failed: %v", tt.value, err)
			}

			if !got.Equal(tt.want) {
				t.Errorf("parseBoardSessionStart(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}

func todayAt(hour, minute, second int) time.Time {
	now := time.Now()

	return time.Date(
		now.Year(), now.Month(), now.Day(),
		hour, minute, second, 0, time.Local,
	)
}

func TestResolveChromecastDeviceID(t *testing.T) {
	devices := []chromecast.Device{
		{ID: "device-1", Name: "Living Room", IP: "10.0.0.21", Port: 8009},
		{ID: "device-2", Name: "Bedroom", IP: "10.0.0.22", Port: 8009},
	}

	tests := []struct {
		name             string
		requestDeviceID  string
		selectedDeviceID string
		devices          []chromecast.Device
		want             string
	}{
		{
			name:             "explicit device wins",
			requestDeviceID:  " device-2 ",
			selectedDeviceID: "device-1",
			devices:          devices,
			want:             "device-2",
		},
		{
			name:             "selection used when request is empty",
			requestDeviceID:  "",
			selectedDeviceID: "device-1",
			devices:          devices,
			want:             "device-1",
		},
		{
			name:             "whitespace request falls back to selection",
			requestDeviceID:  "   ",
			selectedDeviceID: "device-1",
			devices:          devices,
			want:             "device-1",
		},
		{
			name:             "first discovered device when nothing selected",
			requestDeviceID:  "",
			selectedDeviceID: "",
			devices:          devices,
			want:             "device-1",
		},
		{
			name:             "no devices rejects",
			requestDeviceID:  "",
			selectedDeviceID: "",
			devices:          nil,
			want:             "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveChromecastDeviceID(
				tt.requestDeviceID,
				tt.selectedDeviceID,
				tt.devices,
			)

			if got != tt.want {
				t.Errorf(
					"resolveChromecastDeviceID(%q, %q, %d devices) = %q, want %q",
					tt.requestDeviceID, tt.selectedDeviceID, len(tt.devices), got, tt.want,
				)
			}
		})
	}
}

// newChromecastTestAPI wires the chromecast stop and display handlers
// over a fresh service: no devices discovered and nothing selected.
func newChromecastTestAPI() http.Handler {
	a := &API{services: &app.Services{
		Chromecast: chromecastapp.NewChromecastService(""),
	}}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/devices/chromecast/display", a.displayChromecastBoard)
	mux.HandleFunc("POST /api/v1/devices/chromecast/stop", a.stopChromecastBoard)

	return mux
}

func TestChromecastAPIRequiresDeviceWithNoDevicesDiscovered(t *testing.T) {
	handler := newChromecastTestAPI()

	for _, path := range []string{
		"/api/v1/devices/chromecast/display",
		"/api/v1/devices/chromecast/stop",
	} {
		rec := performJSONRequest(t, handler, http.MethodPost, path, `{}`)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("POST %s with no devices = %d, body %s", path, rec.Code, rec.Body)
		}

		var body struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode %s error body: %v", path, err)
		}

		if body.Error != "deviceId is required" {
			t.Errorf("POST %s error = %q, want %q", path, body.Error, "deviceId is required")
		}
	}
}
