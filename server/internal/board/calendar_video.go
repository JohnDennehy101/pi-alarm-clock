package board

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// ffmpegBinary is the external encode dependency probed on demand.
const ffmpegBinary = "ffmpeg"

const videoEncoderFailureThreshold = 2

// videoTmpInFlightWindow bounds how recent a clip's .tmp file may be to
// count as an encode in progress; anything older is a corpse from a
// killed encode and gets overwritten by a fresh attempt.
const videoTmpInFlightWindow = 10 * time.Minute

var (
	// ErrVideoUnavailable reports that video clips cannot be produced (no
	// ffmpeg, or the encoder failed too often); the caller falls back to
	// the frames pipeline.
	ErrVideoUnavailable = errors.New("board video unavailable")

	// ErrVideoEncoding reports that the requested clip is still encoding;
	// the caller falls back to the frames pipeline for this cycle.
	ErrVideoEncoding = errors.New("board video is encoding")
)

// StoryboardEncoder renders a storyboard clip into a silent mp4 at target.
// Implementations write to a temporary sibling file and rename on success.
type StoryboardEncoder interface {
	Encode(
		ctx context.Context,
		clip *StoryboardClip,
		render func(FrameSpec) ([]byte, error),
		target string,
	) error
}

// ffmpegStoryboardEncoder streams frame PNGs into ffmpeg over stdin. Frame
// buffer bytes are piped as generated; nothing is batched in memory.
type ffmpegStoryboardEncoder struct{}

// Encode streams the clip's frame PNGs into ffmpeg over stdin, writing
// the mp4 to a temporary sibling of target and renaming on success.
// Frame buffer bytes are piped as generated; nothing is batched in memory.
func (ffmpegStoryboardEncoder) Encode(
	ctx context.Context,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
	target string,
) error {
	if !clip.playable() {
		return fmt.Errorf("storyboard clip is empty")
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("creating video cache dir: %w", err)
	}

	tmp := target + ".tmp"

	if err := runFfmpegEncode(ctx, clip, render, tmp); err != nil {
		return err
	}

	return os.Rename(tmp, target)
}

// runFfmpegEncode runs one ffmpeg encode of the clip into tmp, streaming
// frames over stdin. A failed encode removes the temporary file.
func runFfmpegEncode(
	ctx context.Context,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
	tmp string,
) error {
	cmd := ffmpegCommand(ctx, clip, tmp)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting %s: %w", ffmpegBinary, err)
	}

	writeErr := streamFramesToStdin(ctx, stdin, clip, render)

	waitErr := cmd.Wait()

	if err := <-writeErr; err != nil && waitErr == nil {
		waitErr = err
	}

	if waitErr != nil {
		_ = os.Remove(tmp)

		return ffmpegEncodeError(stderr.String(), waitErr)
	}

	return nil
}

// ffmpegCommand builds the encode recipe: silent, software x264 at a
// Pi-tolerable preset, and the exact flags the Chromecast Default Media
// Receiver requires (yuv420p, faststart).
func ffmpegCommand(ctx context.Context, clip *StoryboardClip, target string) *exec.Cmd {
	return exec.CommandContext(
		ctx,
		ffmpegBinary,
		"-loglevel", "error",
		"-f", "image2pipe",
		"-framerate", strconv.Itoa(clip.FPS),
		"-i", "-",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-tune", "fastdecode",
		"-crf", "26",
		"-profile:v", "main",
		"-pix_fmt", "yuv420p",
		"-movflags", "+faststart",
		"-an",
		"-f", "mp4",
		"-y",
		target,
	)
}

// streamFramesToStdin renders each frame and writes it to ffmpeg's stdin
// on a goroutine. The returned channel receives the first render or
// write error, or nil once every frame was written and stdin closed.
func streamFramesToStdin(
	ctx context.Context,
	stdin io.WriteCloser,
	clip *StoryboardClip,
	render func(FrameSpec) ([]byte, error),
) <-chan error {
	writeErr := make(chan error, 1)

	go func() {
		var frameErr error

		defer func() {
			_ = stdin.Close()
			writeErr <- frameErr
		}()

		for _, spec := range clip.Frames {
			if frameErr = ctx.Err(); frameErr != nil {
				return
			}

			png, err := render(spec)
			if err != nil {
				frameErr = err

				return
			}

			if _, frameErr = stdin.Write(png); frameErr != nil {
				return
			}
		}
	}()

	return writeErr
}

// ffmpegEncodeError wraps a failed encode, including ffmpeg's stderr
// message when it produced one.
func ffmpegEncodeError(stderr string, waitErr error) error {
	message := strings.TrimSpace(stderr)
	if message != "" {
		return fmt.Errorf("%s encode: %s: %w", ffmpegBinary, message, waitErr)
	}

	return fmt.Errorf("%s encode: %w", ffmpegBinary, waitErr)
}

// NewStoryboardEncoder returns the production encoder or nil when ffmpeg is
// not installed on the host.
func NewStoryboardEncoder() StoryboardEncoder {
	if _, err := exec.LookPath(ffmpegBinary); err != nil {
		return nil
	}

	return ffmpegStoryboardEncoder{}
}

// newStoryboardEncoder probes the cast tool once per store and is swappable
// for tests.
var newStoryboardEncoder = NewStoryboardEncoder

// prewarmEncodeTimeout bounds one background encode - prewarm or
// workbench render, including the wait for the prewarm gate - so a hung
// encode cannot block the queue forever. Generous versus the slowest
// clip (minutes on the Pi) but short enough to reclaim the gate well
// inside the prewarm tick interval.
const prewarmEncodeTimeout = 30 * time.Minute

// videoEncodeClaim is a cache key already claimed in the video store's
// single-flight set (see StartPreviewVideoRender): the render pipeline
// encodes against the claimed key and reports through the claim's
// completion callback instead of claiming the key itself. release hands
// the key back when no encode ran.
type videoEncodeClaim struct {
	key     string
	done    func(success bool)
	release func()
}

// releaseClaim hands a claim back without encoding: no encode ran, so
// the failure count must not move.
func releaseClaim(claim *videoEncodeClaim) {
	if claim != nil {
		claim.release()
	}
}

// videoStore caches encoded clips and single-flights encodes per cache key,
// with a single global encode lock because the target hardware runs one
// encode at a time.
type videoStore struct {
	encoder StoryboardEncoder

	mu          sync.Mutex
	encoding    map[string]bool
	failures    int
	unavailable bool

	// prewarmGate serialises background prewarm encodes: on the Pi,
	// concurrent encodes contend for CPU, stretch each other out past
	// their slot boundaries, and fail together against the failure
	// threshold. Foreground (cast) encodes are unaffected.
	prewarmGate chan struct{}

	// probeFailedOnce logs the missing-ffmpeg case once instead of on
	// every prewarm tick.
	probeFailedOnce sync.Once
}

func newVideoStore() *videoStore {
	return &videoStore{
		encoding:    map[string]bool{},
		prewarmGate: make(chan struct{}, 1),
	}
}

func (v *videoStore) encoderInstance() (StoryboardEncoder, error) {
	if v.encoder == nil {
		v.encoder = newStoryboardEncoder()
	}

	if v.encoder == nil || v.unavailable {
		return nil, ErrVideoUnavailable
	}

	return v.encoder, nil
}

// claimedEncoder resolves the encode's completion callback: a claim
// whose key matches the clip being encoded is consumed, so the encode
// reports through the callback that reserved the slot. A claim for a
// different key — the calendar's inputs changed while the encode waited
// for the gate — is released and the resolved key claimed fresh.
func (v *videoStore) claimedEncoder(claim *videoEncodeClaim, key string) (func(success bool), error) {
	if claim != nil && claim.key == key {
		return claim.done, nil
	}

	if claim != nil {
		claim.release()
	}

	return v.beginEncode(key)
}

// releaseEncode hands a claimed key back without encoding. Unlike
// beginEncode's success callback, the consecutive-failure count does
// not move: only real encode outcomes count toward the failure
// threshold.
func (v *videoStore) releaseEncode(key string) {
	v.mu.Lock()
	defer v.mu.Unlock()

	delete(v.encoding, key)
}

func (v *videoStore) beginEncode(key string) (func(success bool), error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.unavailable {
		return nil, ErrVideoUnavailable
	}

	if v.encoding[key] {
		return nil, ErrVideoEncoding
	}

	v.encoding[key] = true

	return func(success bool) {
		v.mu.Lock()
		defer v.mu.Unlock()

		delete(v.encoding, key)

		if !success {
			v.failures++
			if v.failures >= videoEncoderFailureThreshold {
				v.unavailable = true
				log.Printf(
					"Calendar: board video disabled after %d encode failures; "+
						"falling back to frames keyframes",
					v.failures,
				)
			}

			return
		}

		// The threshold counts consecutive failures: a healthy encode
		// clears it so one transient failure does not arm a much later
		// disable.
		v.failures = 0
	}, nil
}

// encodeState reports the store's encode state for a key: inFlight is
// true while the key is claimed in the single-flight set, and the
// failure state (consecutive failures, and the disabled latch) explains
// why a clip that is neither cached nor encoding will not appear.
func (v *videoStore) encodeState(key string) (inFlight bool, failures int, unavailable bool) {
	v.mu.Lock()
	defer v.mu.Unlock()

	return v.encoding[key], v.failures, v.unavailable
}

// acquirePrewarmSlot blocks until this background encode may run or the
// context ends.
func (v *videoStore) acquirePrewarmSlot(ctx context.Context) error {
	select {
	case v.prewarmGate <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (v *videoStore) releasePrewarmSlot() {
	<-v.prewarmGate
}

// BoardVideoURLForTimeline returns the cast URL of the video slot at the
// render time, encoding it on first use. It reports ErrVideoUnavailable or
// ErrVideoEncoding when the frames pipeline should take over this cycle.
func (b *BoardService) BoardVideoURLForTimeline(
	ctx context.Context,
	req BoardRenderRequest,
) (string, error) {
	return b.boardVideoURLForTimeline(ctx, req, false, nil)
}

// PrewarmVideoForTimeline starts a background encode of today's video slots
// so the alarm hot path hits a warm cache. Callers do not wait for it.
func (b *BoardService) PrewarmVideoForTimeline(ctx context.Context, req BoardRenderRequest) error {
	prewarmCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		prewarmEncodeTimeout,
	)

	go func() {
		defer cancel()

		// One background encode at a time (see prewarmGate): queued
		// slots wait behind the running encode. The 15-minute prewarm
		// tick and the 24h lookahead absorb the wait.
		if err := b.video.acquirePrewarmSlot(prewarmCtx); err != nil {
			log.Printf("Calendar: prewarming board video: %v", err)
			return
		}

		defer b.video.releasePrewarmSlot()

		if _, err := b.boardVideoURLForTimeline(prewarmCtx, req, true, nil); err != nil {
			log.Printf("Calendar: prewarming board video: %v", err)
		}
	}()

	return nil
}

func (b *BoardService) boardVideoURLForTimeline(
	ctx context.Context,
	req BoardRenderRequest,
	background bool,
	claim *videoEncodeClaim,
) (string, error) {
	state, err := b.loadRenderState(req.Timeline)
	if err != nil {
		releaseClaim(claim)

		return "", err
	}

	plan, err := b.planVideoEncode(ctx, state, req)
	if err != nil {
		releaseClaim(claim)

		return "", err
	}

	if plan.cached {
		releaseClaim(claim)

		return plan.url, nil
	}

	if shouldBackOff(background, claim, plan.target) {
		return "", ErrVideoEncoding
	}

	return b.executeVideoEncode(ctx, plan, claim)
}

// shouldBackOff reports whether an unclaimed background encode must
// yield to an encode already writing the clip. A claim already holds
// the single-flight slot for its key, so the .tmp back-off only guards
// unclaimed background encodes.
func shouldBackOff(background bool, claim *videoEncodeClaim, target string) bool {
	if !background || claim != nil {
		return false
	}

	return encodeInFlight(target)
}

// executeVideoEncode runs the planned encode under the single-flight
// claim, reporting the outcome through the claim's done callback.
func (b *BoardService) executeVideoEncode(
	ctx context.Context,
	plan *videoEncodePlan,
	claim *videoEncodeClaim,
) (string, error) {
	encoder, done, err := b.claimEncoder(claim, plan.key)
	if err != nil {
		return "", err
	}

	render, renderErr := b.storyboardRender(ctx, plan)
	if renderErr != nil {
		done(true)

		return "", renderErr
	}

	encodeStart := time.Now()

	encodeErr := encoder.Encode(ctx, plan.clip, render, plan.target)
	done(encodeErr == nil)

	if encodeErr != nil {
		return "", fmt.Errorf("encoding board video %s: %w", plan.key, encodeErr)
	}

	logEncodeResult(plan, time.Since(encodeStart))

	return plan.url, nil
}

// claimEncoder resolves the encoder and the single-flight done callback
// for the key. A missing encoder releases the claim; a claim error does
// not — claimedEncoder already released any mismatched claim itself.
func (b *BoardService) claimEncoder(
	claim *videoEncodeClaim,
	key string,
) (StoryboardEncoder, func(success bool), error) {
	encoder, err := b.video.encoderInstance()
	if err != nil {
		releaseClaim(claim)

		return nil, nil, err
	}

	done, err := b.video.claimedEncoder(claim, key)
	if err != nil {
		return nil, nil, err
	}

	return encoder, done, nil
}

// logEncodeResult logs a successful encode's duration and shape.
func logEncodeResult(plan *videoEncodePlan, elapsed time.Duration) {
	log.Printf(
		"Calendar: encoded board video %s in %s (%d frames at %d fps)",
		plan.key,
		elapsed.Round(time.Millisecond),
		len(plan.clip.Frames),
		plan.clip.FPS,
	)
}

// videoEncodePlan is the resolved encode job for one video slot: the
// clip and its cache identity, the render clock base, whether the clip
// is already cached, and the inputs the frame render needs.
type videoEncodePlan struct {
	slot      BoardSlot
	clip      *StoryboardClip
	stepStart time.Time
	key       string
	target    string
	url       string
	cached    bool

	// renderer draws each frame; calendarID and preview select the day
	// content the frames show.
	renderer   BoardRenderer
	calendarID string
	preview    bool
}

// planVideoEncode resolves everything the encode needs short of running
// it: the video slot and its clock base, the storyboard clip, the day
// content resolution, and the cache key and target. Callers release any
// encode claim when this fails.
func (b *BoardService) planVideoEncode(
	ctx context.Context,
	state boardRenderState,
	req BoardRenderRequest,
) (*videoEncodePlan, error) {
	renderTime := req.RenderTime.Truncate(time.Second)
	sessionStart := req.SessionStart.Truncate(time.Minute)

	slot := state.timeline.At(sessionStart, renderTime)
	if slot.Kind != StepKindVideo {
		return nil, fmt.Errorf(
			"timeline slot %s at %s is not a video step",
			slot.Panel,
			renderTime.Format(time.RFC3339),
		)
	}

	// The clip's frames carry the step's own clock: frame N renders at the
	// step start plus N seconds, so the board clock ticks inside the video
	// and prewarmed clips stay truthful. The cache key includes the step
	// start so a clip encoded for one play time is never reused at another.
	stepStart := renderTime.Add(-state.timeline.StepElapsed(sessionStart, renderTime, slot))

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	clip, err := storyboardForSlot(slot, state.timeline.Duration(slot))
	if err != nil {
		return nil, err
	}

	if b.calendar == nil {
		return nil, fmt.Errorf("calendar service is not configured")
	}

	b.resolveVideoDayContent(ctx, req.CalendarID, stepStart, req.Preview)

	key, err := b.videoCacheKey(slot, clip, stepStart, req)
	if err != nil {
		return nil, err
	}

	target := filepath.Join(state.boardsRoot, "videos", key+".mp4")

	plan := &videoEncodePlan{
		slot:       slot,
		clip:       clip,
		stepStart:  stepStart,
		key:        key,
		target:     target,
		url:        videoURL(state.baseURL, key),
		renderer:   state.renderer,
		calendarID: req.CalendarID,
		preview:    req.Preview,
	}

	if _, err := os.Stat(target); err == nil {
		plan.cached = true
	}

	return plan, nil
}

// resolveVideoDayContent resolves the day content before the cache key
// is computed: the recording variant writes the day's draw so the key
// and the clip agree, while a preview resolves transiently and records
// nothing. An empty reference resolves no content. Failures are logged
// and never fail the encode.
func (b *BoardService) resolveVideoDayContent(
	ctx context.Context,
	calendarID string,
	stepStart time.Time,
	preview bool,
) {
	if preview {
		if _, err := b.calendar.DayContentTransient(calendarID, stepStart); err != nil {
			log.Printf("Calendar: resolving preview day content: %v", err)
		}
	} else if _, err := b.calendar.DayContent(ctx, calendarID, stepStart); err != nil {
		log.Printf("Calendar: resolving day content for video cache key: %v", err)
	}
}

// encodeInFlight reports whether a fresh .tmp file means another encode
// is writing the clip right now. An old .tmp is a corpse from a killed
// encode (container restart mid-write): re-encode rather than waiting
// forever for a writer that no longer exists — the new encode overwrites
// the corpse.
func encodeInFlight(target string) bool {
	info, err := os.Stat(target + ".tmp")

	return err == nil && time.Since(info.ModTime()) < videoTmpInFlightWindow
}

func videoURL(baseURL, key string) string {
	return fmt.Sprintf("%s/videos/%s.mp4", baseURL, key)
}

// videoCacheKeyForRequest resolves the cache key a render request would
// use, for tests and introspection. A preview request resolves the day
// content transiently, so computing the key records nothing.
func (b *BoardService) videoCacheKeyForRequest(
	ctx context.Context,
	req BoardRenderRequest,
) (string, error) {
	state, err := b.loadTimelineState(req.Timeline)
	if err != nil {
		return "", err
	}

	renderTime := req.RenderTime.Truncate(time.Second)
	sessionStart := req.SessionStart.Truncate(time.Minute)
	slot := state.timeline.At(sessionStart, renderTime)

	stepStart := renderTime.Add(-state.timeline.StepElapsed(sessionStart, renderTime, slot))

	b.resolveVideoDayContent(ctx, req.CalendarID, stepStart, req.Preview)

	clip, err := storyboardForSlot(slot, state.timeline.Duration(slot))
	if err != nil {
		return "", err
	}

	return b.videoCacheKey(slot, clip, stepStart, req)
}

// videoCacheKey identifies one clip: the step's start moment (the clip's
// frames carry that clock), the panel, the addressed calendar, and the
// content/theme/recipe inputs. A preview clip's key carries a preview
// marker, keeping workbench clips in their own namespace: an alarm
// cast's key never carries the marker, so a cast never reuses or plays
// a preview clip.
func (b *BoardService) videoCacheKey(
	slot BoardSlot,
	clip *StoryboardClip,
	stepStart time.Time,
	req BoardRenderRequest,
) (string, error) {
	date := stepStart.Format("2006-01-02")

	// The day content was resolved just before this key is computed —
	// recorded for the cast, transient for the preview — so the content
	// read reflects the clip.
	var content string

	if req.Preview {
		content = b.calendar.ContentKeyTransientFor(req.CalendarID, date)
	} else {
		content = b.calendar.ContentKeyFor(req.CalendarID, date)
	}

	grid := b.calendar.GridData(req.CalendarID, stepStart)
	theme := b.calendar.ThemeFor(stepStart)

	// The calendar is part of the key even when two calendars resolve
	// identical content: a clip encoded for one calendar is never reused
	// by another.
	summary := fmt.Sprintf(
		"%s|%s|%d|%d-%d-%d|%d|%02x%02x%02x|%d|%s|%s|%s|%d",
		slot.Panel.String(),
		req.CalendarID,
		clip.FPS,
		grid.Year,
		grid.Month,
		grid.Today,
		grid.Style,
		theme.Accent.R,
		theme.Accent.G,
		theme.Accent.B,
		theme.Style,
		calendar.NormaliserVersion,
		stepStart.Format(time.RFC3339),
		content,
		len(clip.Frames),
	)

	hash := fnv.New64a()
	hash.Write([]byte(summary))

	key := fmt.Sprintf(
		"%s-%s-%s",
		stepStart.Format("2006-01-02-150405"),
		slot.Panel,
		strconv.FormatUint(hash.Sum64(), 16),
	)

	if req.Preview {
		key = "preview-" + key
	}

	return key, nil
}

// storyboardRender builds per-frame CalendarViews from cached day data and
// renders them as PNGs. The step start is the clip's clock base: frame N
// renders at stepStart + N seconds so the board clock ticks inside the
// video and prewarmed clips show the times the step will actually play.
func (b *BoardService) storyboardRender(
	ctx context.Context,
	plan *videoEncodePlan,
) (func(FrameSpec) ([]byte, error), error) {
	frames := &storyboardFrames{
		renderer:  plan.renderer,
		panel:     plan.slot.Panel,
		stepStart: plan.stepStart,
		grid:      b.calendar.GridData(plan.calendarID, plan.stepStart),
		theme:     b.calendar.ThemeFor(plan.stepStart),
		day:       b.loadStoryboardDay(ctx, plan),
	}

	return func(spec FrameSpec) ([]byte, error) {
		return frames.render(ctx, spec)
	}, nil
}

// storyboardDay is the day content a storyboard's frames show: the
// day's image, title, and message.
type storyboardDay struct {
	image   image.Image
	title   string
	message string
}

// loadStoryboardDay resolves the day content the frames show. A preview
// resolves transiently and records nothing; a failure is logged and the
// frames render without day content.
func (b *BoardService) loadStoryboardDay(
	ctx context.Context,
	plan *videoEncodePlan,
) storyboardDay {
	var (
		content *calendar.DayContent
		err     error
	)

	if plan.preview {
		content, err = b.calendar.DayContentTransient(plan.calendarID, plan.stepStart)
	} else {
		content, err = b.calendar.DayContent(ctx, plan.calendarID, plan.stepStart)
	}

	if err != nil {
		log.Printf("Calendar: loading storyboard day content: %v", err)

		return storyboardDay{}
	}

	if content == nil {
		return storyboardDay{}
	}

	return storyboardDay{
		image:   content.Image,
		title:   content.Title,
		message: content.Message,
	}
}

// storyboardFrames renders one clip's frames from cached day data.
type storyboardFrames struct {
	renderer  BoardRenderer
	panel     display.Panel
	stepStart time.Time
	grid      *display.CalendarGrid
	theme     *display.CalendarTheme
	day       storyboardDay
}

// view builds the calendar view for one frame spec.
func (f *storyboardFrames) view(spec FrameSpec) (*display.CalendarView, error) {
	view := &display.CalendarView{Theme: f.theme, Phase: spec.Phase}

	switch spec.Scene {
	case display.CalendarSceneCountdownTick:
		view.Scene = spec.Scene
		view.Countdown = &display.CalendarCountdown{
			Grid:    *f.grid,
			Seconds: spec.Seconds,
		}
	case display.CalendarSceneFinalCount:
		view.Scene = spec.Scene
		view.Progress = spec.Progress
		view.Countdown = &display.CalendarCountdown{Seconds: spec.Seconds}
	case display.CalendarSceneDoorsFocus, display.CalendarSceneDoorsOpen:
		view.Scene = spec.Scene
		view.Progress = spec.Progress
		view.Reveal = &display.CalendarReveal{
			Grid:    *f.grid,
			Image:   f.day.image,
			Title:   f.day.title,
			Message: f.day.message,
		}
	case display.CalendarSceneSettle:
		view.Scene = spec.Scene
		view.Content = &display.CalendarContent{
			Image:   f.day.image,
			Title:   f.day.title,
			Message: f.day.message,
		}
	default:
		return nil, fmt.Errorf("unknown storyboard scene %d", spec.Scene)
	}

	return view, nil
}

// render draws one frame at its clip-elapsed clock.
func (f *storyboardFrames) render(
	ctx context.Context,
	spec FrameSpec,
) ([]byte, error) {
	view, err := f.view(spec)
	if err != nil {
		return nil, err
	}

	frameNow := f.stepStart.Add(time.Duration(spec.Phase * float64(time.Second)))

	return f.renderer.RenderBoard(ctx, frameNow, display.BoardView{
		Panel:    f.panel,
		Calendar: view,
	})
}
