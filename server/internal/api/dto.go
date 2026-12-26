package api

import (
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecast"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonos"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
)

// errorResponse is the body written by writeError.
type errorResponse struct {
	Error string `json:"error"`
}

// messageResponse is a simple {"message": "..."} body used by several
// handlers for success confirmations.
type messageResponse struct {
	Message string `json:"message"`
}

// --- Alarm responses ---

type listAlarmsResponse struct {
	Alarms []alarm.Alarm `json:"alarms"`
}

type alarmResponse struct {
	Alarm alarm.Alarm `json:"alarm"`
}

// --- Board timeline responses ---

type boardTimelinePresetsResponse struct {
	Presets []board.BoardPreset `json:"presets"`
}

// --- Calendar responses ---

type listCalendarsResponse struct {
	Items []calendarView `json:"items"`
}

// calendarDetailResponse is the getCalendar answer: the calendar view
// plus the ordered pool, the one read that exposes pool membership.
type calendarDetailResponse struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Type      string              `json:"type"`
	StartDate string              `json:"startDate"`
	EndDate   string              `json:"endDate"`
	Alarms    []calendarAlarmView `json:"alarms"`
	Pool      []string            `json:"pool"`
}

type calendarAssignmentsResponse struct {
	Assignments []calendarAssignmentView `json:"assignments"`
}

type calendarVideoCastResponse struct {
	Message  string `json:"message"`
	DeviceID string `json:"deviceId"`
	URL      string `json:"url"`
}

// --- Chromecast responses ---

type chromecastStatusResponse struct {
	Status  chromecastapp.ChromecastStatus `json:"status"`
	Devices []chromecast.Device            `json:"devices"`
}

type chromecastDiscoverResponse struct {
	Devices []chromecast.Device            `json:"devices"`
	Status  chromecastapp.ChromecastStatus `json:"status"`
}

type chromecastConnectResponse struct {
	Message string                         `json:"message"`
	Status  chromecastapp.ChromecastStatus `json:"status"`
}

type chromecastDisplayResponse struct {
	Message       string `json:"message"`
	DeviceID      string `json:"deviceId"`
	WindowMinutes int    `json:"windowMinutes"`
	SessionStart  string `json:"sessionStart"`
}

type chromecastStopResponse struct {
	Message  string `json:"message"`
	DeviceID string `json:"deviceId"`
}

// --- Hue responses ---

type hueBrightnessResponse struct {
	Message    string `json:"message"`
	Brightness int    `json:"brightness"`
}

// --- Kasa responses ---

type kasaSwitchResponse struct {
	Message string `json:"message"`
	PlugID  string `json:"plugId"`
}

// --- Media responses ---

type listMediaResponse struct {
	Items []mediaItem `json:"items"`
}

// --- Sonos responses ---

type sonosStatusResponse struct {
	Status   sonosapp.SonosStatus `json:"status"`
	Speakers []sonos.Speaker      `json:"speakers"`
}

type sonosDiscoverResponse struct {
	Speakers []sonos.Speaker      `json:"speakers"`
	Status   sonosapp.SonosStatus `json:"status"`
}

type sonosConnectResponse struct {
	Message string               `json:"message"`
	Status  sonosapp.SonosStatus `json:"status"`
}

type sonosGroupsResponse struct {
	Groups []sonos.Group `json:"groups"`
}

type sonosRadioStationsResponse struct {
	Stations []sonos.RadioStation `json:"stations"`
}

type sonosGroupVolumeResponse struct {
	Message string `json:"message"`
	Volume  int    `json:"volume"`
}

// --- Audio responses ---

type volumeResponse struct {
	Volume int `json:"volume"`
}

// --- Device pairing responses ---

type pairDeviceResponse struct {
	DeviceID string `json:"deviceId"`
	Token    string `json:"token"`
}

// --- Health response ---

type healthResponse struct {
	Status string `json:"status"`
}
