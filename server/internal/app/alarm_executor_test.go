package app

import (
	"context"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

// A disabled Sonos setting makes StartAudio a no-op even without a Sonos
// service, while the alarm's other legs still run.
func TestStartAudioDisabledNoopsWhileOtherLegsRun(t *testing.T) {
	service, fake := discoveredKasaService(t, "plug-1")
	executor := NewAlarmExecutor(nil, nil, service, nil)

	a := alarm.Alarm{
		ID:    "alarm-1",
		Sonos: alarm.SonosSettings{Enabled: false},
		Kasa:  alarm.KasaSettings{Enabled: true, PlugIDs: []string{"plug-1"}},
	}

	if err := executor.StartAudio(context.Background(), a); err != nil {
		t.Fatalf("StartAudio error = %v, want nil when sonos is disabled", err)
	}

	if err := executor.StartPlugControl(context.Background(), a); err != nil {
		t.Fatalf("StartPlugControl error = %v, want nil", err)
	}

	waitForRelayChanges(t, fake, []string{"plug-1:on"})
}
