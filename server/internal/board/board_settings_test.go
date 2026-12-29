package board

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

func TestBoardServiceUpdateViewSettingsPersistsAndReloads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board-timeline.yml")
	board := NewBoardService("", nil, nil, BoardTimelineConfig{
		Timeline:     nil,
		Catalog:      nil,
		TimelinePath: path,
	})

	duration := int64(90)
	refresh := int64(15)

	if err := board.UpdateViewSettings("weather", &duration, &refresh); err != nil {
		t.Fatalf("UpdateViewSettings: %v", err)
	}

	settings := board.TimelineSettings(context.Background())
	if settings.Views["weather"].DurationSeconds != 90 {
		t.Fatalf("in-memory weather duration = %d, want 90", settings.Views["weather"].DurationSeconds)
	}

	if settings.Views["weather"].RefreshSeconds != 15 {
		t.Fatalf("in-memory weather refresh = %d, want 15", settings.Views["weather"].RefreshSeconds)
	}

	catalog, err := LoadTimelineCatalog(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}

	timeline, err := catalog.Resolve("weather,bus.map")
	if err != nil {
		t.Fatalf("reload resolve: %v", err)
	}

	if timeline.Steps[0].Duration != 90*time.Second ||
		timeline.Steps[0].Refresh != 15*time.Second {
		t.Fatalf("reloaded weather step = %+v", timeline.Steps[0])
	}

	timeline, err = board.ResolveTimeline("")
	if err != nil {
		t.Fatalf("default timeline after mutation: %v", err)
	}

	if timeline.Steps[0].Panel != display.PanelWeather ||
		timeline.Steps[0].Duration != 90*time.Second {
		t.Fatalf("default timeline not swapped after mutation: %+v", timeline.Steps[0])
	}
}

func TestBoardServiceViewSettingsValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board-timeline.yml")
	board := NewBoardService("", nil, nil, BoardTimelineConfig{
		Timeline:     nil,
		Catalog:      nil,
		TimelinePath: path,
	})

	second := int64(1)
	nine := int64(9)
	tooLong := int64(60*60 + 1)
	thirty := int64(30)
	ninety := int64(90)

	tests := []struct {
		name      string
		view      string
		duration  *int64
		refresh   *int64
		wantError string
	}{
		{name: "no fields", view: "weather", wantError: "durationSeconds or refreshSeconds"},
		{name: "unknown view", view: "mup", duration: &second, wantError: "unknown board view"},
		{name: "duration below 1s", view: "weather", duration: &zeroInt64, wantError: "duration"},
		{name: "duration above 60m", view: "weather", duration: &tooLong, wantError: "duration"},
		{name: "refresh below floor", view: "weather", refresh: &nine, wantError: "refresh"},
		{name: "refresh exceeds duration", view: "weather", duration: &thirty, refresh: &ninety, wantError: "exceeds duration"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := board.UpdateViewSettings(test.view, test.duration, test.refresh)
			if err == nil {
				t.Fatal("UpdateViewSettings = nil error")
			}

			if !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("UpdateViewSettings error = %q, want containing %q", err, test.wantError)
			}
		})
	}
}

func TestBoardServiceOrderMutations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board-timeline.yml")
	board := NewBoardService("", nil, nil, BoardTimelineConfig{
		Timeline:     nil,
		Catalog:      nil,
		TimelinePath: path,
	})

	if err := board.SetTimelineOrderViews([]string{"bus", "progress"}); err != nil {
		t.Fatalf("SetTimelineOrderViews: %v", err)
	}

	settings := board.TimelineSettings(context.Background())
	want := []string{"bus.schedule", "bus.progress"}
	for i := range want {
		if settings.Order[i] != want[i] {
			t.Fatalf("order = %v, want %v", settings.Order, want)
		}
	}

	timeline, err := board.ResolveTimeline("")
	if err != nil {
		t.Fatalf("ResolveTimeline: %v", err)
	}

	if timeline.Steps[0].Panel != display.PanelBus {
		t.Fatalf("default timeline starts with %s, want bus", timeline.Steps[0].Panel)
	}

	if err := board.SetTimelineOrder("bus-focus"); err != nil {
		t.Fatalf("SetTimelineOrder preset: %v", err)
	}

	settings = board.TimelineSettings(context.Background())
	if settings.Order[0] != "bus.map" || settings.Order[3] != "weather" {
		t.Fatalf("bus-focus order = %v", settings.Order)
	}

	if err := board.SetTimelineOrderViews([]string{"weather", "mup"}); err == nil {
		t.Fatal("SetTimelineOrderViews(unknown view) = nil error")
	}

	if err := board.SetTimelineOrder("no-such-preset"); err == nil {
		t.Fatal("SetTimelineOrder(unknown preset) = nil error")
	}
}

// newStoredBoardService returns a board service backed by a real SQLite
// database — the migrations seed the built-in presets — plus the data
// directory and database handle for building sibling services over the
// same store.
func newStoredBoardService(t *testing.T) (*BoardService, *database.Database, string) {
	t.Helper()

	dataDir := t.TempDir()

	db, err := database.New(context.Background(), dataDir)
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	return newBoardServiceOnStoredDB(t, db, dataDir), db, dataDir
}

func newBoardServiceOnStoredDB(t *testing.T, db *database.Database, dataDir string) *BoardService {
	t.Helper()

	return NewBoardService("", nil, nil, BoardTimelineConfig{
		TimelinePath: filepath.Join(dataDir, "board-timeline.yml"),
		Presets:      db.BoardPresetRepository,
	})
}

func findPreset(presets []BoardPreset, name string) *BoardPreset {
	for i := range presets {
		if presets[i].Name == name {
			return &presets[i]
		}
	}

	return nil
}

func assertOrder(t *testing.T, got []string, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("order = %v, want %v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

// assertSettingsIntro checks the settings' intro view names.
func assertSettingsIntro(t *testing.T, settings BoardTimelineSettings, want ...string) {
	t.Helper()

	if len(settings.Intro) != len(want) {
		t.Fatalf("intro = %v, want %v", settings.Intro, want)
	}

	for i, name := range want {
		if settings.Intro[i] != name {
			t.Errorf("intro[%d] = %q, want %q", i, settings.Intro[i], name)
		}
	}
}

// assertCatalogIntro checks the loaded catalog's intro entry names.
func assertCatalogIntro(t *testing.T, catalog *TimelineCatalog, want ...string) {
	t.Helper()

	if len(catalog.intro) != len(want) {
		t.Fatalf("catalog intro = %v, want %v", catalog.intro, want)
	}

	for i, name := range want {
		if string(catalog.intro[i].Name) != name {
			t.Errorf("catalog intro[%d] = %q, want %q", i, catalog.intro[i].Name, name)
		}
	}
}

// setIntroOK sets the board's intro, failing the test on error.
func setIntroOK(t *testing.T, board *BoardService, views []string) {
	t.Helper()

	if err := board.SetTimelineIntro(views); err != nil {
		t.Fatalf("SetTimelineIntro(%v): %v", views, err)
	}
}

// resolveBoardTimelineOK resolves the board's default timeline,
// failing the test on error.
func resolveBoardTimelineOK(t *testing.T, board *BoardService) *Timeline {
	t.Helper()

	timeline, err := board.ResolveTimeline("")
	if err != nil {
		t.Fatalf("ResolveTimeline: %v", err)
	}

	return timeline
}

// assertSerializedLacks checks the serialized catalog file holds none
// of the unwanted substrings.
func assertSerializedLacks(t *testing.T, data []byte, unwanted ...string) {
	t.Helper()

	for _, s := range unwanted {
		if strings.Contains(string(data), s) {
			t.Fatalf("serialized file should not hold %q:\n%s", s, data)
		}
	}
}

func TestBoardServicePresetLifecycle(t *testing.T) {
	board, _, _ := newStoredBoardService(t)

	if err := board.CreatePreset(context.Background(), "morning", []string{"weather", "bus.map"}); err != nil {
		t.Fatalf("CreatePreset: %v", err)
	}

	if err := board.CreatePreset(context.Background(), "morning", []string{"weather"}); !errors.Is(err, ErrBoardTimelinePresetExists) {
		t.Fatalf("duplicate CreatePreset error = %v, want ErrBoardTimelinePresetExists", err)
	}

	preset, err := board.GetPreset(context.Background(), "morning")
	if err != nil {
		t.Fatalf("GetPreset: %v", err)
	}

	if preset.BuiltIn {
		t.Fatalf("user preset should not be builtIn: %+v", preset)
	}

	assertOrder(t, preset.Order, []string{"weather", "bus.map"})

	if err := board.DeletePreset(context.Background(), "morning"); err != nil {
		t.Fatalf("DeletePreset: %v", err)
	}

	if _, err := board.GetPreset(context.Background(), "morning"); !errors.Is(err, ErrBoardTimelinePresetNotFound) {
		t.Fatalf("GetPreset after delete error = %v, want ErrBoardTimelinePresetNotFound", err)
	}

	if err := board.DeletePreset(context.Background(), "morning"); !errors.Is(err, ErrBoardTimelinePresetNotFound) {
		t.Fatalf("DeletePreset again error = %v, want ErrBoardTimelinePresetNotFound", err)
	}
}

func TestBoardServicePresetsRoundTripThroughTable(t *testing.T) {
	board, db, dataDir := newStoredBoardService(t)

	// A timeline-file mutation must not write a presets section: preset
	// storage lives entirely in the database.
	if err := board.SetTimelineOrderViews([]string{"weather", "bus.map"}); err != nil {
		t.Fatalf("SetTimelineOrderViews: %v", err)
	}

	if err := board.CreatePreset(context.Background(), "commute", []string{"weather:2m:30s", "bus.map:45s"}); err != nil {
		t.Fatalf("CreatePreset: %v", err)
	}

	if data := mustReadFile(t, filepath.Join(dataDir, "board-timeline.yml")); strings.Contains(string(data), "presets:") {
		t.Fatalf("timeline file should not hold a presets section:\n%s", data)
	}

	if err := board.UpdatePreset(context.Background(), "commute", []string{"weather", "bus.progress:30s"}); err != nil {
		t.Fatalf("UpdatePreset: %v", err)
	}

	// A fresh service over the same database sees the stored presets.
	reloaded := newBoardServiceOnStoredDB(t, db, dataDir)

	preset, err := reloaded.GetPreset(context.Background(), "commute")
	if err != nil {
		t.Fatalf("reloaded GetPreset: %v", err)
	}

	assertOrder(t, preset.Order, []string{"weather", "bus.progress:30s"})
}

func TestBoardServiceSettingsListsStoredPresets(t *testing.T) {
	board, _, _ := newStoredBoardService(t)

	if err := board.CreatePreset(context.Background(), "commute", []string{"calendar.countdown:2m:1m", "bus.schedule:45s"}); err != nil {
		t.Fatalf("CreatePreset: %v", err)
	}

	settings := board.TimelineSettings(context.Background())

	commute := findPreset(settings.Presets, "commute")
	if commute == nil {
		t.Fatalf("settings presets = %+v, want commute", settings.Presets)
	}

	if commute.BuiltIn {
		t.Errorf("commute should not be builtIn: %+v", commute)
	}

	assertOrder(t, commute.Order, []string{"calendar.countdown:2m:1m", "bus.schedule:45s"})

	builtin := findPreset(settings.Presets, "default")
	if builtin == nil || !builtin.BuiltIn {
		t.Fatalf("settings presets = %+v, want built-in default", settings.Presets)
	}

	assertOrder(t, builtin.Order, []string{"weather", "bus.map", "bus.schedule", "bus.progress"})
}

func TestBoardServiceBuiltInPresetsProtected(t *testing.T) {
	board, _, _ := newStoredBoardService(t)

	if err := board.UpdatePreset(context.Background(), "interleaved", []string{"weather", "bus.progress"}); !errors.Is(err, ErrBoardTimelineBuiltinPreset) {
		t.Fatalf("UpdatePreset(builtin) error = %v, want ErrBoardTimelineBuiltinPreset", err)
	}

	if err := board.DeletePreset(context.Background(), "default"); !errors.Is(err, ErrBoardTimelineBuiltinPreset) {
		t.Fatalf("DeletePreset(builtin) error = %v, want ErrBoardTimelineBuiltinPreset", err)
	}

	preset, err := board.GetPreset(context.Background(), "interleaved")
	if err != nil {
		t.Fatalf("GetPreset(interleaved): %v", err)
	}

	if !preset.BuiltIn {
		t.Fatalf("builtin preset should report builtIn: %+v", preset)
	}

	assertOrder(t, preset.Order, []string{
		"weather", "bus.map", "weather", "bus.schedule", "weather", "bus.progress",
	})
}

func TestSerializeCatalogRoundTrip(t *testing.T) {
	catalog := DefaultTimelineCatalog()

	catalog.views[display.PanelWeather] = TimelineStep{
		Duration: 3 * time.Minute,
		Refresh:  45 * time.Second,
	}

	catalog.presets["commute"] = entriesForNames([]string{"weather", "bus.map", "bus.progress"})
	catalog.order = entriesForNames([]string{"weather", "bus.progress"})
	catalog.intro = entriesForNames([]string{"weather"})

	data, err := serializeCatalog(catalog)
	if err != nil {
		t.Fatalf("serializeCatalog: %v", err)
	}

	assertSerializedLacks(t, data, "presets:", "commute", "bus.map")

	path := filepath.Join(t.TempDir(), "board-timeline.yml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	reloaded, err := LoadTimelineCatalog(path)
	if err != nil {
		t.Fatalf("LoadTimelineCatalog: %v", err)
	}

	if reloaded.views[display.PanelWeather].Duration != 3*time.Minute ||
		reloaded.views[display.PanelWeather].Refresh != 45*time.Second {
		t.Fatalf("reloaded weather settings = %+v", reloaded.views[display.PanelWeather])
	}

	assertCatalogIntro(t, reloaded, "weather")

	timeline, err := reloaded.Resolve("")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	assertIntroPanels(t, timeline, display.PanelWeather)

	if len(timeline.Steps) != 2 || timeline.Steps[1].Panel != display.PanelBusProgress {
		t.Fatalf("reloaded order timeline = %+v", timeline.Steps)
	}
}

func TestNormalizeViewEntries(t *testing.T) {
	entries, err := normalizeViewEntries(entriesForNames([]string{"bus", "map", "progress"}))
	if err != nil {
		t.Fatalf("normalizeViewEntries: %v", err)
	}

	want := []string{"bus.schedule", "bus.map", "bus.progress"}
	for i := range want {
		if string(entries[i].Name) != want[i] {
			t.Fatalf("normalized = %v, want %v", entries, want)
		}
	}

	if _, err := normalizeViewEntries(nil); err == nil {
		t.Fatal("normalizeViewEntries(empty) = nil error")
	}

	if _, err := normalizeViewEntries(entriesForNames([]string{"weather", "mup"})); err == nil {
		t.Fatal("normalizeViewEntries(unknown) = nil error")
	}

	longOrder := make([]viewEntry, 21)
	for i := range longOrder {
		longOrder[i] = viewEntry{Name: "weather"}
	}

	if _, err := normalizeViewEntries(longOrder); err == nil {
		t.Fatal("normalizeViewEntries(21 views) = nil error")
	}
}

var zeroInt64 = int64(0)

func TestBoardServiceIntroMutations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board-timeline.yml")
	board := NewBoardService("", nil, nil, BoardTimelineConfig{
		Timeline:     nil,
		Catalog:      nil,
		TimelinePath: path,
	})

	assertSettingsIntro(t, board.TimelineSettings(context.Background()))

	if err := board.SetTimelineOrderViews([]string{"bus.schedule", "bus.map", "bus.progress"}); err != nil {
		t.Fatalf("SetTimelineOrderViews: %v", err)
	}

	// Optional: configuring the intro must not disturb the order.
	setIntroOK(t, board, []string{"weather"})

	settings := board.TimelineSettings(context.Background())
	assertSettingsIntro(t, settings, "weather")
	assertOrder(t, settings.Order, []string{"bus.schedule", "bus.map", "bus.progress"})

	timeline := resolveBoardTimelineOK(t, board)
	assertIntroPanels(t, timeline, display.PanelWeather)
	assertStepPanels(t, timeline, "", display.PanelBus, display.PanelBusMap, display.PanelBusProgress)

	catalog, err := LoadTimelineCatalog(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	assertCatalogIntro(t, catalog, "weather")

	reloaded, err := catalog.Resolve("")
	if err != nil {
		t.Fatalf("Resolve after reload: %v", err)
	}
	assertIntroPanels(t, reloaded, display.PanelWeather)

	// Clearing the intro restores pure loop behaviour.
	setIntroOK(t, board, nil)

	settings = board.TimelineSettings(context.Background())
	assertSettingsIntro(t, settings)
	if settings.Order[0] != "bus.schedule" {
		t.Fatalf("order disturbed by intro clear = %v", settings.Order)
	}

	// Invalid view names are rejected and change nothing.
	if err := board.SetTimelineIntro([]string{"mup"}); err == nil {
		t.Fatal("SetTimelineIntro(unknown view) = nil error")
	}
	assertSettingsIntro(t, board.TimelineSettings(context.Background()))

	tooManyViews := make([]string, 21)
	for i := range tooManyViews {
		tooManyViews[i] = "weather"
	}

	if err := board.SetTimelineIntro(tooManyViews); err == nil {
		t.Fatal("SetTimelineIntro(21 views) = nil error")
	}
}

func TestSerializeCatalogGroupedEntriesWithOverrides(t *testing.T) {
	catalog := DefaultTimelineCatalog()

	duration := 3 * time.Minute
	refresh := 15 * time.Second

	catalog.order = []viewEntry{
		{Name: "weather", Duration: &duration},
		{Name: "bus.schedule", Refresh: &refresh},
	}

	data, err := serializeCatalog(catalog)
	if err != nil {
		t.Fatalf("serializeCatalog: %v", err)
	}

	rendered := string(data)

	if strings.Contains(rendered, "bus.map") ||
		strings.Contains(rendered, "bus.schedule") ||
		strings.Contains(rendered, "bus.progress") {
		t.Fatalf("serialized file should use grouped entries:\n%s", rendered)
	}

	path := filepath.Join(t.TempDir(), "board-timeline.yml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	reloaded, err := LoadTimelineCatalog(path)
	if err != nil {
		t.Fatalf("LoadTimelineCatalog: %v", err)
	}

	timeline, err := reloaded.Resolve("")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	if len(timeline.Steps) != 2 ||
		timeline.Steps[0].Duration != 3*time.Minute ||
		timeline.Steps[0].Refresh != time.Minute ||
		timeline.Steps[1].Refresh != 15*time.Second {
		t.Fatalf("reloaded order timeline = %+v", timeline.Steps)
	}
}

func TestBoardServiceSetTimelineOrderWithOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board-timeline.yml")
	board := NewBoardService("", nil, nil, BoardTimelineConfig{
		Timeline:     nil,
		Catalog:      nil,
		TimelinePath: path,
	})

	// The per-entry compact grammar flows through the API into the YAML file.
	if err := board.SetTimelineOrder("weather:2m:30s,bus.map:45s:15s"); err != nil {
		t.Fatalf("SetTimelineOrder: %v", err)
	}

	settings := board.TimelineSettings(context.Background())
	assertOrder(t, settings.Order, []string{"weather:2m:30s", "bus.map:45s:15s"})

	timeline := resolveBoardTimelineOK(t, board)
	assertSteps(t, timeline, []TimelineStep{
		{Panel: display.PanelWeather, Duration: 2 * time.Minute, Refresh: 30 * time.Second},
		{Panel: display.PanelBusMap, Duration: 45 * time.Second, Refresh: 15 * time.Second},
	})

	catalog, err := LoadTimelineCatalog(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}

	assertSerializedLacks(t, mustReadFile(t, path), "bus.map")

	reloaded, err := catalog.Resolve("")
	if err != nil {
		t.Fatalf("resolve after reload: %v", err)
	}

	if len(reloaded.Steps) != 2 || reloaded.Steps[1].Duration != 45*time.Second {
		t.Fatalf("reloaded timeline = %+v", reloaded.Steps)
	}
}

func TestBoardServiceActivePresetTracking(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board-timeline.yml")
	board := NewBoardService("", nil, nil, BoardTimelineConfig{
		Timeline:     nil,
		Catalog:      nil,
		TimelinePath: path,
	})

	if got := board.TimelineSettings(context.Background()).ActivePreset; got != "" {
		t.Fatalf("default activePreset = %q, want empty", got)
	}

	if err := board.SetTimelineOrder("bus-focus"); err != nil {
		t.Fatalf("SetTimelineOrder preset: %v", err)
	}

	if got := board.TimelineSettings(context.Background()).ActivePreset; got != "bus-focus" {
		t.Fatalf("activePreset after applying a preset = %q, want %q", got, "bus-focus")
	}

	if data := string(mustReadFile(t, path)); !strings.Contains(data, "activePreset: bus-focus") {
		t.Fatalf("timeline file should record the active preset:\n%s", data)
	}

	// The recorded name survives a file reload.
	catalog, err := LoadTimelineCatalog(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}

	if got := catalog.settings().ActivePreset; got != "bus-focus" {
		t.Fatalf("reloaded activePreset = %q, want %q", got, "bus-focus")
	}

	// Setting an explicit order clears the record, in memory and in the file.
	if err := board.SetTimelineOrderViews([]string{"weather", "bus.map"}); err != nil {
		t.Fatalf("SetTimelineOrderViews: %v", err)
	}

	if got := board.TimelineSettings(context.Background()).ActivePreset; got != "" {
		t.Fatalf("activePreset after an explicit order = %q, want empty", got)
	}

	if data := string(mustReadFile(t, path)); strings.Contains(data, "activePreset") {
		t.Fatalf("cleared activePreset should not persist:\n%s", data)
	}

	// An order expression that is not a preset name also clears it.
	if err := board.SetTimelineOrder("bus-focus"); err != nil {
		t.Fatalf("SetTimelineOrder preset: %v", err)
	}

	if err := board.SetTimelineOrder("weather,bus.map"); err != nil {
		t.Fatalf("SetTimelineOrder expression: %v", err)
	}

	if got := board.TimelineSettings(context.Background()).ActivePreset; got != "" {
		t.Fatalf("activePreset after a non-preset expression = %q, want empty", got)
	}
}

func TestLoadTimelineCatalogWithoutActivePreset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board-timeline.yml")

	data := []byte("order:\n  - weather\n  - bus.progress\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	catalog, err := LoadTimelineCatalog(path)
	if err != nil {
		t.Fatalf("LoadTimelineCatalog: %v", err)
	}

	if got := catalog.settings().ActivePreset; got != "" {
		t.Fatalf("activePreset = %q, want empty for a file without the field", got)
	}
}

func TestBoardServiceTimelineSettingsViewPreviews(t *testing.T) {
	board := NewBoardService("", nil, nil, BoardTimelineConfig{
		Timeline:     nil,
		Catalog:      nil,
		TimelinePath: filepath.Join(t.TempDir(), "board-timeline.yml"),
	})
	board.SetBaseURL("http://10.0.0.5:8080")

	settings := board.TimelineSettings(context.Background())

	const prefix = "http://10.0.0.5:8080/display/board.png?panel="

	if len(settings.ViewPreviews) != len(settings.AvailableViews) {
		t.Fatalf(
			"viewPreviews has %d entries, want one per offered view (%d)",
			len(settings.ViewPreviews),
			len(settings.AvailableViews),
		)
	}

	for _, name := range settings.AvailableViews {
		url, ok := settings.ViewPreviews[name]
		if !ok {
			t.Fatalf("offered view %q has no preview URL", name)
		}

		if !strings.HasPrefix(url, prefix) {
			t.Fatalf("preview URL for %q = %q, want prefix %q", name, url, prefix)
		}

		// The URL's panel parameter must parse back to the view's panel.
		panel, err := parsePanelName(strings.TrimPrefix(url, prefix))
		if err != nil {
			t.Fatalf("preview URL for %q: parsing panel parameter: %v", name, err)
		}

		wantPanel, err := panelForViewName(name)
		if err != nil {
			t.Fatalf("panelForViewName(%q): %v", name, err)
		}

		if panel != wantPanel {
			t.Fatalf(
				"preview URL for %q resolves to panel %s, want %s",
				name,
				panel,
				wantPanel,
			)
		}
	}

	wantParameters := map[string]string{
		"bus":                "schedule",
		"schedule":           "schedule",
		"bus.map":            "bus-map",
		"bus.progress":       "progress",
		"weather":            "weather",
		"calendar.countdown": "calendar.countdown",
		"calendar.grid":      "calendar.grid",
		"calendar.reveal":    "calendar.reveal",
		"calendar.content":   "calendar.content",
	}

	for name, parameter := range wantParameters {
		if got := settings.ViewPreviews[name]; got != prefix+parameter {
			t.Fatalf("preview URL for %q = %q, want %q", name, got, prefix+parameter)
		}
	}
}

func TestBoardServiceTimelineSettingsViewPreviewsWithoutBaseURL(t *testing.T) {
	board := NewBoardService("", nil, nil, BoardTimelineConfig{
		Timeline:     nil,
		Catalog:      nil,
		TimelinePath: filepath.Join(t.TempDir(), "board-timeline.yml"),
	})

	settings := board.TimelineSettings(context.Background())

	if len(settings.ViewPreviews) != 0 {
		t.Fatalf("viewPreviews without a base URL = %v, want empty", settings.ViewPreviews)
	}

	if len(settings.AvailableViews) == 0 || len(settings.Views) == 0 {
		t.Fatalf("settings without a base URL lost their content: %+v", settings)
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path) // #nosec G304 -- helper reads fixtures under t.TempDir().
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return data
}
