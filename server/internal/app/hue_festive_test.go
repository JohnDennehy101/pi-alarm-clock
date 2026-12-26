package app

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
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/openhue/openhue-go"
)

func TestRGBToXY(t *testing.T) {
	tests := []struct {
		name                   string
		r, g, b                float64
		minX, maxX, minY, maxY float64
	}{
		// Pure primaries land on the known Hue gamut corners (pure green
		// converts to (0.3, 0.6) per the documented Philips formula).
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
				test.name,
				x,
				y,
				test.minX,
				test.maxX,
				test.minY,
				test.maxY,
			)
		}
	}

	// Black degenerates to the neutral point instead of dividing by zero.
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

	service := NewCalendarService(dataDir)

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

	service := NewCalendarService(dataDir)

	if _, _, ok := service.FestiveLightingFor(
		time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC),
	); ok {
		t.Fatal("festive lighting resolved without a hue block")
	}
}

func TestTimelineHasCalendarIntro(t *testing.T) {
	withCalendar := &Timeline{Intro: []TimelineStep{
		{Panel: display.PanelCalendarCountdown, Kind: StepKindVideo},
		{Panel: display.PanelWeather},
	}}
	if !timelineHasCalendarIntro(withCalendar) {
		t.Fatal("intro with a calendar step not detected")
	}

	without := &Timeline{Intro: []TimelineStep{
		{Panel: display.PanelWeather},
	}}
	if timelineHasCalendarIntro(without) {
		t.Fatal("intro without calendar steps reported as calendar intro")
	}

	if timelineHasCalendarIntro(nil) {
		t.Fatal("nil timeline reported as calendar intro")
	}
}

func TestPruneOldBoardClips(t *testing.T) {
	boardsRoot := t.TempDir()
	videoDir := filepath.Join(boardsRoot, "videos")

	if err := os.MkdirAll(videoDir, 0o755); err != nil {
		t.Fatalf("video dir: %v", err)
	}

	stale := filepath.Join(videoDir, "2026-12-13-070000-calendar.reveal-old.mp4")
	fresh := filepath.Join(videoDir, "2026-12-14-070000-calendar.reveal-new.mp4")

	for _, path := range []string{stale, fresh} {
		if err := os.WriteFile(path, []byte("clip"), 0o644); err != nil {
			t.Fatalf("writing clip: %v", err)
		}
	}

	old := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatalf("aging clip: %v", err)
	}

	pruneOldBoardClips(boardsRoot)

	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("stale clip survived pruning")
	}

	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("fresh clip pruned: %v", err)
	}
}

func TestFestiveColourForDayDeterministic(t *testing.T) {
	day := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	first := festiveColourForDay(day)
	sameDay := festiveColourForDay(day.Add(11 * time.Hour))

	if first.name != sameDay.name {
		t.Fatalf(
			"colour changed within a day: %s then %s",
			first.name,
			sameDay.name,
		)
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

func (f *fakeHueBridge) SetBrightness(
	ctx context.Context,
	brightness int,
) error {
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

func (f *fakeHueBridge) SetLightPower(
	ctx context.Context,
	lightID string,
	on bool,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	state, err := f.state(lightID)
	if err != nil {
		return err
	}

	state.on = on

	return nil
}

func (f *fakeHueBridge) SetLightBrightness(
	ctx context.Context,
	lightID string,
	brightness int,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	state, err := f.state(lightID)
	if err != nil {
		return err
	}

	state.brightness = brightness

	return nil
}

func (f *fakeHueBridge) SetLightColourTemperature(
	ctx context.Context,
	lightID string,
	temperature int,
) error {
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

func (f *fakeHueBridge) SetLightColourXY(
	ctx context.Context,
	lightID string,
	x, y float64,
	brightness int,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	state, err := f.state(lightID)
	if err != nil {
		return err
	}

	xy := [2]float64{x, y}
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

func (f *fakeHueBridge) waitForBrightness(
	t *testing.T,
	lightID string,
	want int,
) {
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
// festive ceremony takes it over for the board intro. The ramp's next
// step write pauses for the whole hold, the ceremony restores the
// pre-ceremony state, and the ramp resumes where it paused once the
// light is released.
func TestFestiveTakeoverPausesWakeUpRamp(t *testing.T) {
	rampMirek := 370 // ~2700K, the ramp's starting warm white

	bridge := newFakeHueBridge(map[string]fakeLightState{
		"1": {on: true, brightness: 5, mirek: &rampMirek},
	})
	service := &HueService{
		client:    bridge,
		available: true,
		arbiter:   newLightArbiter(),
	}

	day := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	// The ramp starts first: gradual over one minute (6s steps),
	// brightening 10 -> 100.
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

	// The ramp's initial setup lands: warm white at the start
	// brightness.
	bridge.waitForBrightness(t, "1", 10)

	// The ceremony takes the light over mid-ramp and holds it for the
	// intro (7s here, spanning the ramp's first 6s step boundary).
	festiveDone := make(chan error, 1)

	go func() {
		festiveDone <- service.RunFestiveLighting(
			context.Background(), []string{"1"}, 60, 7*time.Second, day,
		)
	}()

	// The ceremony glows the light in the festive colour.
	bridge.waitForBrightness(t, "1", 60)

	// The ramp's first step falls due inside the ceremony's hold: its
	// write must stay paused, leaving the festive glow untouched.
	time.Sleep(6500 * time.Millisecond)

	if got := bridge.brightnessOf("1"); got != 60 {
		t.Fatalf(
			"brightness during the ceremony hold = %d, want the festive glow 60: the ramp's step write must be paused",
			got,
		)
	}

	// The ceremony ends: it restores the pre-ceremony state and
	// releases the light, and the ramp's paused step write lands.
	if err := <-festiveDone; err != nil {
		t.Fatalf("RunFestiveLighting: %v", err)
	}

	// Step 1 of 10 from 10 to 100 lands at 19.
	bridge.waitForBrightness(t, "1", 19)

	// Stopping the alarm cancels the ramp cleanly even mid-schedule.
	cancelRamp()

	if err := <-rampDone; !errors.Is(err, context.Canceled) {
		t.Errorf("ramp error after cancel = %v, want context.Canceled", err)
	}
}
