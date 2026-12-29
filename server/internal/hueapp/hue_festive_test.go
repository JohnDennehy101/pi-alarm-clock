package hueapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hue"
	"github.com/openhue/openhue-go"
)

// writeCalendarConfig writes a calendar.yml fixture for festive-lighting
// resolution tests.
func writeCalendarConfig(t *testing.T, dataDir, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(dataDir, "calendar"), 0o750); err != nil {
		t.Fatalf("creating calendar dir: %v", err)
	}

	if err := os.WriteFile(
		filepath.Join(dataDir, "calendar", "calendar.yml"),
		[]byte(content),
		0o600,
	); err != nil {
		t.Fatalf("writing calendar config: %v", err)
	}
}

func TestRGBToXY(t *testing.T) {
	tests := []struct {
		name                   string
		r, g, b                float64
		minX, maxX, minY, maxY float64
	}{
		{"red", 255, 0, 0, 0.64, 0.70, 0.28, 0.36},
		{"green", 0, 255, 0, 0.25, 0.35, 0.55, 0.65},
		{"white", 255, 255, 255, 0.28, 0.36, 0.28, 0.36},
	}

	for _, test := range tests {
		x, y := rgbToXY(test.r, test.g, test.b)

		if math.IsNaN(x) || math.IsNaN(y) {
			t.Fatalf("%s: xy = (%v, %v), not a number", test.name, x, y)
		}

		if x < test.minX || x > test.maxX || y < test.minY || y > test.maxY {
			t.Errorf(
				"%s: xy = (%.3f, %.3f), want x in [%.2f, %.2f], y in [%.2f, %.2f]",
				test.name, x, y, test.minX, test.maxX, test.minY, test.maxY,
			)
		}
	}

	x, y := rgbToXY(0, 0, 0)
	if x == 0 || y == 0 {
		t.Fatalf("black: xy = (%v, %v), want the neutral gamut position", x, y)
	}
}

func TestCalendarFestiveLightingResolution(t *testing.T) {
	dataDir := t.TempDir()
	writeCalendarConfig(t, dataDir, `
themes:
  christmas:
    active: [2026-11-25, 2026-12-27]
    style: christmas
    hue:
      lights: ["1", "3"]
      brightness: 55
`)

	service := calendar.NewService(dataDir)

	december := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)
	lights, brightness, ok := service.FestiveLightingFor(december)
	if !ok {
		t.Fatal("expected festive lighting during the active theme")
	}

	if len(lights) != 2 || lights[0] != "1" || lights[1] != "3" {
		t.Fatalf("lights = %v, want [1 3]", lights)
	}

	if brightness != 55 {
		t.Fatalf("brightness = %d, want 55", brightness)
	}

	june := time.Date(2026, 6, 1, 7, 0, 0, 0, time.UTC)
	if _, _, ok := service.FestiveLightingFor(june); ok {
		t.Fatal("festive lighting resolved outside the active range")
	}
}

func TestCalendarFestiveLightingUnconfigured(t *testing.T) {
	dataDir := t.TempDir()
	writeCalendarConfig(t, dataDir, `
themes:
  christmas:
    active: [2026-11-25, 2026-12-27]
    style: christmas
`)

	service := calendar.NewService(dataDir)

	if _, _, ok := service.FestiveLightingFor(
		time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC),
	); ok {
		t.Fatal("festive lighting resolved without a hue block")
	}
}

func TestFestiveColourForDayDeterministic(t *testing.T) {
	day := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	first := festiveColourForDay(day)
	sameDay := festiveColourForDay(day.Add(11 * time.Hour))

	if first.name != sameDay.name {
		t.Fatalf("colour changed within a day: %s then %s", first.name, sameDay.name)
	}

	palette := map[string]bool{"red": true, "green": true, "gold": true}

	for _, date := range []time.Time{
		time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
	} {
		colour := festiveColourForDay(date)

		if !palette[colour.name] {
			t.Errorf("date %s: colour %q is not in the palette", date.Format("2006-01-02"), colour.name)
		}
	}
}

// fakeLightState is one light's mutable state on the fake bridge.
type fakeLightState struct {
	on         bool
	brightness int
	mirek      *int
	xy         *[2]float64
}

// fakeHueBridge is an in-memory hueBridge: GetLights serves the seeded
// state as openhue.LightGet values and the Set* calls mutate it, so a
// test drives the festive snapshot-glow-restore sequence and the
// wake-up ramp against the same lights and inspects the end state.
type fakeHueBridge struct {
	mu     sync.Mutex
	lights map[string]*fakeLightState
}

func newFakeHueBridge(states map[string]fakeLightState) *fakeHueBridge {
	lights := make(map[string]*fakeLightState, len(states))
	for id, state := range states {
		copy := state
		lights[id] = &copy
	}

	return &fakeHueBridge{lights: lights}
}

func (f *fakeHueBridge) IP() string { return "fake-bridge" }

func (f *fakeHueBridge) GetLights(
	ctx context.Context,
) (map[string]openhue.LightGet, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	lights := make(map[string]openhue.LightGet, len(f.lights))

	for id, state := range f.lights {
		doc := map[string]any{
			"on":      map[string]any{"on": state.on},
			"dimming": map[string]any{"brightness": state.brightness},
		}

		if state.mirek != nil {
			doc["color_temperature"] = map[string]any{"mirek": *state.mirek}
		}

		if state.xy != nil {
			doc["color"] = map[string]any{
				"xy": map[string]any{"x": state.xy[0], "y": state.xy[1]},
			}
		}

		raw, err := json.Marshal(doc)
		if err != nil {
			return nil, err
		}

		var light openhue.LightGet
		if err := json.Unmarshal(raw, &light); err != nil {
			return nil, err
		}

		lights[id] = light
	}

	return lights, nil
}

func (f *fakeHueBridge) SetBrightness(ctx context.Context, brightness int) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, state := range f.lights {
		state.brightness = brightness
	}

	return nil
}

func (f *fakeHueBridge) TurnOn(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, state := range f.lights {
		state.on = true
	}

	return nil
}

func (f *fakeHueBridge) TurnOff(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, state := range f.lights {
		state.on = false
	}

	return nil
}

func (f *fakeHueBridge) state(lightID string) (*fakeLightState, error) {
	state, ok := f.lights[lightID]
	if !ok {
		return nil, fmt.Errorf("light %s not found", lightID)
	}

	return state, nil
}

func (f *fakeHueBridge) SetLightPower(ctx context.Context, lightID string, on bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	state, err := f.state(lightID)
	if err != nil {
		return err
	}

	state.on = on

	return nil
}

func (f *fakeHueBridge) SetLightBrightness(ctx context.Context, lightID string, brightness int) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	state, err := f.state(lightID)
	if err != nil {
		return err
	}

	state.brightness = brightness

	return nil
}

func (f *fakeHueBridge) SetLightColourTemperature(ctx context.Context, lightID string, temperature int) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	state, err := f.state(lightID)
	if err != nil {
		return err
	}

	mirek := 1000000 / temperature
	state.mirek = &mirek
	state.xy = nil

	return nil
}

func (f *fakeHueBridge) SetLightColourXY(ctx context.Context, lightID string, point hue.ColourPoint, brightness int) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	state, err := f.state(lightID)
	if err != nil {
		return err
	}

	xy := [2]float64{point.X, point.Y}
	state.xy = &xy
	state.mirek = nil
	state.brightness = brightness
	state.on = true

	return nil
}

func (f *fakeHueBridge) brightnessOf(lightID string) int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.lights[lightID].brightness
}

func (f *fakeHueBridge) waitForBrightness(t *testing.T, lightID string, want int) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if f.brightnessOf(lightID) == want {
			return
		}

		time.Sleep(5 * time.Millisecond)
	}

	t.Fatalf("light %s brightness = %d, want %d", lightID, f.brightnessOf(lightID), want)
}

// TestFestiveTakeoverPausesWakeUpRamp drives the user-facing scenario
// end to end: the wake-up ramp is mid-flight on a light when the
// festive ceremony takes it over for the board intro.
func TestFestiveTakeoverPausesWakeUpRamp(t *testing.T) {
	rampMirek := 370

	bridge := newFakeHueBridge(map[string]fakeLightState{
		"1": {on: true, brightness: 5, mirek: &rampMirek},
	})
	service := &HueService{
		client:    bridge,
		available: true,
		arbiter:   newLightArbiter(),
	}

	day := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	rampCtx, cancelRamp := context.WithCancel(context.Background())
	defer cancelRamp()

	rampDone := make(chan error, 1)

	go func() {
		rampDone <- service.RunWakeUpLighting(rampCtx, alarm.HueSettings{
			Enabled:            true,
			LightIDs:           []string{"1"},
			StartBrightness:    10,
			Brightness:         100,
			GradualBrightness:  true,
			BrightnessDuration: 1,
		})
	}()

	bridge.waitForBrightness(t, "1", 10)

	festiveDone := make(chan error, 1)

	go func() {
		festiveDone <- service.RunFestiveLighting(
			context.Background(),
			FestiveLightingParams{
				LightIDs:   []string{"1"},
				Brightness: 60,
				Duration:   7 * time.Second,
				Day:        day,
			},
		)
	}()

	bridge.waitForBrightness(t, "1", 60)

	time.Sleep(6500 * time.Millisecond)

	if got := bridge.brightnessOf("1"); got != 60 {
		t.Fatalf("brightness during ceremony hold = %d, want 60", got)
	}

	if err := <-festiveDone; err != nil {
		t.Fatalf("RunFestiveLighting: %v", err)
	}

	bridge.waitForBrightness(t, "1", 19)

	cancelRamp()

	if err := <-rampDone; !errors.Is(err, context.Canceled) {
		t.Errorf("ramp error after cancel = %v, want context.Canceled", err)
	}
}
