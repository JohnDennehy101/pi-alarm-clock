package display

import (
	"bytes"
	"context"
	"image"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// fakeBusSource records the panels the live handler resolves through it
// and answers each bus panel with its distinctive payload.
type fakeBusSource struct {
	calls      []Panel
	departures []BusDeparture
	mapBoard   *MapBoard
	progress   *BusProgress
}

func (s *fakeBusSource) load(
	ctx context.Context,
	now time.Time,
	panel Panel,
) ([]BusDeparture, *MapBoard, *BusProgress) {
	s.calls = append(s.calls, panel)

	switch panel {
	case PanelBus:
		return s.departures, nil, nil
	case PanelBusMap:
		return nil, s.mapBoard, nil
	case PanelBusProgress:
		return nil, nil, s.progress
	default:
		return nil, nil, nil
	}
}

func getBoardPNG(t *testing.T, handler http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", target, recorder.Code)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != "image/png" {
		t.Fatalf("GET %s content type = %q, want image/png", target, contentType)
	}

	decoded, _, err := image.DecodeConfig(bytes.NewReader(recorder.Body.Bytes()))
	if err != nil {
		t.Fatalf("GET %s returned an undecodable PNG: %v", target, err)
	}
	if decoded.Width != BoardWidth || decoded.Height != BoardHeight {
		t.Fatalf(
			"GET %s board size = %dx%d, want %dx%d",
			target,
			decoded.Width,
			decoded.Height,
			BoardWidth,
			BoardHeight,
		)
	}

	return recorder
}

func TestLiveBoardBusPanelsResolveThroughSource(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	source := &fakeBusSource{
		departures: []BusDeparture{
			{Route: "66", Destination: "Maynooth", MinutesAway: 10},
		},
		mapBoard: &MapBoard{
			StopNumber:   "000001",
			StopPosition: MapPoint{Lat: 53.3, Lon: -6.2},
		},
		progress: &BusProgress{Route: "66", StopNumber: "000001"},
	}
	renderer.SetBusSource(source.load)

	handler := Handler(renderer, "")

	for _, target := range []string{
		"/display/board.png?panel=schedule",
		"/display/board.png?panel=bus-map",
		"/display/board.png?panel=progress",
	} {
		getBoardPNG(t, handler, target)
	}

	want := []Panel{PanelBus, PanelBusMap, PanelBusProgress}
	if len(source.calls) != len(want) {
		t.Fatalf("source calls = %v, want %v", source.calls, want)
	}
	for i, panel := range want {
		if source.calls[i] != panel {
			t.Errorf("source call %d = %s, want %s", i, source.calls[i], panel)
		}
	}

	// A non-bus panel renders without touching the bus source.
	getBoardPNG(t, handler, "/display/board.png?panel=weather")
	if len(source.calls) != len(want) {
		t.Errorf("weather preview called the bus source: %v", source.calls)
	}
}

func TestLiveBoardBusPanelsWithoutSourceAnswerNoData(t *testing.T) {
	renderer, err := NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	// No bus source attached — the cast path's loaders are not wired —
	// so each bus panel renders its no-data state rather than failing.
	handler := Handler(renderer, "")

	for _, target := range []string{
		"/display/board.png?panel=schedule",
		"/display/board.png?panel=bus-map",
		"/display/board.png?panel=progress",
	} {
		getBoardPNG(t, handler, target)
	}
}
