package chromecastapp

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// fakeBoardPresetStore serves fixed stored presets by name.
type fakeBoardPresetStore struct {
	presets map[string]string
}

func (f fakeBoardPresetStore) Get(ctx context.Context, name string) (alarmapp.BoardPreset, error) {
	_, ok := f.presets[name]
	if !ok {
		return alarmapp.BoardPreset{}, alarmapp.ErrBoardPresetNotFound
	}

	return alarmapp.BoardPreset{Name: name}, nil
}

func boardPresetAlarm(preset, order string) *alarm.Alarm {
	return &alarm.Alarm{
		Name:    "preset board alarm",
		Time:    "07:00",
		Enabled: true,
		Days:    []alarm.Weekday{alarm.Monday},
		Chromecast: alarm.ChromecastSettings{
			Enabled:             true,
			DeviceID:            "cast-uuid",
			BoardTimelinePreset: preset,
			BoardTimeline:       order,
		},
	}
}

func TestValidateChromecastBoardTimelinePresetExclusive(t *testing.T) {
	both := boardPresetAlarm("morning", "weather,bus.map")

	if err := alarmapp.ValidateChromecast(both.Chromecast); err == nil {
		t.Fatal("alarmapp.ValidateChromecast(preset + custom order) = nil, want error")
	} else if !strings.Contains(err.Error(), "both") {
		t.Errorf("alarmapp.ValidateChromecast(preset + custom order) = %v, want a both-set explanation", err)
	}

	presetOnly := boardPresetAlarm("morning", "")
	if err := alarmapp.ValidateChromecast(presetOnly.Chromecast); err != nil {
		t.Errorf("alarmapp.ValidateChromecast(preset only) = %v, want nil", err)
	}

	orderOnly := boardPresetAlarm("", "weather:30s,bus.map")
	if err := alarmapp.ValidateChromecast(orderOnly.Chromecast); err != nil {
		t.Errorf("alarmapp.ValidateChromecast(order only) = %v, want nil", err)
	}
}

func TestAlarmServiceBoardTimelinePreset(t *testing.T) {
	store := fakeBoardPresetStore{presets: map[string]string{
		"morning": "weather,bus.map",
	}}

	tests := []struct {
		name    string
		preset  string
		order   string
		wantErr string
	}{
		{name: "stored preset is accepted", preset: "morning"},
		{name: "custom order needs no preset", order: "weather:30s,bus.map"},
		{
			name:    "both set is rejected",
			preset:  "morning",
			order:   "weather,bus.map",
			wantErr: "both",
		},
		{
			name:    "unknown preset is rejected naming the field",
			preset:  "no-such-preset",
			wantErr: `board timeline preset "no-such-preset"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeAlarmRepository{}
			service := alarmapp.NewService(repo, store, nil)

			err := service.Create(context.Background(), boardPresetAlarm(tt.preset, tt.order))

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Create = %v, want nil", err)
				}

				return
			}

			if err == nil {
				t.Fatalf("Create = nil, want error containing %q", tt.wantErr)
			}

			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Create = %v, want error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestChromecastTimelineForCastResolvesPresetReference(t *testing.T) {
	db, err := database.New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	if err := db.BoardPresetRepository.Create(context.Background(), "morning", "calendar.grid,weather:30s"); err != nil {
		t.Fatalf("Create preset: %v", err)
	}

	boardSvc := board.NewBoardService("", nil, nil, board.BoardTimelineConfig{
		Catalog: board.DefaultTimelineCatalog(),
		Presets: db.BoardPresetRepository,
	})

	cast := NewChromecastService("")
	cast.SetBoardProvider(boardSvc)

	// "morning" is not a catalog preset, so the cast follows the stored
	// reference's composition directly rather than name-matching an
	// order expression.
	timeline, err := cast.timelineFor(context.Background(), "morning", "", "", nil)
	if err != nil {
		t.Fatalf("timelineFor(preset): %v", err)
	}

	if len(timeline.Steps) != 2 ||
		timeline.Steps[0].Panel != display.PanelCalendarGrid ||
		timeline.Steps[1].Panel != display.PanelWeather ||
		timeline.Steps[1].Duration != 30*time.Second {
		t.Fatalf("cast timeline = %+v", timeline.Steps)
	}

	// An unknown reference fails instead of silently casting the default;
	// the cast path adapts to a default timeline itself.
	if _, err := cast.timelineFor(context.Background(), "no-such-preset", "", "", nil); err == nil {
		t.Fatal("timelineFor(unknown preset) = nil, want error")
	}
}

func TestMigratedPresetAlarmCastsItsPreset(t *testing.T) {
	ctx := context.Background()

	db, err := database.New(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	if err := db.BoardPresetRepository.Create(context.Background(), "morning", "calendar.grid,weather:30s"); err != nil {
		t.Fatalf("Create preset: %v", err)
	}

	// The migration backfill shape: the board timeline moved to the
	// preset reference column and the expression column is empty.
	a := boardPresetAlarm("morning", "")

	if err := db.AlarmRepository.Create(ctx, a); err != nil {
		t.Fatalf("create alarm: %v", err)
	}

	got, err := db.AlarmRepository.Get(ctx, a.ID)
	if err != nil {
		t.Fatalf("get alarm: %v", err)
	}

	boardSvc := board.NewBoardService("", nil, nil, board.BoardTimelineConfig{
		Catalog: board.DefaultTimelineCatalog(),
		Presets: db.BoardPresetRepository,
	})

	cast := NewChromecastService("")
	cast.SetBoardProvider(boardSvc)

	timeline, err := cast.timelineFor(context.Background(),
		got.Chromecast.BoardTimelinePreset,
		got.Chromecast.BoardTimeline,
		got.Chromecast.BoardIntro,
		nil,
	)
	if err != nil {
		t.Fatalf("timelineFor(migrated alarm): %v", err)
	}

	if len(timeline.Steps) != 2 ||
		timeline.Steps[0].Panel != display.PanelCalendarGrid ||
		timeline.Steps[1].Panel != display.PanelWeather ||
		timeline.Steps[1].Duration != 30*time.Second {
		t.Fatalf("cast timeline = %+v", timeline.Steps)
	}
}

// An alarm's board cast carries its stored calendar reference into the
// render requests, so the session renders the alarm's calendar.
func TestRunBoardCastCarriesCalendarReference(t *testing.T) {
	provider := newRecordingBoardProvider()

	cast := NewChromecastService("")
	cast.SetBoardProvider(provider)

	err := cast.RunBoardCast(
		context.Background(),
		alarmapp.BoardCastParams{
			DeviceID:      "cast-uuid",
			WindowMinutes: 30,
			Preset:        "morning",
			CalendarID:    "cal-1",
		},
	)

	// The provider halts the cast at its first request.
	if err == nil {
		t.Fatal("RunBoardCast = nil, want the provider's stop error")
	}

	req := provider.firstRequest(t)

	if req.CalendarID != "cal-1" {
		t.Fatalf("cast request CalendarID = %q, want %q", req.CalendarID, "cal-1")
	}
}

// The manual order-based board cast has no alarm context: it addresses
// no calendar, so the calendar panels render their no-content state.
func TestManualBoardCastRendersNoCalendarContent(t *testing.T) {
	provider := newRecordingBoardProvider()

	cast := NewChromecastService("")
	cast.SetBoardProvider(provider)

	err := cast.CastBoard(
		context.Background(),
		CastBoardParams{
			DeviceID:      "cast-uuid",
			WindowMinutes: 1,
			Order:         "weather:30s",
		},
	)

	// The provider halts the cast at its first request.
	if err == nil {
		t.Fatal("CastBoard = nil, want the provider's stop error")
	}

	req := provider.firstRequest(t)

	if req.CalendarID != "" {
		t.Fatalf("manual cast CalendarID = %q, want no calendar reference", req.CalendarID)
	}
}
