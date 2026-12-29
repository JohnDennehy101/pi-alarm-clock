package database

import (
	"context"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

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
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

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

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Chromecast != a.Chromecast {
		t.Fatalf("get mismatch: %+v vs %+v", got.Chromecast, a.Chromecast)
	}

	got.Chromecast.DisplayDurationMinutes = 30
	got.Chromecast.DisplayOffsetMinutes = 15
	got.Chromecast.BoardIntro = "weather,bus.map"
	got.Hue.StartOffsetMinutes = 3

	if err := db.AlarmRepository.Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}

	updated, err := db.AlarmRepository.Get(ctx, got.ID)
	if err != nil {
		t.Fatalf("get2: %v", err)
	}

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

	list, err := db.AlarmRepository.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %d", err, len(list))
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
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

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

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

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

	if err := db.AlarmRepository.Create(ctx, padded); err != nil {
		t.Fatalf("create padded: %v", err)
	}

	paddedGot, err := db.AlarmRepository.Get(ctx, padded.ID)
	if err != nil {
		t.Fatalf("get padded: %v", err)
	}

	if paddedGot.Chromecast.BoardTimelinePreset != "morning" {
		t.Errorf("padded BoardTimelinePreset = %q, want %q", paddedGot.Chromecast.BoardTimelinePreset, "morning")
	}

	// Switching to a custom order clears the reference.
	got.Chromecast.BoardTimelinePreset = ""
	got.Chromecast.BoardTimeline = "weather:30s,bus.map"

	if err := db.AlarmRepository.Update(ctx, got); err != nil {
		t.Fatalf("update to custom order: %v", err)
	}

	custom, err := db.AlarmRepository.Get(ctx, got.ID)
	if err != nil {
		t.Fatalf("get custom: %v", err)
	}

	if custom.Chromecast.BoardTimeline != "weather:30s,bus.map" {
		t.Errorf("BoardTimeline = %q, want %q", custom.Chromecast.BoardTimeline, "weather:30s,bus.map")
	}

	if custom.Chromecast.BoardTimelinePreset != "" {
		t.Errorf("BoardTimelinePreset = %q, want empty", custom.Chromecast.BoardTimelinePreset)
	}

	list, err := db.AlarmRepository.List(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("list with a NULL preset reference: %v %d", err, len(list))
	}

	// Switching back stores the reference again; a seeded built-in is a
	// valid target.
	custom.Chromecast.BoardTimeline = ""
	custom.Chromecast.BoardTimelinePreset = "bus-focus"

	if err := db.AlarmRepository.Update(ctx, custom); err != nil {
		t.Fatalf("update to preset: %v", err)
	}

	repointed, err := db.AlarmRepository.Get(ctx, custom.ID)
	if err != nil {
		t.Fatalf("get repointed: %v", err)
	}

	if repointed.Chromecast.BoardTimelinePreset != "bus-focus" {
		t.Errorf("BoardTimelinePreset = %q, want %q", repointed.Chromecast.BoardTimelinePreset, "bus-focus")
	}

	if repointed.Chromecast.BoardTimeline != "" {
		t.Errorf("BoardTimeline = %q, want empty", repointed.Chromecast.BoardTimeline)
	}
}

func TestChromecastCalendarIDRepoRoundTrip(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	// The alarm reference is a foreign key into calendars, so the
	// referenced calendar must exist first.
	calendar, err := db.CalendarRepository.Create(context.Background(), CalendarDraft{
		Name:      "Winter",
		Type:      CalendarTypeStandard,
		StartDate: "2026-12-01",
		EndDate:   "2026-12-24",
	})
	if err != nil {
		t.Fatalf("create calendar: %v", err)
	}

	a := &alarm.Alarm{
		Name:    "calendar board",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			DeviceID:   "cast-uuid",
			CalendarID: calendar.ID,
		},
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Chromecast.CalendarID != calendar.ID {
		t.Errorf("created CalendarID = %q, want %q", got.Chromecast.CalendarID, calendar.ID)
	}

	// An update repoints the reference; the update path stores it too.
	repointed, err := db.CalendarRepository.Create(context.Background(), CalendarDraft{
		Name:      "Spring",
		Type:      CalendarTypeStandard,
		StartDate: "2027-03-01",
		EndDate:   "2027-03-24",
	})
	if err != nil {
		t.Fatalf("create repointed calendar: %v", err)
	}

	got.Chromecast.CalendarID = repointed.ID

	if err := db.AlarmRepository.Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}

	updated, err := db.AlarmRepository.Get(ctx, got.ID)
	if err != nil {
		t.Fatalf("get after update: %v", err)
	}

	if updated.Chromecast.CalendarID != repointed.ID {
		t.Errorf("updated CalendarID = %q, want %q", updated.Chromecast.CalendarID, repointed.ID)
	}

	// Clearing the reference stores NULL again: the alarm stays
	// calendar-free.
	updated.Chromecast.CalendarID = ""

	if err := db.AlarmRepository.Update(ctx, updated); err != nil {
		t.Fatalf("update to clear: %v", err)
	}

	cleared, err := db.AlarmRepository.Get(ctx, updated.ID)
	if err != nil {
		t.Fatalf("get cleared: %v", err)
	}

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

	if err := db.AlarmRepository.Create(ctx, plain); err != nil {
		t.Fatalf("create plain: %v", err)
	}

	plainGot, err := db.AlarmRepository.Get(ctx, plain.ID)
	if err != nil {
		t.Fatalf("get plain: %v", err)
	}

	if plainGot.Chromecast.CalendarID != "" {
		t.Errorf("plain CalendarID = %q, want empty", plainGot.Chromecast.CalendarID)
	}

	list, err := db.AlarmRepository.List(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("list with a NULL calendar reference: %v %d", err, len(list))
	}
}

func TestChromecastBoardIntroDurationRepoRoundTrip(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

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

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	// Unset round-trips as NULL, leaving the resolved views' default
	// durations in play.
	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Chromecast.BoardIntroDuration != nil {
		t.Errorf("BoardIntroDuration = %v, want nil", *got.Chromecast.BoardIntroDuration)
	}

	var columnNULL bool
	err = db.DB.QueryRowContext(ctx,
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

	if err := db.AlarmRepository.Update(ctx, a); err != nil {
		t.Fatalf("update: %v", err)
	}

	updated, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get after update: %v", err)
	}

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

	if err := db.AlarmRepository.Create(ctx, withDuration); err != nil {
		t.Fatalf("create with duration: %v", err)
	}

	created, err := db.AlarmRepository.Get(ctx, withDuration.ID)
	if err != nil {
		t.Fatalf("get created: %v", err)
	}

	if created.Chromecast.BoardIntroDuration == nil ||
		*created.Chromecast.BoardIntroDuration != 120 {
		t.Errorf("created BoardIntroDuration = %v, want 120", created.Chromecast.BoardIntroDuration)
	}

	// Clearing the duration stores NULL again.
	created.Chromecast.BoardIntroDuration = nil

	if err := db.AlarmRepository.Update(ctx, created); err != nil {
		t.Fatalf("update to clear: %v", err)
	}

	cleared, err := db.AlarmRepository.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get cleared: %v", err)
	}

	if cleared.Chromecast.BoardIntroDuration != nil {
		t.Errorf("cleared BoardIntroDuration = %v, want nil", *cleared.Chromecast.BoardIntroDuration)
	}
}
