package board

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/scheduler"
)

const (
	// boardPrewarmInterval is how often the prewarmer looks for upcoming
	// alarm board sessions. Warm ticks are no-ops (cache hits), so a short
	// interval is cheap.
	boardPrewarmInterval = 15 * time.Minute

	// boardPrewarmLookahead is how far ahead alarm board sessions are
	// prewarmed. Clips are keyed by their step start, so a morning alarm is
	// encoded with the correct in-clip clock as early as the previous
	// midnight. The clip retention (24h) is never hit before use because
	// the prewarm always happens less than a day ahead.
	boardPrewarmLookahead = 24 * time.Hour
)

type alarmLister interface {
	List(ctx context.Context) ([]alarm.Alarm, error)
}

type BoardPrewarmer struct {
	alarms   alarmLister
	board    *BoardService
	location *time.Location
}

func NewBoardPrewarmer(
	alarms alarmLister,
	board *BoardService,
	location *time.Location,
) *BoardPrewarmer {
	if location == nil {
		location = time.Local
	}

	return &BoardPrewarmer{alarms: alarms, board: board, location: location}
}

func (p *BoardPrewarmer) Run(ctx context.Context) {
	p.prewarmOnce(ctx)

	ticker := time.NewTicker(boardPrewarmInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.prewarmOnce(ctx)
		}
	}
}

func (p *BoardPrewarmer) prewarmOnce(ctx context.Context) {
	p.prewarm(ctx, time.Now())
}

func (p *BoardPrewarmer) prewarm(ctx context.Context, now time.Time) {
	alarms, err := p.alarms.List(ctx)
	if err != nil {
		log.Printf("Board prewarm: listing alarms: %v", err)

		return
	}

	horizon := now.Add(boardPrewarmLookahead)

	for _, a := range alarms {
		p.prewarmAlarm(ctx, a, now, horizon)
	}
}

// prewarmAlarm warms every board session one alarm produces within the
// lookahead horizon. Disabled alarms and alarms without a Chromecast
// board produce nothing.
func (p *BoardPrewarmer) prewarmAlarm(
	ctx context.Context,
	a alarm.Alarm,
	now time.Time,
	horizon time.Time,
) {
	if !a.Enabled || !a.Chromecast.Enabled {
		return
	}

	occurrence, ok := scheduler.NextOccurrence(a, now, p.location)
	if !ok {
		return
	}

	p.prewarmOccurrences(ctx, a, occurrence, horizon)
}

// prewarmOccurrences warms the session start derived from occurrence
// and each of its successors, until a session start reaches the
// horizon or the alarm has no further occurrence.
func (p *BoardPrewarmer) prewarmOccurrences(
	ctx context.Context,
	a alarm.Alarm,
	occurrence time.Time,
	horizon time.Time,
) {
	for {
		sessionStart := occurrence.Add(
			time.Duration(a.Chromecast.DisplayOffsetMinutes) * time.Minute,
		).Truncate(time.Minute)

		if !sessionStart.Before(horizon) {
			return
		}

		p.board.PrewarmAlarmBoard(ctx, PrewarmRequest{
			SessionStart:  sessionStart,
			Preset:        a.Chromecast.BoardTimelinePreset,
			Order:         a.Chromecast.BoardTimeline,
			Intro:         a.Chromecast.BoardIntro,
			IntroDuration: boardIntroDuration(a.Chromecast),
			CalendarID:    calendar.CalendarID(a.Chromecast.CalendarID),
		})

		next, ok := scheduler.NextOccurrence(
			a,
			occurrence.Add(time.Minute),
			p.location,
		)
		if !ok {
			return
		}

		occurrence = next
	}
}

// PrewarmRequest describes one alarm board session to warm: when the
// session starts, the board selection (a preset reference or a custom
// order expression), the intro, and the calendar the session renders.
type PrewarmRequest struct {
	SessionStart  time.Time
	Preset        string
	Order         string
	Intro         string
	IntroDuration *time.Duration
	CalendarID    calendar.CalendarID
}

// PrewarmAlarmBoard warms one upcoming alarm board session. The
// request's calendar reference is carried into the warm clip so it
// matches the render the alarm's cast will produce.
func (b *BoardService) PrewarmAlarmBoard(
	ctx context.Context,
	req PrewarmRequest,
) {
	if !b.VideoEnabled() {
		return
	}

	timeline, err := b.resolveAlarmTimeline(ctx, req)
	if err != nil {
		log.Printf(
			"Board prewarm: board preset %q, timeline %q + intro %q invalid: %v",
			req.Preset,
			req.Order,
			req.Intro,
			err,
		)

		withoutIntro := req
		withoutIntro.Intro = ""
		withoutIntro.IntroDuration = nil

		if timeline, err = b.resolveAlarmTimeline(ctx, withoutIntro); err != nil {
			if timeline, err = b.resolveAlarmTimeline(ctx, PrewarmRequest{}); err != nil {
				return
			}
		}
	}

	b.prewarmTimelineCycle(ctx, req.SessionStart, timeline, req.CalendarID)
}

// resolveAlarmTimeline resolves an alarm's board selection: a preset
// reference resolves through the preset store; without one, the order
// expression resolves as before.
func (b *BoardService) resolveAlarmTimeline(
	ctx context.Context,
	req PrewarmRequest,
) (*Timeline, error) {
	if strings.TrimSpace(req.Preset) != "" {
		return b.ResolvePresetTimelineForCast(ctx, req.Preset, req.Intro, req.IntroDuration)
	}

	return b.ResolveTimelineForCast(req.Order, req.Intro, req.IntroDuration)
}

func (b *BoardService) prewarmTimelineCycle(
	ctx context.Context,
	start time.Time,
	timeline *Timeline,
	calendarID calendar.CalendarID,
) {
	PrewarmVideoSlots(ctx, b, VideoCycle{
		SessionStart: start,
		Timeline:     timeline,
		CalendarID:   calendarID,
	}, func(panel display.Panel, err error) {
		log.Printf("Board prewarm: prewarming %s: %v", panel, err)
	})
}

// VideoCycle describes one timeline cycle to walk for video
// prewarming: the session start, the timeline, and the calendar the
// session renders.
type VideoCycle struct {
	SessionStart time.Time
	Timeline     *Timeline
	CalendarID   calendar.CalendarID
}

// PrewarmVideoSlots walks one full timeline cycle and kicks off a
// background encode for each distinct video panel. errLog receives
// prewarm failures so callers keep their exact log wording.
func PrewarmVideoSlots(
	ctx context.Context,
	provider BoardProvider,
	cycle VideoCycle,
	errLog func(panel display.Panel, err error),
) {
	if cycle.Timeline == nil {
		return
	}

	span := cycle.Timeline.IntroTotal() + cycle.Timeline.Total()
	if span <= 0 {
		return
	}

	seen := map[display.Panel]bool{}
	now := cycle.SessionStart

	for now.Before(cycle.SessionStart.Add(span)) {
		slot := cycle.Timeline.At(cycle.SessionStart, now)

		if slot.Kind == StepKindVideo && !seen[slot.Panel] {
			seen[slot.Panel] = true

			if err := provider.PrewarmVideoForTimeline(ctx, BoardRenderRequest{
				SessionStart: cycle.SessionStart,
				RenderTime:   now,
				Timeline:     cycle.Timeline,
				CalendarID:   cycle.CalendarID,
			}); err != nil {
				errLog(slot.Panel, err)
			}
		}

		boundary := cycle.Timeline.NextBoundary(cycle.SessionStart, now)
		if !boundary.After(now) {
			return
		}

		now = boundary
	}
}

func (b *BoardService) VideoEnabled() bool {
	return b.video.enabled()
}

func (v *videoStore) enabled() bool {
	v.mu.Lock()
	defer v.mu.Unlock()

	// Materialise the encoder on demand: a fresh process starts with a
	// nil encoder, and without this probe the prewarmer's VideoEnabled
	// check reports false on every tick - silently - until a cast path
	// happens to probe first. Overnight board clips then never warm and
	// the alarm session encodes them live, far too late for its intro.
	if v.encoder == nil {
		v.encoder = newStoryboardEncoder()
	}

	if v.encoder == nil {
		v.probeFailedOnce.Do(func() {
			log.Printf(
				"Calendar: %s not found in PATH; board videos disabled, frames keyframes only",
				ffmpegBinary,
			)
		})
	}

	return v.encoder != nil && !v.unavailable
}
