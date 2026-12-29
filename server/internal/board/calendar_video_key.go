package board

import (
	"context"
	"fmt"
	"hash/fnv"
	"strconv"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
)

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

	return b.videoCacheKey(ctx, slot, clip, stepStart, req)
}

// videoCacheKey identifies one clip: the step's start moment (the clip's
// frames carry that clock), the panel, the addressed calendar, and the
// content/theme/recipe inputs. A preview clip's key carries a preview
// marker, keeping workbench clips in their own namespace: an alarm
// cast's key never carries the marker, so a cast never reuses or plays
// a preview clip.
func (b *BoardService) videoCacheKey(
	ctx context.Context,
	slot BoardSlot,
	clip *StoryboardClip,
	stepStart time.Time,
	req BoardRenderRequest,
) (string, error) {
	date := calendar.CalendarDate(stepStart.Format("2006-01-02"))

	// The day content was resolved just before this key is computed —
	// recorded for the cast, transient for the preview — so the content
	// read reflects the clip.
	var content string

	if req.Preview {
		content = b.calendar.ContentKeyTransientFor(ctx, req.CalendarID, date)
	} else {
		content = b.calendar.ContentKeyFor(ctx, req.CalendarID, date)
	}

	grid := b.calendar.GridData(ctx, req.CalendarID, stepStart)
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
	// fnv.Hash.Write always returns a nil error.
	_, _ = hash.Write([]byte(summary))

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
