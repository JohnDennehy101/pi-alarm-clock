package board

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
)

// videoTmpInFlightWindow bounds how recent a clip's .tmp file may be to
// count as an encode in progress; anything older is a corpse from a
// killed encode and gets overwritten by a fresh attempt.
const videoTmpInFlightWindow = 10 * time.Minute

// prewarmEncodeTimeout bounds one background encode - prewarm or
// workbench render, including the wait for the prewarm gate - so a hung
// encode cannot block the queue forever. Generous versus the slowest
// clip (minutes on the Pi) but short enough to reclaim the gate well
// inside the prewarm tick interval.
const prewarmEncodeTimeout = 30 * time.Minute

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
	calendarID calendar.CalendarID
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
		return nil, errors.New("calendar service is not configured")
	}

	b.resolveVideoDayContent(ctx, req.CalendarID, stepStart, req.Preview)

	key, err := b.videoCacheKey(ctx, slot, clip, stepStart, req)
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
	calendarID calendar.CalendarID,
	stepStart time.Time,
	preview bool,
) {
	if preview {
		if _, err := b.calendar.DayContentTransient(ctx, calendarID, stepStart); err != nil {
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
