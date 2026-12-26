package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecast"
)

func (a *API) getChromecast(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, chromecastStatusResponse{
		Status:  a.services.Chromecast.Status(),
		Devices: a.services.Chromecast.Devices(),
	})
}

func (a *API) discoverChromecast(w http.ResponseWriter, r *http.Request) {
	devices, err := a.services.Chromecast.Discover(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, chromecastDiscoverResponse{
		Devices: devices,
		Status:  a.services.Chromecast.Status(),
	})
}

func (a *API) connectChromecast(w http.ResponseWriter, r *http.Request) {
	var request struct {
		DeviceID string `json:"deviceId"`
	}

	if !decodeBody(w, r, &request) {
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

	writeJSON(w, http.StatusOK, chromecastConnectResponse{
		Message: "Connected to Chromecast device",
		Status:  a.services.Chromecast.Status(),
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

	if !decodeBody(w, r, &request) {
		return
	}

	deviceID, ok := a.chromecastDeviceID(w, request.DeviceID)
	if !ok {
		return
	}

	if request.WindowMinutes < 0 || request.WindowMinutes > alarmapp.MaxChromecastDisplayDurationMinutes {
		writeError(w, http.StatusBadRequest, fmt.Sprintf(
			"windowMinutes must be between 0 and %d",
			alarmapp.MaxChromecastDisplayDurationMinutes,
		))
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

	writeJSON(w, http.StatusOK, chromecastDisplayResponse{
		Message:       "Board displayed on Chromecast",
		DeviceID:      deviceID,
		WindowMinutes: request.WindowMinutes,
		SessionStart:  boardSessionStartForResponse(sessionStart),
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

// resolveChromecastDeviceID resolves the target device for a request:
// the explicit deviceId, then the currently selected device, then the
// first discovered device. The app only sends an explicit deviceId when
// it has a client-side selection, so a stop or board display before any
// server-side Connect must still target a discovered device instead of
// failing. Returns "" when no device can be resolved.
func resolveChromecastDeviceID(
	requestDeviceID string,
	selectedDeviceID string,
	devices []chromecast.Device,
) string {
	if deviceID := strings.TrimSpace(requestDeviceID); deviceID != "" {
		return deviceID
	}

	if selectedDeviceID != "" {
		return selectedDeviceID
	}

	if len(devices) > 0 {
		return devices[0].ID
	}

	return ""
}

// chromecastDeviceID resolves the device a request targets, falling
// back to the selected device and then the first discovered device.
// ok is false after the error response has been written.
func (a *API) chromecastDeviceID(w http.ResponseWriter, requestDeviceID string) (string, bool) {
	deviceID := resolveChromecastDeviceID(
		requestDeviceID,
		a.services.Chromecast.SelectedDevice(),
		a.services.Chromecast.Devices(),
	)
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

	if !decodeBody(w, r, &request) {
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

	writeJSON(w, http.StatusOK, chromecastStopResponse{
		Message:  "Chromecast board stopped",
		DeviceID: deviceID,
	})
}
