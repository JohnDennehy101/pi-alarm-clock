package board

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

func TestVideoStoreEnabledProbesEncoder(t *testing.T) {
	original := newStoryboardEncoder
	t.Cleanup(func() { newStoryboardEncoder = original })

	newStoryboardEncoder = func() StoryboardEncoder { return &fakeStoryboardEncoder{} }

	fresh := newVideoStore()
	if fresh.encoder != nil {
		t.Fatal("a fresh store must start without a materialised encoder")
	}

	if !fresh.enabled() {
		t.Fatal("enabled() must probe for the encoder on demand")
	}

	if _, ok := fresh.encoder.(*fakeStoryboardEncoder); !ok {
		t.Fatal("enabled() did not materialise the encoder")
	}

	newStoryboardEncoder = func() StoryboardEncoder { return nil }

	withoutFFmpeg := newVideoStore()
	if withoutFFmpeg.enabled() {
		t.Fatal("enabled() must be false when the encoder probe fails")
	}
}

func TestVideoStoreFailuresResetOnSuccess(t *testing.T) {
	v := newVideoStore()

	encode := func(success bool) {
		done, err := v.beginEncode("same-key")
		if err != nil {
			t.Fatalf("beginEncode: %v", err)
		}

		done(success)
	}

	encode(false)
	encode(true)
	encode(false)

	if v.unavailable {
		t.Fatal("one failure after a success must not disable the video store")
	}

	encode(false)

	if !v.unavailable {
		t.Fatal("two consecutive failures must disable the video store")
	}
}

// trackingStoryboardEncoder records how many encodes run at once; the
// embedded fake keeps the invocation counter the prewarm helpers poll.
type trackingStoryboardEncoder struct {
	fakeStoryboardEncoder

	mu        sync.Mutex
	active    int
	maxActive int
}

func (f *trackingStoryboardEncoder) Encode(
	ctx context.Context,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
	target string,
) error {
	f.mu.Lock()
	f.active++
	f.maxActive = max(f.maxActive, f.active)
	f.mu.Unlock()

	defer func() {
		f.mu.Lock()
		f.active--
		f.mu.Unlock()
	}()

	// Keep the encode in flight long enough for a second prewarm to
	// reach the gate; a concurrent encode would record maxActive 2.
	time.Sleep(50 * time.Millisecond)

	return f.fakeStoryboardEncoder.Encode(ctx, clip, render, target)
}

func (f *trackingStoryboardEncoder) peakConcurrency() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.maxActive
}

func TestPrewarmSerializesEncodes(t *testing.T) {
	board, _ := videoBoardService(t)

	encoder := &trackingStoryboardEncoder{}
	board.video.encoder = encoder

	board.timeline = &Timeline{Steps: []TimelineStep{
		{
			Panel:    display.PanelCalendarCountdown,
			Duration: 2 * time.Minute,
			Kind:     StepKindVideo,
		},
		{
			Panel:    display.PanelCalendarReveal,
			Duration: 25 * time.Second,
			Kind:     StepKindVideo,
		},
	}}

	start := time.Date(2026, 12, 3, 6, 46, 0, 0, time.UTC)

	_ = board.PrewarmVideoForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     board.timeline,
	})
	_ = board.PrewarmVideoForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start.Add(2 * time.Minute),
		Timeline:     board.timeline,
	})

	waitForInvocations(t, &encoder.fakeStoryboardEncoder, 2)

	if peak := encoder.peakConcurrency(); peak != 1 {
		t.Fatalf("prewarm peak concurrency = %d, want 1 (one encode at a time)", peak)
	}
}
