package database

import (
	"context"
	"errors"
	"testing"
)

func TestCalendarRepositoryCRUD(t *testing.T) {
	db, err := New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := db.CalendarRepository

	// The import leaves one advent-typed Advent calendar with empty
	// content and no referencing alarms.
	calendars, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(calendars) != 1 || calendars[0].Name != "Advent" || calendars[0].Type != CalendarTypeAdvent {
		t.Fatalf("List after import = %+v, want one advent-typed Advent calendar", calendars)
	}
	if len(calendars[0].Alarms) != 0 {
		t.Errorf("imported calendar alarms = %v, want none", calendars[0].Alarms)
	}
	advent := calendars[0]

	// Create carries the name, type, range, and ordered pool.
	first, err := db.MediaRepository.Insert(context.Background(), "first.jpg", encodeTestJPEG(t, 640, 360))
	if err != nil {
		t.Fatalf("Insert first: %v", err)
	}
	second, err := db.MediaRepository.Insert(context.Background(), "second.jpg", encodeTestJPEG(t, 640, 360))
	if err != nil {
		t.Fatalf("Insert second: %v", err)
	}

	summer, err := repo.Create(context.Background(), CalendarDraft{
		Name:      "Summer",
		Type:      CalendarTypeStandard,
		StartDate: "2026-07-01",
		EndDate:   "2026-07-14",
		Pool:      []string{second.ID, first.ID},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if summer.Name != "Summer" || summer.Type != CalendarTypeStandard ||
		summer.StartDate != "2026-07-01" || summer.EndDate != "2026-07-14" {
		t.Errorf("created calendar = %+v, want standard Summer over Jul 1-14", summer)
	}

	pool, err := repo.Pool(context.Background(), summer.ID)
	if err != nil {
		t.Fatalf("Pool: %v", err)
	}
	if len(pool) != 2 || pool[0] != second.ID || pool[1] != first.ID {
		t.Errorf("pool = %v, want [%s %s] in order", pool, second.ID, first.ID)
	}

	calendars, err = repo.List(context.Background())
	if err != nil {
		t.Fatalf("List after create: %v", err)
	}
	if len(calendars) != 2 {
		t.Fatalf("List holds %d calendars, want 2", len(calendars))
	}
	for _, calendar := range calendars {
		if calendar.Name == "Summer" {
			if calendar.Type != CalendarTypeStandard {
				t.Errorf("Summer type = %q, want standard", calendar.Type)
			}
			if calendar.Summary.PoolItems != 2 || calendar.Summary.Entries != 0 || calendar.Summary.Assignments != 0 {
				t.Errorf("Summer summary = %+v, want pool 2, entries 0, assignments 0", calendar.Summary)
			}
			if len(calendar.Alarms) != 0 {
				t.Errorf("Summer alarms = %v, want none", calendar.Alarms)
			}
		}
	}

	// Update replaces the name, type, range, and pool; the type
	// round-trips through the update.
	updated, err := repo.Update(context.Background(), summer.ID, CalendarDraft{
		Name:      "Summer 2027",
		Type:      CalendarTypeAdvent,
		StartDate: "2027-07-01",
		EndDate:   "2027-07-14",
		Pool:      []string{first.ID},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Summer 2027" || updated.Type != CalendarTypeAdvent || updated.StartDate != "2027-07-01" {
		t.Errorf("updated calendar = %+v, want advent-typed Summer 2027 from 2027-07-01", updated)
	}

	pool, err = repo.Pool(context.Background(), summer.ID)
	if err != nil {
		t.Fatalf("Pool after update: %v", err)
	}
	if len(pool) != 1 || pool[0] != first.ID {
		t.Errorf("pool after update = %v, want [%s]", pool, first.ID)
	}

	// The by-ID lookup answers the known calendar with its stored type
	// and refuses an unknown id.
	byID, err := repo.Get(context.Background(), summer.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if byID.ID != summer.ID || byID.Name != "Summer 2027" || byID.Type != CalendarTypeAdvent {
		t.Errorf("Get = %+v, want the updated calendar", byID)
	}
	if _, err := repo.Get(context.Background(), "no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Get unknown = %v, want ErrCalendarNotFound", err)
	}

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

	calendars, err = repo.List(context.Background())
	if err != nil {
		t.Fatalf("List with references: %v", err)
	}
	for _, calendar := range calendars {
		if calendar.ID != advent.ID {
			continue
		}
		if len(calendar.Alarms) != 2 {
			t.Fatalf("Advent alarms = %+v, want the two referencing alarms", calendar.Alarms)
		}
		if calendar.Alarms[0].ID != "alarm-run" || calendar.Alarms[0].Name != "alarm-run" ||
			calendar.Alarms[1].ID != "alarm-wake" || calendar.Alarms[1].Name != "alarm-wake" {
			t.Errorf("Advent alarms = %+v, want alarm-run then alarm-wake (name order)", calendar.Alarms)
		}
	}

	if err := repo.Delete(context.Background(), advent.ID); !errors.Is(err, ErrCalendarReferenced) {
		t.Errorf("Delete referenced = %v, want ErrCalendarReferenced", err)
	}

	// Validation refuses an empty name, an unknown type, a malformed
	// date, an inverted range, a taken name, and unknown media.
	if _, err := repo.Create(context.Background(), CalendarDraft{Name: "  ", Type: CalendarTypeStandard, StartDate: "2026-07-01", EndDate: "2026-07-14"}); !errors.Is(err, ErrCalendarEmptyName) {
		t.Errorf("Create with empty name = %v, want ErrCalendarEmptyName", err)
	}
	if _, err := repo.Create(context.Background(), CalendarDraft{Name: "Bad", Type: "bogus", StartDate: "2026-07-01", EndDate: "2026-07-14"}); !errors.Is(err, ErrCalendarInvalidType) {
		t.Errorf("Create with unknown type = %v, want ErrCalendarInvalidType", err)
	}
	if _, err := repo.Create(context.Background(), CalendarDraft{Name: "Bad", Type: "", StartDate: "2026-07-01", EndDate: "2026-07-14"}); !errors.Is(err, ErrCalendarInvalidType) {
		t.Errorf("Create with empty type = %v, want ErrCalendarInvalidType", err)
	}
	if _, err := repo.Create(context.Background(), CalendarDraft{Name: "Bad", Type: CalendarTypeStandard, StartDate: "not-a-date", EndDate: "2026-07-14"}); err == nil {
		t.Error("Create with malformed date succeeded, want error")
	}
	if _, err := repo.Create(context.Background(), CalendarDraft{Name: "Inverted", Type: CalendarTypeStandard, StartDate: "2026-07-14", EndDate: "2026-07-01"}); !errors.Is(err, ErrCalendarInvalidRange) {
		t.Errorf("Create with inverted range = %v, want ErrCalendarInvalidRange", err)
	}
	if _, err := repo.Create(context.Background(), CalendarDraft{Name: "Advent", Type: CalendarTypeStandard, StartDate: "2026-07-01", EndDate: "2026-07-14"}); !errors.Is(err, ErrCalendarNameTaken) {
		t.Errorf("Create with taken name = %v, want ErrCalendarNameTaken", err)
	}
	if _, err := repo.Create(context.Background(), CalendarDraft{Name: "Ghost", Type: CalendarTypeStandard, StartDate: "2026-07-01", EndDate: "2026-07-14", Pool: []string{"no-such-media"}}); !errors.Is(err, ErrCalendarUnknownMedia) {
		t.Errorf("Create with unknown media = %v, want ErrCalendarUnknownMedia", err)
	}
	if err := repo.Delete(context.Background(), "no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Delete unknown = %v, want ErrCalendarNotFound", err)
	}
	if _, err := repo.Update(context.Background(), "no-such-id", CalendarDraft{Name: "X", Type: CalendarTypeStandard, StartDate: "2026-07-01", EndDate: "2026-07-14"}); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Update unknown = %v, want ErrCalendarNotFound", err)
	}
}

func TestCalendarRepositoryContent(t *testing.T) {
	db, err := New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	calendars, err := db.CalendarRepository.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	calendarID := calendars[0].ID

	first, err := db.MediaRepository.Insert(context.Background(), "first.jpg", encodeTestJPEG(t, 640, 360))
	if err != nil {
		t.Fatalf("Insert first: %v", err)
	}
	second, err := db.MediaRepository.Insert(context.Background(), "second.jpg", encodeTestJPEG(t, 640, 360))
	if err != nil {
		t.Fatalf("Insert second: %v", err)
	}

	if _, err := db.CalendarRepository.Update(context.Background(),
		calendarID, CalendarDraft{
			Name:      calendars[0].Name,
			Type:      calendars[0].Type,
			StartDate: calendars[0].StartDate,
			EndDate:   calendars[0].EndDate,
			Pool:      []string{first.ID, second.ID},
		},
	); err != nil {
		t.Fatalf("Update pool: %v", err)
	}

	// Entries round-trip through the table; re-pinning replaces the row.
	if err := db.CalendarRepository.SetEntry(context.Background(), calendarID, "2026-12-25", first.ID, "Wisemen"); err != nil {
		t.Fatalf("SetEntry: %v", err)
	}

	entries, err := db.CalendarRepository.ListEntries(context.Background(), calendarID)
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	if len(entries) != 1 ||
		entries[0].Date != "2026-12-25" ||
		!entries[0].HasMedia || entries[0].MediaID != first.ID ||
		entries[0].Message != "Wisemen" {
		t.Fatalf("entries = %+v, want one pinned entry", entries)
	}

	if err := db.CalendarRepository.SetEntry(context.Background(), calendarID, "2026-12-25", "", "Updated"); err != nil {
		t.Fatalf("SetEntry re-pin: %v", err)
	}

	entries, err = db.CalendarRepository.ListEntries(context.Background(), calendarID)
	if err != nil {
		t.Fatalf("ListEntries after re-pin: %v", err)
	}
	if len(entries) != 1 || entries[0].HasMedia || entries[0].Message != "Updated" {
		t.Fatalf("entries after re-pin = %+v, want message-only entry", entries)
	}

	if err := db.CalendarRepository.DeleteEntry(context.Background(), calendarID, "2026-12-25"); err != nil {
		t.Fatalf("DeleteEntry: %v", err)
	}
	if err := db.CalendarRepository.DeleteEntry(context.Background(), calendarID, "2026-12-25"); !errors.Is(err, ErrCalendarEntryNotFound) {
		t.Errorf("DeleteEntry twice = %v, want ErrCalendarEntryNotFound", err)
	}

	if err := db.CalendarRepository.SetEntry(context.Background(), calendarID, "2026-12-25", "no-such-media", "x"); !errors.Is(err, ErrCalendarUnknownMedia) {
		t.Errorf("SetEntry unknown media = %v, want ErrCalendarUnknownMedia", err)
	}

	// Assignments round-trip; ReplaceAssignments swaps the whole set.
	if err := db.CalendarRepository.SetAssignment(context.Background(), calendarID, "2026-12-01", first.ID); err != nil {
		t.Fatalf("SetAssignment: %v", err)
	}
	if err := db.CalendarRepository.SetAssignment(context.Background(), calendarID, "2026-12-02", second.ID); err != nil {
		t.Fatalf("SetAssignment: %v", err)
	}

	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), calendarID)
	if err != nil {
		t.Fatalf("ListAssignments: %v", err)
	}
	if len(assignments) != 2 ||
		assignments[0].Date != "2026-12-01" || assignments[0].MediaID != first.ID ||
		assignments[1].Date != "2026-12-02" || assignments[1].MediaID != second.ID {
		t.Fatalf("assignments = %+v, want two rows in date order", assignments)
	}

	if err := db.CalendarRepository.ReplaceAssignments(context.Background(),
		calendarID, map[string]string{"2026-12-03": second.ID},
	); err != nil {
		t.Fatalf("ReplaceAssignments: %v", err)
	}

	assignments, err = db.CalendarRepository.ListAssignments(context.Background(), calendarID)
	if err != nil {
		t.Fatalf("ListAssignments after replace: %v", err)
	}
	if len(assignments) != 1 ||
		assignments[0].Date != "2026-12-03" || assignments[0].MediaID != second.ID {
		t.Fatalf("assignments after replace = %+v, want only 2026-12-03", assignments)
	}

	if err := db.CalendarRepository.DeleteAssignment(context.Background(), calendarID, "2026-12-03"); err != nil {
		t.Fatalf("DeleteAssignment: %v", err)
	}
	if err := db.CalendarRepository.DeleteAssignment(context.Background(), calendarID, "2026-12-03"); !errors.Is(err, ErrCalendarAssignmentNotFound) {
		t.Errorf("DeleteAssignment twice = %v, want ErrCalendarAssignmentNotFound", err)
	}

	// Day resolution reports the pinned entry, the existing
	// assignment, the pool, and the drawn-media used set.
	if err := db.CalendarRepository.SetAssignment(context.Background(), calendarID, "2026-12-01", first.ID); err != nil {
		t.Fatalf("SetAssignment: %v", err)
	}
	if err := db.CalendarRepository.SetAssignment(context.Background(), calendarID, "2026-12-02", second.ID); err != nil {
		t.Fatalf("SetAssignment: %v", err)
	}
	if err := db.CalendarRepository.SetEntry(context.Background(), calendarID, "2026-12-25", second.ID, "Wisemen"); err != nil {
		t.Fatalf("SetEntry: %v", err)
	}

	pinned, err := db.CalendarRepository.DayResolution(context.Background(), calendarID, "2026-12-25")
	if err != nil {
		t.Fatalf("DayResolution pinned: %v", err)
	}
	if !pinned.HasEntry || pinned.Entry.MediaID != second.ID || pinned.Entry.Message != "Wisemen" {
		t.Errorf("pinned resolution = %+v, want the pinned entry", pinned)
	}
	if pinned.HasAssignment {
		t.Errorf("pinned resolution carries assignment %+v, want none", pinned.Assignment)
	}
	if !pinned.HasPool || len(pinned.Pool) != 2 || pinned.Pool[0] != first.ID || pinned.Pool[1] != second.ID {
		t.Errorf("pinned pool = %v, want [first second]", pinned.Pool)
	}
	if !pinned.Used[first.ID] || !pinned.Used[second.ID] || len(pinned.Used) != 2 {
		t.Errorf("pinned used set = %v, want both assigned media", pinned.Used)
	}

	assigned, err := db.CalendarRepository.DayResolution(context.Background(), calendarID, "2026-12-01")
	if err != nil {
		t.Fatalf("DayResolution assigned: %v", err)
	}
	if assigned.HasEntry {
		t.Errorf("assigned resolution carries entry %+v, want none", assigned.Entry)
	}
	if !assigned.HasAssignment || assigned.Assignment.MediaID != first.ID {
		t.Errorf("assigned resolution = %+v, want assignment of first", assigned)
	}

	empty, err := db.CalendarRepository.DayResolution(context.Background(), calendarID, "2026-12-10")
	if err != nil {
		t.Fatalf("DayResolution empty: %v", err)
	}
	if empty.HasEntry || empty.HasAssignment {
		t.Errorf("empty resolution = %+v, want no entry and no assignment", empty)
	}

	if _, err := db.CalendarRepository.DayResolution(context.Background(), "no-such-id", "2026-12-01"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("DayResolution unknown calendar = %v, want ErrCalendarNotFound", err)
	}
	if _, err := db.CalendarRepository.Pool(context.Background(), "no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Pool unknown calendar = %v, want ErrCalendarNotFound", err)
	}
	if _, err := db.CalendarRepository.ListEntries(context.Background(), "no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("ListEntries unknown calendar = %v, want ErrCalendarNotFound", err)
	}
	if _, err := db.CalendarRepository.ListAssignments(context.Background(), "no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("ListAssignments unknown calendar = %v, want ErrCalendarNotFound", err)
	}
}
