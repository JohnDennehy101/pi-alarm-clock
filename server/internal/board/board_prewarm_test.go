package board

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

type fakeAlarmLister struct {
	alarms []alarm.Alarm
}

func (f *fakeAlarmLister) List(ctx context.Context) ([]alarm.Alarm, error) {
	return f.alarms, nil
}

func waitForInvocations(t *testing.T, encoder *fakeStoryboardEncoder, want int) {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		if encoder.invocations() >= want {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("encodes = %d after 3s, want %d", encoder.invocations(), want)
}

// adventPrewarmRequest builds the prewarm request most tests share: an
// advent-intro session at sessionStart, optionally addressing a
// calendar.
func adventPrewarmRequest(sessionStart time.Time, calendarID string) PrewarmRequest {
	return PrewarmRequest{
		SessionStart: sessionStart,
		Intro:        "advent-intro",
		CalendarID:   calendar.CalendarID(calendarID),
	}
}

// contentVideoBoardService builds a board service whose calendar service
// resolves content from a fresh database holding a one-item calendar,
// so a test can observe the calendar a cast or prewarm addressed
// through the assignments it records.
func contentVideoBoardService(
	t *testing.T,
) (*BoardService, *database.Database, database.MediaItem, database.Calendar) {
	t.Helper()

	service, db := contentCalendarService(t)

	item := insertTestMedia(t, db, "a.jpg", 320, 240)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2026-12-01", end: "2026-12-24", pool: []string{item.ID}})

	board := NewBoardService(
		t.TempDir(),
		nil,
		nil,
		BoardTimelineConfig{Timeline: &Timeline{}},
	)

	renderer, err := display.NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}

	board.Configure(renderer, "http://boards.local/display/boards")
	board.SetCalendar(service)
	board.video.encoder = &fakeStoryboardEncoder{}

	return board, db, item, calendar
}

func TestPrewarmAlarmBoardCarriesCalendarReference(t *testing.T) {
	board, db, item, calendar := contentVideoBoardService(t)

	sessionStart := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	board.PrewarmAlarmBoard(
		context.Background(),
		adventPrewarmRequest(sessionStart, calendar.ID),
	)

	encoder := board.video.encoder.(*fakeStoryboardEncoder)

	waitForInvocations(t, encoder, 2)

	// The warm clip renders the addressed calendar, so its recording
	// draw leaves the session's date in the calendar's ledger.
	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), calendar.ID)
	if err != nil {
		t.Fatalf("listing assignments: %v", err)
	}

	if len(assignments) != 1 ||
		assignments[0].Date != "2026-12-14" ||
		assignments[0].MediaID != item.ID {
		t.Fatalf(
			"assignments = %+v, want the session date drawn from %s",
			assignments,
			item.ID,
		)
	}
}

func TestPrewarmAlarmBoardWithoutCalendarRecordsNothing(t *testing.T) {
	board, db, _, calendar := contentVideoBoardService(t)

	board.PrewarmAlarmBoard(
		context.Background(),
		adventPrewarmRequest(time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC), ""),
	)

	waitForInvocations(t, board.video.encoder.(*fakeStoryboardEncoder), 2)

	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), calendar.ID)
	if err != nil {
		t.Fatalf("listing assignments: %v", err)
	}

	if len(assignments) != 0 {
		t.Fatalf("assignments = %+v, want none without a calendar reference", assignments)
	}
}

func TestPrewarmAlarmBoardEncodesCeremonyClips(t *testing.T) {
	board, _ := videoBoardService(t)

	sessionStart := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)

	board.PrewarmAlarmBoard(
		context.Background(),
		adventPrewarmRequest(sessionStart, ""),
	)

	encoder := board.video.encoder.(*fakeStoryboardEncoder)

	// The advent-intro ceremony has two video steps: the countdown and the
	// reveal clips.
	waitForInvocations(t, encoder, 2)

	// A second prewarm of the same session hits the cache.
	board.PrewarmAlarmBoard(context.Background(), adventPrewarmRequest(sessionStart, ""))

	time.Sleep(100 * time.Millisecond)

	if encoder.invocations() != 2 {
		t.Fatalf("encodes after cache hit = %d, want 2", encoder.invocations())
	}
}

func TestPrewarmAlarmBoardSkipsWhenVideoUnavailable(t *testing.T) {
	board, _ := videoBoardService(t)

	board.video.mu.Lock()
	board.video.unavailable = true
	board.video.mu.Unlock()

	board.PrewarmAlarmBoard(
		context.Background(),
		adventPrewarmRequest(time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC), ""),
	)

	encoder := board.video.encoder.(*fakeStoryboardEncoder)

	time.Sleep(100 * time.Millisecond)

	if encoder.invocations() != 0 {
		t.Fatalf("encodes = %d, want 0 with video unavailable", encoder.invocations())
	}
}

func TestBoardPrewarmerPrewarmsUpcomingAlarm(t *testing.T) {
	board, db, item, calendar := contentVideoBoardService(t)

	lister := &fakeAlarmLister{alarms: []alarm.Alarm{{
		ID:      "advent-morning",
		Name:    "Advent morning",
		Time:    "07:00",
		Enabled: true,
		Days: []alarm.Weekday{
			alarm.Monday,
			alarm.Tuesday,
			alarm.Wednesday,
			alarm.Thursday,
			alarm.Friday,
			alarm.Saturday,
			alarm.Sunday,
		},
		Chromecast: alarm.ChromecastSettings{
			Enabled:    true,
			BoardIntro: "advent-intro",
			CalendarID: calendar.ID,
		},
	}}}

	prewarmer := NewBoardPrewarmer(lister, board, time.UTC)

	// 06:00 on the session day: the 07:00 alarm is inside the lookahead
	// window and must be prewarmed for its exact session start.
	now := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)

	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()
		prewarmer.prewarm(context.Background(), now)
	}()

	encoder := board.video.encoder.(*fakeStoryboardEncoder)

	waitForInvocations(t, encoder, 2)

	// Tomorrow's 07:00 session is outside the 24h horizon from 06:00, so
	// exactly one session's clips were encoded.
	time.Sleep(100 * time.Millisecond)

	if encoder.invocations() != 2 {
		t.Fatalf("encodes = %d, want 2 (one session, no lookahead overflow)", encoder.invocations())
	}

	// The prewarmer hands the alarm's stored calendar reference to the
	// warm clip, so the alarm's ledger carries the session's draw.
	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), calendar.ID)
	if err != nil {
		t.Fatalf("listing assignments: %v", err)
	}

	if len(assignments) != 1 ||
		assignments[0].Date != "2026-12-14" ||
		assignments[0].MediaID != item.ID {
		t.Fatalf(
			"assignments = %+v, want the session date drawn from %s",
			assignments,
			item.ID,
		)
	}
}

func TestAdventIntroPresetContainsCeremony(t *testing.T) {
	catalog := DefaultTimelineCatalog()

	timeline, err := catalog.ResolveForCast("default", "advent-intro", nil)
	if err != nil {
		t.Fatalf("resolving advent-intro: %v", err)
	}

	if len(timeline.Intro) != 3 {
		t.Fatalf("intro steps = %d, want 3", len(timeline.Intro))
	}

	want := []display.Panel{
		display.PanelCalendarCountdown,
		display.PanelCalendarReveal,
		display.PanelCalendarContent,
	}

	for i, panel := range want {
		if timeline.Intro[i].Panel != panel {
			t.Errorf("intro step %d = %s, want %s", i, timeline.Intro[i].Panel, panel)
		}
	}

	if timeline.Intro[0].Kind != StepKindVideo || timeline.Intro[1].Kind != StepKindVideo {
		t.Error("advent-intro countdown/reveal steps are not video steps")
	}
}
