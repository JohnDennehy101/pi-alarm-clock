package board

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/weather"
)

// previewFakeClock is the mutable clock the preview cache's TTL is
// measured against, so expiry is tested without sleeping.
type previewFakeClock struct{ now time.Time }

func (c *previewFakeClock) Now() time.Time { return c.now }

// countingWeather counts upstream forecast calls and varies the
// temperature per call, so a re-render produces different PNG bytes than
// the stored ones — byte equality then proves a cache hit.
type countingWeather struct{ calls int }

func (w *countingWeather) Forecast(ctx context.Context) (*weather.Forecast, error) {
	w.calls++

	return &weather.Forecast{
		Current: weather.Current{
			Time:        time.Date(2026, 3, 2, 7, 0, 0, 0, time.UTC),
			Temperature: float64(9 + w.calls),
			Code:        2,
		},
	}, nil
}

// countingCalendarSource counts preview calendar resolutions.
type countingCalendarSource struct{ calls int }

func (s *countingCalendarSource) view(
	ctx context.Context,
	now time.Time,
	panel display.Panel,
	calendarID string,
) *display.CalendarView {
	s.calls++

	return nil
}

// countingBusSource counts preview bus payload loads.
type countingBusSource struct{ calls int }

func (s *countingBusSource) load(
	ctx context.Context,
	now time.Time,
	panel display.Panel,
) ([]display.BusDeparture, *display.MapBoard, *display.BusProgress) {
	s.calls++

	return []display.BusDeparture{
		{Route: "66", Destination: "Maynooth", MinutesAway: 10},
	}, nil, nil
}

func getPreview(t *testing.T, handler http.Handler, target string) []byte {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", target, recorder.Code)
	}

	return recorder.Body.Bytes()
}

func TestLiveBoardPreviewCacheServesStoredBytesWithinTTL(t *testing.T) {
	clock := &previewFakeClock{now: time.Date(2026, 3, 2, 7, 50, 0, 0, time.UTC)}
	forecast := &countingWeather{}

	renderer, err := display.NewBoardRenderer(forecast, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderer.SetPreviewCache(display.NewPreviewCache(display.PreviewCacheTTL, clock.Now))
	handler := display.Handler(renderer, "")

	first := getPreview(t, handler, "/display/board.png?panel=weather")
	second := getPreview(t, handler, "/display/board.png?panel=weather")

	if forecast.calls != 1 {
		t.Errorf("forecast calls = %d, want 1 — the second request should serve the stored render", forecast.calls)
	}

	if !bytes.Equal(first, second) {
		t.Errorf("second response bytes differ from the first — the stored render was not served")
	}

	// The first request after the TTL re-renders.
	clock.now = clock.now.Add(display.PreviewCacheTTL + time.Minute)
	third := getPreview(t, handler, "/display/board.png?panel=weather")

	if forecast.calls != 2 {
		t.Errorf("forecast calls after TTL = %d, want 2 — the expired entry should re-render", forecast.calls)
	}

	if bytes.Equal(first, third) {
		t.Errorf("post-TTL response still serves the stored bytes — the render did not refresh")
	}
}

func TestLiveBoardPreviewCacheKeepsCalendarsApart(t *testing.T) {
	clock := &previewFakeClock{now: time.Date(2026, 3, 2, 7, 50, 0, 0, time.UTC)}
	source := &countingCalendarSource{}

	renderer, err := display.NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderer.SetCalendarSource(source.view)
	renderer.SetPreviewCache(display.NewPreviewCache(display.PreviewCacheTTL, clock.Now))
	handler := display.Handler(renderer, "")

	first := getPreview(t, handler, "/display/board.png?panel=calendar.grid&calendar=advent")
	getPreview(t, handler, "/display/board.png?panel=calendar.grid&calendar=birthdays")
	again := getPreview(t, handler, "/display/board.png?panel=calendar.grid&calendar=advent")

	if source.calls != 2 {
		t.Errorf("calendar source calls = %d, want 2 — each calendar renders once, the repeat serves the stored render", source.calls)
	}

	if !bytes.Equal(first, again) {
		t.Errorf("repeat request for the same calendar did not serve the stored bytes")
	}
}

func TestLiveBoardPreviewCacheDoesNotRepeatBusCalls(t *testing.T) {
	clock := &previewFakeClock{now: time.Date(2026, 3, 2, 7, 50, 0, 0, time.UTC)}
	source := &countingBusSource{}

	renderer, err := display.NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	renderer.SetBusSource(source.load)
	renderer.SetPreviewCache(display.NewPreviewCache(display.PreviewCacheTTL, clock.Now))
	handler := display.Handler(renderer, "")

	first := getPreview(t, handler, "/display/board.png?panel=schedule")
	second := getPreview(t, handler, "/display/board.png?panel=schedule")

	if source.calls != 1 {
		t.Errorf("bus source calls = %d, want 1 — the second fetch should serve the stored render", source.calls)
	}

	if !bytes.Equal(first, second) {
		t.Errorf("second response bytes differ from the first — the stored render was not served")
	}

	clock.now = clock.now.Add(display.PreviewCacheTTL + time.Minute)
	getPreview(t, handler, "/display/board.png?panel=schedule")

	if source.calls != 2 {
		t.Errorf("bus source calls after TTL = %d, want 2 — the expired entry should re-render", source.calls)
	}
}
