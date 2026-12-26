package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

func newAlarmTestAPI(t *testing.T) (http.Handler, string) {
	t.Helper()

	db, err := database.New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}

	t.Cleanup(func() { db.Close() })

	if err := db.BoardPresetRepository.Create("morning", "weather,bus.map"); err != nil {
		t.Fatalf("creating preset: %v", err)
	}

	calendar, err := db.CalendarRepository.Create(
		"Morning calendar",
		database.CalendarTypeStandard,
		"2026-07-01",
		"2026-07-14",
		nil,
	)
	if err != nil {
		t.Fatalf("creating calendar: %v", err)
	}

	a := &API{
		services: &Services{
			Alarm: alarmapp.NewService(
				db.AlarmRepository,
				alarmapp.NewBoardPresetStorePort(db.BoardPresetRepository),
				alarmapp.NewCalendarStorePort(db.CalendarRepository),
			),
		},
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/alarms", a.createAlarm)
	mux.HandleFunc("GET /api/v1/alarms/{id}", a.getAlarm)
	mux.HandleFunc("PUT /api/v1/alarms/{id}", a.updateAlarm)

	return mux, calendar.ID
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

// calendarAlarmBody builds an alarm payload whose Chromecast settings
// carry the given calendar reference.
func calendarAlarmBody(calendarID string) string {
	return `{"name":"calendar board","time":"07:00","days":["monday"],` +
		`"chromecast":{"enabled":true,"deviceId":"cast-uuid",` +
		`"calendarId":` + jsonQuote(calendarID) + `}}`
}

// alarmCalendarID reads the alarm's stored calendar reference from a
// get response body.
func alarmCalendarID(t *testing.T, body []byte) string {
	t.Helper()

	var response struct {
		Alarm struct {
			Chromecast struct {
				CalendarID string `json:"calendarId"`
			} `json:"chromecast"`
		} `json:"alarm"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("decoding alarm response: %v", err)
	}

	return response.Alarm.Chromecast.CalendarID
}

func TestAlarmAPICalendarReferenceRoundTrip(t *testing.T) {
	handler, calendarID := newAlarmTestAPI(t)

	created := performBoardRequest(
		t, handler, "POST", "/api/v1/alarms",
		calendarAlarmBody(calendarID),
	)

	if created.Code != http.StatusCreated {
		t.Fatalf("create = %d, want 201: %s", created.Code, created.Body)
	}

	var createResponse struct {
		Alarm struct {
			ID string `json:"id"`
		} `json:"alarm"`
	}

	if err := json.Unmarshal(created.Body.Bytes(), &createResponse); err != nil {
		t.Fatalf("decoding create response: %v", err)
	}

	fetched := performBoardRequest(t, handler, "GET", "/api/v1/alarms/"+createResponse.Alarm.ID, "")

	if fetched.Code != http.StatusOK {
		t.Fatalf("get = %d, want 200: %s", fetched.Code, fetched.Body)
	}

	if got := alarmCalendarID(t, fetched.Body.Bytes()); got != calendarID {
		t.Errorf("calendarId = %q, want %q", got, calendarID)
	}

	// Updating to an empty reference clears it: the alarm reads back
	// with no calendar.
	updated := performBoardRequest(
		t, handler, "PUT", "/api/v1/alarms/"+createResponse.Alarm.ID,
		calendarAlarmBody(""),
	)

	if updated.Code != http.StatusOK {
		t.Fatalf("update = %d, want 200: %s", updated.Code, updated.Body)
	}

	refetched := performBoardRequest(
		t, handler, "GET", "/api/v1/alarms/"+createResponse.Alarm.ID, "",
	)

	if refetched.Code != http.StatusOK {
		t.Fatalf("refetch = %d, want 200: %s", refetched.Code, refetched.Body)
	}

	if got := alarmCalendarID(t, refetched.Body.Bytes()); got != "" {
		t.Errorf("calendarId after clearing = %q, want empty", got)
	}
}

func TestAlarmAPICalendarReferenceUnsetRoundTrip(t *testing.T) {
	handler, _ := newAlarmTestAPI(t)

	created := performBoardRequest(
		t, handler, "POST", "/api/v1/alarms",
		calendarAlarmBody(""),
	)

	if created.Code != http.StatusCreated {
		t.Fatalf("create = %d, want 201: %s", created.Code, created.Body)
	}

	var createResponse struct {
		Alarm struct {
			ID string `json:"id"`
		} `json:"alarm"`
	}

	if err := json.Unmarshal(created.Body.Bytes(), &createResponse); err != nil {
		t.Fatalf("decoding create response: %v", err)
	}

	fetched := performBoardRequest(t, handler, "GET", "/api/v1/alarms/"+createResponse.Alarm.ID, "")

	if fetched.Code != http.StatusOK {
		t.Fatalf("get = %d, want 200: %s", fetched.Code, fetched.Body)
	}

	if got := alarmCalendarID(t, fetched.Body.Bytes()); got != "" {
		t.Errorf("calendarId = %q, want empty", got)
	}
}

func TestAlarmAPICalendarReferenceUnknownRejected(t *testing.T) {
	handler, calendarID := newAlarmTestAPI(t)

	created := performBoardRequest(
		t, handler, "POST", "/api/v1/alarms",
		calendarAlarmBody(calendarID),
	)

	if created.Code != http.StatusCreated {
		t.Fatalf("create = %d, want 201: %s", created.Code, created.Body)
	}

	var createResponse struct {
		Alarm struct {
			ID string `json:"id"`
		} `json:"alarm"`
	}

	if err := json.Unmarshal(created.Body.Bytes(), &createResponse); err != nil {
		t.Fatalf("decoding create response: %v", err)
	}

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{name: "create", method: "POST", path: "/api/v1/alarms"},
		{name: "update", method: "PUT", path: "/api/v1/alarms/" + createResponse.Alarm.ID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := performBoardRequest(
				t, handler, tt.method, tt.path,
				calendarAlarmBody("no-such-calendar"),
			)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s = %d, want 400: %s", tt.name, rec.Code, rec.Body)
			}

			var errResponse struct {
				Error string `json:"error"`
			}

			if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
				t.Fatalf("decoding error response: %v", err)
			}

			if !strings.Contains(
				errResponse.Error,
				`Chromecast calendar ID "no-such-calendar"`,
			) {
				t.Fatalf(
					"%s error = %q, want naming the calendar ID field",
					tt.name,
					errResponse.Error,
				)
			}
		})
	}

	// The rejected update leaves the stored reference untouched.
	fetched := performBoardRequest(
		t, handler, "GET", "/api/v1/alarms/"+createResponse.Alarm.ID, "",
	)

	if fetched.Code != http.StatusOK {
		t.Fatalf("get = %d, want 200: %s", fetched.Code, fetched.Body)
	}

	if got := alarmCalendarID(t, fetched.Body.Bytes()); got != calendarID {
		t.Errorf("calendarId after rejected update = %q, want %q", got, calendarID)
	}
}

func TestAlarmAPIBoardTimelinePresetRoundTrip(t *testing.T) {
	handler, _ := newAlarmTestAPI(t)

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
	handler, _ := newAlarmTestAPI(t)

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

// boardIntroDurationBody builds an alarm payload whose Chromecast
// settings carry the given board intro duration as raw JSON (which may
// be a number or null).
func boardIntroDurationBody(durationJSON string) string {
	return `{"name":"intro board","time":"07:00","days":["monday"],` +
		`"chromecast":{"enabled":true,"deviceId":"cast-uuid",` +
		`"boardIntro":"weather",` +
		`"boardIntroDuration":` + durationJSON + `}}`
}

func TestAlarmAPIBoardIntroDurationRoundTrip(t *testing.T) {
	handler, _ := newAlarmTestAPI(t)

	created := performBoardRequest(
		t, handler, "POST", "/api/v1/alarms",
		boardIntroDurationBody("45"),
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
				BoardIntroDuration *int `json:"boardIntroDuration"`
			} `json:"chromecast"`
		} `json:"alarm"`
	}

	if err := json.Unmarshal(fetched.Body.Bytes(), &getResponse); err != nil {
		t.Fatalf("decoding get response: %v", err)
	}

	if getResponse.Alarm.Chromecast.BoardIntroDuration == nil ||
		*getResponse.Alarm.Chromecast.BoardIntroDuration != 45 {
		t.Errorf("boardIntroDuration = %v, want 45", getResponse.Alarm.Chromecast.BoardIntroDuration)
	}

	// An unset duration round-trips as null: the payload's null
	// survives create and GET reports no duration.
	unset := performBoardRequest(
		t, handler, "POST", "/api/v1/alarms",
		boardIntroDurationBody("null"),
	)

	if unset.Code != http.StatusCreated {
		t.Fatalf("create null = %d, want 201: %s", unset.Code, unset.Body)
	}

	var unsetResponse struct {
		Alarm map[string]any `json:"alarm"`
	}

	if err := json.Unmarshal(unset.Body.Bytes(), &unsetResponse); err != nil {
		t.Fatalf("decoding create response: %v", err)
	}

	unsetID, _ := unsetResponse.Alarm["id"].(string)

	unsetFetched := performBoardRequest(t, handler, "GET", "/api/v1/alarms/"+unsetID, "")

	if unsetFetched.Code != http.StatusOK {
		t.Fatalf("get null = %d, want 200: %s", unsetFetched.Code, unsetFetched.Body)
	}

	var unsetGet struct {
		Alarm struct {
			Chromecast struct {
				BoardIntroDuration *int `json:"boardIntroDuration"`
			} `json:"chromecast"`
		} `json:"alarm"`
	}

	if err := json.Unmarshal(unsetFetched.Body.Bytes(), &unsetGet); err != nil {
		t.Fatalf("decoding get response: %v", err)
	}

	if unsetGet.Alarm.Chromecast.BoardIntroDuration != nil {
		t.Errorf("boardIntroDuration = %v, want null", *unsetGet.Alarm.Chromecast.BoardIntroDuration)
	}
}

func TestAlarmAPIBoardIntroDurationValidation(t *testing.T) {
	handler, _ := newAlarmTestAPI(t)

	tests := []struct {
		name     string
		duration string
	}{
		{name: "zero is rejected", duration: "0"},
		{name: "negative is rejected", duration: "-5"},
		{name: "beyond the timeline max duration is rejected", duration: "3601"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := performBoardRequest(
				t, handler, "POST", "/api/v1/alarms",
				boardIntroDurationBody(tt.duration),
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

			if !strings.Contains(errResponse.Error, "board intro duration") {
				t.Fatalf("create error = %q, want naming board intro duration", errResponse.Error)
			}
		})
	}
}

func TestAlarmAPIBoardTimelineValidation(t *testing.T) {
	handler, _ := newAlarmTestAPI(t)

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
