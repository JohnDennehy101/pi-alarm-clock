package hueapp

import (
	"context"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

// A ramp that starts while the festive ceremony holds its lights waits
// for the hold instead of writing over the ceremony, then runs to
// completion once the lights are released.
func TestWakeUpRampWaitsForFestiveHold(t *testing.T) {
	bridge := newFakeHueBridge(map[string]fakeLightState{
		"1": {on: true, brightness: 30},
	})
	service := &HueService{
		client:    bridge,
		available: true,
		arbiter:   newLightArbiter(),
	}

	// The ceremony holds the light first - a board session that beat
	// the ramp to it, or a manual cast during a firing.
	release, err := service.acquireLights(context.Background(), []string{"1"})
	if err != nil {
		t.Fatalf("acquireLights: %v", err)
	}

	done := make(chan error, 1)

	go func() {
		done <- service.RunWakeUpLighting(context.Background(), alarm.HueSettings{
			Enabled:         true,
			LightIDs:        []string{"1"},
			StartBrightness: 10,
			Brightness:      80,
		})
	}()

	// The ramp's initial writes must not land while the ceremony holds
	// the light.
	time.Sleep(150 * time.Millisecond)

	if got := bridge.brightnessOf("1"); got != 30 {
		t.Fatalf(
			"brightness while the ceremony holds = %d, want the light untouched at 30",
			got,
		)
	}

	// Releasing the light lets the ramp resume and finish.
	release()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("RunWakeUpLighting: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ramp did not resume after the ceremony released the light")
	}

	if got := bridge.brightnessOf("1"); got != 80 {
		t.Errorf("brightness after the ramp resumed = %d, want target 80", got)
	}
}
