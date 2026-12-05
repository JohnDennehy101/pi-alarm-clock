package app

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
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
