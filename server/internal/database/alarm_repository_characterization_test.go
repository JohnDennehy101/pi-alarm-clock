package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

func TestAlarmRepoHueSettingsRoundTrip(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	a := &alarm.Alarm{
		Name:    "hue full",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday, alarm.Friday},
		Hue: alarm.HueSettings{
			Enabled:            true,
			LightIDs:           []string{"light-1", "light-2", "light-3"},
			StartOffsetMinutes: 15,
			StartBrightness:    10,
			Brightness:         80,
			GradualBrightness:  true,
			BrightnessDuration: 20,
			ColourTemperature:  4000,
		},
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if !got.Hue.Enabled {
		t.Error("Hue.Enabled = false, want true")
	}
	if len(got.Hue.LightIDs) != 3 {
		t.Errorf("LightIDs = %v, want 3 entries", got.Hue.LightIDs)
	}
	if got.Hue.StartOffsetMinutes != 15 {
		t.Errorf("StartOffsetMinutes = %d, want 15", got.Hue.StartOffsetMinutes)
	}
	if got.Hue.StartBrightness != 10 {
		t.Errorf("StartBrightness = %d, want 10", got.Hue.StartBrightness)
	}
	if got.Hue.Brightness != 80 {
		t.Errorf("Brightness = %d, want 80", got.Hue.Brightness)
	}
	if !got.Hue.GradualBrightness {
		t.Error("GradualBrightness = false, want true")
	}
	if got.Hue.BrightnessDuration != 20 {
		t.Errorf("BrightnessDuration = %d, want 20", got.Hue.BrightnessDuration)
	}
	if got.Hue.ColourTemperature != 4000 {
		t.Errorf("ColourTemperature = %d, want 4000", got.Hue.ColourTemperature)
	}
}

func TestAlarmRepoHueColourTemperatureNullable(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	// Zero colour temperature stores NULL.
	a := &alarm.Alarm{
		Name:    "no colour temp",
		Time:    "07:00",
		Enabled: true,
		Hue:     alarm.HueSettings{Enabled: true, ColourTemperature: 0},
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Hue.ColourTemperature != 0 {
		t.Errorf("ColourTemperature = %d, want 0 (NULL round-trips as zero)", got.Hue.ColourTemperature)
	}

	var columnNULL bool
	err = db.DB.QueryRowContext(ctx,
		"SELECT hue_colour_temperature IS NULL FROM alarms WHERE id = ?", a.ID,
	).Scan(&columnNULL)
	if err != nil {
		t.Fatalf("checking column: %v", err)
	}

	if !columnNULL {
		t.Error("hue_colour_temperature column is not NULL for zero value")
	}
}

func TestAlarmRepoSonosFullSettingsRoundTrip(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	a := &alarm.Alarm{
		Name:    "sonos full",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Saturday},
		Sonos: alarm.SonosSettings{
			Enabled: true,
			Target: alarm.SonosTarget{
				Type: alarm.TargetGroup,
				ID:   "RINCON_GROUP_1",
			},
			Source: alarm.AudioSource{
				Type: alarm.SourceRadio,
				URI:  "https://example.com/stream",
				Name: "My Favorite Station",
			},
			Volume:             55,
			StartVolume:        5,
			GradualVolume:      true,
			VolumeDuration:     30,
			StartOffsetMinutes: 10,
		},
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Sonos.Target.Type != alarm.TargetGroup {
		t.Errorf("Target.Type = %q, want %q", got.Sonos.Target.Type, alarm.TargetGroup)
	}
	if got.Sonos.Target.ID != "RINCON_GROUP_1" {
		t.Errorf("Target.ID = %q, want RINCON_GROUP_1", got.Sonos.Target.ID)
	}
	if got.Sonos.Source.Type != alarm.SourceRadio {
		t.Errorf("Source.Type = %q, want %q", got.Sonos.Source.Type, alarm.SourceRadio)
	}
	if got.Sonos.Source.URI != "https://example.com/stream" {
		t.Errorf("Source.URI = %q", got.Sonos.Source.URI)
	}
	if got.Sonos.Source.Name != "My Favorite Station" {
		t.Errorf("Source.Name = %q", got.Sonos.Source.Name)
	}
	if got.Sonos.Volume != 55 {
		t.Errorf("Volume = %d, want 55", got.Sonos.Volume)
	}
	if got.Sonos.StartVolume != 5 {
		t.Errorf("StartVolume = %d, want 5", got.Sonos.StartVolume)
	}
	if !got.Sonos.GradualVolume {
		t.Error("GradualVolume = false, want true")
	}
	if got.Sonos.VolumeDuration != 30 {
		t.Errorf("VolumeDuration = %d, want 30", got.Sonos.VolumeDuration)
	}
	if got.Sonos.StartOffsetMinutes != 10 {
		t.Errorf("StartOffsetMinutes = %d, want 10", got.Sonos.StartOffsetMinutes)
	}
}

func TestAlarmRepoDateRoundTrip(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	// One-off alarm with a date.
	date := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	a := &alarm.Alarm{
		Name:    "christmas",
		Time:    "06:00",
		Enabled: true,
		Date:    &date,
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Date == nil {
		t.Fatal("Date = nil, want 2026-12-25")
	}

	if got.Date.Year() != 2026 || got.Date.Month() != 12 || got.Date.Day() != 25 {
		t.Errorf("Date = %v, want 2026-12-25", got.Date)
	}

	// Recurring alarm with no date stores NULL.
	recurring := &alarm.Alarm{
		Name:    "weekly",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
	}

	if err := db.AlarmRepository.Create(ctx, recurring); err != nil {
		t.Fatalf("create recurring: %v", err)
	}

	gotRecurring, err := db.AlarmRepository.Get(ctx, recurring.ID)
	if err != nil {
		t.Fatalf("get recurring: %v", err)
	}

	if gotRecurring.Date != nil {
		t.Errorf("Date = %v, want nil for recurring alarm", gotRecurring.Date)
	}
}

func TestAlarmRepoTimestampsSetOnCreate(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	before := time.Now().UTC()

	a := &alarm.Alarm{
		Name:    "timestamped",
		Time:    "07:00",
		Enabled: true,
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	after := time.Now().UTC()

	if a.CreatedAt.Before(before) || a.CreatedAt.After(after) {
		t.Errorf("CreatedAt = %v, want between %v and %v", a.CreatedAt, before, after)
	}

	if a.UpdatedAt.Before(before) || a.UpdatedAt.After(after) {
		t.Errorf("UpdatedAt = %v, want between %v and %v", a.UpdatedAt, before, after)
	}

	// The stored timestamps round-trip.
	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if !got.CreatedAt.Equal(a.CreatedAt) {
		t.Errorf("stored CreatedAt = %v, want %v", got.CreatedAt, a.CreatedAt)
	}

	if !got.UpdatedAt.Equal(a.UpdatedAt) {
		t.Errorf("stored UpdatedAt = %v, want %v", got.UpdatedAt, a.UpdatedAt)
	}
}

func TestAlarmRepoUpdateBumpsUpdatedAt(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	a := &alarm.Alarm{
		Name:    "original",
		Time:    "07:00",
		Enabled: true,
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	originalUpdatedAt := a.UpdatedAt
	originalCreatedAt := a.CreatedAt

	// Ensure a measurable gap before updating.
	time.Sleep(10 * time.Millisecond)

	a.Name = "renamed"

	if err := db.AlarmRepository.Update(ctx, a); err != nil {
		t.Fatalf("update: %v", err)
	}

	if !a.UpdatedAt.After(originalUpdatedAt) {
		t.Errorf("UpdatedAt = %v, want after %v", a.UpdatedAt, originalUpdatedAt)
	}

	// CreatedAt is unchanged by the update.
	if !a.CreatedAt.Equal(originalCreatedAt) {
		t.Error("CreatedAt changed on update")
	}
}

func TestAlarmRepoGetNotFound(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	_, err = db.AlarmRepository.Get(ctx, "no-such-id")
	if !errors.Is(err, alarm.ErrNotFound) {
		t.Errorf("error = %v, want alarm.ErrNotFound", err)
	}
}

func TestAlarmRepoUpdateNotFound(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	a := &alarm.Alarm{
		ID:      "no-such-id",
		Name:    "ghost",
		Time:    "07:00",
		Enabled: true,
	}

	err = db.AlarmRepository.Update(ctx, a)
	if !errors.Is(err, alarm.ErrNotFound) {
		t.Errorf("error = %v, want alarm.ErrNotFound", err)
	}
}

func TestAlarmRepoDeleteNotFound(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	err = db.AlarmRepository.Delete(ctx, "no-such-id")
	if !errors.Is(err, alarm.ErrNotFound) {
		t.Errorf("error = %v, want alarm.ErrNotFound", err)
	}
}

func TestAlarmRepoDeleteRemovesRow(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	a := &alarm.Alarm{
		Name:    "doomed",
		Time:    "07:00",
		Enabled: true,
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := db.AlarmRepository.Delete(ctx, a.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	_, err = db.AlarmRepository.Get(ctx, a.ID)
	if !errors.Is(err, alarm.ErrNotFound) {
		t.Errorf("get after delete: error = %v, want alarm.ErrNotFound", err)
	}
}

func TestAlarmRepoListOrdersByTime(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	for _, timeStr := range []string{"09:00", "06:30", "12:00", "07:15"} {
		a := &alarm.Alarm{
			Name:    "alarm at " + timeStr,
			Time:    timeStr,
			Enabled: true,
		}
		if err := db.AlarmRepository.Create(ctx, a); err != nil {
			t.Fatalf("create %s: %v", timeStr, err)
		}
	}

	list, err := db.AlarmRepository.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(list) != 4 {
		t.Fatalf("list length = %d, want 4", len(list))
	}

	wantOrder := []string{"06:30", "07:15", "09:00", "12:00"}
	for i, want := range wantOrder {
		if list[i].Time != want {
			t.Errorf("list[%d].Time = %q, want %q", i, list[i].Time, want)
		}
	}
}

func TestAlarmRepoEmptyDaysRoundTripsAsEmpty(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	// An alarm with no days and no date (effectively disabled by
	// schedule) still round-trips its empty days list.
	a := &alarm.Alarm{
		Name:    "no schedule",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{},
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if len(got.Days) != 0 {
		t.Errorf("Days = %v, want empty", got.Days)
	}
}

func TestAlarmRepoMultipleWeekdaysRoundTrip(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	a := &alarm.Alarm{
		Name:    "weekdays",
		Time:    "07:00",
		Enabled: true,
		Days: []alarm.Weekday{
			alarm.Monday,
			alarm.Tuesday,
			alarm.Wednesday,
			alarm.Thursday,
			alarm.Friday,
		},
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if len(got.Days) != 5 {
		t.Fatalf("Days = %v, want 5 entries", got.Days)
	}

	want := []alarm.Weekday{
		alarm.Monday, alarm.Tuesday, alarm.Wednesday, alarm.Thursday, alarm.Friday,
	}
	for i, day := range want {
		if got.Days[i] != day {
			t.Errorf("Days[%d] = %q, want %q", i, got.Days[i], day)
		}
	}
}

func TestAlarmRepoBoardPresetFKConstraint(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	// Create a preset and an alarm referencing it.
	if err := db.BoardPresetRepository.Create(ctx, "my-preset", "weather,bus.map"); err != nil {
		t.Fatalf("create preset: %v", err)
	}

	a := &alarm.Alarm{
		Name:    "preset user",
		Time:    "07:00",
		Enabled: true,
		Chromecast: alarm.ChromecastSettings{
			Enabled:             true,
			BoardTimelinePreset: "my-preset",
		},
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create alarm: %v", err)
	}

	// Deleting the referenced preset must fail.
	err = db.BoardPresetRepository.Delete(context.Background(), "my-preset")
	if err == nil {
		t.Fatal("expected an error deleting a preset referenced by an alarm")
	}
}

func TestAlarmRepoCalendarFKConstraint(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	calendar, err := db.CalendarRepository.Create(context.Background(), CalendarDraft{
		Name:      "FK Test",
		Type:      CalendarTypeStandard,
		StartDate: "2026-01-01",
		EndDate:   "2026-01-31",
	})
	if err != nil {
		t.Fatalf("create calendar: %v", err)
	}

	a := &alarm.Alarm{
		Name:    "calendar user",
		Time:    "07:00",
		Enabled: true,
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			CalendarID: calendar.ID,
		},
	}

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create alarm: %v", err)
	}

	// Deleting the referenced calendar must fail.
	err = db.CalendarRepository.Delete(context.Background(), calendar.ID)
	if err == nil {
		t.Fatal("expected an error deleting a calendar referenced by an alarm")
	}
}

func TestAlarmRepoUnknownBoardPresetRejected(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	// Referencing a preset that does not exist violates the FK.
	a := &alarm.Alarm{
		Name:    "bad preset ref",
		Time:    "07:00",
		Enabled: true,
		Chromecast: alarm.ChromecastSettings{
			Enabled:             true,
			BoardTimelinePreset: "nonexistent-preset",
		},
	}

	err = db.AlarmRepository.Create(ctx, a)
	if err == nil {
		t.Fatal("expected an error for an unknown preset reference")
	}
}

func TestAlarmRepoUnknownCalendarRejected(t *testing.T) {
	ctx := context.Background()

	db, err := New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	defer func() { _ = db.Close() }()

	// Referencing a calendar that does not exist violates the FK.
	a := &alarm.Alarm{
		Name:    "bad calendar ref",
		Time:    "07:00",
		Enabled: true,
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			CalendarID: "nonexistent-calendar-id",
		},
	}

	err = db.AlarmRepository.Create(ctx, a)
	if err == nil {
		t.Fatal("expected an error for an unknown calendar reference")
	}
}
