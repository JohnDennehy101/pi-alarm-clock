package database

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// boardPresetsFixture builds the legacy board-presets scenario: a
// timeline file with a default and a morning preset, five legacy alarms
// covering each reference shape, migrated and seeded.
func boardPresetsFixture(t *testing.T) *sql.DB {
	t.Helper()

	dataDir := t.TempDir()
	writeTimelineFile(t, dataDir, `
presets:
  default:
    - weather
    - bus.map
  morning:
    - calendar.countdown:
        duration: 2m
        refresh: 1m
    - bus:
        schedule: 45s
`)

	db := openLegacyDB(t, dataDir)
	t.Cleanup(func() { _ = db.Close() })

	insertLegacyAlarm(t, db, "preset-alarm", "default")
	insertLegacyAlarm(t, db, "builtin-alarm", "bus-focus")
	insertLegacyAlarm(t, db, "file-preset-alarm", "morning")
	insertLegacyAlarm(t, db, "custom-alarm", "weather,bus.map")
	insertLegacyAlarm(t, db, "unknown-alarm", "no-such-preset")

	paths := migrationPaths{boardTimeline: boardTimelinePath(dataDir)}
	if err := applyMigrations(db); err != nil {
		t.Fatalf("applyMigrations: %v", err)
	}
	if err := seedDatabase(context.Background(), db, paths); err != nil {
		t.Fatalf("seedDatabase: %v", err)
	}

	return db
}

// assertPreset checks one stored preset's composition, built-in flag,
// and presence.
func assertPreset(t *testing.T, db *sql.DB, name, wantComposition string, wantBuiltIn bool) {
	t.Helper()

	composition, builtIn, ok := queryPreset(t, db, name)
	if !ok {
		t.Errorf("preset %s was not stored", name)

		return
	}
	if composition != wantComposition || builtIn != wantBuiltIn {
		t.Errorf("preset %s = (%q, %t), want (%q, %t)", name, composition, builtIn, wantComposition, wantBuiltIn)
	}
}

func TestBoardPresetsMigrationImportsFilePresets(t *testing.T) {
	db := boardPresetsFixture(t)

	// A file preset wins over a same-named built-in, keeping the
	// built-in flag with the name.
	assertPreset(t, db, "default", "weather,bus.map", true)

	// The imported file preset carries its rendered composition.
	assertPreset(t, db, "morning", "calendar.countdown:2m:1m,bus.schedule:45s", false)
}

func TestBoardPresetsMigrationSeedsMissingBuiltins(t *testing.T) {
	db := boardPresetsFixture(t)

	// Built-ins for names the file did not import are seeded.
	assertPreset(t, db, "bus-focus", "bus.map,bus.schedule,bus.progress,weather", true)
	assertPreset(t, db, "interleaved", "weather,bus.map,weather,bus.schedule,weather,bus.progress", true)
	assertPreset(t, db, "advent", "weather,bus.schedule,calendar.grid,calendar.content", true)
	assertPreset(t, db, "advent-intro", "calendar.countdown,calendar.reveal,calendar.content", true)
}

func TestBoardPresetsMigrationBackfillsAlarmReferences(t *testing.T) {
	db := boardPresetsFixture(t)

	// The backfill moves expressions that exactly match a preset name and
	// clears the expression column for those rows.
	assertAlarmBoardTimeline(t, db, "preset-alarm", "", "default")
	assertAlarmBoardTimeline(t, db, "builtin-alarm", "", "bus-focus")
	assertAlarmBoardTimeline(t, db, "file-preset-alarm", "", "morning")

	// Unmatched expressions are left alone.
	assertAlarmBoardTimeline(t, db, "custom-alarm", "weather,bus.map", "")
	assertAlarmBoardTimeline(t, db, "unknown-alarm", "no-such-preset", "")
}

func TestBoardPresetsMigrationEnforcesReferences(t *testing.T) {
	db := boardPresetsFixture(t)

	// The reference is enforced: deleting a referenced preset is refused,
	// deleting an unreferenced one succeeds.
	if _, err := db.ExecContext(context.Background(), `DELETE FROM board_presets WHERE name = 'default'`); err == nil {
		t.Error("deleting referenced preset default succeeded, want foreign key refusal")
	}

	if _, err := db.ExecContext(context.Background(), `DELETE FROM board_presets WHERE name = 'interleaved'`); err != nil {
		t.Errorf("deleting unreferenced preset interleaved: %v", err)
	}
}

func TestBoardPresetsMigrationDown(t *testing.T) {
	dataDir := t.TempDir()
	writeTimelineFile(t, dataDir, `
presets:
  morning:
    - weather
`)

	db := openLegacyDB(t, dataDir)
	defer func() { _ = db.Close() }()

	insertLegacyAlarm(t, db, "preset-alarm", "morning")
	insertLegacyAlarm(t, db, "custom-alarm", "weather,bus.map")

	paths := migrationPaths{boardTimeline: boardTimelinePath(dataDir)}
	if err := applyMigrations(db); err != nil {
		t.Fatalf("applyMigrations: %v", err)
	}
	if err := seedDatabase(context.Background(), db, paths); err != nil {
		t.Fatalf("seedDatabase: %v", err)
	}

	m := newMigrator(t, db)

	if err := m.Migrate(8); err != nil {
		t.Fatalf("migrating down to version 8: %v", err)
	}

	if columnExists(t, db, "alarms", "board_timeline_preset") {
		t.Error("alarms.board_timeline_preset still exists after down migration")
	}

	if tableExists(t, db, "board_presets") {
		t.Error("board_presets table still exists after down migration")
	}

	// The backfilled values are restored to the expression column.
	var boardTimeline string
	if err := db.QueryRowContext(context.Background(), `SELECT board_timeline FROM alarms WHERE id = 'preset-alarm'`).Scan(&boardTimeline); err != nil {
		t.Fatalf("querying restored alarm: %v", err)
	}

	if boardTimeline != "morning" {
		t.Errorf("preset-alarm board_timeline = %q, want %q", boardTimeline, "morning")
	}

	if err := db.QueryRowContext(context.Background(), `SELECT board_timeline FROM alarms WHERE id = 'custom-alarm'`).Scan(&boardTimeline); err != nil {
		t.Fatalf("querying custom alarm: %v", err)
	}

	if boardTimeline != "weather,bus.map" {
		t.Errorf("custom-alarm board_timeline = %q, want %q", boardTimeline, "weather,bus.map")
	}
}

func TestBoardPresetsMigrationSeedsBuiltins(t *testing.T) {
	db, err := New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	want := map[string]string{
		"default":      "weather,bus.map,bus.schedule,bus.progress",
		"interleaved":  "weather,bus.map,weather,bus.schedule,weather,bus.progress",
		"bus-focus":    "bus.map,bus.schedule,bus.progress,weather",
		"advent":       "weather,bus.schedule,calendar.grid,calendar.content",
		"advent-intro": "calendar.countdown,calendar.reveal,calendar.content",
	}

	for name, composition := range want {
		got, builtIn, ok := queryPreset(t, db.DB, name)
		if !ok || got != composition || !builtIn {
			t.Errorf("preset %s = (%q, %t, %t), want (%q, true, true)", name, got, builtIn, ok, composition)
		}
	}

	var count int
	if err := db.DB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM board_presets`).Scan(&count); err != nil {
		t.Fatalf("counting presets: %v", err)
	}

	if count != len(want) {
		t.Errorf("board_presets holds %d rows, want %d", count, len(want))
	}
}

func openLegacyDB(t *testing.T, dataDir string) *sql.DB {
	t.Helper()

	db, err := OpenSQLite(context.Background(), filepath.Join(dataDir, "alarms.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}

	m := newMigrator(t, db)
	if err := m.Migrate(8); err != nil {
		_ = db.Close()
		t.Fatalf("migrating to version 8: %v", err)
	}

	// The migrator is deliberately not closed: its sqlite driver closes
	// the underlying *sql.DB, which the caller owns.
	return db
}

func newMigrator(t *testing.T, db *sql.DB) *migrate.Migrate {
	t.Helper()

	source, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		t.Fatalf("creating migration source: %v", err)
	}

	driver, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		t.Fatalf("creating migration driver: %v", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, "sqlite", driver)
	if err != nil {
		t.Fatalf("creating migration instance: %v", err)
	}

	return m
}

func writeTimelineFile(t *testing.T, dataDir, content string) {
	t.Helper()

	if err := os.WriteFile(
		filepath.Join(dataDir, "board-timeline.yml"),
		[]byte(content),
		0o600,
	); err != nil {
		t.Fatalf("writing timeline file: %v", err)
	}
}

func insertLegacyAlarm(t *testing.T, db *sql.DB, id, boardTimeline string) {
	t.Helper()

	if _, err := db.ExecContext(context.Background(),
		`INSERT INTO alarms (id, name, time, target_type, target_id, source_type,
		                     created_at, updated_at, board_timeline)
		 VALUES (?, ?, '07:00', 'speaker', 'spk-1', 'radio',
		         '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', ?)`,
		id, id, boardTimeline,
	); err != nil {
		t.Fatalf("inserting legacy alarm %q: %v", id, err)
	}
}

func assertAlarmBoardTimeline(t *testing.T, db *sql.DB, id, wantTimeline, wantPreset string) {
	t.Helper()

	var timeline string
	var preset sql.NullString
	if err := db.QueryRowContext(context.Background(),
		`SELECT board_timeline, board_timeline_preset FROM alarms WHERE id = ?`,
		id,
	).Scan(&timeline, &preset); err != nil {
		t.Fatalf("querying alarm %q: %v", id, err)
	}

	if timeline != wantTimeline {
		t.Errorf("alarm %q board_timeline = %q, want %q", id, timeline, wantTimeline)
	}

	gotPreset := ""
	if preset.Valid {
		gotPreset = preset.String
	}

	if gotPreset != wantPreset {
		t.Errorf("alarm %q board_timeline_preset = %q, want %q", id, gotPreset, wantPreset)
	}
}

func queryPreset(t *testing.T, db *sql.DB, name string) (composition string, builtIn bool, ok bool) {
	t.Helper()

	err := db.QueryRowContext(context.Background(),
		`SELECT composition, built_in FROM board_presets WHERE name = ?`,
		name,
	).Scan(&composition, &builtIn)
	if err == sql.ErrNoRows {
		return "", false, false
	}
	if err != nil {
		t.Fatalf("querying preset %q: %v", name, err)
	}

	return composition, builtIn, true
}

func columnExists(t *testing.T, db *sql.DB, table, column string) bool {
	t.Helper()

	rows, err := db.QueryContext(context.Background(), `PRAGMA table_info(`+table+`)`)
	if err != nil {
		t.Fatalf("reading %s columns: %v", table, err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cid int
		var name string
		var columnType string
		var notNull int
		var defaultValue any
		var primary_key int

		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primary_key); err != nil {
			t.Fatalf("reading %s columns: %v", table, err)
		}

		if name == column {
			return true
		}
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("reading %s columns: %v", table, err)
	}

	return false
}

func tableExists(t *testing.T, db *sql.DB, table string) bool {
	t.Helper()

	var count int
	if err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`,
		table,
	).Scan(&count); err != nil {
		t.Fatalf("checking table %s: %v", table, err)
	}

	return count > 0
}
