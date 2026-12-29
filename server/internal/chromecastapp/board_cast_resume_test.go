package chromecastapp

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// fakeBoardSessionClient is a boardSessionClient fake: LoadImage fails
// as scripted (simulating a receiver app that exited) and every call is
// recorded.
type fakeBoardSessionClient struct {
	mu         sync.Mutex
	loadErrors []error // consumed one per LoadImage call; exhausted = success
	loadCalls  int
	stopCalls  int
	closeCalls int
	onLoad     func() // optional hook fired after each LoadImage
}

func (f *fakeBoardSessionClient) LoadImage(ctx context.Context, uri string) error {
	f.mu.Lock()
	f.loadCalls++
	var err error
	if len(f.loadErrors) > 0 {
		err = f.loadErrors[0]
		f.loadErrors = f.loadErrors[1:]
	}
	hook := f.onLoad
	f.mu.Unlock()

	if hook != nil {
		hook()
	}

	return err
}

func (f *fakeBoardSessionClient) LoadVideo(ctx context.Context, uri string) error {
	return errors.New("no video in this test")
}

func (f *fakeBoardSessionClient) Stop() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopCalls++
	return nil
}

func (f *fakeBoardSessionClient) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closeCalls++
	return nil
}

func (f *fakeBoardSessionClient) counts() (loads, stops, closes int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.loadCalls, f.stopCalls, f.closeCalls
}

// alwaysFailClient is a boardSessionClient whose every load fails,
// simulating a receiver app that stays down.
type alwaysFailClient struct {
	mu        sync.Mutex
	loadCalls int
}

func (f *alwaysFailClient) LoadImage(ctx context.Context, uri string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.loadCalls++
	return errors.New("receiver did not acknowledge the load")
}

func (f *alwaysFailClient) LoadVideo(ctx context.Context, uri string) error {
	return errors.New("no video in this test")
}

func (f *alwaysFailClient) Stop() error { return nil }

func (f *alwaysFailClient) Close() error { return nil }

func (f *alwaysFailClient) loads() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.loadCalls
}

// fakeBoardProvider serves frame URLs so the session loop reaches the
// load path; video lookups fail so video slots fall back to frames.
type fakeBoardProvider struct{}

func (f *fakeBoardProvider) ResolveTimeline(order string) (*board.Timeline, error) {
	return nil, errors.New("not used")
}

func (f *fakeBoardProvider) ResolveTimelineForCast(
	order, intro string,
	introDuration *time.Duration,
) (*board.Timeline, error) {
	return nil, errors.New("not used")
}

func (f *fakeBoardProvider) ResolvePresetTimelineForCast(
	preset, intro string,
	introDuration *time.Duration,
) (*board.Timeline, error) {
	return nil, errors.New("not used")
}

func (f *fakeBoardProvider) BoardURLForTimeline(
	ctx context.Context,
	req board.BoardRenderRequest,
	stopNumber string,
) (string, error) {
	return "http://example.test/frame.png", nil
}

func (f *fakeBoardProvider) BoardVideoURLForTimeline(
	ctx context.Context,
	req board.BoardRenderRequest,
) (string, error) {
	return "", errors.New("no video")
}

func (f *fakeBoardProvider) PrewarmVideoForTimeline(
	ctx context.Context,
	req board.BoardRenderRequest,
) error {
	return nil
}

// refreshTestTimeline is a frames-only timeline whose 20ms refresh makes
// the session loop iterate quickly in tests.
func refreshTestTimeline() *board.Timeline {
	return &board.Timeline{
		Steps: []board.TimelineStep{
			{
				Panel:    display.PanelWeather,
				Duration: 10 * time.Minute,
				Refresh:  20 * time.Millisecond,
			},
		},
	}
}

// runSession starts refreshBoardCast on a cancellable context and
// returns a channel that receives the loop's error.
func runSession(
	s *ChromecastService,
	ctx context.Context,
	client boardSessionClient,
) chan error {
	done := make(chan error, 1)

	go func() {
		done <- s.refreshBoardCast(
			ctx,
			client,
			boardCastSession{
				deviceID:      "cast-uuid",
				start:         time.Now(),
				windowMinutes: 60,
				timeline:      refreshTestTimeline(),
			},
		)
	}()

	return done
}

func awaitSession(t *testing.T, done chan error) error {
	t.Helper()

	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("refreshBoardCast did not return within 5s")
		return nil
	}
}

// When a frame load fails because the receiver app exited, the session
// resumes within a bounded time: the failed client is closed, the
// resume path reconnects and reloads, and the loop continues on the new
// connection until the context ends the session.
func TestBoardSessionResumesWhenReceiverAppExits(t *testing.T) {
	appExited := errors.New("receiver did not acknowledge the load")

	failing := &fakeBoardSessionClient{loadErrors: []error{appExited}}
	healthy := &fakeBoardSessionClient{}

	var resumeCalls int
	var resumeDeviceID, resumeURL string

	s := NewChromecastService("")
	s.SetBoardProvider(&fakeBoardProvider{})
	s.resumeBoardSession = func(
		ctx context.Context,
		deviceID, imageURL string,
	) (boardSessionClient, error) {
		resumeCalls++
		resumeDeviceID = deviceID
		resumeURL = imageURL
		return healthy, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Cancel once the resumed connection has loaded a few frames.
	healthy.onLoad = func() {
		if loads, _, _ := healthy.counts(); loads >= 3 {
			cancel()
		}
	}

	done := runSession(s, ctx, failing)

	if err := awaitSession(t, done); !errors.Is(err, context.Canceled) {
		t.Fatalf("refreshBoardCast error = %v, want context.Canceled", err)
	}

	if resumeCalls != 1 {
		t.Errorf("resume calls = %d, want 1", resumeCalls)
	}

	if resumeDeviceID != "cast-uuid" {
		t.Errorf("resume deviceID = %q, want cast-uuid", resumeDeviceID)
	}

	if resumeURL == "" {
		t.Error("resume received an empty frame URL")
	}

	if _, _, closes := failing.counts(); closes != 1 {
		t.Errorf("failed client close calls = %d, want 1", closes)
	}

	loads, stops, _ := healthy.counts()
	if loads < 3 {
		t.Errorf("resumed client load calls = %d, want at least 3", loads)
	}

	if stops != 0 {
		t.Errorf("resumed client stop calls = %d, want 0 (no blind restart)", stops)
	}
}

// When the resume path itself is exhausted, the loop keeps its bound:
// it falls back to the next boundary and tries again rather than
// hanging or dying, until the context ends the session.
func TestBoardSessionKeepsBoundedWhenResumeFails(t *testing.T) {
	resumeErr := errors.New("device unreachable")

	s := NewChromecastService("")
	s.SetBoardProvider(&fakeBoardProvider{})

	var mu sync.Mutex
	var resumeCalls int

	s.resumeBoardSession = func(
		ctx context.Context,
		deviceID, imageURL string,
	) (boardSessionClient, error) {
		mu.Lock()
		resumeCalls++
		mu.Unlock()
		return nil, resumeErr
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := runSession(s, ctx, &alwaysFailClient{})

	// Wait until several resume attempts have happened, then cancel.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		calls := resumeCalls
		mu.Unlock()
		if calls >= 3 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	cancel()

	if err := awaitSession(t, done); !errors.Is(err, context.Canceled) {
		t.Fatalf("refreshBoardCast error = %v, want context.Canceled", err)
	}

	mu.Lock()
	calls := resumeCalls
	mu.Unlock()
	if calls < 3 {
		t.Errorf("resume calls = %d, want at least 3 (loop kept retrying at boundaries)", calls)
	}
}

// A session whose loads all succeed never stops or replaces the
// receiver app mid-window: the blind fixed-interval restart is gone,
// and the queue-based frame loads hold the session instead.
func TestBoardSessionHoldsReceiverWithoutBlindRestart(t *testing.T) {
	client := &fakeBoardSessionClient{}

	s := NewChromecastService("")
	s.SetBoardProvider(&fakeBoardProvider{})

	var resumeCalls int

	s.resumeBoardSession = func(
		ctx context.Context,
		deviceID, imageURL string,
	) (boardSessionClient, error) {
		resumeCalls++
		return nil, errors.New("must not be called")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client.onLoad = func() {
		if loads, _, _ := client.counts(); loads >= 5 {
			cancel()
		}
	}

	done := runSession(s, ctx, client)

	if err := awaitSession(t, done); !errors.Is(err, context.Canceled) {
		t.Fatalf("refreshBoardCast error = %v, want context.Canceled", err)
	}

	loads, stops, closes := client.counts()

	if loads < 5 {
		t.Errorf("load calls = %d, want at least 5", loads)
	}

	if stops != 0 {
		t.Errorf("stop calls = %d, want 0 (no mid-window receiver restart)", stops)
	}

	if closes != 0 {
		t.Errorf("close calls = %d, want 0 (no mid-window reconnect)", closes)
	}

	if resumeCalls != 0 {
		t.Errorf("resume calls = %d, want 0", resumeCalls)
	}
}
