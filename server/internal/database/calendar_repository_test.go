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
	defer db.Close()

	repo := db.CalendarRepository

	// The import leaves one active Advent calendar with empty content.
	calendars, err := repo.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(calendars) != 1 || calendars[0].Name != "Advent" || !calendars[0].Active {
		t.Fatalf("List after import = %+v, want one active Advent calendar", calendars)
	}
	advent := calendars[0]

	// Create carries the name, range, and ordered pool.
	first, err := db.MediaRepository.Insert("first.jpg", encodeTestJPEG(t, 640, 360))
	if err != nil {
		t.Fatalf("Insert first: %v", err)
	}
	second, err := db.MediaRepository.Insert("second.jpg", encodeTestJPEG(t, 640, 360))
	if err != nil {
		t.Fatalf("Insert second: %v", err)
	}

	summer, err := repo.Create("Summer", "2026-07-01", "2026-07-14", []string{second.ID, first.ID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if summer.Name != "Summer" || summer.StartDate != "2026-07-01" || summer.EndDate != "2026-07-14" {
		t.Errorf("created calendar = %+v, want Jul 1-14 range", summer)
	}
	if summer.Active {
		t.Error("created calendar reports active, want inactive")
	}

	pool, err := repo.Pool(summer.ID)
	if err != nil {
		t.Fatalf("Pool: %v", err)
	}
	if len(pool) != 2 || pool[0] != second.ID || pool[1] != first.ID {
		t.Errorf("pool = %v, want [%s %s] in order", pool, second.ID, first.ID)
	}

	calendars, err = repo.List()
	if err != nil {
		t.Fatalf("List after create: %v", err)
	}
	if len(calendars) != 2 {
		t.Fatalf("List holds %d calendars, want 2", len(calendars))
	}
	for _, calendar := range calendars {
		if calendar.Name == "Summer" {
			if calendar.Summary.PoolItems != 2 || calendar.Summary.Entries != 0 || calendar.Summary.Assignments != 0 {
				t.Errorf("Summer summary = %+v, want pool 2, entries 0, assignments 0", calendar.Summary)
			}
		}
	}

	// Update replaces the name, range, and pool.
	updated, err := repo.Update(summer.ID, "Summer 2027", "2027-07-01", "2027-07-14", []string{first.ID})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Summer 2027" || updated.StartDate != "2027-07-01" {
		t.Errorf("updated calendar = %+v, want Summer 2027 from 2027-07-01", updated)
	}

	pool, err = repo.Pool(summer.ID)
	if err != nil {
		t.Fatalf("Pool after update: %v", err)
	}
	if len(pool) != 1 || pool[0] != first.ID {
		t.Errorf("pool after update = %v, want [%s]", pool, first.ID)
	}

	// Activation moves the active flag; the acknowledged state is what
	// the list and Active report.
	if err := repo.Activate(summer.ID); err != nil {
		t.Fatalf("Activate: %v", err)
	}

	active, err := repo.Active()
	if err != nil {
		t.Fatalf("Active: %v", err)
	}
	if active.ID != summer.ID {
		t.Errorf("Active = %q, want %q", active.ID, summer.ID)
	}

	calendars, err = repo.List()
	if err != nil {
		t.Fatalf("List after activate: %v", err)
	}
	for _, calendar := range calendars {
		switch calendar.Name {
		case "Summer 2027":
			if !calendar.Active {
				t.Error("Summer 2027 not active after activation")
			}
		case "Advent":
			if calendar.Active {
				t.Error("Advent still active after activation moved elsewhere")
			}
		}
	}

	// The active calendar cannot be deleted; activating another one
	// frees it, and deleting it leaves its media in the library.
	if err := repo.Delete(summer.ID); !errors.Is(err, ErrCalendarActive) {
		t.Errorf("Delete active = %v, want ErrCalendarActive", err)
	}

	if err := repo.Activate(advent.ID); err != nil {
		t.Fatalf("Activate Advent: %v", err)
	}

	if err := repo.Delete(summer.ID); err != nil {
		t.Fatalf("Delete inactive: %v", err)
	}

	media, err := db.MediaRepository.List()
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

	// Validation refuses an empty name, an unknown calendar, and a
	// taken name or unknown media.
	if _, err := repo.Create("  ", "2026-07-01", "2026-07-14", nil); !errors.Is(err, ErrCalendarEmptyName) {
		t.Errorf("Create with empty name = %v, want ErrCalendarEmptyName", err)
	}
	if _, err := repo.Create("Bad", "not-a-date", "2026-07-14", nil); err == nil {
		t.Error("Create with malformed date succeeded, want error")
	}
	if _, err := repo.Create("Inverted", "2026-07-14", "2026-07-01", nil); !errors.Is(err, ErrCalendarInvalidRange) {
		t.Errorf("Create with inverted range = %v, want ErrCalendarInvalidRange", err)
	}
	if _, err := repo.Create("Advent", "2026-07-01", "2026-07-14", nil); !errors.Is(err, ErrCalendarNameTaken) {
		t.Errorf("Create with taken name = %v, want ErrCalendarNameTaken", err)
	}
	if _, err := repo.Create("Ghost", "2026-07-01", "2026-07-14", []string{"no-such-media"}); !errors.Is(err, ErrCalendarUnknownMedia) {
		t.Errorf("Create with unknown media = %v, want ErrCalendarUnknownMedia", err)
	}
	if err := repo.Delete("no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Delete unknown = %v, want ErrCalendarNotFound", err)
	}
	if err := repo.Activate("no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Activate unknown = %v, want ErrCalendarNotFound", err)
	}
	if _, err := repo.Update("no-such-id", "X", "2026-07-01", "2026-07-14", nil); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Update unknown = %v, want ErrCalendarNotFound", err)
	}
}

func TestCalendarRepositoryContent(t *testing.T) {
	db, err := New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer db.Close()

	calendars, err := db.CalendarRepository.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	calendarID := calendars[0].ID

	first, err := db.MediaRepository.Insert("first.jpg", encodeTestJPEG(t, 640, 360))
	if err != nil {
		t.Fatalf("Insert first: %v", err)
	}
	second, err := db.MediaRepository.Insert("second.jpg", encodeTestJPEG(t, 640, 360))
	if err != nil {
		t.Fatalf("Insert second: %v", err)
	}

	if _, err := db.CalendarRepository.Update(
		calendarID, calendars[0].Name, calendars[0].StartDate, calendars[0].EndDate,
		[]string{first.ID, second.ID},
	); err != nil {
		t.Fatalf("Update pool: %v", err)
	}

	// Entries round-trip through the table; re-pinning replaces the row.
	if err := db.CalendarRepository.SetEntry(calendarID, "2026-12-25", first.ID, "Wisemen"); err != nil {
		t.Fatalf("SetEntry: %v", err)
	}

	entries, err := db.CalendarRepository.ListEntries(calendarID)
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	if len(entries) != 1 ||
		entries[0].Date != "2026-12-25" ||
		!entries[0].HasMedia || entries[0].MediaID != first.ID ||
		entries[0].Message != "Wisemen" {
		t.Fatalf("entries = %+v, want one pinned entry", entries)
	}

	if err := db.CalendarRepository.SetEntry(calendarID, "2026-12-25", "", "Updated"); err != nil {
		t.Fatalf("SetEntry re-pin: %v", err)
	}

	entries, err = db.CalendarRepository.ListEntries(calendarID)
	if err != nil {
		t.Fatalf("ListEntries after re-pin: %v", err)
	}
	if len(entries) != 1 || entries[0].HasMedia || entries[0].Message != "Updated" {
		t.Fatalf("entries after re-pin = %+v, want message-only entry", entries)
	}

	if err := db.CalendarRepository.DeleteEntry(calendarID, "2026-12-25"); err != nil {
		t.Fatalf("DeleteEntry: %v", err)
	}
	if err := db.CalendarRepository.DeleteEntry(calendarID, "2026-12-25"); !errors.Is(err, ErrCalendarEntryNotFound) {
		t.Errorf("DeleteEntry twice = %v, want ErrCalendarEntryNotFound", err)
	}

	if err := db.CalendarRepository.SetEntry(calendarID, "2026-12-25", "no-such-media", "x"); !errors.Is(err, ErrCalendarUnknownMedia) {
		t.Errorf("SetEntry unknown media = %v, want ErrCalendarUnknownMedia", err)
	}

	// Assignments round-trip; ReplaceAssignments swaps the whole set.
	if err := db.CalendarRepository.SetAssignment(calendarID, "2026-12-01", first.ID); err != nil {
		t.Fatalf("SetAssignment: %v", err)
	}
	if err := db.CalendarRepository.SetAssignment(calendarID, "2026-12-02", second.ID); err != nil {
		t.Fatalf("SetAssignment: %v", err)
	}

	assignments, err := db.CalendarRepository.ListAssignments(calendarID)
	if err != nil {
		t.Fatalf("ListAssignments: %v", err)
	}
	if len(assignments) != 2 ||
		assignments[0].Date != "2026-12-01" || assignments[0].MediaID != first.ID ||
		assignments[1].Date != "2026-12-02" || assignments[1].MediaID != second.ID {
		t.Fatalf("assignments = %+v, want two rows in date order", assignments)
	}

	if err := db.CalendarRepository.ReplaceAssignments(
		calendarID, map[string]string{"2026-12-03": second.ID},
	); err != nil {
		t.Fatalf("ReplaceAssignments: %v", err)
	}

	assignments, err = db.CalendarRepository.ListAssignments(calendarID)
	if err != nil {
		t.Fatalf("ListAssignments after replace: %v", err)
	}
	if len(assignments) != 1 ||
		assignments[0].Date != "2026-12-03" || assignments[0].MediaID != second.ID {
		t.Fatalf("assignments after replace = %+v, want only 2026-12-03", assignments)
	}

	if err := db.CalendarRepository.DeleteAssignment(calendarID, "2026-12-03"); err != nil {
		t.Fatalf("DeleteAssignment: %v", err)
	}
	if err := db.CalendarRepository.DeleteAssignment(calendarID, "2026-12-03"); !errors.Is(err, ErrCalendarAssignmentNotFound) {
		t.Errorf("DeleteAssignment twice = %v, want ErrCalendarAssignmentNotFound", err)
	}

	// Day resolution reports the pinned entry, the existing
	// assignment, the pool, and the drawn-media used set.
	if err := db.CalendarRepository.SetAssignment(calendarID, "2026-12-01", first.ID); err != nil {
		t.Fatalf("SetAssignment: %v", err)
	}
	if err := db.CalendarRepository.SetAssignment(calendarID, "2026-12-02", second.ID); err != nil {
		t.Fatalf("SetAssignment: %v", err)
	}
	if err := db.CalendarRepository.SetEntry(calendarID, "2026-12-25", second.ID, "Wisemen"); err != nil {
		t.Fatalf("SetEntry: %v", err)
	}

	pinned, err := db.CalendarRepository.DayResolution(calendarID, "2026-12-25")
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

	assigned, err := db.CalendarRepository.DayResolution(calendarID, "2026-12-01")
	if err != nil {
		t.Fatalf("DayResolution assigned: %v", err)
	}
	if assigned.HasEntry {
		t.Errorf("assigned resolution carries entry %+v, want none", assigned.Entry)
	}
	if !assigned.HasAssignment || assigned.Assignment.MediaID != first.ID {
		t.Errorf("assigned resolution = %+v, want assignment of first", assigned)
	}

	empty, err := db.CalendarRepository.DayResolution(calendarID, "2026-12-10")
	if err != nil {
		t.Fatalf("DayResolution empty: %v", err)
	}
	if empty.HasEntry || empty.HasAssignment {
		t.Errorf("empty resolution = %+v, want no entry and no assignment", empty)
	}

	if _, err := db.CalendarRepository.DayResolution("no-such-id", "2026-12-01"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("DayResolution unknown calendar = %v, want ErrCalendarNotFound", err)
	}
	if _, err := db.CalendarRepository.Pool("no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("Pool unknown calendar = %v, want ErrCalendarNotFound", err)
	}
	if _, err := db.CalendarRepository.ListEntries("no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("ListEntries unknown calendar = %v, want ErrCalendarNotFound", err)
	}
	if _, err := db.CalendarRepository.ListAssignments("no-such-id"); !errors.Is(err, ErrCalendarNotFound) {
		t.Errorf("ListAssignments unknown calendar = %v, want ErrCalendarNotFound", err)
	}
}
