package board

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

type fakeStoryboardEncoder struct {
	mu    sync.Mutex
	calls int
}

func (f *fakeStoryboardEncoder) Encode(
	ctx context.Context,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
	target string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls++

	if len(clip.Frames) == 0 {
		return errors.New("empty clip")
	}

	png, err := render(clip.Frames[0])
	if err != nil {
		return err
	}

	if len(png) == 0 || png[0] != 0x89 {
		return errors.New("rendered frame is not a png")
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return err
	}

	return os.WriteFile(target, []byte("fake mp4"), 0o600)
}

func (f *fakeStoryboardEncoder) invocations() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.calls
}

func videoBoardService(t *testing.T) (*BoardService, *calendar.Service) {
	t.Helper()

	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images", "advent_calendar")
	writeTestJPEG(t, filepath.Join(imagesDir, "a.jpg"), 320, 240)
	writeCalendarConfig(t, dataDir, "images:\n  advent: "+imagesDir)

	board := NewBoardService(
		filepath.Join(dataDir, "boards"),
		nil,
		nil,
		BoardTimelineConfig{Timeline: &Timeline{}},
	)

	renderer, err := display.NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}

	board.Configure(renderer, "http://boards.local/display/boards")

	calendarSvc := calendar.NewService(dataDir)
	board.SetCalendar(calendarSvc)
	board.video.encoder = &fakeStoryboardEncoder{}

	return board, calendarSvc
}

func countdownTimeline() *Timeline {
	return &Timeline{Steps: []TimelineStep{
		{
			Panel:    display.PanelCalendarCountdown,
			Duration: 2 * time.Minute,
			Kind:     StepKindVideo,
		},
		{
			Panel:    display.PanelWeather,
			Duration: time.Minute,
			Refresh:  time.Minute,
		},
	}}
}

func TestCountdownStoryboardClip(t *testing.T) {
	clip, err := CountdownStoryboardClip(2 * time.Minute)
	if err != nil {
		t.Fatalf("clip: %v", err)
	}

	// The clip is the step minus the cast start allowance, so the visible
	// countdown lands on zero as the reveal loads.
	want := int((2*time.Minute - countdownClipAllowance) / time.Second)

	if clip.FPS != 1 || len(clip.Frames) != want {
		t.Fatalf("clip = %d frames at %d fps, want %d at 1", len(clip.Frames), clip.FPS, want)
	}

	if clip.Frames[0].Seconds != want || clip.Frames[0].Scene != display.CalendarSceneCountdownTick {
		t.Fatalf("first frame = %+v, want %d seconds countdown tick", clip.Frames[0], want)
	}

	if clip.Frames[len(clip.Frames)-1].Seconds != 1 {
		t.Fatalf("last frame seconds = %d, want 1", clip.Frames[len(clip.Frames)-1].Seconds)
	}
}

func TestCountdownStoryboardClipRejectsShortSteps(t *testing.T) {
	if _, err := CountdownStoryboardClip(10 * time.Second); err == nil {
		t.Fatal("expected a 10s countdown step to be rejected (below the clip minimum plus allowance)")
	}

	if _, err := CountdownStoryboardClip(29 * time.Second); err == nil {
		t.Fatal("expected a 29s countdown step to be rejected (one second short of the minimum)")
	}

	if _, err := CountdownStoryboardClip(30 * time.Second); err != nil {
		t.Fatalf("expected a 30s countdown step to build: %v", err)
	}
}

func TestRevealStoryboardClip(t *testing.T) {
	clip, err := RevealStoryboardClip(25 * time.Second)
	if err != nil {
		t.Fatalf("clip: %v", err)
	}

	if clip.Duration() != 25*time.Second {
		t.Fatalf("clip duration = %s, want 25s", clip.Duration())
	}

	var counts = map[display.CalendarScene]int{}
	for _, frame := range clip.Frames {
		counts[frame.Scene]++
	}

	if counts[display.CalendarSceneFinalCount] != 10*storyboardFPS {
		t.Errorf("final count frames = %d, want 240", counts[display.CalendarSceneFinalCount])
	}

	if counts[display.CalendarSceneDoorsFocus] != 2*storyboardFPS {
		t.Errorf("doors focus frames = %d, want 48", counts[display.CalendarSceneDoorsFocus])
	}

	if counts[display.CalendarSceneDoorsOpen] != 3*storyboardFPS {
		t.Errorf("doors open frames = %d, want 72", counts[display.CalendarSceneDoorsOpen])
	}

	if counts[display.CalendarSceneSettle] != 10*storyboardFPS {
		t.Errorf("settle frames = %d, want 240", counts[display.CalendarSceneSettle])
	}
}

func TestStoryboardClipErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{"countdown fractional duration", func() error {
			_, err := CountdownStoryboardClip(90*time.Second + 500*time.Millisecond)
			return err
		}()},
		{"countdown over the cap", func() error {
			_, err := CountdownStoryboardClip(timelineMaxVideoDuration + time.Minute)
			return err
		}()},
		{"reveal below the animated budget", func() error {
			_, err := RevealStoryboardClip(10 * time.Second)
			return err
		}()},
		{"reveal over the cap", func() error {
			_, err := RevealStoryboardClip(timelineMaxVideoDuration + time.Minute)
			return err
		}()},
	}

	for _, test := range tests {
		if test.err == nil {
			t.Errorf("%s: expected an error", test.name)
		}
	}
}

func TestBoardServiceVideoURLAndCache(t *testing.T) {
	board, _ := videoBoardService(t)
	board.timeline = countdownTimeline()

	start := time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC)

	url, err := board.BoardVideoURLForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     board.timeline,
	})
	if err != nil {
		t.Fatalf("video url: %v", err)
	}

	want := "/videos/"
	if !strings.Contains(url, want) || !strings.Contains(url, "calendar.countdown") {
		t.Fatalf("url = %q, want a calendar countdown video", url)
	}

	encoder := board.video.encoder

	if encoder.(*fakeStoryboardEncoder).invocations() != 1 {
		t.Fatalf("encodes = %d, want 1", encoder.(*fakeStoryboardEncoder).invocations())
	}

	url2, err := board.BoardVideoURLForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start.Add(time.Minute),
		Timeline:     board.timeline,
	})
	if err != nil {
		t.Fatalf("second url: %v", err)
	}

	if url != url2 {
		t.Fatalf("cache miss: %q vs %q", url, url2)
	}

	if encoder.(*fakeStoryboardEncoder).invocations() != 1 {
		t.Fatalf("encodes after cache hit = %d, want 1", encoder.(*fakeStoryboardEncoder).invocations())
	}
}

func TestVideoStoreReleaseEncodeKeepsFailureCount(t *testing.T) {
	v := newVideoStore()

	encodeDone, err := v.beginEncode("first")
	if err != nil {
		t.Fatalf("beginEncode: %v", err)
	}

	encodeDone(false)

	_, err = v.beginEncode("second")
	if err != nil {
		t.Fatalf("beginEncode: %v", err)
	}

	v.releaseEncode("second")

	v.mu.Lock()
	failures := v.failures
	v.mu.Unlock()

	if failures != 1 {
		t.Fatalf("failures = %d, want 1: a release without encoding must not move the count", failures)
	}
}

// keyRequest builds the render request the cache-key tests share: the
// same moment as session start and render time.
func keyRequest(timeline *Timeline, calendarID string, at time.Time, preview bool) BoardRenderRequest {
	return BoardRenderRequest{
		Timeline:     timeline,
		SessionStart: at,
		RenderTime:   at,
		CalendarID:   calendar.CalendarID(calendarID),
		Preview:      preview,
	}
}

func TestBoardServiceVideoSingleFlight(t *testing.T) {
	board, _ := videoBoardService(t)
	board.timeline = countdownTimeline()

	start := time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC)

	key, err := board.videoCacheKeyForRequest(context.Background(), keyRequest(board.timeline, "", start, false))
	if err != nil {
		t.Fatalf("cache key: %v", err)
	}

	_, busy := board.video.beginEncode(key)
	if busy != nil {
		t.Fatal("failed to occupy the encode slot")
	}

	_, err = board.BoardVideoURLForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     board.timeline,
	})
	if !errors.Is(err, ErrVideoEncoding) {
		t.Fatalf("err = %v, want ErrVideoEncoding", err)
	}
}

func TestBoardServiceVideoUnavailableLatches(t *testing.T) {
	board, _ := videoBoardService(t)
	board.timeline = countdownTimeline()
	board.video.encoder = failingEncoder{}

	start := time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC)

	for range videoEncoderFailureThreshold {
		_, err := board.BoardVideoURLForTimeline(context.Background(), BoardRenderRequest{
			SessionStart: start,
			RenderTime:   start,
			Timeline:     board.timeline,
		})
		if err == nil {
			t.Fatal("expected the failing encoder to error")
		}
	}

	if !board.video.unavailable {
		t.Fatal("video store did not latch into frames-only mode")
	}

	_, err := board.BoardVideoURLForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     board.timeline,
	})
	if !errors.Is(err, ErrVideoUnavailable) {
		t.Fatalf("err = %v, want ErrVideoUnavailable", err)
	}
}

type failingEncoder struct{}

func (failingEncoder) Encode(
	ctx context.Context,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
	target string,
) error {
	return errors.New("boom")
}

func TestBoardServiceVideoSessionFallbackRendersFrames(t *testing.T) {
	board, _ := videoBoardService(t)
	board.timeline = countdownTimeline()
	board.video.unavailable = true

	start := time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC)

	url, err := board.BoardURLForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start.Add(90 * time.Second),
		Timeline:     board.timeline,
	}, "")
	if err != nil {
		t.Fatalf("frames fallback: %v", err)
	}

	framePath := strings.TrimPrefix(url, "http://boards.local/display/boards/")

	if _, err := os.Stat(filepath.Join(board.boardsRoot, framePath)); err != nil {
		t.Fatalf("fallback frame file %s: %v", framePath, err)
	}
}

// TestFFmpegStoryboardEncodeIntegration runs the production encoder against
// the installed ffmpeg: a short countdown clip must become a real mp4.
// Skipped on hosts without ffmpeg.
func TestFFmpegStoryboardEncodeIntegration(t *testing.T) {
	if NewStoryboardEncoder() == nil {
		t.Skip("ffmpeg not installed")
	}

	board, _ := videoBoardService(t)
	board.video.encoder = nil
	board.video.unavailable = false

	board.timeline = &Timeline{Steps: []TimelineStep{
		{Panel: display.PanelCalendarCountdown, Duration: 45 * time.Second, Kind: StepKindVideo},
	}}

	start := time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC)

	url, err := board.BoardVideoURLForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     board.timeline,
	})
	if err != nil {
		t.Fatalf("video url: %v", err)
	}

	path := filepath.Join(board.boardsRoot, strings.TrimPrefix(url, "http://boards.local/display/boards/"))

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("encoded clip: %v", err)
	}

	if info.Size() < 1000 {
		t.Fatalf("encoded clip size = %d, want a real mp4", info.Size())
	}

	if _, err := exec.LookPath("ffprobe"); err != nil {
		return
	}

	// #nosec G204 -- test-only probe of the local ffmpeg installation.
	probe, err := exec.CommandContext(
		t.Context(),
		"ffprobe",
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=codec_name,pix_fmt,width,height",
		"-of", "csv=p=0",
		path,
	).Output()
	if err != nil {
		t.Fatalf("ffprobe: %v", err)
	}

	fields := strings.Split(strings.TrimSpace(string(probe)), ",")
	if len(fields) != 4 || fields[0] != "h264" || fields[1] != "1280" ||
		fields[2] != "720" || fields[3] != "yuv420p" {
		t.Fatalf("clip stream = %q, want h264,1280,720,yuv420p", probe)
	}
}

func TestStoryboardFramesAdvanceClock(t *testing.T) {
	board, _ := videoBoardService(t)
	board.timeline = countdownTimeline()

	start := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	state, err := board.loadRenderState(board.timeline)
	if err != nil {
		t.Fatalf("render state: %v", err)
	}

	slot := BoardSlot{Panel: display.PanelCalendarCountdown, Step: 0, Kind: StepKindVideo}

	render, err := board.storyboardRender(context.Background(), &videoEncodePlan{
		renderer:  state.renderer,
		stepStart: start,
		slot:      slot,
	})
	if err != nil {
		t.Fatalf("storyboard render: %v", err)
	}

	// Same countdown numeral one minute apart: with the plain theme the
	// only thing that can differ is the board clock ticking forward.
	early, err := render(FrameSpec{
		Scene:   display.CalendarSceneCountdownTick,
		Seconds: 100,
		Phase:   0,
	})
	if err != nil {
		t.Fatalf("rendering early frame: %v", err)
	}

	later, err := render(FrameSpec{
		Scene:   display.CalendarSceneCountdownTick,
		Seconds: 100,
		Phase:   61,
	})
	if err != nil {
		t.Fatalf("rendering later frame: %v", err)
	}

	if bytes.Equal(early, later) {
		t.Fatal("frames one minute apart are identical: the clip clock does not tick")
	}
}

func TestVideoCacheKeySeparatesCalendars(t *testing.T) {
	board, db, _, _ := contentVideoBoardService(t)
	board.timeline = countdownTimeline()

	at := time.Date(2025, 12, 7, 7, 0, 0, 0, time.UTC)

	// Two calendars pin the same entry on the same date: even though the
	// resolved content is identical, the clips must never share a key.
	north := createCalendar(t, db, "North", "2025-12-01", "2025-12-24", nil)
	south := createCalendar(t, db, "South", "2025-12-01", "2025-12-24", nil)

	for _, cal := range []database.Calendar{north, south} {
		if err := db.CalendarRepository.SetEntry(context.Background(),
			cal.ID, "2025-12-07", "", "same entry",
		); err != nil {
			t.Fatalf("pinning entry: %v", err)
		}
	}

	northKey, err := board.videoCacheKeyForRequest(
		context.Background(), keyRequest(board.timeline, north.ID, at, false),
	)
	if err != nil {
		t.Fatalf("north key: %v", err)
	}

	southKey, err := board.videoCacheKeyForRequest(
		context.Background(), keyRequest(board.timeline, south.ID, at, false),
	)
	if err != nil {
		t.Fatalf("south key: %v", err)
	}

	noneKey, err := board.videoCacheKeyForRequest(
		context.Background(), keyRequest(board.timeline, "", at, false),
	)
	if err != nil {
		t.Fatalf("unaddressed key: %v", err)
	}

	if northKey == southKey {
		t.Fatal("two calendars with identical content share a cache key")
	}

	if northKey == noneKey || southKey == noneKey {
		t.Fatal("an addressed calendar shares a cache key with the no-calendar render")
	}
}

func TestBoardServiceLiveCalendarViewFollowsAddressedCalendar(t *testing.T) {
	board, db, _, _ := contentVideoBoardService(t)

	north := createCalendar(t, db, "North", "2025-12-01", "2025-12-24", nil)

	if err := db.CalendarRepository.SetEntry(context.Background(),
		north.ID, "2025-12-07", "", "north pole",
	); err != nil {
		t.Fatalf("pinning north entry: %v", err)
	}

	now := time.Date(2025, 12, 7, 7, 0, 0, 0, time.UTC)

	view := board.LiveCalendarView(
		context.Background(), now, display.PanelCalendarContent, north.ID,
	)
	if view == nil || view.Content == nil || view.Content.Message != "north pole" {
		t.Fatalf("addressed content view = %+v, want the north entry", view)
	}

	// Without the calendar parameter the panel renders the no-content
	// state.
	view = board.LiveCalendarView(
		context.Background(), now, display.PanelCalendarContent, "",
	)
	if view == nil || view.Content == nil ||
		view.Content.Message != "" || view.Content.Image != nil {
		t.Fatalf("unaddressed content view = %+v, want the no-content state", view)
	}
}

func TestVideoCacheKeyFollowsStepStart(t *testing.T) {
	board, _ := videoBoardService(t)
	board.timeline = countdownTimeline()

	start := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	midStep, err := board.videoCacheKeyForRequest(context.Background(), keyRequest(board.timeline, "", start.Add(37*time.Second), false))
	if err != nil {
		t.Fatalf("mid-step key: %v", err)
	}

	stepStartKey, err := board.videoCacheKeyForRequest(context.Background(), keyRequest(board.timeline, "", start, false))
	if err != nil {
		t.Fatalf("step-start key: %v", err)
	}

	if midStep != stepStartKey {
		t.Fatalf("mid-step request split the cache: %q vs %q", midStep, stepStartKey)
	}

	// A later loop of the same step is a different play time, so its clip
	// (which carries that step's clock) needs its own key.
	laterLoop, err := board.videoCacheKeyForRequest(
		context.Background(),
		keyRequest(board.timeline, "", start.Add(10*time.Minute), false),
	)
	if err != nil {
		t.Fatalf("later loop key: %v", err)
	}

	if laterLoop == stepStartKey {
		t.Fatal("clips encoded for different play times share a cache key")
	}
}

func TestVideoCacheKeyIncludesGridStyle(t *testing.T) {
	board, calendar := videoBoardService(t)
	board.timeline = countdownTimeline()

	at := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	doorsKey, err := board.videoCacheKeyForRequest(context.Background(), keyRequest(board.timeline, "", at, false))
	if err != nil {
		t.Fatalf("doors key: %v", err)
	}

	// Same service, but the config forces the month grid for December: the
	// clip backs onto a different backdrop, so the key must change.
	dataDir := filepath.Dir(filepath.Dir(calendar.ConfigPath()))
	writeCalendarConfig(t, dataDir, `
grid:
  style: month
images:
  advent: `+filepath.Join(dataDir, "images", "advent_calendar")+`
`)

	monthKey, err := board.videoCacheKeyForRequest(context.Background(), keyRequest(board.timeline, "", at, false))
	if err != nil {
		t.Fatalf("month key: %v", err)
	}

	if doorsKey == monthKey {
		t.Fatal("doors and month grid styles share a clip cache key")
	}
}

func TestPrewarmIgnoresStaleClipTmp(t *testing.T) {
	board, _ := videoBoardService(t)
	board.timeline = countdownTimeline()

	start := time.Date(2026, 11, 30, 18, 43, 0, 0, time.UTC)

	key, err := board.videoCacheKeyForRequest(context.Background(), keyRequest(board.timeline, "", start, false))
	if err != nil {
		t.Fatalf("cache key: %v", err)
	}

	videoDir := filepath.Join(board.boardsRoot, "videos")
	if err := os.MkdirAll(videoDir, 0o750); err != nil {
		t.Fatalf("video dir: %v", err)
	}

	// A fresh tmp: an encode is in flight, prewarm must back off.
	freshTmp := filepath.Join(videoDir, key+".mp4.tmp")
	if err := os.WriteFile(freshTmp, []byte("half an mp4"), 0o600); err != nil {
		t.Fatalf("writing fresh tmp: %v", err)
	}

	err = board.PrewarmVideoForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     board.timeline,
	})
	if err != nil {
		t.Fatalf("prewarm: %v", err)
	}

	time.Sleep(150 * time.Millisecond)

	encoder := board.video.encoder.(*fakeStoryboardEncoder)
	if encoder.invocations() != 0 {
		t.Fatalf("encodes = %d, want 0 while a fresh tmp marks an in-flight encode", encoder.invocations())
	}

	// The same tmp aged past the in-flight window is a corpse from a
	// killed encode: prewarm must re-encode (overwriting it) instead of
	// skipping the key forever.
	old := time.Now().Add(-videoTmpInFlightWindow - time.Minute)
	if err := os.Chtimes(freshTmp, old, old); err != nil {
		t.Fatalf("aging tmp: %v", err)
	}

	if err := board.PrewarmVideoForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     board.timeline,
	}); err != nil {
		t.Fatalf("prewarm with stale tmp: %v", err)
	}

	waitForInvocations(t, encoder, 1)
}

// previewTimeline builds the single-step timeline the workbench render
// uses for a panel, so tests can address the same slot a cast would.
func previewTimeline(t *testing.T, board *BoardService) *Timeline {
	t.Helper()

	settings, err := board.viewSettingsForPanel(display.PanelCalendarReveal)
	if err != nil {
		t.Fatalf("view settings: %v", err)
	}

	return &Timeline{Steps: []TimelineStep{settings}}
}

func TestRenderPreviewVideoRecordsNoAssignment(t *testing.T) {
	board, db, _, cal := contentVideoBoardService(t)

	// 2026-12-14 sits inside the calendar's range with no entry and no
	// assignment: the transient draw resolves the content, but the
	// workbench render must leave the ledger untouched.
	at := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	url, err := board.RenderPreviewVideo(
		context.Background(), calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at,
	)
	if err != nil {
		t.Fatalf("preview render: %v", err)
	}

	if !strings.Contains(url, "/videos/preview-") {
		t.Fatalf("url = %q, want a preview-namespaced clip", url)
	}

	if encoder := board.video.encoder.(*fakeStoryboardEncoder); encoder.invocations() != 1 {
		t.Fatalf("encodes = %d, want 1", encoder.invocations())
	}

	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), cal.ID)
	if err != nil {
		t.Fatalf("listing assignments: %v", err)
	}

	if len(assignments) != 0 {
		t.Fatalf("assignments = %+v, want none: previewing records nothing", assignments)
	}
}

func TestPreviewClipKeysStayInTheirOwnNamespace(t *testing.T) {
	board, _, _, cal := contentVideoBoardService(t)

	timeline := previewTimeline(t, board)
	at := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	castKey, err := board.videoCacheKeyForRequest(
		context.Background(), keyRequest(timeline, cal.ID, at, false),
	)
	if err != nil {
		t.Fatalf("cast key: %v", err)
	}

	previewKey, err := board.videoCacheKeyForRequest(
		context.Background(), keyRequest(timeline, cal.ID, at, true),
	)
	if err != nil {
		t.Fatalf("preview key: %v", err)
	}

	if castKey == previewKey {
		t.Fatal("a preview clip shares its key with the cast's clip")
	}

	if !strings.HasPrefix(previewKey, "preview-") {
		t.Fatalf("preview key = %q, want the preview marker", previewKey)
	}

	// The key carries the workbench render's moment: a preview for
	// another moment is a different clip.
	previewLater, err := board.videoCacheKeyForRequest(
		context.Background(), keyRequest(timeline, cal.ID, at.Add(time.Hour), true),
	)
	if err != nil {
		t.Fatalf("later preview key: %v", err)
	}

	if previewLater == previewKey {
		t.Fatal("previews for different moments share a cache key")
	}
}

func TestAlarmCastEncodesItsOwnClipAfterPreview(t *testing.T) {
	board, _, _, cal := contentVideoBoardService(t)

	timeline := previewTimeline(t, board)
	start := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	previewURL, err := board.RenderPreviewVideo(
		context.Background(), calendar.CalendarID(cal.ID), display.PanelCalendarReveal, start,
	)
	if err != nil {
		t.Fatalf("preview render: %v", err)
	}

	// The alarm cast for the same calendar, panel, and moment renders
	// its own clip: the preview's namespaced key is never reused.
	castURL, err := board.BoardVideoURLForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     timeline,
		CalendarID:   calendar.CalendarID(cal.ID),
	})
	if err != nil {
		t.Fatalf("cast render: %v", err)
	}

	if previewURL == castURL {
		t.Fatal("the alarm cast reused the preview clip")
	}

	if encoder := board.video.encoder.(*fakeStoryboardEncoder); encoder.invocations() != 2 {
		t.Fatalf("encodes = %d, want 2: the cast encodes its own clip", encoder.invocations())
	}
}

// gatedStoryboardEncoder blocks the first encode until released, so a
// test can observe the store's single-flight set while an encode is
// genuinely in flight.
type gatedStoryboardEncoder struct {
	fakeStoryboardEncoder

	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (g *gatedStoryboardEncoder) Encode(
	ctx context.Context,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
	target string,
) error {
	g.once.Do(func() { close(g.entered) })

	<-g.release

	return g.fakeStoryboardEncoder.Encode(ctx, clip, render, target)
}

func TestStartPreviewVideoRenderEncodesInBackground(t *testing.T) {
	board, db, _, cal := contentVideoBoardService(t)

	at := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	// The answer comes back without waiting for the encode: the status
	// reports the clip as encoding the moment the call returns.
	status, err := board.StartPreviewVideoRender(
		context.Background(), calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at,
	)
	if err != nil {
		t.Fatalf("start preview render: %v", err)
	}

	if status.State != "encoding" {
		t.Fatalf("status = %+v, want the encoding state", status)
	}

	if !strings.Contains(status.URL, "/videos/preview-") {
		t.Fatalf("url = %v, want a preview-namespaced clip", status.URL)
	}

	encoder := board.video.encoder.(*fakeStoryboardEncoder)
	waitForInvocations(t, encoder, 1)

	// The background encode lands the clip in the cache.
	final, err := board.VideoPreviewStatus(calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at)
	if err != nil {
		t.Fatalf("status: %v", err)
	}

	if final.State != "ready" {
		t.Fatalf("status = %+v, want ready after the background encode", final)
	}

	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), cal.ID)
	if err != nil {
		t.Fatalf("listing assignments: %v", err)
	}

	if len(assignments) != 0 {
		t.Fatalf("assignments = %+v, want none: previewing records nothing", assignments)
	}
}

func TestSecondPreviewRenderTriggerJoinsTheInFlightEncode(t *testing.T) {
	board, _, _, cal := contentVideoBoardService(t)

	gated := &gatedStoryboardEncoder{
		entered: make(chan struct{}),
		release: make(chan struct{}),
	}
	board.video.encoder = gated

	at := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	first, err := board.StartPreviewVideoRender(
		context.Background(), calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at,
	)
	if err != nil {
		t.Fatalf("first trigger: %v", err)
	}

	if first.State != "encoding" {
		t.Fatalf("first status = %+v, want encoding", first)
	}

	<-gated.entered

	// The first trigger's claim is still held (its encode is blocked),
	// so the second trigger answers the encoding status instead of
	// double-encoding.
	second, err := board.StartPreviewVideoRender(
		context.Background(), calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at,
	)
	if err != nil {
		t.Fatalf("second trigger: %v", err)
	}

	if second.State != "encoding" {
		t.Fatalf("second status = %+v, want encoding", second)
	}

	close(gated.release)

	waitForInvocations(t, &gated.fakeStoryboardEncoder, 1)

	time.Sleep(50 * time.Millisecond)

	if got := gated.invocations(); got != 1 {
		t.Fatalf("encodes = %d, want 1: the second trigger double-encoded", got)
	}
}

func TestVideoPreviewStatusAnswersCachedAlarmCastClip(t *testing.T) {
	board, _, _, cal := contentVideoBoardService(t)

	timeline := previewTimeline(t, board)
	start := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	// The alarm cast renders and caches the clip for this calendar,
	// panel, and moment. Its recording draw is recorded, so the status
	// call's transient resolution agrees on the content and derives the
	// same cast key.
	castURL, err := board.BoardVideoURLForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   start,
		Timeline:     timeline,
		CalendarID:   calendar.CalendarID(cal.ID),
	})
	if err != nil {
		t.Fatalf("cast render: %v", err)
	}

	status, err := board.VideoPreviewStatus(calendar.CalendarID(cal.ID), display.PanelCalendarReveal, start)
	if err != nil {
		t.Fatalf("status: %v", err)
	}

	if status.State != "ready" {
		t.Fatalf("status = %+v, want ready from the cached alarm-cast clip", status)
	}

	if status.URL != castURL {
		t.Fatalf("url = %v, want the alarm cast's clip URL %q", status.URL, castURL)
	}

	if strings.Contains(castURL, "/videos/preview-") {
		t.Fatalf("url = %v, want the cast namespace", status.URL)
	}

	// The cached clip needs no encode, and the ready clip is fetchable:
	// its URL resolves to the cached file.
	if encoder := board.video.encoder.(*fakeStoryboardEncoder); encoder.invocations() != 1 {
		t.Fatalf("encodes = %d, want 1: the cached cast clip must not re-encode", encoder.invocations())
	}

	clipPath := strings.TrimPrefix(castURL, "http://boards.local/display/boards/")
	if _, err := os.Stat(filepath.Join(board.boardsRoot, clipPath)); err != nil {
		t.Fatalf("cached clip %s: %v", clipPath, err)
	}
}

func TestVideoPreviewStatusReportsEncodingFromInFlightSet(t *testing.T) {
	board, _, _, cal := contentVideoBoardService(t)

	gated := &gatedStoryboardEncoder{
		entered: make(chan struct{}),
		release: make(chan struct{}),
	}
	board.video.encoder = gated

	at := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	if _, err := board.StartPreviewVideoRender(
		context.Background(), calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at,
	); err != nil {
		t.Fatalf("start preview render: %v", err)
	}

	<-gated.entered

	// The encode is claimed in the single-flight set but has written no
	// cache file yet: the status reports encoding from the in-memory set.
	status, err := board.VideoPreviewStatus(calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at)
	if err != nil {
		t.Fatalf("status: %v", err)
	}

	if status.State != "encoding" {
		t.Fatalf("status = %+v, want encoding from the in-flight set", status)
	}

	close(gated.release)
}

func TestVideoPreviewStatusReportsFailedEncode(t *testing.T) {
	board, _, _, cal := contentVideoBoardService(t)
	board.video.encoder = failingEncoder{}

	at := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	render := func() {
		if _, err := board.RenderPreviewVideo(
			context.Background(), calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at,
		); err == nil {
			t.Fatal("expected the failing encoder to error")
		}
	}

	render()

	status, err := board.VideoPreviewStatus(calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at)
	if err != nil {
		t.Fatalf("status: %v", err)
	}

	if status.State != "failed" {
		t.Fatalf("status = %+v, want failed after one encode failure", status)
	}

	// The threshold trips the encoder's self-disable: the status reports
	// unavailable rather than a failed clip that will never appear.
	render()

	status, err = board.VideoPreviewStatus(calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at)
	if err != nil {
		t.Fatalf("status: %v", err)
	}

	if status.State != "unavailable" {
		t.Fatalf("status = %+v, want unavailable after the failure threshold", status)
	}
}

func TestPreviewRenderEncodeOutlivesItsRequest(t *testing.T) {
	board, _, _, cal := contentVideoBoardService(t)

	at := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	ctx, cancel := context.WithCancel(context.Background())

	if _, err := board.StartPreviewVideoRender(
		ctx, calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at,
	); err != nil {
		t.Fatalf("start preview render: %v", err)
	}

	// The request ends before the encode runs: the encode must still
	// complete on its detached context.
	cancel()

	encoder := board.video.encoder.(*fakeStoryboardEncoder)
	waitForInvocations(t, encoder, 1)

	status, err := board.VideoPreviewStatus(calendar.CalendarID(cal.ID), display.PanelCalendarReveal, at)
	if err != nil {
		t.Fatalf("status: %v", err)
	}

	if status.State != "ready" {
		t.Fatalf("status = %+v, want ready: the detached encode completed", status)
	}
}
