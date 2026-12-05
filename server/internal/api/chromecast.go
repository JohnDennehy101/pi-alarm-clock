package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// maxDisplayWindowMinutes mirrors the app-layer bound on the Chromecast
// display window (see app.chromecastMaxDisplayDurationMinutes).
const maxDisplayWindowMinutes = 240

func (a *API) getChromecast(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  a.services.Chromecast.Status(),
		"devices": a.services.Chromecast.Devices(),
	})
}

func (a *API) discoverChromecast(w http.ResponseWriter, r *http.Request) {
	devices, err := a.services.Chromecast.Discover(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"devices": devices,
		"status":  a.services.Chromecast.Status(),
	})
}

func (a *API) connectChromecast(w http.ResponseWriter, r *http.Request) {
	var request struct {
		DeviceID string `json:"deviceId"`
	}

	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if strings.TrimSpace(request.DeviceID) == "" {
		writeError(w, http.StatusBadRequest, "deviceId is required")
		return
	}

	if err := a.services.Chromecast.Connect(r.Context(), request.DeviceID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Connected to Chromecast device",
		"status":  a.services.Chromecast.Status(),
	})
}

func (a *API) displayChromecastBoard(w http.ResponseWriter, r *http.Request) {
	var request struct {
		DeviceID      string `json:"deviceId"`
		WindowMinutes int    `json:"windowMinutes"`
		StopNumber    string `json:"stopNumber"`
		BoardTimeline string `json:"boardTimeline"`
		BoardIntro    string `json:"boardIntro"`
		SessionStart  string `json:"sessionStart"`
	}

	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	deviceID, ok := a.chromecastDeviceID(w, request.DeviceID)
	if !ok {
		return
	}

	if request.WindowMinutes < 0 || request.WindowMinutes > maxDisplayWindowMinutes {
		writeError(w, http.StatusBadRequest, "windowMinutes must be between 0 and 240")
		return
	}

	if request.WindowMinutes == 0 {
		request.WindowMinutes = 1
	}

	sessionStart, err := parseBoardSessionStart(request.SessionStart)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := a.services.Chromecast.CastBoard(
		r.Context(),
		deviceID,
		request.WindowMinutes,
		strings.TrimSpace(request.StopNumber),
		strings.TrimSpace(request.BoardTimeline),
		strings.TrimSpace(request.BoardIntro),
		sessionStart,
	); err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":       "Board displayed on Chromecast",
		"deviceId":      deviceID,
		"windowMinutes": request.WindowMinutes,
		"sessionStart":  boardSessionStartForResponse(sessionStart),
	})
}

func parseBoardSessionStart(value string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, nil
	}

	today := func(at time.Time) time.Time {
		now := time.Now()
		return time.Date(
			now.Year(), now.Month(), now.Day(),
			at.Hour(), at.Minute(), at.Second(), 0,
			at.Location(),
		)
	}

	for _, layout := range []string{
		"15:04",
		"15:04:05",
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
		time.RFC3339,
	} {
		parsed, err := time.ParseInLocation(layout, trimmed, time.Local)
		if err != nil {
			continue
		}

		if layout == "15:04" || layout == "15:04:05" {
			return today(parsed), nil
		}

		return parsed, nil
	}

	return time.Time{}, fmt.Errorf(
		"sessionStart must be HH:MM, YYYY-MM-DD HH:MM or an RFC3339 timestamp",
	)
}

func boardSessionStartForResponse(sessionStart time.Time) string {
	if sessionStart.IsZero() {
		return ""
	}

	return sessionStart.Truncate(time.Minute).Format(time.RFC3339)
}

// chromecastDeviceID resolves the explicit request deviceId, falling
// back to the currently selected device. ok is false after the error
// response has been written.
func (a *API) chromecastDeviceID(w http.ResponseWriter, requestDeviceID string) (string, bool) {
	deviceID := strings.TrimSpace(requestDeviceID)
	if deviceID == "" {
		deviceID = a.services.Chromecast.SelectedDevice()
	}
	if deviceID == "" {
		writeError(w, http.StatusBadRequest, "deviceId is required")
		return "", false
	}
	return deviceID, true
}

func (a *API) stopChromecastBoard(w http.ResponseWriter, r *http.Request) {
	var request struct {
		DeviceID string `json:"deviceId"`
	}

	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	deviceID, ok := a.chromecastDeviceID(w, request.DeviceID)
	if !ok {
		return
	}

	if err := a.services.Chromecast.StopBoard(r.Context(), deviceID); err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":  "Chromecast board stopped",
		"deviceId": deviceID,
	})
}
