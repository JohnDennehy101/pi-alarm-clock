package display

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/weather"
)

// goldenDir is where golden PNG files are stored.
const goldenDir = "testdata/golden"

// fakeWeatherService returns a fixed forecast for deterministic rendering.
type fakeWeatherService struct {
	forecast *weather.Forecast
}

func (f *fakeWeatherService) Forecast(ctx context.Context) (*weather.Forecast, error) {
	return f.forecast, nil
}

// fixedNow returns a deterministic timestamp for golden rendering.
func fixedNow() time.Time {
	return time.Date(2026, 3, 8, 8, 25, 0, 0, time.UTC)
}

// fixedForecast returns a deterministic weather forecast.
func fixedForecast(now time.Time) *weather.Forecast {
	hourly := make([]weather.Conditions, 12)
	for i := range hourly {
		hourly[i] = weather.Conditions{
			Time:          now.Add(time.Duration(i) * time.Hour),
			Temperature:   8.0 + float64(i)*0.5,
			Precipitation: i * 5,
			Code:          2,
		}
	}

	return &weather.Forecast{
		Current: weather.Current{
			Time:        now,
			Temperature: 8.2,
			FeelsLike:   6.1,
			WindSpeed:   14.0,
			Code:        2,
		},
		Hourly: hourly,
	}
}

// fixedDepartures returns deterministic bus departures.
func fixedDepartures(now time.Time) []BusDeparture {
	return []BusDeparture{
		{
			Route:         "145",
			Destination:   "Heuston Station",
			ScheduledTime: now.Add(2 * time.Minute),
			ExpectedTime:  now.Add(2 * time.Minute),
			MinutesAway:   2,
			IsRealtime:    true,
		},
		{
			Route:         "39A",
			Destination:   "Ongar",
			ScheduledTime: now.Add(11 * time.Minute),
			ExpectedTime:  now.Add(12 * time.Minute),
			MinutesAway:   11,
			IsRealtime:    false,
		},
		{
			Route:         "66",
			Destination:   "Maynooth",
			ScheduledTime: now.Add(20 * time.Minute),
			ExpectedTime:  now.Add(20 * time.Minute),
			MinutesAway:   20,
			IsRealtime:    true,
		},
	}
}

// fixedMapBoard returns a deterministic bus map.
func fixedMapBoard() *MapBoard {
	return &MapBoard{
		StopNumber:   "475",
		StopPosition: MapPoint{Lat: 53.3127, Lon: -6.2019},
		Trips: []MapTrip{
			{
				Route:            "66",
				Destination:      "Maynooth",
				ShapeID:          "shape-1",
				Position:         MapPoint{Lat: 53.3150, Lon: -6.2100},
				Previous:         MapPoint{Lat: 53.3149, Lon: -6.2098},
				MinutesToStop:    4,
				IsRealtime:       true,
				Arrival:          fixedNow().Add(4 * time.Minute),
				ScheduledArrival: fixedNow().Add(4 * time.Minute),
				Polyline: []MapPoint{
					{Lat: 53.3150, Lon: -6.2100},
					{Lat: 53.3130, Lon: -6.2020},
				},
				Stops: []MapPoint{
					{Lat: 53.3150, Lon: -6.2100},
					{Lat: 53.3130, Lon: -6.2020},
				},
			},
			{
				Route:            "145",
				Destination:      "Heuston",
				ShapeID:          "shape-2",
				Position:         MapPoint{Lat: 53.3100, Lon: -6.2050},
				Previous:         MapPoint{Lat: 53.3101, Lon: -6.2051},
				MinutesToStop:    7,
				IsRealtime:       false,
				Arrival:          fixedNow().Add(7 * time.Minute),
				ScheduledArrival: fixedNow().Add(7 * time.Minute),
				Polyline: []MapPoint{
					{Lat: 53.3100, Lon: -6.2050},
					{Lat: 53.3127, Lon: -6.2019},
				},
				Stops: []MapPoint{
					{Lat: 53.3100, Lon: -6.2050},
					{Lat: 53.3127, Lon: -6.2019},
				},
			},
		},
	}
}

// fixedCalendarGrid returns a deterministic advent calendar grid.
func fixedCalendarGrid() *CalendarGrid {
	return &CalendarGrid{
		Year:  2026,
		Month: time.December,
		Today: 8,
		Style: CalendarGridDoors,
	}
}

// fixedCalendarMonth returns a deterministic month-style calendar grid.
func fixedCalendarMonth() *CalendarGrid {
	return &CalendarGrid{
		Year:  2026,
		Month: time.December,
		Today: 8,
		Style: CalendarGridMonth,
	}
}

// renderGolden renders a board view and compares against the stored golden
// PNG. On first run (or when UPDATE_GOLDEN=1), the golden file is written.
func renderGolden(
	t *testing.T,
	name string,
	renderer *BoardRenderer,
	now time.Time,
	view BoardView,
) {
	t.Helper()

	png, err := renderer.RenderBoard(context.Background(), now, view)
	if err != nil {
		t.Fatalf("RenderBoard %s: %v", name, err)
	}

	path := filepath.Join(goldenDir, name+".png")

	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(goldenDir, 0o750); err != nil {
			t.Fatalf("mkdir golden dir: %v", err)
		}
		if err := os.WriteFile(path, png, 0o600); err != nil {
			t.Fatalf("write golden %s: %v", name, err)
		}
		t.Logf("updated golden: %s", path)
		return
	}

	golden, err := os.ReadFile(path) // #nosec G304 -- fixed golden fixture in testdata.
	if err != nil {
		t.Fatalf("read golden %s (run with UPDATE_GOLDEN=1 to create): %v", name, err)
	}

	if !bytes.Equal(png, golden) {
		t.Errorf(
			"golden mismatch for %s: rendered %d bytes, golden %d bytes — pixels changed",
			name,
			len(png),
			len(golden),
		)
	}
}

func TestGoldenWeatherPanel(t *testing.T) {
	now := fixedNow()
	renderer, err := NewBoardRenderer(
		&fakeWeatherService{forecast: fixedForecast(now)},
		nil,
	)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "weather", renderer, now, BoardView{Panel: PanelWeather})
}

func TestGoldenWeatherUnavailable(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "weather-unavailable", renderer, fixedNow(), BoardView{Panel: PanelWeather})
}

func TestGoldenBusDepartures(t *testing.T) {
	now := fixedNow()
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "bus-departures", renderer, now, BoardView{
		Panel:      PanelBus,
		Departures: fixedDepartures(now),
	})
}

func TestGoldenBusDeparturesEmpty(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "bus-departures-empty", renderer, fixedNow(), BoardView{Panel: PanelBus})
}

func TestGoldenBusMap(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "bus-map", renderer, fixedNow(), BoardView{
		Panel: PanelBusMap,
		Map:   fixedMapBoard(),
	})
}

func TestGoldenBusMapEmpty(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "bus-map-empty", renderer, fixedNow(), BoardView{
		Panel: PanelBusMap,
		Map: &MapBoard{
			StopNumber:   "475",
			StopPosition: MapPoint{Lat: 53.3127, Lon: -6.2019},
		},
	})
}

func TestGoldenCalendarDoors(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "calendar-doors", renderer, fixedNow(), BoardView{
		Panel: PanelCalendarGrid,
		Calendar: &CalendarView{
			Grid: fixedCalendarGrid(),
		},
	})
}

func TestGoldenCalendarMonth(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "calendar-month", renderer, fixedNow(), BoardView{
		Panel: PanelCalendarGrid,
		Calendar: &CalendarView{
			Grid: fixedCalendarMonth(),
		},
	})
}

func TestGoldenCalendarCountdown(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "calendar-countdown", renderer, fixedNow(), BoardView{
		Panel: PanelCalendarCountdown,
		Calendar: &CalendarView{
			Countdown: &CalendarCountdown{
				Grid:    *fixedCalendarGrid(),
				Seconds: 42,
			},
		},
	})
}

func TestGoldenCalendarContentNoImage(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderGolden(t, "calendar-content-no-image", renderer, fixedNow(), BoardView{
		Panel: PanelCalendarContent,
		Calendar: &CalendarView{
			Content: &CalendarContent{
				Title:   "December 8",
				Message: "See you tomorrow",
			},
		},
	})
}
