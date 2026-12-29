package board

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// livePreviewLocation is the timezone the bus fixture's timetable speaks.
func livePreviewLocation(t *testing.T) *time.Location {
	t.Helper()

	location, err := time.LoadLocation("Europe/Dublin")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	return location
}

// livePreviewTimetable loads the bus package's GTFS fixture, whose stop
// 000001 sees route 66 to Maynooth at 08:00, so the live preview tests
// resolve real stop data through the cast path's loaders.
func livePreviewTimetable(t *testing.T) *bus.Timetable {
	t.Helper()

	timetable, err := bus.NewTimetable(
		filepath.Join("..", "bus", "testdata", "gtfs.zip"),
		livePreviewLocation(t),
		"000001",
	)
	if err != nil {
		t.Fatalf("NewTimetable: %v", err)
	}

	return timetable
}

func livePreviewBoard(t *testing.T, timetable *bus.Timetable) *BoardService {
	t.Helper()

	// Convert a nil concrete timetable to a nil port interface so the
	// service's nil checks work correctly.
	var timetablePort BoardTimetable
	if timetable != nil {
		timetablePort = timetable
	}

	return NewBoardService(
		t.TempDir(),
		timetablePort,
		bus.NewRealtimeService(nil),
		BoardTimelineConfig{},
	)
}

// assertLiveSchedulePanel checks the schedule panel's live payload:
// departures only, headed by the fixture's route 66 to Maynooth.
func assertLiveSchedulePanel(t *testing.T, board *BoardService, ctx context.Context, now time.Time) {
	t.Helper()

	departures, mapBoard, progress := board.LiveBusView(ctx, now, display.PanelBus)
	if len(departures) == 0 {
		t.Fatalf("schedule preview loaded no departures for the configured stop")
	}
	if mapBoard != nil || progress != nil {
		t.Fatalf("schedule preview carried another panel's payload")
	}
	if departures[0].Route != "66" || departures[0].Destination != "Maynooth" {
		t.Errorf(
			"schedule preview departure = %s to %s, want route 66 to Maynooth",
			departures[0].Route,
			departures[0].Destination,
		)
	}
}

// assertLiveMapPanel checks the bus-map panel's live payload: the map
// board only, at the fixture stop with its route 66 trip.
func assertLiveMapPanel(t *testing.T, board *BoardService, ctx context.Context, now time.Time) {
	t.Helper()

	departures, mapBoard, progress := board.LiveBusView(ctx, now, display.PanelBusMap)
	if departures != nil || progress != nil {
		t.Fatalf("bus-map preview carried another panel's payload")
	}
	if mapBoard == nil {
		t.Fatalf("bus-map preview loaded no map board for the configured stop")
	}
	if mapBoard.StopNumber != "000001" {
		t.Errorf("bus-map stop = %q, want 000001", mapBoard.StopNumber)
	}
	if mapBoard.StopPosition.Lat != 53.3 || mapBoard.StopPosition.Lon != -6.2 {
		t.Errorf(
			"bus-map stop position = %+v, want the fixture stop's coordinates",
			mapBoard.StopPosition,
		)
	}
	if len(mapBoard.Trips) == 0 || mapBoard.Trips[0].Route != "66" {
		t.Errorf("bus-map trips = %+v, want the fixture's route 66 trip", mapBoard.Trips)
	}
}

// assertLiveProgressPanel checks the progress panel's live payload: the
// progress only, for the fixture's route 66 at stop 000001.
func assertLiveProgressPanel(t *testing.T, board *BoardService, ctx context.Context, now time.Time) {
	t.Helper()

	departures, mapBoard, progress := board.LiveBusView(ctx, now, display.PanelBusProgress)
	if departures != nil || mapBoard != nil {
		t.Fatalf("progress preview carried another panel's payload")
	}
	if progress == nil {
		t.Fatalf("progress preview loaded no progress for the configured stop")
	}
	if progress.Route != "66" || progress.StopNumber != "000001" {
		t.Errorf(
			"progress preview = route %s at stop %s, want route 66 at 000001",
			progress.Route,
			progress.StopNumber,
		)
	}
}

func TestBoardServiceLiveBusViewLoadsConfiguredStop(t *testing.T) {
	board := livePreviewBoard(t, livePreviewTimetable(t))
	board.SetBusStopNumber("000001")

	now := time.Date(2026, 3, 2, 7, 50, 0, 0, livePreviewLocation(t))
	ctx := context.Background()

	assertLiveSchedulePanel(t, board, ctx, now)
	assertLiveMapPanel(t, board, ctx, now)
	assertLiveProgressPanel(t, board, ctx, now)

	// A non-bus panel carries no bus payload.
	departures, mapBoard, progress := board.LiveBusView(ctx, now, display.PanelWeather)
	if len(departures) != 0 || mapBoard != nil || progress != nil {
		t.Errorf("weather preview carried a bus payload")
	}
}

func TestBoardServiceLiveBusViewWithoutStopAnswersNoData(t *testing.T) {
	now := time.Date(2026, 3, 2, 7, 50, 0, 0, livePreviewLocation(t))
	ctx := context.Background()

	// No stop configured: the loaders have nothing to resolve, so every
	// bus panel's payload stays zero and renders its no-data state.
	board := livePreviewBoard(t, livePreviewTimetable(t))

	for _, panel := range []display.Panel{
		display.PanelBus,
		display.PanelBusMap,
		display.PanelBusProgress,
	} {
		departures, mapBoard, progress := board.LiveBusView(ctx, now, panel)
		if len(departures) != 0 || mapBoard != nil || progress != nil {
			t.Errorf(
				"panel %s without a stop carried a payload: %d departures, map %v, progress %v",
				panel,
				len(departures),
				mapBoard != nil,
				progress != nil,
			)
		}
	}

	// A stop configured against no timetable fails the same way: the
	// loaders error and the preview keeps its no-data state.
	board = livePreviewBoard(t, nil)
	board.SetBusStopNumber("000001")

	for _, panel := range []display.Panel{
		display.PanelBus,
		display.PanelBusMap,
		display.PanelBusProgress,
	} {
		departures, mapBoard, progress := board.LiveBusView(ctx, now, panel)
		if len(departures) != 0 || mapBoard != nil || progress != nil {
			t.Errorf(
				"panel %s without a timetable carried a payload",
				panel,
			)
		}
	}
}
