package scheduler

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

func NextOccurrence(
	a alarm.Alarm,
	now time.Time,
	location *time.Location,
) (time.Time, bool) {
	if !a.Enabled || location == nil {
		return time.Time{}, false
	}

	parts := strings.Split(a.Time, ":")
	if len(parts) != 2 {
		return time.Time{}, false
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return time.Time{}, false
	}

	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		return time.Time{}, false
	}

	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return time.Time{}, false
	}

	now = now.In(location)

	if a.Date != nil {
		date := a.Date

		occurrence := time.Date(
			date.Year(),
			date.Month(),
			date.Day(),
			hour,
			minute,
			0,
			0,
			location,
		)

		if occurrence.Before(now) {
			return time.Time{}, false
		}

		return occurrence, true
	}

	weekdays := make(map[string]bool)

	for _, day := range a.Days {
		weekdays[strings.ToLower(string(day))] = true
	}

	for offset := 0; offset <= 7; offset++ {
		date := now.AddDate(0, 0, offset)

		occurrence := time.Date(
			date.Year(),
			date.Month(),
			date.Day(),
			hour,
			minute,
			0,
			0,
			location,
		)

		weekday := strings.ToLower(occurrence.Weekday().String())

		if !weekdays[weekday] {
			continue
		}

		if occurrence.Before(now) {
			continue
		}

		return occurrence, true
	}

	return time.Time{}, false
}

const checkInterval = 15 * time.Second

// castDisplayGrace bounds how late a Chromecast image can still be
// displayed (e.g. after an API restart) before it is skipped.
const castDisplayGrace = 5 * time.Minute

type AlarmProvider interface {
	List(ctx context.Context) ([]alarm.Alarm, error)
}

type AlarmExecutor interface {
	StartAudio(ctx context.Context, a alarm.Alarm) error
	StartLighting(ctx context.Context, a alarm.Alarm) error
	StartPlugControl(ctx context.Context, a alarm.Alarm) error
	StartBoardDisplay(ctx context.Context, a alarm.Alarm) error
}

type Scheduler struct {
	alarms   AlarmProvider
	executor AlarmExecutor
	location *time.Location
	now      func() time.Time
}

func New(
	alarms AlarmProvider,
	executor AlarmExecutor,
	location *time.Location,
) *Scheduler {
	return NewWithClock(alarms, executor, location, time.Now)
}

// NewWithClock constructs a Scheduler with an injectable clock, so tests
// can drive the due-window and deduplication logic deterministically.
func NewWithClock(
	alarms AlarmProvider,
	executor AlarmExecutor,
	location *time.Location,
	now func() time.Time,
) *Scheduler {
	if location == nil {
		location = time.Local
	}

	if now == nil {
		now = time.Now
	}

	return &Scheduler{
		alarms:   alarms,
		executor: executor,
		location: location,
		now:      now,
	}
}

func (s *Scheduler) Run(ctx context.Context) {
	if s.alarms == nil || s.executor == nil {
		log.Println("scheduler: alarm provider or executor is not configured")
		return
	}

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	audioFired := make(map[string]string)
	lightingFired := make(map[string]string)
	plugsFired := make(map[string]string)
	imageFired := make(map[string]string)

	s.check(ctx, audioFired, lightingFired, plugsFired, imageFired)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.check(ctx, audioFired, lightingFired, plugsFired, imageFired)
		}
	}
}

// fireLeg encapsulates one alarm output leg's due-window check,
// deduplication, and execution. The four firing paths (audio, lighting,
// plugs, image) previously duplicated this logic inline; each is now
// expressed as a fireLeg with its own fire time, deadline, and log
// messages.
type fireLeg struct {
	enabled       bool
	fireTime      time.Time
	deadline      time.Time
	fired         map[string]string
	alarmID       string
	occurrenceKey string
	overdueMsg    string // log format with one %q verb; empty means no overdue log
	errorMsg      string // log format with %q and %v verbs
	execute       func(ctx context.Context) error
}

// tryFire checks whether the leg is due in the current minute and has
// not already fired for this occurrence, then executes it.
func (l *fireLeg) tryFire(ctx context.Context, currentMinute time.Time) {
	if !l.enabled {
		return
	}

	due := !currentMinute.Before(l.fireTime) && currentMinute.Before(l.deadline)
	if !due {
		return
	}

	if l.fired[l.alarmID] == l.occurrenceKey {
		return
	}

	l.fired[l.alarmID] = l.occurrenceKey

	if l.overdueMsg != "" && l.fireTime.Before(currentMinute) {
		log.Printf(l.overdueMsg, l.alarmID)
	}

	if err := l.execute(ctx); err != nil {
		log.Printf(l.errorMsg, l.alarmID, err)
	}
}

func (s *Scheduler) check(
	ctx context.Context,
	audioFired map[string]string,
	lightingFired map[string]string,
	plugsFired map[string]string,
	imageFired map[string]string,
) {
	alarms, err := s.alarms.List(ctx)
	if err != nil {
		log.Printf("scheduler: failed to retrieve alarms: %v", err)
		return
	}

	now := s.now().In(s.location)
	currentMinute := now.Truncate(time.Minute)

	base := currentMinute.Add(-alarm.MaxStartOffsetMinutes * time.Minute)

	for _, a := range alarms {
		occurrence, ok := NextOccurrence(a, base, s.location)
		if !ok {
			continue
		}

		occurrenceKey := occurrence.Format("2006-01-02")

		// preOccurrenceDeadline returns the due-window deadline for legs
		// that fire before the occurrence (audio, lighting). When the
		// start offset is zero the fire time equals the occurrence, so
		// the deadline extends one minute past it to include the
		// occurrence minute itself — matching the original exact-match
		// semantics. With a non-zero offset the window closes at the
		// occurrence.
		preOccurrenceDeadline := func(fireTime time.Time) time.Time {
			if d := fireTime.Add(time.Minute); d.After(occurrence) {
				return d
			}
			return occurrence
		}

		lightingFireTime := occurrence.Add(-time.Duration(a.Hue.StartOffsetMinutes) * time.Minute)
		audioFireTime := occurrence.Add(-time.Duration(a.Sonos.StartOffsetMinutes) * time.Minute)
		imageFireTime := occurrence.Add(time.Duration(a.Chromecast.DisplayOffsetMinutes) * time.Minute)

		legs := []fireLeg{
			{
				enabled:       a.Hue.Enabled,
				fireTime:      lightingFireTime,
				deadline:      preOccurrenceDeadline(lightingFireTime),
				fired:         lightingFired,
				alarmID:       a.ID,
				occurrenceKey: occurrenceKey,
				overdueMsg:    "scheduler: lighting start for alarm %q is overdue, starting now",
				errorMsg:      "scheduler: failed to start lighting for alarm %q: %v",
				execute: func(ctx context.Context) error {
					return s.executor.StartLighting(ctx, a)
				},
			},
			{
				enabled:       a.Kasa.Enabled,
				fireTime:      occurrence,
				deadline:      occurrence.Add(time.Minute),
				fired:         plugsFired,
				alarmID:       a.ID,
				occurrenceKey: occurrenceKey,
				errorMsg:      "scheduler: failed to start plug control for alarm %q: %v",
				execute: func(ctx context.Context) error {
					return s.executor.StartPlugControl(ctx, a)
				},
			},
			{
				enabled:       a.Chromecast.Enabled,
				fireTime:      imageFireTime,
				deadline:      imageFireTime.Add(castDisplayGrace),
				fired:         imageFired,
				alarmID:       a.ID,
				occurrenceKey: occurrenceKey,
				overdueMsg:    "scheduler: image display for alarm %q is overdue, starting now",
				errorMsg:      "scheduler: failed to start image display for alarm %q: %v",
				execute: func(ctx context.Context) error {
					return s.executor.StartBoardDisplay(ctx, a)
				},
			},
			{
				enabled:       a.Sonos.Enabled,
				fireTime:      audioFireTime,
				deadline:      preOccurrenceDeadline(audioFireTime),
				fired:         audioFired,
				alarmID:       a.ID,
				occurrenceKey: occurrenceKey,
				overdueMsg:    "scheduler: audio start for alarm %q is overdue, starting now",
				errorMsg:      "scheduler: failed to start audio for alarm %q: %v",
				execute: func(ctx context.Context) error {
					return s.executor.StartAudio(ctx, a)
				},
			},
		}

		for i := range legs {
			legs[i].tryFire(ctx, currentMinute)
		}
	}
}
