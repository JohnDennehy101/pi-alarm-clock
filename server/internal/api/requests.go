package api

import (
	"encoding/json"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

// --- Alarm requests ---

// alarmRequest is the transport DTO for alarm create and update. It
// mirrors the wire format of alarm.Alarm but excludes server-managed
// fields (ID, CreatedAt, UpdatedAt). The handler maps it to the domain
// type via toDomain before calling the service, decoupling the JSON
// contract from the domain model.
type alarmRequest struct {
	Name    string `json:"name"`
	Time    string `json:"time"`
	Enabled bool   `json:"enabled"`

	Days []alarm.Weekday `json:"days,omitempty"`
	Date *time.Time      `json:"date,omitempty"`

	Sonos      sonosSettingsRequest     `json:"sonos"`
	Hue        alarm.HueSettings        `json:"hue"`
	Kasa       alarm.KasaSettings       `json:"kasa"`
	Chromecast alarm.ChromecastSettings `json:"chromecast"`
}

// sonosSettingsRequest is the transport DTO for the alarm's Sonos
// settings. Enabled is a *bool so the transport layer can distinguish
// an absent key from an explicit false — the domain default is true
// when the key is absent, matching alarm.SonosSettings.UnmarshalJSON.
// The remaining fields alias the domain types since their shapes are
// identical.
type sonosSettingsRequest struct {
	Enabled *bool `json:"enabled"`

	Target alarm.SonosTarget `json:"target"`
	Source alarm.AudioSource `json:"source"`
	Volume int               `json:"volume"`

	StartVolume int `json:"startVolume"`

	GradualVolume  bool `json:"gradualVolume"`
	VolumeDuration int  `json:"volumeDuration"`

	StartOffsetMinutes int `json:"startOffsetMinutes"`
}

// toDomain maps the transport DTO to the domain alarm type. Server-
// managed fields (ID, CreatedAt, UpdatedAt) are left zero — the service
// layer sets them. The Sonos enabled flag defaults to true when absent,
// matching the domain type's UnmarshalJSON behavior.
func (r *alarmRequest) toDomain() alarm.Alarm {
	sonosEnabled := true
	if r.Sonos.Enabled != nil {
		sonosEnabled = *r.Sonos.Enabled
	}

	return alarm.Alarm{
		Name:    r.Name,
		Time:    r.Time,
		Enabled: r.Enabled,
		Days:    r.Days,
		Date:    r.Date,
		Sonos: alarm.SonosSettings{
			Enabled:            sonosEnabled,
			Target:             r.Sonos.Target,
			Source:             r.Sonos.Source,
			Volume:             r.Sonos.Volume,
			StartVolume:        r.Sonos.StartVolume,
			GradualVolume:      r.Sonos.GradualVolume,
			VolumeDuration:     r.Sonos.VolumeDuration,
			StartOffsetMinutes: r.Sonos.StartOffsetMinutes,
		},
		Hue:        r.Hue,
		Kasa:       r.Kasa,
		Chromecast: r.Chromecast,
	}
}

// --- Board timeline requests ---

type boardTimelineViewRequest struct {
	DurationSeconds *int64 `json:"durationSeconds"`
	RefreshSeconds  *int64 `json:"refreshSeconds"`
}

type boardTimelineOrderRequest struct {
	Order json.RawMessage `json:"order"`
}

type boardTimelineIntroRequest struct {
	Intro *[]string `json:"intro"`
}

type boardTimelinePresetCreateRequest struct {
	Name  string   `json:"name"`
	Order []string `json:"order"`
}

type boardTimelinePresetUpdateRequest struct {
	Order []string `json:"order"`
}

// --- Device connect requests ---

type sonosConnectRequest struct {
	SpeakerID string `json:"speakerId"`
}

type chromecastConnectRequest struct {
	DeviceID string `json:"deviceId"`
}

type chromecastDisplayRequest struct {
	DeviceID      string `json:"deviceId"`
	WindowMinutes int    `json:"windowMinutes"`
	StopNumber    string `json:"stopNumber"`
	BoardTimeline string `json:"boardTimeline"`
	BoardIntro    string `json:"boardIntro"`
	SessionStart  string `json:"sessionStart"`
}

type chromecastStopRequest struct {
	DeviceID string `json:"deviceId"`
}

type kasaSwitchRequest struct {
	PlugID string `json:"plugId"`
}

type hueBrightnessRequest struct {
	Brightness int `json:"brightness"`
}

// --- Calendar entry/assignment requests ---

type calendarEntryRequest struct {
	MediaID string `json:"mediaId"`
	Message string `json:"message"`
}

type calendarAssignmentsRequest struct {
	Assignments map[string]string `json:"assignments"`
}

// --- Audio requests ---

type volumeRequest struct {
	Volume int `json:"volume"`
}

// --- Sonos group requests ---

type sonosGroupPlayRequest struct {
	URI      string `json:"uri"`
	Metadata string `json:"metadata"`
}

type sonosGroupRadioRequest struct {
	Name string `json:"name"`
}
