package database

import (
	"context"
	"errors"
	"testing"
)

// newTestDB opens a fresh database in a temp dir, failing the test on
// error.
func newTestDB(t *testing.T) *Database {
	t.Helper()

	db, err := New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	return db
}

// insertMediaRow stores a generated JPEG in the media library, failing
// the test on error.
func insertMediaRow(t *testing.T, db *Database, name string, width, height int) MediaItem {
	t.Helper()

	item, err := db.MediaRepository.Insert(context.Background(), name, encodeTestJPEG(t, width, height))
	if err != nil {
		t.Fatalf("Insert %s: %v", name, err)
	}

	return item
}

// listCalendarsOK answers the calendar listing, failing the test on
// error.
func listCalendarsOK(t *testing.T, repo *CalendarRepository) []Calendar {
	t.Helper()

	calendars, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	return calendars
}

// createCalendarOK stores one calendar, failing the test on error.
func createCalendarOK(t *testing.T, repo *CalendarRepository, draft CalendarDraft) Calendar {
	t.Helper()

	created, err := repo.Create(context.Background(), draft)
	if err != nil {
		t.Fatalf("Create %s: %v", draft.Name, err)
	}

	return created
}

// updateCalendarOK replaces one calendar, failing the test on error.
func updateCalendarOK(t *testing.T, repo *CalendarRepository, id string, draft CalendarDraft) Calendar {
	t.Helper()

	updated, err := repo.Update(context.Background(), id, draft)
	if err != nil {
		t.Fatalf("Update %s: %v", id, err)
	}

	return updated
}

// getCalendarOK answers one calendar by id, failing the test on error.
func getCalendarOK(t *testing.T, repo *CalendarRepository, id string) Calendar {
	t.Helper()

	calendar, err := repo.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("Get %s: %v", id, err)
	}

	return calendar
}

// poolOK answers one calendar's ordered pool, failing the test on error.
func poolOK(t *testing.T, repo *CalendarRepository, id string) []string {
	t.Helper()

	pool, err := repo.Pool(context.Background(), id)
	if err != nil {
		t.Fatalf("Pool %s: %v", id, err)
	}

	return pool
}

// calendarByName answers the named calendar from a listing, failing the
// test when the listing lacks it.
func calendarByName(t *testing.T, calendars []Calendar, name string) Calendar {
	t.Helper()

	for _, calendar := range calendars {
		if calendar.Name == name {
			return calendar
		}
	}

	t.Fatalf("listing lacks %s: %+v", name, calendars)

	return Calendar{}
}

// assertCreatedListing checks a created calendar's listing row: its
// type, content summary, and no referencing alarms.
func assertCreatedListing(t *testing.T, calendars []Calendar, name, wantType string, wantPoolItems int) {
	t.Helper()

	for _, calendar := range calendars {
		if calendar.Name != name {
			continue
		}

		if calendar.Type != wantType {
			t.Errorf("%s type = %q, want %s", name, calendar.Type, wantType)
		}
		if calendar.Summary.PoolItems != wantPoolItems ||
			calendar.Summary.Entries != 0 || calendar.Summary.Assignments != 0 {
			t.Errorf("%s summary = %+v, want pool %d, entries 0, assignments 0",
				name, calendar.Summary, wantPoolItems)
		}
		if len(calendar.Alarms) != 0 {
			t.Errorf("%s alarms = %v, want none", name, calendar.Alarms)
		}

		return
	}

	t.Errorf("listing lacks %s: %+v", name, calendars)
}

// assertReferencingAlarms checks a listing row carries the referencing
// alarms in name order, each alarm's id and name matching.
func assertReferencingAlarms(t *testing.T, calendar Calendar, want ...string) {
	t.Helper()

	if len(calendar.Alarms) != len(want) {
		t.Fatalf("%s alarms = %+v, want %d referencing alarms", calendar.Name, calendar.Alarms, len(want))
	}

	for i, name := range want {
		if calendar.Alarms[i].ID != name || calendar.Alarms[i].Name != name {
			t.Errorf("%s alarms = %+v, want %v (name order)", calendar.Name, calendar.Alarms, want)
		}
	}
}

// setEntryOK pins one entry, failing the test on error.
func setEntryOK(t *testing.T, repo *CalendarRepository, calendarID string, entry CalendarEntry) {
	t.Helper()

	if err := repo.SetEntry(context.Background(), calendarID, entry.Date, entry.MediaID, entry.Message); err != nil {
		t.Fatalf("SetEntry %s: %v", entry.Date, err)
	}
}

// listEntriesOK answers the calendar's pinned entries, failing the test
// on error.
func listEntriesOK(t *testing.T, repo *CalendarRepository, calendarID string) []CalendarEntry {
	t.Helper()

	entries, err := repo.ListEntries(context.Background(), calendarID)
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}

	return entries
}

// setAssignmentOK records one assignment, failing the test on error.
func setAssignmentOK(t *testing.T, repo *CalendarRepository, calendarID, date, mediaID string) {
	t.Helper()

	if err := repo.SetAssignment(context.Background(), calendarID, date, mediaID); err != nil {
		t.Fatalf("SetAssignment %s: %v", date, err)
	}
}

// listAssignmentsOK answers the calendar's recorded assignments,
// failing the test on error.
func listAssignmentsOK(t *testing.T, repo *CalendarRepository, calendarID string) []CalendarAssignment {
	t.Helper()

	assignments, err := repo.ListAssignments(context.Background(), calendarID)
	if err != nil {
		t.Fatalf("ListAssignments: %v", err)
	}

	return assignments
}

// dayResolutionOK answers one date's day resolution, failing the test
// on error.
func dayResolutionOK(t *testing.T, repo *CalendarRepository, calendarID, date string) DayResolution {
	t.Helper()

	resolution, err := repo.DayResolution(context.Background(), calendarID, date)
	if err != nil {
		t.Fatalf("DayResolution %s: %v", date, err)
	}

	return resolution
}

// contentTestFixture builds a fresh database whose imported calendar
// carries a two-item pool, answering the database, the calendar id, and
// the two media items.
func contentTestFixture(t *testing.T) (*Database, string, MediaItem, MediaItem) {
	t.Helper()

	db := newTestDB(t)
	repo := db.CalendarRepository

	calendars := listCalendarsOK(t, repo)
	calendarID := calendars[0].ID

	first := insertMediaRow(t, db, "first.jpg", 640, 360)
	second := insertMediaRow(t, db, "second.jpg", 640, 360)

	updateCalendarOK(t, repo, calendarID, CalendarDraft{
		Name:      calendars[0].Name,
		Type:      calendars[0].Type,
		StartDate: calendars[0].StartDate,
		EndDate:   calendars[0].EndDate,
		Pool:      []string{first.ID, second.ID},
	})

	return db, calendarID, first, second
}

// assertPinnedResolution checks the day resolution of a pinned date:
// the entry wins, no assignment rides along, and the pool and used set
// carry both media items.
func assertPinnedResolution(t *testing.T, resolution DayResolution, firstID, secondID string) {
	t.Helper()

	if !resolution.HasEntry || resolution.Entry.MediaID != secondID || resolution.Entry.Message != "Wisemen" {
		t.Errorf("pinned resolution = %+v, want the pinned entry", resolution)
	}
	if resolution.HasAssignment {
		t.Errorf("pinned resolution carries assignment %+v, want none", resolution.Assignment)
	}
	if !resolution.HasPool || len(resolution.Pool) != 2 ||
		resolution.Pool[0] != firstID || resolution.Pool[1] != secondID {
		t.Errorf("pinned pool = %v, want [first second]", resolution.Pool)
	}
	if !resolution.Used[firstID] || !resolution.Used[secondID] || len(resolution.Used) != 2 {
		t.Errorf("pinned used set = %v, want both assigned media", resolution.Used)
	}
}

func TestCalendarRepositoryListAfterImport(t *testing.T) {
	db := newTestDB(t)

	// The import leaves one advent-typed Advent calendar with empty
	// content and no referencing alarms.
	calendars := listCalendarsOK(t, db.CalendarRepository)
	if len(calendars) != 1 || calendars[0].Name != "Advent" || calendars[0].Type != CalendarTypeAdvent {
		t.Fatalf("List after import = %+v, want one advent-typed Advent calendar", calendars)
	}
	if len(calendars[0].Alarms) != 0 {
		t.Errorf("imported calendar alarms = %v, want none", calendars[0].Alarms)
	}
}

func TestCalendarRepositoryCreateAndPool(t *testing.T) {
	db := newTestDB(t)
	repo := db.CalendarRepository

	first := insertMediaRow(t, db, "first.jpg", 640, 360)
	second := insertMediaRow(t, db, "second.jpg", 640, 360)

	// Create carries the name, type, range, and ordered pool.
	summer := createCalendarOK(t, repo, CalendarDraft{
		Name:      "Summer",
		Type:      CalendarTypeStandard,
		StartDate: "2026-07-01",
		EndDate:   "2026-07-14",
		Pool:      []string{second.ID, first.ID},
	})
	if summer.Name != "Summer" || summer.Type != CalendarTypeStandard ||
		summer.StartDate != "2026-07-01" || summer.EndDate != "2026-07-14" {
		t.Errorf("created calendar = %+v, want standard Summer over Jul 1-14", summer)
	}

	pool := poolOK(t, repo, summer.ID)
	if len(pool) != 2 || pool[0] != second.ID || pool[1] != first.ID {
		t.Errorf("pool = %v, want [%s %s] in order", pool, second.ID, first.ID)
	}

	calendars := listCalendarsOK(t, repo)
	if len(calendars) != 2 {
		t.Fatalf("List holds %d calendars, want 2", len(calendars))
	}
	assertCreatedListing(t, calendars, "Summer", CalendarTypeStandard, 2)
}

func TestCalendarRepositoryUpdateAndGet(t *testing.T) {
	db := newTestDB(t)
	repo := db.CalendarRepository

	first := insertMediaRow(t, db, "first.jpg", 640, 360)
	second := insertMediaRow(t, db, "second.jpg", 640, 360)

	summer := createCalendarOK(t, repo, CalendarDraft{
		Name:      "Summer",
		Type:      CalendarTypeStandard,
		StartDate: "2026-07-01",
		EndDate:   "2026-07-14",
		Pool:      []string{second.ID, first.ID},
	})

	// Update replaces the name, type, range, and pool; the type
	// round-trips through the update.
	updated := updateCalendarOK(t, repo, summer.ID, CalendarDraft{
		Name:      "Summer 2027",
		Type:      CalendarTypeAdvent,
		StartDate: "2027-07-01",
		EndDate:   "2027-07-14",
		Pool:      []string{first.ID},
	})
	if updated.Name != "Summer 2027" || updated.Type != CalendarTypeAdvent || updated.StartDate != "2027-07-01" {
		t.Errorf("updated calendar = %+v, want advent-typed Summer 2027 from 2027-07-01", updated)
	}

	pool := poolOK(t, repo, summer.ID)
	if len(pool) != 1 || pool[0] != first.ID {
		t.Errorf("pool after update = %v, want [%s]", pool, first.ID)
	}

	// The by-ID lookup answers the known calendar with its stored type
	// and refuses an unknown id.
	byID := getCalendarOK(t, repo, summer.ID)
	if byID.ID != summer.ID || byID.Name != "Summer 2027" || byID.Type != CalendarTypeAdvent {
		t.Errorf("Get = %+v, want the updated calendar", byID)
	}
	if _, err := repo.Get(context.Background(), "no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Get unknown = %v, want ErrCalendarNotFound", err)
	}
}

func TestCalendarRepositoryDelete(t *testing.T) {
	db := newTestDB(t)
	repo := db.CalendarRepository

	first := insertMediaRow(t, db, "first.jpg", 640, 360)
	second := insertMediaRow(t, db, "second.jpg", 640, 360)

	summer := createCalendarOK(t, repo, CalendarDraft{
		Name:      "Summer",
		Type:      CalendarTypeStandard,
		StartDate: "2026-07-01",
		EndDate:   "2026-07-14",
		Pool:      []string{first.ID, second.ID},
	})
	advent := calendarByName(t, listCalendarsOK(t, repo), "Advent")

	// An unreferenced calendar deletes, leaving its media in the
	// library.
	if err := repo.Delete(context.Background(), summer.ID); err != nil {
		t.Fatalf("Delete unreferenced: %v", err)
	}

	media, err := db.MediaRepository.List(context.Background())
	if err != nil {
		t.Fatalf("List media after calendar delete: %v", err)
	}
	if len(media) != 2 {
		t.Fatalf("media library holds %d items after calendar delete, want 2", len(media))
	}
	for _, item := range media {
		if len(item.ReferencedBy) != 0 {
			t.Errorf("media %q still referenced by %v", item.Name, item.ReferencedBy)
		}
	}

	// The alarms referencing a calendar ride along in the listing with
	// their ids and names, and the database refuses the delete.
	if err := insertAlarmWithCalendar(t, db.DB, "alarm-wake", advent.ID); err != nil {
		t.Fatalf("inserting referencing alarm: %v", err)
	}
	if err := insertAlarmWithCalendar(t, db.DB, "alarm-run", advent.ID); err != nil {
		t.Fatalf("inserting second referencing alarm: %v", err)
	}

	listed := calendarByName(t, listCalendarsOK(t, repo), "Advent")
	assertReferencingAlarms(t, listed, "alarm-run", "alarm-wake")

	if err := repo.Delete(context.Background(), advent.ID); !errors.Is(err, ErrCalendarReferenced) {
		t.Errorf("Delete referenced = %v, want ErrCalendarReferenced", err)
	}
}

func TestCalendarRepositoryValidation(t *testing.T) {
	db := newTestDB(t)
	repo := db.CalendarRepository

	// Validation refuses an empty name, an unknown type, a malformed
	// date, an inverted range, a taken name, and unknown media. A nil
	// wantErr means any error answers.
	tests := []struct {
		name    string
		draft   CalendarDraft
		wantErr error
	}{
		{
			name:    "empty name",
			draft:   CalendarDraft{Name: "  ", Type: CalendarTypeStandard, StartDate: "2026-07-01", EndDate: "2026-07-14"},
			wantErr: ErrCalendarEmptyName,
		},
		{
			name:    "unknown type",
			draft:   CalendarDraft{Name: "Bad", Type: "bogus", StartDate: "2026-07-01", EndDate: "2026-07-14"},
			wantErr: ErrCalendarInvalidType,
		},
		{
			name:    "empty type",
			draft:   CalendarDraft{Name: "Bad", Type: "", StartDate: "2026-07-01", EndDate: "2026-07-14"},
			wantErr: ErrCalendarInvalidType,
		},
		{
			name:  "malformed date",
			draft: CalendarDraft{Name: "Bad", Type: CalendarTypeStandard, StartDate: "not-a-date", EndDate: "2026-07-14"},
		},
		{
			name:    "inverted range",
			draft:   CalendarDraft{Name: "Inverted", Type: CalendarTypeStandard, StartDate: "2026-07-14", EndDate: "2026-07-01"},
			wantErr: ErrCalendarInvalidRange,
		},
		{
			name:    "taken name",
			draft:   CalendarDraft{Name: "Advent", Type: CalendarTypeStandard, StartDate: "2026-07-01", EndDate: "2026-07-14"},
			wantErr: ErrCalendarNameTaken,
		},
		{
			name: "unknown media",
			draft: CalendarDraft{
				Name: "Ghost", Type: CalendarTypeStandard,
				StartDate: "2026-07-01", EndDate: "2026-07-14",
				Pool: []string{"no-such-media"},
			},
			wantErr: ErrCalendarUnknownMedia,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := repo.Create(context.Background(), test.draft)
			if test.wantErr == nil {
				if err == nil {
					t.Error("Create succeeded, want error")
				}

				return
			}
			if !errors.Is(err, test.wantErr) {
				t.Errorf("Create = %v, want %v", err, test.wantErr)
			}
		})
	}

	// Unknown-id mutations refuse with ErrCalendarNotFound.
	if err := repo.Delete(context.Background(), "no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Delete unknown = %v, want ErrCalendarNotFound", err)
	}
	if _, err := repo.Update(context.Background(), "no-such-id", CalendarDraft{
		Name: "X", Type: CalendarTypeStandard, StartDate: "2026-07-01", EndDate: "2026-07-14",
	}); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Update unknown = %v, want ErrCalendarNotFound", err)
	}
}

func TestCalendarRepositoryEntries(t *testing.T) {
	db, calendarID, first, _ := contentTestFixture(t)
	repo := db.CalendarRepository

	// Entries round-trip through the table; re-pinning replaces the row.
	setEntryOK(t, repo, calendarID, CalendarEntry{Date: "2026-12-25", MediaID: first.ID, Message: "Wisemen"})

	entries := listEntriesOK(t, repo, calendarID)
	if len(entries) != 1 ||
		entries[0].Date != "2026-12-25" ||
		!entries[0].HasMedia || entries[0].MediaID != first.ID ||
		entries[0].Message != "Wisemen" {
		t.Fatalf("entries = %+v, want one pinned entry", entries)
	}

	setEntryOK(t, repo, calendarID, CalendarEntry{Date: "2026-12-25", Message: "Updated"})

	entries = listEntriesOK(t, repo, calendarID)
	if len(entries) != 1 || entries[0].HasMedia || entries[0].Message != "Updated" {
		t.Fatalf("entries after re-pin = %+v, want message-only entry", entries)
	}

	if err := repo.DeleteEntry(context.Background(), calendarID, "2026-12-25"); err != nil {
		t.Fatalf("DeleteEntry: %v", err)
	}
	if err := repo.DeleteEntry(context.Background(), calendarID, "2026-12-25"); !errors.Is(err, ErrCalendarEntryNotFound) {
		t.Errorf("DeleteEntry twice = %v, want ErrCalendarEntryNotFound", err)
	}

	if err := repo.SetEntry(context.Background(), calendarID, "2026-12-25", "no-such-media", "x"); !errors.Is(err, ErrCalendarUnknownMedia) {
		t.Errorf("SetEntry unknown media = %v, want ErrCalendarUnknownMedia", err)
	}
}

func TestCalendarRepositoryAssignments(t *testing.T) {
	db, calendarID, first, second := contentTestFixture(t)
	repo := db.CalendarRepository

	// Assignments round-trip; ReplaceAssignments swaps the whole set.
	setAssignmentOK(t, repo, calendarID, "2026-12-01", first.ID)
	setAssignmentOK(t, repo, calendarID, "2026-12-02", second.ID)

	assignments := listAssignmentsOK(t, repo, calendarID)
	if len(assignments) != 2 ||
		assignments[0].Date != "2026-12-01" || assignments[0].MediaID != first.ID ||
		assignments[1].Date != "2026-12-02" || assignments[1].MediaID != second.ID {
		t.Fatalf("assignments = %+v, want two rows in date order", assignments)
	}

	if err := repo.ReplaceAssignments(context.Background(),
		calendarID, map[string]string{"2026-12-03": second.ID},
	); err != nil {
		t.Fatalf("ReplaceAssignments: %v", err)
	}

	assignments = listAssignmentsOK(t, repo, calendarID)
	if len(assignments) != 1 ||
		assignments[0].Date != "2026-12-03" || assignments[0].MediaID != second.ID {
		t.Fatalf("assignments after replace = %+v, want only 2026-12-03", assignments)
	}

	if err := repo.DeleteAssignment(context.Background(), calendarID, "2026-12-03"); err != nil {
		t.Fatalf("DeleteAssignment: %v", err)
	}
	if err := repo.DeleteAssignment(context.Background(), calendarID, "2026-12-03"); !errors.Is(err, ErrCalendarAssignmentNotFound) {
		t.Errorf("DeleteAssignment twice = %v, want ErrCalendarAssignmentNotFound", err)
	}
}

func TestCalendarRepositoryDayResolution(t *testing.T) {
	db, calendarID, first, second := contentTestFixture(t)
	repo := db.CalendarRepository

	setAssignmentOK(t, repo, calendarID, "2026-12-01", first.ID)
	setAssignmentOK(t, repo, calendarID, "2026-12-02", second.ID)
	setEntryOK(t, repo, calendarID, CalendarEntry{Date: "2026-12-25", MediaID: second.ID, Message: "Wisemen"})

	// Day resolution reports the pinned entry, the existing
	// assignment, the pool, and the drawn-media used set.
	pinned := dayResolutionOK(t, repo, calendarID, "2026-12-25")
	assertPinnedResolution(t, pinned, first.ID, second.ID)

	assigned := dayResolutionOK(t, repo, calendarID, "2026-12-01")
	if assigned.HasEntry {
		t.Errorf("assigned resolution carries entry %+v, want none", assigned.Entry)
	}
	if !assigned.HasAssignment || assigned.Assignment.MediaID != first.ID {
		t.Errorf("assigned resolution = %+v, want assignment of first", assigned)
	}

	empty := dayResolutionOK(t, repo, calendarID, "2026-12-10")
	if empty.HasEntry || empty.HasAssignment {
		t.Errorf("empty resolution = %+v, want no entry and no assignment", empty)
	}

	// Unknown-id lookups refuse with ErrCalendarNotFound.
	for _, lookup := range []struct {
		name string
		call func() error
	}{
		{"DayResolution", func() error {
			_, err := repo.DayResolution(context.Background(), "no-such-id", "2026-12-01")
			return err
		}},
		{"Pool", func() error {
			_, err := repo.Pool(context.Background(), "no-such-id")
			return err
		}},
		{"ListEntries", func() error {
			_, err := repo.ListEntries(context.Background(), "no-such-id")
			return err
		}},
		{"ListAssignments", func() error {
			_, err := repo.ListAssignments(context.Background(), "no-such-id")
			return err
		}},
	} {
		if err := lookup.call(); !errors.Is(err, ErrCalendarNotFound) {
			t.Errorf("%s unknown calendar = %v, want ErrCalendarNotFound", lookup.name, err)
		}
	}
}
