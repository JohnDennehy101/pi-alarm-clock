package app

import (
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hueapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
)

// Type aliases preserving the old app-package names during the migration
// to the internal/alarmapp package. These will be removed in task 6.1
// when the facade is retired.

// AlarmService is the alarm application service.
type AlarmService = alarmapp.Service

// AlarmExecutor is the alarm firing executor.
type AlarmExecutor = alarmapp.Executor

// MaxChromecastDisplayDurationMinutes bounds how long a board cast may run.
const MaxChromecastDisplayDurationMinutes = alarmapp.MaxChromecastDisplayDurationMinutes

// NewAlarmService builds the alarm application service.
func NewAlarmService(
	repository alarm.Repository,
	presets alarmapp.BoardPresetStore,
	calendars alarmapp.CalendarStore,
) *AlarmService {
	return alarmapp.NewService(repository, presets, calendars)
}

// NewAlarmExecutor builds the alarm executor around the device services.
func NewAlarmExecutor(
	sonos *sonosapp.SonosService,
	hue *hueapp.HueService,
	kasa *kasaapp.KasaService,
	chromecast *chromecastapp.ChromecastService,
) *AlarmExecutor {
	return alarmapp.NewExecutor(
		NewSonosPlayerPort(sonos),
		NewHueLightingPort(hue),
		NewKasaPlugControlPort(kasa),
		NewChromecastBoardCastPort(chromecast),
	)
}
