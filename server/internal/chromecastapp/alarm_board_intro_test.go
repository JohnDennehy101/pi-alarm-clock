package chromecastapp

import (
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
)

func validBoardIntroAlarm(intro string) *alarm.Alarm {
	return &alarm.Alarm{
		Name: "board intro alarm",
		Time: "07:00",
		Days: []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:                true,
			DeviceID:               "cast-uuid",
			DisplayOffsetMinutes:   1,
			DisplayDurationMinutes: 45,
			BoardTimeline:          "bus-focus",
			BoardIntro:             intro,
		},
	}
}

func TestValidateChromecastBoardIntro(t *testing.T) {
	validIntros := []string{
		"",
		"weather",
		"weather,bus.map",
		"bus-focus",
	}

	for _, intro := range validIntros {
		if err := alarmapp.ValidateChromecast(validBoardIntroAlarm(intro).Chromecast); err != nil {
			t.Errorf("alarmapp.ValidateChromecast(boardIntro %q) = %v, want nil", intro, err)
		}
	}

	if err := alarmapp.ValidateChromecast(validBoardIntroAlarm(strings.Repeat("w", 201)).Chromecast); err == nil {
		t.Error("alarmapp.ValidateChromecast(201-char board intro) = nil, want error")
	}

	if err := alarmapp.ValidateChromecast(validBoardIntroAlarm("weather\nbus.map").Chromecast); err == nil {
		t.Error("alarmapp.ValidateChromecast(multi-line board intro) = nil, want error")
	}

	// Disabled chromecast settings skip validation entirely.
	disabled := validBoardIntroAlarm(strings.Repeat("w", 300))
	disabled.Chromecast.Enabled = false

	if err := alarmapp.ValidateChromecast(disabled.Chromecast); err != nil {
		t.Errorf("alarmapp.ValidateChromecast(disabled) = %v, want nil", err)
	}
}
