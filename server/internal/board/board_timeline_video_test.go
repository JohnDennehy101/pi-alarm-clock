package board

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

func loadCatalogYAML(t *testing.T, content string) (*TimelineCatalog, error) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "board-timeline.yml")

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing catalog: %v", err)
	}

	return LoadTimelineCatalog(path)
}

func TestTimelineVideoStepSlotsAndBoundaries(t *testing.T) {
	timeline := Timeline{Steps: []TimelineStep{
		{Panel: display.PanelCalendarCountdown, Duration: 120 * time.Second, Kind: StepKindVideo},
		{Panel: display.PanelCalendarReveal, Duration: 25 * time.Second, Kind: StepKindVideo},
		{Panel: display.PanelWeather, Duration: 60 * time.Second, Refresh: 60 * time.Second},
	}}

	if err := timeline.validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}

	start := time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC)

	tests := []struct {
		offset time.Duration
		panel  display.Panel
		step   int
		tick   int
		kind   StepKind
	}{
		{0, display.PanelCalendarCountdown, 0, 0, StepKindVideo},
		{119 * time.Second, display.PanelCalendarCountdown, 0, 0, StepKindVideo},
		{120 * time.Second, display.PanelCalendarReveal, 1, 0, StepKindVideo},
		{144 * time.Second, display.PanelCalendarReveal, 1, 0, StepKindVideo},
		{145 * time.Second, display.PanelWeather, 2, 0, StepKindFrames},
	}

	for _, test := range tests {
		slot := timeline.At(start, start.Add(test.offset))

		if slot.Panel != test.panel ||
			slot.Step != test.step ||
			slot.Tick != test.tick ||
			slot.Kind != test.kind {
			t.Errorf(
				"At(+%s) = {panel %s step %d tick %d kind %d}, want {panel %s step %d tick %d kind %d}",
				test.offset,
				slot.Panel,
				slot.Step,
				slot.Tick,
				slot.Kind,
				test.panel,
				test.step,
				test.tick,
				test.kind,
			)
		}
	}

	expectedBoundaries := []time.Duration{
		120 * time.Second,
		145 * time.Second,
		205 * time.Second,
	}

	now := start
	for i, want := range expectedBoundaries {
		next := timeline.NextBoundary(start, now)
		if next != start.Add(want) {
			t.Fatalf("boundary %d = %s, want %s", i, next.Sub(start), want)
		}

		now = next
	}
}

func TestTimelineVideoStepValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		steps   []TimelineStep
		message string
	}{
		{
			name: "video step with a refresh",
			steps: []TimelineStep{
				{
					Panel:    display.PanelCalendarCountdown,
					Duration: 2 * time.Minute,
					Refresh:  30 * time.Second,
					Kind:     StepKindVideo,
				},
			},
			message: "cannot set a refresh",
		},
		{
			name: "video step above the clip maximum",
			steps: []TimelineStep{
				{
					Panel:    display.PanelCalendarCountdown,
					Duration: timelineMaxVideoDuration + time.Second,
					Kind:     StepKindVideo,
				},
			},
			message: "exceeds the video clip maximum",
		},
	}

	for _, test := range tests {
		timeline := Timeline{Steps: test.steps}

		err := timeline.validate()
		if err == nil {
			t.Fatalf("%s: validate: expected an error", test.name)
		}

		if !strings.Contains(err.Error(), test.message) {
			t.Errorf("%s: validate error %q, want it to contain %q", test.name, err.Error(), test.message)
		}
	}
}

func TestTimelineCatalogCalendarViews(t *testing.T) {
	catalog := DefaultTimelineCatalog()

	timeline, err := catalog.Resolve("calendar.countdown:2m,calendar.grid,calendar.content")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	if len(timeline.Steps) != 3 {
		t.Fatalf("steps = %d, want 3", len(timeline.Steps))
	}

	first := timeline.Steps[0]
	if first.Panel != display.PanelCalendarCountdown ||
		first.Kind != StepKindVideo ||
		first.Refresh != 0 ||
		first.Duration != 2*time.Minute {
		t.Errorf(
			"first step = {panel %s kind %d refresh %s duration %s}, want countdown video 0s 2m",
			first.Panel,
			first.Kind,
			first.Refresh,
			first.Duration,
		)
	}

	if timeline.Steps[1].Kind != StepKindFrames {
		t.Errorf("grid kind = %d, want frames", timeline.Steps[1].Kind)
	}
}

func TestTimelineCatalogCalendarGroupedEntries(t *testing.T) {
	catalog, err := loadCatalogYAML(t, `
views:
  calendar:
    reveal:
      duration: 45s
intro:
  - calendar: {countdown: 2m, reveal: 45s, content: 5m}
order:
  - calendar: {grid: 1m, content: 45s}
`)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	timeline, err := catalog.Resolve("")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	expectedPanels := []display.Panel{
		display.PanelCalendarCountdown,
		display.PanelCalendarReveal,
		display.PanelCalendarContent,
	}

	for i, panel := range expectedPanels {
		if timeline.Intro[i].Panel != panel {
			t.Errorf("intro step %d panel = %s, want %s", i, timeline.Intro[i].Panel, panel)
		}
	}

	if timeline.Intro[1].Duration != 45*time.Second {
		t.Errorf(
			"reveal duration = %s, want 45s (view setting override)",
			timeline.Intro[1].Duration,
		)
	}

	if len(timeline.Steps) != 2 ||
		timeline.Steps[0].Panel != display.PanelCalendarGrid {
		t.Errorf("steps = %v, want grid and content in the loop", timeline.Steps)
	}
}

func TestTimelineCatalogVideoKindErrors(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		message string
	}{
		{
			name: "unknown kind",
			yaml: `
views:
  calendar:
    grid:
      kind: animation
`,
			message: "unknown kind",
		},
		{
			name: "refresh on a video view",
			yaml: `
views:
  calendar:
    reveal:
      duration: 45s
      refresh: 30s
      kind: video
`,
			message: "kind video cannot set a refresh",
		},
		{
			name: "video view duration above the cap",
			yaml: `
views:
  calendar:
    countdown:
      duration: 10m
`,
			message: "exceeds the video clip maximum",
		},
	}

	for _, test := range tests {
		_, err := loadCatalogYAML(t, test.yaml)
		if err == nil {
			t.Fatalf("%s: expected an error", test.name)
		}

		if !strings.Contains(err.Error(), test.message) {
			t.Errorf("%s: error %q, want it to contain %q", test.name, err.Error(), test.message)
		}
	}
}

func TestTimelineResolveInlineRefreshOnVideoView(t *testing.T) {
	catalog := DefaultTimelineCatalog()

	_, err := catalog.Resolve("calendar.reveal:45s:30s")
	if err == nil {
		t.Fatal("expected an error")
	}

	if !strings.Contains(err.Error(), "cannot set a refresh") {
		t.Errorf("error %q, want it to contain %q", err.Error(), "cannot set a refresh")
	}
}

func TestParseBoardScheduleCalendarGroup(t *testing.T) {
	schedule, err := ParseBoardSchedule("calendar:{countdown:2,grid:1,content:5}")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	expected := []BoardSegment{
		{Panel: display.PanelCalendarCountdown, Minutes: 2},
		{Panel: display.PanelCalendarGrid, Minutes: 1},
		{Panel: display.PanelCalendarContent, Minutes: 5},
	}

	if len(schedule) != len(expected) {
		t.Fatalf("segments = %d, want %d", len(schedule), len(expected))
	}

	for i, want := range expected {
		if schedule[i].Panel != want.Panel || schedule[i].Minutes != want.Minutes {
			t.Errorf("segment %d = {panel %s minutes %d}, want {panel %s minutes %d}", i, schedule[i].Panel, schedule[i].Minutes, want.Panel, want.Minutes)
		}
	}
}

func TestParseBoardScheduleUnknownGroup(t *testing.T) {
	_, err := ParseBoardSchedule("ferry{schedule:2}")
	if err == nil {
		t.Fatal("expected an unknown group error")
	}
}
