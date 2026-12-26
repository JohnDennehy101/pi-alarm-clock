package scheduler

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

// fakeClock is a manually-advanced clock for deterministic scheduler tests.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(t time.Time) *fakeClock {
	return &fakeClock{now: t}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func (c *fakeClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

// fakeAlarmProvider returns a fixed set of alarms.
type fakeAlarmProvider struct {
	alarms []alarm.Alarm
	err    error
}

func (p *fakeAlarmProvider) List(ctx context.Context) ([]alarm.Alarm, error) {
	return p.alarms, p.err
}

// recordingExecutor records which legs fired for which alarms.
type recordingExecutor struct {
	mu            sync.Mutex
	audioFired    []string
	lightingFired []string
	plugsFired    []string
	boardFired    []string
}

func (e *recordingExecutor) StartAudio(ctx context.Context, a alarm.Alarm) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.audioFired = append(e.audioFired, a.ID)
	return nil
}

func (e *recordingExecutor) StartLighting(ctx context.Context, a alarm.Alarm) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.lightingFired = append(e.lightingFired, a.ID)
	return nil
}

func (e *recordingExecutor) StartPlugControl(ctx context.Context, a alarm.Alarm) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.plugsFired = append(e.plugsFired, a.ID)
	return nil
}

func (e *recordingExecutor) StartBoardDisplay(ctx context.Context, a alarm.Alarm) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.boardFired = append(e.boardFired, a.ID)
	return nil
}

func (e *recordingExecutor) counts() (audio, lighting, plugs, board int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.audioFired), len(e.lightingFired), len(e.plugsFired), len(e.boardFired)
}

// runCheck invokes the scheduler's check once with fresh dedup maps.
func runCheck(s *Scheduler) {
	s.check(
		context.Background(),
		make(map[string]string),
		make(map[string]string),
		make(map[string]string),
		make(map[string]string),
	)
}

// runCheckWithMaps invokes check with the caller's dedup maps, so a test
// can verify deduplication across successive checks.
func runCheckWithMaps(
	s *Scheduler,
	audio, lighting, plugs, image map[string]string,
) {
	s.check(context.Background(), audio, lighting, plugs, image)
}

func TestSchedulerCheckFiresAudioAtOccurrence(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 on Wednesday; now is exactly 07:00 Wednesday.
	now := time.Date(2024, 6, 5, 7, 0, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Sonos:   alarm.SonosSettings{Enabled: true},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	audio, _, _, _ := executor.counts()
	if audio != 1 {
		t.Errorf("audio fired = %d, want 1", audio)
	}
}

func TestSchedulerCheckFiresAudioWithStartOffset(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 with a 5-minute start offset; now is 06:55.
	now := time.Date(2024, 6, 5, 6, 55, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Sonos: alarm.SonosSettings{
				Enabled:            true,
				StartOffsetMinutes: 5,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	audio, _, _, _ := executor.counts()
	if audio != 1 {
		t.Errorf("audio fired = %d, want 1 (start offset reached)", audio)
	}
}

func TestSchedulerCheckDoesNotFireAudioBeforeOffset(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 with a 5-minute start offset; now is 06:54.
	now := time.Date(2024, 6, 5, 6, 54, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Sonos: alarm.SonosSettings{
				Enabled:            true,
				StartOffsetMinutes: 5,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	audio, _, _, _ := executor.counts()
	if audio != 0 {
		t.Errorf("audio fired = %d, want 0 (before start offset)", audio)
	}
}

func TestSchedulerCheckFiresOverdueAudioWithinWindow(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 with a 5-minute start offset; now is 06:58 — the
	// audio start (06:55) is overdue but the occurrence (07:00) hasn't
	// passed, so it still fires.
	now := time.Date(2024, 6, 5, 6, 58, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Sonos: alarm.SonosSettings{
				Enabled:            true,
				StartOffsetMinutes: 5,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	audio, _, _, _ := executor.counts()
	if audio != 1 {
		t.Errorf("audio fired = %d, want 1 (overdue but within window)", audio)
	}
}

func TestSchedulerCheckDoesNotFireAudioAfterOccurrence(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00; now is 07:01 — the occurrence has passed.
	now := time.Date(2024, 6, 5, 7, 1, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Sonos:   alarm.SonosSettings{Enabled: true},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	audio, _, _, _ := executor.counts()
	if audio != 0 {
		t.Errorf("audio fired = %d, want 0 (occurrence passed)", audio)
	}
}

func TestSchedulerCheckFiresLightingWithStartOffset(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 with Hue start offset 10; now is 06:50.
	now := time.Date(2024, 6, 5, 6, 50, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Hue: alarm.HueSettings{
				Enabled:            true,
				StartOffsetMinutes: 10,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	_, lighting, _, _ := executor.counts()
	if lighting != 1 {
		t.Errorf("lighting fired = %d, want 1", lighting)
	}
}

func TestSchedulerCheckFiresLightingOverdueBeforeOccurrence(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 with Hue start offset 10; now is 06:55 — lighting
	// start (06:50) is overdue but occurrence (07:00) hasn't passed.
	now := time.Date(2024, 6, 5, 6, 55, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Hue: alarm.HueSettings{
				Enabled:            true,
				StartOffsetMinutes: 10,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	_, lighting, _, _ := executor.counts()
	if lighting != 1 {
		t.Errorf("lighting fired = %d, want 1 (overdue but before occurrence)", lighting)
	}
}

func TestSchedulerCheckDoesNotFireLightingAfterOccurrence(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 with Hue start offset 10; now is 07:00 — the
	// occurrence has arrived, so the lighting window has closed.
	now := time.Date(2024, 6, 5, 7, 0, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Hue: alarm.HueSettings{
				Enabled:            true,
				StartOffsetMinutes: 10,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	_, lighting, _, _ := executor.counts()
	if lighting != 0 {
		t.Errorf("lighting fired = %d, want 0 (at occurrence, window closed)", lighting)
	}
}

func TestSchedulerCheckFiresPlugsExactlyAtOccurrence(t *testing.T) {
	loc := testLocation()
	now := time.Date(2024, 6, 5, 7, 0, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Kasa:    alarm.KasaSettings{Enabled: true, PlugIDs: []string{"plug-1"}},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	_, _, plugs, _ := executor.counts()
	if plugs != 1 {
		t.Errorf("plugs fired = %d, want 1", plugs)
	}
}

func TestSchedulerCheckDoesNotFirePlugsBeforeOccurrence(t *testing.T) {
	loc := testLocation()
	// Plugs have no start offset — they fire exactly at the occurrence.
	now := time.Date(2024, 6, 5, 6, 59, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Kasa:    alarm.KasaSettings{Enabled: true, PlugIDs: []string{"plug-1"}},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	_, _, plugs, _ := executor.counts()
	if plugs != 0 {
		t.Errorf("plugs fired = %d, want 0 (before occurrence)", plugs)
	}
}

func TestSchedulerCheckFiresBoardWithinDisplayGrace(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 with display offset 0; now is 07:03 — within the
	// 5-minute cast display grace.
	now := time.Date(2024, 6, 5, 7, 3, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Chromecast: alarm.ChromecastSettings{
				Enabled: true,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	_, _, _, board := executor.counts()
	if board != 1 {
		t.Errorf("board fired = %d, want 1 (within display grace)", board)
	}
}

func TestSchedulerCheckDoesNotFireBoardAfterDisplayGrace(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 with display offset 0; now is 07:06 — past the
	// 5-minute cast display grace.
	now := time.Date(2024, 6, 5, 7, 6, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Chromecast: alarm.ChromecastSettings{
				Enabled: true,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	_, _, _, board := executor.counts()
	if board != 0 {
		t.Errorf("board fired = %d, want 0 (past display grace)", board)
	}
}

func TestSchedulerCheckFiresBoardWithDisplayOffset(t *testing.T) {
	loc := testLocation()
	// Alarm at 07:00 with display offset 5; now is 07:05.
	now := time.Date(2024, 6, 5, 7, 5, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Chromecast: alarm.ChromecastSettings{
				Enabled:              true,
				DisplayOffsetMinutes: 5,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	_, _, _, board := executor.counts()
	if board != 1 {
		t.Errorf("board fired = %d, want 1 (at display offset)", board)
	}
}

func TestSchedulerCheckDeduplicatesAcrossChecks(t *testing.T) {
	loc := testLocation()
	now := time.Date(2024, 6, 5, 7, 0, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Sonos:   alarm.SonosSettings{Enabled: true},
			Hue:     alarm.HueSettings{Enabled: true},
			Kasa:    alarm.KasaSettings{Enabled: true, PlugIDs: []string{"p1"}},
			Chromecast: alarm.ChromecastSettings{
				Enabled: true,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)

	audioFired := make(map[string]string)
	lightingFired := make(map[string]string)
	plugsFired := make(map[string]string)
	imageFired := make(map[string]string)

	// First check fires all four legs.
	runCheckWithMaps(s, audioFired, lightingFired, plugsFired, imageFired)

	// Second check at the same time must not re-fire.
	runCheckWithMaps(s, audioFired, lightingFired, plugsFired, imageFired)

	audio, lighting, plugs, board := executor.counts()
	if audio != 1 || lighting != 1 || plugs != 1 || board != 1 {
		t.Errorf(
			"counts = audio:%d lighting:%d plugs:%d board:%d, want all 1 (deduplicated)",
			audio, lighting, plugs, board,
		)
	}
}

func TestSchedulerCheckDisabledAlarmNeverFires(t *testing.T) {
	loc := testLocation()
	now := time.Date(2024, 6, 5, 7, 0, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: false,
			Time:    "07:00",
			Days:    []alarm.Weekday{alarm.Wednesday},
			Sonos:   alarm.SonosSettings{Enabled: true},
			Hue:     alarm.HueSettings{Enabled: true},
			Kasa:    alarm.KasaSettings{Enabled: true},
			Chromecast: alarm.ChromecastSettings{
				Enabled: true,
			},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	audio, lighting, plugs, board := executor.counts()
	if audio != 0 || lighting != 0 || plugs != 0 || board != 0 {
		t.Errorf(
			"counts = audio:%d lighting:%d plugs:%d board:%d, want all 0 (disabled)",
			audio, lighting, plugs, board,
		)
	}
}

func TestSchedulerCheckProviderErrorFiresNothing(t *testing.T) {
	loc := testLocation()
	now := time.Date(2024, 6, 5, 7, 0, 0, 0, loc)

	provider := &fakeAlarmProvider{err: context.DeadlineExceeded}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	audio, lighting, plugs, board := executor.counts()
	if audio != 0 || lighting != 0 || plugs != 0 || board != 0 {
		t.Errorf("counts = %d/%d/%d/%d, want all 0 on provider error",
			audio, lighting, plugs, board)
	}
}

func TestSchedulerCheckOneOffDateAlarm(t *testing.T) {
	loc := testLocation()
	// One-off alarm for 2024-06-05 at 07:00; now is exactly 07:00.
	date := time.Date(2024, 6, 5, 0, 0, 0, 0, loc)
	now := time.Date(2024, 6, 5, 7, 0, 0, 0, loc)

	provider := &fakeAlarmProvider{alarms: []alarm.Alarm{
		{
			ID:      "alarm-1",
			Enabled: true,
			Time:    "07:00",
			Date:    &date,
			Sonos:   alarm.SonosSettings{Enabled: true},
		},
	}}

	executor := &recordingExecutor{}
	clock := newFakeClock(now)

	s := NewWithClock(provider, executor, loc, clock.Now)
	runCheck(s)

	audio, _, _, _ := executor.counts()
	if audio != 1 {
		t.Errorf("audio fired = %d, want 1 for one-off date alarm", audio)
	}
}
