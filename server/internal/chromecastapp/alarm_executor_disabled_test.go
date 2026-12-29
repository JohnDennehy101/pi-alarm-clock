package chromecastapp

import (
	"context"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
)

// A disabled Hue setting makes StartLighting a no-op even without a Hue
// service, while the alarm's other legs still run.
func TestStartLightingDisabledNoops(t *testing.T) {
	executor := alarmapp.NewExecutor(nil, nil, nil, nil)

	a := alarm.Alarm{
		ID:  "alarm-1",
		Hue: alarm.HueSettings{Enabled: false},
	}

	if err := executor.StartLighting(context.Background(), a); err != nil {
		t.Fatalf("StartLighting error = %v, want nil when hue is disabled", err)
	}
}

// An enabled Hue setting without a configured Hue service answers an
// error naming the missing service.
func TestStartLightingEnabledWithoutServiceErrors(t *testing.T) {
	executor := alarmapp.NewExecutor(nil, nil, nil, nil)

	a := alarm.Alarm{
		ID:  "alarm-1",
		Hue: alarm.HueSettings{Enabled: true},
	}

	err := executor.StartLighting(context.Background(), a)
	if err == nil {
		t.Fatal("StartLighting error = nil, want an error when hue is enabled but unconfigured")
	}

	if !strings.Contains(err.Error(), "Hue") {
		t.Errorf("error = %q, want it to name the Hue service", err.Error())
	}
}

// A disabled Chromecast setting makes StartBoardDisplay a no-op even
// without a Chromecast service.
func TestStartBoardDisplayDisabledNoops(t *testing.T) {
	executor := alarmapp.NewExecutor(nil, nil, nil, nil)

	a := alarm.Alarm{
		ID:         "alarm-1",
		Chromecast: alarm.ChromecastSettings{Enabled: false},
	}

	if err := executor.StartBoardDisplay(context.Background(), a); err != nil {
		t.Fatalf("StartBoardDisplay error = %v, want nil when chromecast is disabled", err)
	}
}

// An enabled Chromecast setting without a configured Chromecast service
// answers an error naming the missing service.
func TestStartBoardDisplayEnabledWithoutServiceErrors(t *testing.T) {
	executor := alarmapp.NewExecutor(nil, nil, nil, nil)

	a := alarm.Alarm{
		ID:         "alarm-1",
		Chromecast: alarm.ChromecastSettings{Enabled: true, DeviceID: "cast-uuid"},
	}

	err := executor.StartBoardDisplay(context.Background(), a)
	if err == nil {
		t.Fatal("StartBoardDisplay error = nil, want an error when chromecast is enabled but unconfigured")
	}

	if !strings.Contains(err.Error(), "Chromecast") {
		t.Errorf("error = %q, want it to name the Chromecast service", err.Error())
	}
}

// A disabled Kasa setting makes StartPlugControl a no-op even without a
// Kasa service.
func TestStartPlugControlDisabledNoopsWithoutService(t *testing.T) {
	executor := alarmapp.NewExecutor(nil, nil, nil, nil)

	a := alarm.Alarm{
		ID:   "alarm-1",
		Kasa: alarm.KasaSettings{Enabled: false},
	}

	if err := executor.StartPlugControl(context.Background(), a); err != nil {
		t.Fatalf("StartPlugControl error = %v, want nil when kasa is disabled", err)
	}
}

// An enabled Kasa setting without a configured Kasa service answers an
// error naming the missing service.
func TestStartPlugControlEnabledWithoutServiceErrors(t *testing.T) {
	executor := alarmapp.NewExecutor(nil, nil, nil, nil)

	a := alarm.Alarm{
		ID:   "alarm-1",
		Kasa: alarm.KasaSettings{Enabled: true, PlugIDs: []string{"plug-1"}},
	}

	err := executor.StartPlugControl(context.Background(), a)
	if err == nil {
		t.Fatal("StartPlugControl error = nil, want an error when kasa is enabled but unconfigured")
	}

	if !strings.Contains(err.Error(), "Kasa") {
		t.Errorf("error = %q, want it to name the Kasa service", err.Error())
	}
}

// A disabled Sonos setting makes StartAudio a no-op even without a
// Sonos service.
func TestStartAudioDisabledNoopsWithoutService(t *testing.T) {
	executor := alarmapp.NewExecutor(nil, nil, nil, nil)

	a := alarm.Alarm{
		ID:    "alarm-1",
		Sonos: alarm.SonosSettings{Enabled: false},
	}

	if err := executor.StartAudio(context.Background(), a); err != nil {
		t.Fatalf("StartAudio error = %v, want nil when sonos is disabled", err)
	}
}

// An enabled Sonos setting without a configured Sonos service answers
// an error naming the missing service.
func TestStartAudioEnabledWithoutServiceErrors(t *testing.T) {
	executor := alarmapp.NewExecutor(nil, nil, nil, nil)

	a := alarm.Alarm{
		ID:    "alarm-1",
		Sonos: alarm.SonosSettings{Enabled: true},
	}

	err := executor.StartAudio(context.Background(), a)
	if err == nil {
		t.Fatal("StartAudio error = nil, want an error when sonos is enabled but unconfigured")
	}

	if !strings.Contains(strings.ToLower(err.Error()), "sonos") {
		t.Errorf("error = %q, want it to name the Sonos service", err.Error())
	}
}
