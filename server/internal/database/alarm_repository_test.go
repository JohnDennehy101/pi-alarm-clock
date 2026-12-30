package database

import (
	"context"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

// createAlarmOK stores one alarm, failing the test on error.
func createAlarmOK(t *testing.T, db *Database, a *alarm.Alarm) {
	t.Helper()

	if err := db.AlarmRepository.Create(context.Background(), a); err != nil {
		t.Fatalf("create %s: %v", a.Name, err)
	}
}

// getAlarmOK answers one stored alarm, failing the test on error.
func getAlarmOK(t *testing.T, db *Database, id string) *alarm.Alarm {
	t.Helper()

	got, err := db.AlarmRepository.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get %s: %v", id, err)
	}

	return got
}

// updateAlarmOK replaces one stored alarm, failing the test on error.
func updateAlarmOK(t *testing.T, db *Database, a *alarm.Alarm) {
	t.Helper()

	if err := db.AlarmRepository.Update(context.Background(), a); err != nil {
		t.Fatalf("update %s: %v", a.Name, err)
	}
}

// listAlarmsOK answers the alarm listing, failing the test on error.
func listAlarmsOK(t *testing.T, db *Database) []alarm.Alarm {
	t.Helper()

	list, err := db.AlarmRepository.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	return list
}

func TestKasaRepoRoundTrip(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	a := &alarm.Alarm{
		Name:    "kasa enabled",
		Time:    "07:30",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Kasa: alarm.KasaSettings{
			Enabled: true,
			PlugIDs: []string{"plug-1", "plug-2"},
		},
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if !got.Kasa.Enabled {
		t.Fatalf("kasa enabled flag was not persisted: %+v", got.Kasa)
	}
	if len(got.Kasa.PlugIDs) != 2 || got.Kasa.PlugIDs[0] != "plug-1" || got.Kasa.PlugIDs[1] != "plug-2" {
		t.Fatalf("kasa plug list mismatch: %+v", got.Kasa.PlugIDs)
	}

	got.Kasa.Enabled = false
	got.Kasa.PlugIDs = []string{"plug-2"}

	if err := db.AlarmRepository.Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}

	updated, err := db.AlarmRepository.Get(ctx, got.ID)
	if err != nil {
		t.Fatalf("get2: %v", err)
	}

	if updated.Kasa.Enabled {
		t.Fatalf("kasa disabled state was not persisted: %+v", updated.Kasa)
	}
	if len(updated.Kasa.PlugIDs) != 1 || updated.Kasa.PlugIDs[0] != "plug-2" {
		t.Fatalf("kasa plug list was not persisted: %+v", updated.Kasa.PlugIDs)
	}
}

func TestKasaRepoDefaultsRoundTrip(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	a := &alarm.Alarm{
		Name:    "kasa defaults",
		Time:    "08:00",
		Enabled: true,
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Kasa.Enabled {
		t.Fatalf("kasa should default to disabled: %+v", got.Kasa)
	}
	if len(got.Kasa.PlugIDs) != 0 {
		t.Fatalf("kasa plug list should default to empty: %+v", got.Kasa.PlugIDs)
	}
}

func TestChromecastRepoRoundTrip(t *testing.T) {
	db := newTestDB(t)

	a := &alarm.Alarm{
		Name:    "test",
		Time:    "07:30",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Sonos: alarm.SonosSettings{
			Target:             alarm.SonosTarget{Type: alarm.TargetSpeaker, ID: "spk"},
			Source:             alarm.AudioSource{Type: alarm.SourceRadio, URI: "http://x"},
			Volume:             40,
			StartOffsetMinutes: 5,
			GradualVolume:      true,
			StartVolume:        10,
			VolumeDuration:     10,
		},
		Hue: alarm.HueSettings{
			Enabled:            true,
			LightIDs:           []string{"l1"},
			StartOffsetMinutes: 10,
		},
		Chromecast: alarm.ChromecastSettings{
			Enabled:                true,
			DeviceID:               "cast-uuid",
			DisplayOffsetMinutes:   7,
			DisplayDurationMinutes: 90,
			BoardTimeline:          "bus-focus",
			BoardIntro:             "weather",
		},
	}

	createAlarmOK(t, db, a)

	got := getAlarmOK(t, db, a.ID)
	if got.Chromecast != a.Chromecast {
		t.Fatalf("get mismatch: %+v vs %+v", got.Chromecast, a.Chromecast)
	}

	got.Chromecast.DisplayDurationMinutes = 30
	got.Chromecast.DisplayOffsetMinutes = 15
	got.Chromecast.BoardIntro = "weather,bus.map"
	got.Hue.StartOffsetMinutes = 3

	updateAlarmOK(t, db, got)

	updated := getAlarmOK(t, db, got.ID)
	if updated.Chromecast.DisplayDurationMinutes != 30 ||
		updated.Chromecast.DisplayOffsetMinutes != 15 ||
		updated.Chromecast.DeviceID != "cast-uuid" ||
		updated.Chromecast.BoardTimeline != "bus-focus" ||
		updated.Chromecast.BoardIntro != "weather,bus.map" ||
		!updated.Chromecast.Enabled {
		t.Fatalf("update chromecast mismatch: %+v", updated.Chromecast)
	}

	if updated.Hue.StartOffsetMinutes != 3 {
		t.Fatalf("hue start offset was not persisted: %d", updated.Hue.StartOffsetMinutes)
	}

	if list := listAlarmsOK(t, db); len(list) != 1 {
		t.Fatalf("list holds %d alarms, want 1", len(list))
	}
}

func TestSonosEnabledRepoRoundTrip(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	enabled := &alarm.Alarm{
		Name:    "loud",
		Time:    "07:30",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Sonos: alarm.SonosSettings{
			Enabled: true,
			Target:  alarm.SonosTarget{Type: alarm.TargetSpeaker, ID: "spk"},
			Source:  alarm.AudioSource{Type: alarm.SourceRadio, URI: "http://x"},
			Volume:  40,
		},
	}

	if err := db.AlarmRepository.Create(ctx, enabled); err != nil {
		t.Fatalf("create: %v", err)
	}

	gotEnabled, err := db.AlarmRepository.Get(ctx, enabled.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if !gotEnabled.Sonos.Enabled {
		t.Errorf("Sonos.Enabled = false, want true: %+v", gotEnabled.Sonos)
	}

	// A disabled alarm stores no target or station; the empty strings
	// must survive the round-trip with the flag off.
	disabled := &alarm.Alarm{
		Name:    "silent",
		Time:    "08:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Tuesday},
		Sonos:   alarm.SonosSettings{Enabled: false, Volume: 40},
	}

	if err := db.AlarmRepository.Create(ctx, disabled); err != nil {
		t.Fatalf("create disabled: %v", err)
	}

	gotDisabled, err := db.AlarmRepository.Get(ctx, disabled.ID)
	if err != nil {
		t.Fatalf("get disabled: %v", err)
	}

	if gotDisabled.Sonos.Enabled {
		t.Errorf("Sonos.Enabled = true, want false: %+v", gotDisabled.Sonos)
	}

	if gotDisabled.Sonos.Target.ID != "" || gotDisabled.Sonos.Source.URI != "" {
		t.Errorf("disabled sonos should store empty target and source: %+v", gotDisabled.Sonos)
	}

	gotDisabled.Sonos.Enabled = true

	if err := db.AlarmRepository.Update(ctx, gotDisabled); err != nil {
		t.Fatalf("update: %v", err)
	}

	updated, err := db.AlarmRepository.Get(ctx, gotDisabled.ID)
	if err != nil {
		t.Fatalf("get after update: %v", err)
	}

	if !updated.Sonos.Enabled {
		t.Errorf("updated Sonos.Enabled = false, want true: %+v", updated.Sonos)
	}
}

func TestChromecastBoardTimelinePresetRepoRoundTrip(t *testing.T) {
	db := newTestDB(t)

	// The migrations seed the built-in presets; a user preset goes
	// through the preset repository.
	if err := db.BoardPresetRepository.Create(context.Background(), "morning", "weather,bus.map"); err != nil {
		t.Fatalf("creating preset: %v", err)
	}

	a := &alarm.Alarm{
		Name:    "preset board",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:             true,
			DeviceID:            "cast-uuid",
			BoardTimelinePreset: "morning",
		},
	}

	createAlarmOK(t, db, a)

	got := getAlarmOK(t, db, a.ID)
	if got.Chromecast.BoardTimelinePreset != "morning" {
		t.Errorf("BoardTimelinePreset = %q, want %q", got.Chromecast.BoardTimelinePreset, "morning")
	}

	if got.Chromecast.BoardTimeline != "" {
		t.Errorf("BoardTimeline = %q, want empty", got.Chromecast.BoardTimeline)
	}

	// A padded reference stores trimmed, matching the cast path's
	// lookup, so the foreign key never sees a padded name.
	padded := &alarm.Alarm{
		Name:    "padded preset board",
		Time:    "07:05",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:             true,
			DeviceID:            "cast-uuid",
			BoardTimelinePreset: " morning ",
		},
	}

	createAlarmOK(t, db, padded)

	paddedGot := getAlarmOK(t, db, padded.ID)
	if paddedGot.Chromecast.BoardTimelinePreset != "morning" {
		t.Errorf("padded BoardTimelinePreset = %q, want %q", paddedGot.Chromecast.BoardTimelinePreset, "morning")
	}

	// Switching to a custom order clears the reference.
	got.Chromecast.BoardTimelinePreset = ""
	got.Chromecast.BoardTimeline = "weather:30s,bus.map"

	updateAlarmOK(t, db, got)

	custom := getAlarmOK(t, db, got.ID)
	if custom.Chromecast.BoardTimeline != "weather:30s,bus.map" {
		t.Errorf("BoardTimeline = %q, want %q", custom.Chromecast.BoardTimeline, "weather:30s,bus.map")
	}

	if custom.Chromecast.BoardTimelinePreset != "" {
		t.Errorf("BoardTimelinePreset = %q, want empty", custom.Chromecast.BoardTimelinePreset)
	}

	if list := listAlarmsOK(t, db); len(list) != 2 {
		t.Fatalf("list with a NULL preset reference holds %d alarms, want 2", len(list))
	}

	// Switching back stores the reference again; a seeded built-in is a
	// valid target.
	custom.Chromecast.BoardTimeline = ""
	custom.Chromecast.BoardTimelinePreset = "bus-focus"

	updateAlarmOK(t, db, custom)

	repointed := getAlarmOK(t, db, custom.ID)
	if repointed.Chromecast.BoardTimelinePreset != "bus-focus" {
		t.Errorf("BoardTimelinePreset = %q, want %q", repointed.Chromecast.BoardTimelinePreset, "bus-focus")
	}

	if repointed.Chromecast.BoardTimeline != "" {
		t.Errorf("BoardTimeline = %q, want empty", repointed.Chromecast.BoardTimeline)
	}
}

func TestChromecastCalendarIDRepoRoundTrip(t *testing.T) {
	db := newTestDB(t)

	// The alarm reference is a foreign key into calendars, so the
	// referenced calendar must exist first.
	winter := createCalendarOK(t, db.CalendarRepository, CalendarDraft{
		Name:      "Winter",
		Type:      CalendarTypeStandard,
		StartDate: "2026-12-01",
		EndDate:   "2026-12-24",
	})

	a := &alarm.Alarm{
		Name:    "calendar board",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			DeviceID:   "cast-uuid",
			CalendarID: winter.ID,
		},
	}

	createAlarmOK(t, db, a)

	got := getAlarmOK(t, db, a.ID)
	if got.Chromecast.CalendarID != winter.ID {
		t.Errorf("created CalendarID = %q, want %q", got.Chromecast.CalendarID, winter.ID)
	}

	// An update repoints the reference; the update path stores it too.
	spring := createCalendarOK(t, db.CalendarRepository, CalendarDraft{
		Name:      "Spring",
		Type:      CalendarTypeStandard,
		StartDate: "2027-03-01",
		EndDate:   "2027-03-24",
	})

	got.Chromecast.CalendarID = spring.ID

	updateAlarmOK(t, db, got)

	updated := getAlarmOK(t, db, got.ID)
	if updated.Chromecast.CalendarID != spring.ID {
		t.Errorf("updated CalendarID = %q, want %q", updated.Chromecast.CalendarID, spring.ID)
	}

	// Clearing the reference stores NULL again: the alarm stays
	// calendar-free.
	updated.Chromecast.CalendarID = ""

	updateAlarmOK(t, db, updated)

	cleared := getAlarmOK(t, db, updated.ID)
	if cleared.Chromecast.CalendarID != "" {
		t.Errorf("cleared CalendarID = %q, want empty", cleared.Chromecast.CalendarID)
	}

	// An alarm created without a reference stays unset.
	plain := &alarm.Alarm{
		Name:    "no calendar board",
		Time:    "07:05",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:  true,
			DeviceID: "cast-uuid",
		},
	}

	createAlarmOK(t, db, plain)

	plainGot := getAlarmOK(t, db, plain.ID)
	if plainGot.Chromecast.CalendarID != "" {
		t.Errorf("plain CalendarID = %q, want empty", plainGot.Chromecast.CalendarID)
	}

	if list := listAlarmsOK(t, db); len(list) != 2 {
		t.Fatalf("list with a NULL calendar reference holds %d alarms, want 2", len(list))
	}
}

func TestChromecastBoardIntroDurationRepoRoundTrip(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()

	a := &alarm.Alarm{
		Name:    "intro board",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			DeviceID:   "cast-uuid",
			BoardIntro: "weather",
		},
	}

	createAlarmOK(t, db, a)

	// Unset round-trips as NULL, leaving the resolved views' default
	// durations in play.
	got := getAlarmOK(t, db, a.ID)
	if got.Chromecast.BoardIntroDuration != nil {
		t.Errorf("BoardIntroDuration = %v, want nil", *got.Chromecast.BoardIntroDuration)
	}

	var columnNULL bool
	err := db.DB.QueryRowContext(ctx,
		"SELECT board_intro_duration IS NULL FROM alarms WHERE id = ?", a.ID,
	).Scan(&columnNULL)
	if err != nil {
		t.Fatalf("checking column: %v", err)
	}

	if !columnNULL {
		t.Error("board_intro_duration column is not NULL")
	}

	duration := 45
	a.Chromecast.BoardIntroDuration = &duration

	updateAlarmOK(t, db, a)

	updated := getAlarmOK(t, db, a.ID)
	if updated.Chromecast.BoardIntroDuration == nil ||
		*updated.Chromecast.BoardIntroDuration != 45 {
		t.Errorf("BoardIntroDuration = %v, want 45", updated.Chromecast.BoardIntroDuration)
	}

	// The create path stores the duration too.
	presetDuration := 120
	withDuration := &alarm.Alarm{
		Name:    "timed intro board",
		Time:    "07:05",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:            true,
			DeviceID:           "cast-uuid",
			BoardIntro:         "weather",
			BoardIntroDuration: &presetDuration,
		},
	}

	createAlarmOK(t, db, withDuration)

	created := getAlarmOK(t, db, withDuration.ID)
	if created.Chromecast.BoardIntroDuration == nil ||
		*created.Chromecast.BoardIntroDuration != 120 {
		t.Errorf("created BoardIntroDuration = %v, want 120", created.Chromecast.BoardIntroDuration)
	}

	// Clearing the duration stores NULL again.
	created.Chromecast.BoardIntroDuration = nil

	updateAlarmOK(t, db, created)

	cleared := getAlarmOK(t, db, created.ID)
	if cleared.Chromecast.BoardIntroDuration != nil {
		t.Errorf("cleared BoardIntroDuration = %v, want nil", *cleared.Chromecast.BoardIntroDuration)
	}
}
