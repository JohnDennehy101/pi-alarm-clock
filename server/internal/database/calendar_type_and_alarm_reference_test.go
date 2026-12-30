package database

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// calendarTypeFixture walks the stored schema to version 12 the way an
// existing deployment meets it: the pre-change schema holds the
// calendars (the imported "Advent" one among them) and the active
// pointer row, then the up migration types the Advent calendar advent,
// defaults every other calendar to standard, adds the alarms' nullable
// calendar reference behind a RESTRICT foreign key, and drops the
// settings table. It answers the database and the migrator.
func calendarTypeFixture(t *testing.T) (*sql.DB, *migrate.Migrate) {
	t.Helper()

	db := openImportTestDB(t, t.TempDir())
	t.Cleanup(func() { _ = db.Close() })

	m := newMigrator(t, db)
	if err := m.Migrate(11); err != nil {
		t.Fatalf("migrating to version 11: %v", err)
	}

	seedPreChangeCalendars(t, db)

	if err := m.Migrate(12); err != nil {
		t.Fatalf("migrating up to version 12: %v", err)
	}

	return db, m
}

func TestCalendarTypeMigrationTypesCalendars(t *testing.T) {
	db, _ := calendarTypeFixture(t)

	// The imported Advent calendar is typed advent; every other
	// calendar keeps the standard default.
	if got := calendarType(t, db, "advent-1"); got != "advent" {
		t.Errorf("Advent calendar type = %q, want %q", got, "advent")
	}
	if got := calendarType(t, db, "birthday-1"); got != "standard" {
		t.Errorf("Birthday calendar type = %q, want %q", got, "standard")
	}

	// An unknown type is refused by the column's CHECK.
	if _, err := db.ExecContext(context.Background(), `UPDATE calendars SET type = 'bogus' WHERE id = 'birthday-1'`); err == nil {
		t.Error("setting an unknown calendar type succeeded, want CHECK refusal")
	}

	// The global active pointer is gone.
	if tableExists(t, db, "calendar_settings") {
		t.Error("calendar_settings still exists after the up migration")
	}
}

func TestCalendarAlarmReferenceMigration(t *testing.T) {
	db, _ := calendarTypeFixture(t)

	// The alarm reference is nullable: an alarm without one stores no
	// reference, and one naming a calendar round-trips.
	if err := insertAlarmWithCalendar(t, db, "alarm-1", ""); err != nil {
		t.Fatalf("inserting alarm without calendar: %v", err)
	}
	if err := insertAlarmWithCalendar(t, db, "alarm-2", "birthday-1"); err != nil {
		t.Fatalf("inserting alarm with calendar: %v", err)
	}

	if got := alarmCalendarID(t, db, "alarm-1"); got != "" {
		t.Errorf("alarm without calendar reference = %q, want empty", got)
	}
	if got := alarmCalendarID(t, db, "alarm-2"); got != "birthday-1" {
		t.Errorf("alarm calendar reference = %q, want %q", got, "birthday-1")
	}

	// An alarm naming an unknown calendar is refused by the foreign key.
	if err := insertAlarmWithCalendar(t, db, "alarm-3", "no-such-calendar"); err == nil {
		t.Error("inserting an alarm naming an unknown calendar succeeded, want foreign key refusal")
	}

	// A calendar an alarm references cannot be deleted.
	if _, err := db.ExecContext(context.Background(), `DELETE FROM calendars WHERE id = 'birthday-1'`); err == nil {
		t.Error("deleting a referenced calendar succeeded, want RESTRICT refusal")
	}
}

// TestCalendarTypeAndAlarmReferenceMigrationDown walks back to version
// 11: the down migration recreates the settings table empty and removes
// both added columns; the calendar rows survive.
func TestCalendarTypeAndAlarmReferenceMigrationDown(t *testing.T) {
	db, m := calendarTypeFixture(t)

	if err := m.Migrate(11); err != nil {
		t.Fatalf("migrating down to version 11: %v", err)
	}

	if !tableExists(t, db, "calendar_settings") {
		t.Error("calendar_settings missing after the down migration")
	}

	var settings int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM calendar_settings`).Scan(&settings); err != nil {
		t.Fatalf("counting settings rows: %v", err)
	}
	if settings != 0 {
		t.Errorf("calendar_settings holds %d rows, want 0", settings)
	}

	if columnExists(t, db, "calendars", "type") {
		t.Error("calendars.type still exists after the down migration")
	}
	if columnExists(t, db, "alarms", "chromecast_calendar_id") {
		t.Error("alarms.chromecast_calendar_id still exists after the down migration")
	}

	var name string
	if err := db.QueryRowContext(context.Background(),
		`SELECT name FROM calendars WHERE id = 'advent-1'`,
	).Scan(&name); err != nil {
		t.Fatalf("reading Advent calendar after down: %v", err)
	}
	if name != "Advent" {
		t.Errorf("calendar name after down = %q, want %q", name, "Advent")
	}
}

// seedPreChangeCalendars inserts the migration-000011 shape: the
// imported Advent calendar, an ordinary calendar, and the single-row
// active pointer.
func seedPreChangeCalendars(t *testing.T, db *sql.DB) {
	t.Helper()

	if _, err := db.ExecContext(context.Background(),
		`INSERT INTO calendars (id, name, start_date, end_date)
		 VALUES ('advent-1', 'Advent', '2025-12-01', '2025-12-24')`,
	); err != nil {
		t.Fatalf("seeding Advent calendar: %v", err)
	}

	if _, err := db.ExecContext(context.Background(),
		`INSERT INTO calendars (id, name, start_date, end_date)
		 VALUES ('birthday-1', 'Birthday', '2026-01-01', '2026-12-31')`,
	); err != nil {
		t.Fatalf("seeding Birthday calendar: %v", err)
	}

	if _, err := db.ExecContext(context.Background(),
		`INSERT INTO calendar_settings (id, active_calendar_id) VALUES (0, 'advent-1')`,
	); err != nil {
		t.Fatalf("seeding active pointer: %v", err)
	}
}

func calendarType(t *testing.T, db *sql.DB, id string) string {
	t.Helper()

	var calendarType string
	if err := db.QueryRowContext(context.Background(),
		`SELECT type FROM calendars WHERE id = ?`, id,
	).Scan(&calendarType); err != nil {
		t.Fatalf("reading calendar %q type: %v", id, err)
	}

	return calendarType
}

// insertAlarmWithCalendar stores an alarm row; an empty calendarID
// leaves the chromecast calendar reference unset.
func insertAlarmWithCalendar(t *testing.T, db *sql.DB, id, calendarID string) error {
	t.Helper()

	if calendarID == "" {
		_, err := db.ExecContext(context.Background(),
			`INSERT INTO alarms (id, name, time, target_type, target_id, source_type,
			                    created_at, updated_at)
			 VALUES (?, ?, '07:00', 'speaker', 'spk-1', 'radio',
			         '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
			id, id,
		)

		return err
	}

	_, err := db.ExecContext(context.Background(),
		`INSERT INTO alarms (id, name, time, target_type, target_id, source_type,
		                    created_at, updated_at, chromecast_calendar_id)
		 VALUES (?, ?, '07:00', 'speaker', 'spk-1', 'radio',
		         '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', ?)`,
		id, id, calendarID,
	)

	return err
}

func alarmCalendarID(t *testing.T, db *sql.DB, id string) string {
	t.Helper()

	var calendarID sql.NullString
	if err := db.QueryRowContext(context.Background(),
		`SELECT chromecast_calendar_id FROM alarms WHERE id = ?`, id,
	).Scan(&calendarID); err != nil {
		t.Fatalf("reading alarm %q calendar reference: %v", id, err)
	}

	return calendarID.String
}
