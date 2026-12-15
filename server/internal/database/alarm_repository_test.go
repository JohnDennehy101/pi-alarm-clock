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
	defer db.Close()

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
	defer db.Close()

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
	defer db.Close()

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
	defer db.Close()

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
