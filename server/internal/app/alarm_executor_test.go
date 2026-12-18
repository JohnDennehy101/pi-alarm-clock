package app

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// errStopCast halts a cast at its first provider request, so a test can
// inspect the request without a device or an encode.
var errStopCast = errors.New("stop cast")

// recordingBoardProvider records the render requests a cast path sends
// and stops the cast at its first request.
type recordingBoardProvider struct {
	mu       sync.Mutex
	requests []BoardRenderRequest
	timeline *Timeline
}

func newRecordingBoardProvider() *recordingBoardProvider {
	return &recordingBoardProvider{
		timeline: &Timeline{Steps: []TimelineStep{
			{Panel: display.PanelWeather, Duration: time.Minute, Refresh: time.Minute},
		}},
	}
}

func (p *recordingBoardProvider) ResolveTimeline(order string) (*Timeline, error) {
	return p.timeline, nil
}

func (p *recordingBoardProvider) ResolveTimelineForCast(
	order, intro string,
	introDuration *time.Duration,
) (*Timeline, error) {
	return p.timeline, nil
}

func (p *recordingBoardProvider) ResolvePresetTimelineForCast(
	preset, intro string,
	introDuration *time.Duration,
) (*Timeline, error) {
	return p.timeline, nil
}

func (p *recordingBoardProvider) BoardURLForTimeline(
	ctx context.Context,
	req BoardRenderRequest,
	stopNumber string,
) (string, error) {
	p.record(req)

	return "", errStopCast
}

func (p *recordingBoardProvider) BoardVideoURLForTimeline(
	ctx context.Context,
	req BoardRenderRequest,
) (string, error) {
	p.record(req)

	return "", errStopCast
}

func (p *recordingBoardProvider) PrewarmVideoForTimeline(
	ctx context.Context,
	req BoardRenderRequest,
) error {
	p.record(req)

	return errStopCast
}

func (p *recordingBoardProvider) record(req BoardRenderRequest) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.requests = append(p.requests, req)
}

func (p *recordingBoardProvider) firstRequest(t *testing.T) BoardRenderRequest {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		p.mu.Lock()

		if len(p.requests) > 0 {
			req := p.requests[0]
			p.mu.Unlock()

			return req
		}

		p.mu.Unlock()

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("no board render request within 3s")

	return BoardRenderRequest{}
}

// The executor hands the firing alarm's stored calendar reference to the
// board cast, so the session renders that alarm's calendar.
func TestStartBoardDisplayCarriesAlarmCalendarReference(t *testing.T) {
	provider := newRecordingBoardProvider()

	cast := NewChromecastService("")
	cast.setBoardProvider(provider)

	executor := NewAlarmExecutor(nil, nil, nil, cast)

	a := alarm.Alarm{
		ID: "alarm-1",
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			DeviceID:   "cast-uuid",
			CalendarID: "cal-1",
		},
	}

	if err := executor.StartBoardDisplay(context.Background(), a); err != nil {
		t.Fatalf("StartBoardDisplay: %v", err)
	}

	req := provider.firstRequest(t)

	if req.CalendarID != "cal-1" {
		t.Fatalf("cast request CalendarID = %q, want %q", req.CalendarID, "cal-1")
	}
}

// A disabled Sonos setting makes StartAudio a no-op even without a Sonos
// service, while the alarm's other legs still run.
func TestStartAudioDisabledNoopsWhileOtherLegsRun(t *testing.T) {
	service, fake := discoveredKasaService(t, "plug-1")
	executor := NewAlarmExecutor(nil, nil, service, nil)

	a := alarm.Alarm{
		ID:    "alarm-1",
		Sonos: alarm.SonosSettings{Enabled: false},
		Kasa:  alarm.KasaSettings{Enabled: true, PlugIDs: []string{"plug-1"}},
	}

	if err := executor.StartAudio(context.Background(), a); err != nil {
		t.Fatalf("StartAudio error = %v, want nil when sonos is disabled", err)
	}

	if err := executor.StartPlugControl(context.Background(), a); err != nil {
		t.Fatalf("StartPlugControl error = %v, want nil", err)
	}

	waitForRelayChanges(t, fake, []string{"plug-1:on"})
}
