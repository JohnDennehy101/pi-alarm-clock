package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func newAlarmTestAPI(alarmSvc *fakeAlarmService) http.Handler {
	a := &API{
		services: &Services{Alarm: alarmSvc},
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/alarms", a.createAlarm)
	mux.HandleFunc("GET /api/v1/alarms", a.listAlarms)
	mux.HandleFunc("GET /api/v1/alarms/{id}", a.getAlarm)
	mux.HandleFunc("PUT /api/v1/alarms/{id}", a.updateAlarm)
	mux.HandleFunc("DELETE /api/v1/alarms/{id}", a.deleteAlarm)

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
	fake := newFakeAlarmService()
	handler := newAlarmTestAPI(fake)

	created := performJSONRequest(
		t, handler, "POST", "/api/v1/alarms",
		calendarAlarmBody("cal-1"),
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

	fetched := performJSONRequest(t, handler, "GET", "/api/v1/alarms/"+createResponse.Alarm.ID, "")

	if fetched.Code != http.StatusOK {
		t.Fatalf("get = %d, want 200: %s", fetched.Code, fetched.Body)
	}

	if got := alarmCalendarID(t, fetched.Body.Bytes()); got != "cal-1" {
		t.Errorf("calendarId = %q, want %q", got, "cal-1")
	}

	// Updating to an empty reference clears it.
	updated := performJSONRequest(
		t, handler, "PUT", "/api/v1/alarms/"+createResponse.Alarm.ID,
		calendarAlarmBody(""),
	)

	if updated.Code != http.StatusOK {
		t.Fatalf("update = %d, want 200: %s", updated.Code, updated.Body)
	}

	refetched := performJSONRequest(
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
	fake := newFakeAlarmService()
	handler := newAlarmTestAPI(fake)

	created := performJSONRequest(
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

	fetched := performJSONRequest(t, handler, "GET", "/api/v1/alarms/"+createResponse.Alarm.ID, "")

	if fetched.Code != http.StatusOK {
		t.Fatalf("get = %d, want 200: %s", fetched.Code, fetched.Body)
	}

	if got := alarmCalendarID(t, fetched.Body.Bytes()); got != "" {
		t.Errorf("calendarId = %q, want empty", got)
	}
}

func TestAlarmAPICalendarReferenceUnknownRejected(t *testing.T) {
	fake := newFakeAlarmService()
	fake.createErr = errors.New(`Chromecast calendar ID "no-such-calendar" not found`)
	fake.updateErr = errors.New(`Chromecast calendar ID "no-such-calendar" not found`)
	handler := newAlarmTestAPI(fake)

	// First create a valid alarm so we have an ID to update.
	fake.createErr = nil
	created := performJSONRequest(
		t, handler, "POST", "/api/v1/alarms",
		calendarAlarmBody("cal-1"),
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

	// Now set the error and test that create/update surface it as 400.
	fake.createErr = errors.New(`Chromecast calendar ID "no-such-calendar" not found`)
	fake.updateErr = errors.New(`Chromecast calendar ID "no-such-calendar" not found`)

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
			rec := performJSONRequest(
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
}

func TestAlarmAPIBoardTimelinePresetRoundTrip(t *testing.T) {
	fake := newFakeAlarmService()
	handler := newAlarmTestAPI(fake)

	created := performJSONRequest(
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

	fetched := performJSONRequest(t, handler, "GET", "/api/v1/alarms/"+id, "")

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
	fake := newFakeAlarmService()
	handler := newAlarmTestAPI(fake)

	created := performJSONRequest(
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

	fetched := performJSONRequest(t, handler, "GET", "/api/v1/alarms/"+id, "")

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
	fake := newFakeAlarmService()
	handler := newAlarmTestAPI(fake)

	created := performJSONRequest(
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

	fetched := performJSONRequest(t, handler, "GET", "/api/v1/alarms/"+id, "")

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

	// An unset duration round-trips as null.
	unset := performJSONRequest(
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

	unsetFetched := performJSONRequest(t, handler, "GET", "/api/v1/alarms/"+unsetID, "")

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
	fake := newFakeAlarmService()
	fake.createErr = errors.New("board intro duration must be positive and within the timeline max")
	handler := newAlarmTestAPI(fake)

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
			rec := performJSONRequest(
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
	fake := newFakeAlarmService()
	handler := newAlarmTestAPI(fake)

	tests := []struct {
		name    string
		preset  string
		order   string
		wantErr string
		fakeErr error
	}{
		{
			name:    "both set is rejected",
			preset:  "morning",
			order:   "weather,bus.map",
			wantErr: "both",
			fakeErr: errors.New("both boardTimelinePreset and boardTimeline are set"),
		},
		{
			name:    "unknown preset is rejected naming the field",
			preset:  "no-such-preset",
			wantErr: `board timeline preset "no-such-preset"`,
			fakeErr: errors.New(`board timeline preset "no-such-preset" not found`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake.createErr = tt.fakeErr

			rec := performJSONRequest(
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

func TestAlarmAPINotFound(t *testing.T) {
	fake := newFakeAlarmService()
	handler := newAlarmTestAPI(fake)

	rec := performJSONRequest(t, handler, "GET", "/api/v1/alarms/no-such-id", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get unknown = %d, want 404: %s", rec.Code, rec.Body)
	}

	rec = performJSONRequest(t, handler, "PUT", "/api/v1/alarms/no-such-id", `{}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("update unknown = %d, want 404: %s", rec.Code, rec.Body)
	}

	rec = performJSONRequest(t, handler, "DELETE", "/api/v1/alarms/no-such-id", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete unknown = %d, want 404: %s", rec.Code, rec.Body)
	}
}

func TestAlarmAPIList(t *testing.T) {
	fake := newFakeAlarmService()
	handler := newAlarmTestAPI(fake)

	// Empty list.
	rec := performJSONRequest(t, handler, "GET", "/api/v1/alarms", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d, want 200: %s", rec.Code, rec.Body)
	}

	var empty struct {
		Alarms []any `json:"alarms"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &empty); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(empty.Alarms) != 0 {
		t.Errorf("empty list = %d alarms, want 0", len(empty.Alarms))
	}

	// Create two alarms and list them.
	performJSONRequest(t, handler, "POST", "/api/v1/alarms", calendarAlarmBody("cal-1"))
	performJSONRequest(t, handler, "POST", "/api/v1/alarms", calendarAlarmBody("cal-2"))

	rec = performJSONRequest(t, handler, "GET", "/api/v1/alarms", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d, want 200: %s", rec.Code, rec.Body)
	}

	var listing struct {
		Alarms []json.RawMessage `json:"alarms"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listing); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(listing.Alarms) != 2 {
		t.Errorf("list = %d alarms, want 2", len(listing.Alarms))
	}
}
