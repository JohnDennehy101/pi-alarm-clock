package chromecastapp

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
)

// errStopCast halts a cast at its first provider request, so a test can
// inspect the request without a device or an encode.
var errStopCast = errors.New("stop cast")

// recordingBoardProvider records the render requests a cast path sends
// and stops the cast at its first request.
type recordingBoardProvider struct {
	mu       sync.Mutex
	requests []board.BoardRenderRequest
	timeline *board.Timeline
}

func newRecordingBoardProvider() *recordingBoardProvider {
	return &recordingBoardProvider{
		timeline: &board.Timeline{Steps: []board.TimelineStep{
			{Panel: display.PanelWeather, Duration: time.Minute, Refresh: time.Minute},
		}},
	}
}

func (p *recordingBoardProvider) ResolveTimeline(order string) (*board.Timeline, error) {
	return p.timeline, nil
}

func (p *recordingBoardProvider) ResolveTimelineForCast(
	order, intro string,
	introDuration *time.Duration,
) (*board.Timeline, error) {
	return p.timeline, nil
}

func (p *recordingBoardProvider) ResolvePresetTimelineForCast(
	ctx context.Context,
	preset, intro string,
	introDuration *time.Duration,
) (*board.Timeline, error) {
	return p.timeline, nil
}

func (p *recordingBoardProvider) BoardURLForTimeline(
	ctx context.Context,
	req board.BoardRenderRequest,
	stopNumber string,
) (string, error) {
	p.record(req)

	return "", errStopCast
}

func (p *recordingBoardProvider) BoardVideoURLForTimeline(
	ctx context.Context,
	req board.BoardRenderRequest,
) (string, error) {
	p.record(req)

	return "", errStopCast
}

func (p *recordingBoardProvider) PrewarmVideoForTimeline(
	ctx context.Context,
	req board.BoardRenderRequest,
) error {
	p.record(req)

	return errStopCast
}

func (p *recordingBoardProvider) record(req board.BoardRenderRequest) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.requests = append(p.requests, req)
}

func (p *recordingBoardProvider) firstRequest(t *testing.T) board.BoardRenderRequest {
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

	return board.BoardRenderRequest{}
}

// The executor hands the firing alarm's stored calendar reference to the
// board cast, so the session renders that alarm's calendar.
func TestStartBoardDisplayCarriesAlarmCalendarReference(t *testing.T) {
	provider := newRecordingBoardProvider()

	cast := NewChromecastService("")
	cast.SetBoardProvider(provider)

	executor := alarmapp.NewExecutor(nil, nil, nil, cast)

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

// fakeExecutorKasaClient is a minimal hardware-free kasa client for the
// executor integration test below.
type fakeExecutorKasaClient struct {
	mu           sync.Mutex
	plugs        []kasa.Plug
	relayChanges []string
}

func (f *fakeExecutorKasaClient) Discover(ctx context.Context) ([]kasa.Plug, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	return slices.Clone(f.plugs), nil
}

func (f *fakeExecutorKasaClient) SetRelayState(
	ctx context.Context,
	plug kasa.Plug,
	on bool,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	state := "off"
	if on {
		state = "on"
	}

	f.relayChanges = append(f.relayChanges, plug.ID+":"+state)

	return nil
}

func (f *fakeExecutorKasaClient) changes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()

	return slices.Clone(f.relayChanges)
}

// A disabled Sonos setting makes StartAudio a no-op even without a Sonos
// service, while the alarm's other legs still run.
func TestStartAudioDisabledNoopsWhileOtherLegsRun(t *testing.T) {
	fake := &fakeExecutorKasaClient{
		plugs: []kasa.Plug{{ID: "plug-1", Alias: "Lights", Model: "HS100", IP: "127.0.0.1"}},
	}

	service := kasaapp.NewKasaService(fake)
	if err := service.Discover(context.Background()); err != nil {
		t.Fatalf("Discover: %v", err)
	}

	executor := alarmapp.NewExecutor(nil, nil, service, nil)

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

	// Poll for the relay change since StartPlugControl runs async.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if slices.Contains(fake.changes(), "plug-1:on") {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("plug-1:on not recorded within 3s")
}
