// Package alarmapp provides the alarm application service: CRUD
// orchestration, validation, and firing execution. It defines
// consumer-owned ports for storage and device services, keeping the
// application logic decoupled from concrete infrastructure.
package alarmapp

import (
	"context"
	"errors"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

// Sentinel errors for reference validation.
var (
	ErrBoardPresetNotFound = errors.New("board preset not found")
	ErrCalendarNotFound    = errors.New("calendar not found")
)

// MaxChromecastDisplayDurationMinutes bounds how long a board cast may run.
const MaxChromecastDisplayDurationMinutes = 240

// timelineMaxDuration bounds a single timeline's total duration. Used in
// Chromecast board intro validation.
const timelineMaxDuration = 60 * time.Minute

// BoardPreset is the minimal preset data needed for reference validation.
type BoardPreset struct {
	Name string
}

// Calendar is the minimal calendar data needed for reference validation.
type Calendar struct {
	ID string
}

// BoardPresetStore is the consumer-owned port for looking up stored board
// presets by name. A nil store skips the preset reference check.
type BoardPresetStore interface {
	Get(ctx context.Context, name string) (BoardPreset, error)
}

// CalendarStore is the consumer-owned port for looking up stored calendars
// by ID. A nil store skips the calendar reference check.
type CalendarStore interface {
	Get(ctx context.Context, id string) (Calendar, error)
}

// SonosPlayer is the consumer-owned port for Sonos playback control during
// GradualVolumeParams carries one gradual volume ramp request: the
// target to write, the start and target volumes, and the ramp
// duration. It groups the ramp's values so the run takes one struct
// instead of a long argument list.
type GradualVolumeParams struct {
	Target       alarm.SonosTarget
	StartVolume  int
	TargetVolume int
	Duration     time.Duration
}

// alarm firing.
type SonosPlayer interface {
	SetTargetVolume(ctx context.Context, target alarm.SonosTarget, volume int) error
	PlaySpeakerRadioStation(ctx context.Context, speakerID, name string) error
	PlaySpeakerURI(ctx context.Context, speakerID, uri, metadata string) error
	PlayGroupRadioStation(ctx context.Context, groupID, name string) error
	PlayGroupURI(ctx context.Context, groupID, uri, metadata string) error
	RunGradualVolume(ctx context.Context, params GradualVolumeParams) error
}

// HueLighting is the consumer-owned port for Hue wake-up lighting during
// alarm firing.
type HueLighting interface {
	RunWakeUpLighting(ctx context.Context, settings alarm.HueSettings) error
}

// KasaPlugControl is the consumer-owned port for Kasa plug switching during
// alarm firing.
type KasaPlugControl interface {
	SwitchOn(ctx context.Context, plugID string) error
}

// BoardCastParams carries everything a board cast needs, so the port
// takes a single params value instead of a long argument list.
// SessionStart zero means "now"; IntroDuration nil leaves the intro at
// its resolved length; an empty CalendarID renders no calendar content.
type BoardCastParams struct {
	DeviceID      string
	WindowMinutes int
	StopNumber    string
	Preset        string
	Order         string
	Intro         string
	IntroDuration *time.Duration
	SessionStart  time.Time
	CalendarID    string
}

// ChromecastBoardCast is the consumer-owned port for board casting during
// alarm firing.
type ChromecastBoardCast interface {
	RunBoardCast(ctx context.Context, params BoardCastParams) error
}

// BoardIntroDuration converts an alarm's stored intro duration (whole
// seconds, nullable) to the duration form the timeline resolution takes.
func BoardIntroDuration(settings alarm.ChromecastSettings) *time.Duration {
	if settings.BoardIntroDuration == nil {
		return nil
	}

	seconds := time.Duration(*settings.BoardIntroDuration) * time.Second

	return &seconds
}
