package board

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
)

// The sweep covers every date in the calendar's range, drawing each
// date from the pool without repeats until the pool is exhausted.
func TestCalendarRandomSweepCoversRangeWithoutRepeats(t *testing.T) {
	service, db := contentCalendarService(t)

	var pool []string
	for day := 1; day <= 24; day++ {
		item := insertTestMedia(t, db, fmt.Sprintf("day-%02d.jpg", day), 320, 240)
		pool = append(pool, item.ID)
	}

	cal := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: pool})

	proposal, err := service.RandomAssignments(context.Background(), calendar.CalendarID(cal.ID))
	if err != nil {
		t.Fatalf("random sweep: %v", err)
	}

	if len(proposal) != 24 {
		t.Fatalf("proposal = %d entries, want exactly the 24 in-range dates", len(proposal))
	}

	drawn := map[string]string{}

	for day := 1; day <= 24; day++ {
		date := fmt.Sprintf("2025-12-%02d", day)

		mediaID, ok := proposal[calendar.CalendarDate(date)]
		if !ok {
			t.Fatalf("date %s is unproposed, want every in-range date covered", date)
		}

		if other, repeated := drawn[string(mediaID)]; repeated {
			t.Fatalf("media %s drawn twice: on %s and %s", mediaID, other, date)
		}

		drawn[string(mediaID)] = date
	}
}

// When the pool is smaller than the range, the sweep walks the range in
// date order and leaves the leftover dates unassigned; the sweep records
// nothing.
func TestCalendarRandomSweepLeavesDatesUnassignedWhenPoolExhausted(t *testing.T) {
	service, db := contentCalendarService(t)

	pool := make([]string, 0, 3)
	for _, name := range []string{"a.jpg", "b.jpg", "c.jpg"} {
		item := insertTestMedia(t, db, name, 320, 240)
		pool = append(pool, item.ID)
	}

	cal := createCalendar(t, db, calendarSpec{name: "Short Advent", start: "2025-12-01", end: "2025-12-05", pool: pool})

	proposal, err := service.RandomAssignments(context.Background(), calendar.CalendarID(cal.ID))
	if err != nil {
		t.Fatalf("random sweep: %v", err)
	}

	if len(proposal) != len(pool) {
		t.Fatalf("proposal = %d entries, want the pool's size %d", len(proposal), len(pool))
	}

	// The sweep fills the range in date order until the pool runs out.
	for _, date := range []string{"2025-12-01", "2025-12-02", "2025-12-03"} {
		if _, ok := proposal[calendar.CalendarDate(date)]; !ok {
			t.Fatalf("date %s is unproposed, want the range covered in order", date)
		}
	}

	for _, date := range []string{"2025-12-04", "2025-12-05"} {
		if _, ok := proposal[calendar.CalendarDate(date)]; ok {
			t.Fatalf(
				"date %s is proposed after the pool is exhausted; leftover dates must stay unassigned",
				date,
			)
		}
	}

	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), cal.ID)
	if err != nil {
		t.Fatalf("listing assignments: %v", err)
	}

	if len(assignments) != 0 {
		t.Fatalf("assignments = %+v, want none recorded by the sweep", assignments)
	}
}

// The sweep is seeded per call, so two proposals for the same calendar
// map the dates to different media.
func TestCalendarRandomSweepDiffersBetweenCalls(t *testing.T) {
	service, db := contentCalendarService(t)

	var pool []string
	for day := 1; day <= 24; day++ {
		item := insertTestMedia(t, db, fmt.Sprintf("day-%02d.jpg", day), 320, 240)
		pool = append(pool, item.ID)
	}

	cal := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: pool})

	first, err := service.RandomAssignments(context.Background(), calendar.CalendarID(cal.ID))
	if err != nil {
		t.Fatalf("first sweep: %v", err)
	}

	second, err := service.RandomAssignments(context.Background(), calendar.CalendarID(cal.ID))
	if err != nil {
		t.Fatalf("second sweep: %v", err)
	}

	differed := false
	for date, mediaID := range first {
		if second[date] != mediaID {
			differed = true
			break
		}
	}

	if !differed {
		t.Fatal("two sweeps produced identical mappings; the sweep must be seeded per call")
	}
}

// An unknown calendar reference answers the repository's not-found error
// so the proposal endpoint can answer 404.
func TestCalendarRandomSweepUnknownCalendar(t *testing.T) {
	service, _ := contentCalendarService(t)

	_, err := service.RandomAssignments(context.Background(), "no-such-id")
	if err == nil {
		t.Fatal("expected an error for an unknown calendar reference")
	}

	if !errors.Is(err, calendar.ErrNotFound) {
		t.Fatalf("error = %v, want the calendar-not-found error", err)
	}
}
