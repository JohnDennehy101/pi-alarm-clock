package database

import (
	"context"
	"database/sql"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// importFixture builds the media-and-calendars import scenario — two
// images, a calendar config with two entries, and a ledger with one
// valid and one missing assignment — migrated and seeded. It answers
// the database, the year, and the import paths.
func importFixture(t *testing.T) (*sql.DB, int, migrationPaths) {
	t.Helper()

	dataDir := t.TempDir()
	imageDir := t.TempDir()
	year := time.Now().Year()

	writeTestJPEG(t, filepath.Join(imageDir, "three wise men.jpeg"), 640, 360)
	writeTestJPEG(t, filepath.Join(imageDir, "aurora.jpg"), 400, 800)

	writeCalendarImportFile(t, dataDir, fmt.Sprintf(`
advent:
  active: [%d-11-20, %d-12-27]
grid:
  style: doors
images:
  advent: "%s"
entries:
  "%d-12-25":
    image: "three wise men.jpeg"
    message: "Wisemen"
  "%d-12-01":
    message: "First of December"
`, year, year, imageDir, year, year))

	writeLedgerImportFile(t, dataDir, year, fmt.Sprintf(`{
  "season": "%d",
  "assignments": {
    "%d-12-14": "aurora.jpg",
    "%d-12-15": "missing.jpeg"
  },
  "used": ["aurora.jpg"]
}`, year, year, year))

	db := openImportTestDB(t, dataDir)
	t.Cleanup(func() { _ = db.Close() })

	paths := importTestPaths(dataDir)

	if err := applyMigrations(db); err != nil {
		t.Fatalf("applyMigrations: %v", err)
	}
	if err := seedDatabase(context.Background(), db, paths); err != nil {
		t.Fatalf("seedDatabase: %v", err)
	}

	return db, year, paths
}

// mediaItemsByName indexes the queried media rows by name.
func mediaItemsByName(items []testMediaItem) map[string]testMediaItem {
	byName := make(map[string]testMediaItem, len(items))
	for _, item := range items {
		byName[item.name] = item
	}

	return byName
}

// assertImportedMedia checks one imported media row's files on disk:
// the stored file exists with the row's byte size, and the thumbnail
// decodes at the library-grid size.
func assertImportedMedia(t *testing.T, item testMediaItem) {
	t.Helper()

	source, err := os.Stat(item.filePath)
	if err != nil {
		t.Errorf("media %q file path %q missing: %v", item.name, item.filePath, err)

		return
	}

	if item.byteSize != source.Size() {
		t.Errorf("media %q byte size = %d, want %d", item.name, item.byteSize, source.Size())
	}

	width, height := decodeTestImage(t, item.thumb)
	if width != thumbnailWidth || height != thumbnailHeight {
		t.Errorf(
			"media %q thumbnail = %dx%d, want %dx%d",
			item.name, width, height, thumbnailWidth, thumbnailHeight,
		)
	}
}

func TestMediaAndCalendarsMigrationImportsCalendar(t *testing.T) {
	db, year, _ := importFixture(t)

	// The imported Advent calendar carries the configured range and the
	// advent type.
	_, name, calendarType, start, end := queryCalendar(t, db)
	if name != "Advent" {
		t.Errorf("calendar name = %q, want %q", name, "Advent")
	}
	if calendarType != "advent" {
		t.Errorf("calendar type = %q, want %q", calendarType, "advent")
	}
	if want := fmt.Sprintf("%d-11-20", year); start != want {
		t.Errorf("calendar start = %q, want %q", start, want)
	}
	if want := fmt.Sprintf("%d-12-27", year); end != want {
		t.Errorf("calendar end = %q, want %q", end, want)
	}
}

func TestMediaAndCalendarsMigrationImportsMedia(t *testing.T) {
	db, _, _ := importFixture(t)

	// Every image file became a media row with a thumbnail on disk.
	media := queryMediaItems(t, db)
	if len(media) != 2 {
		t.Fatalf("media_items holds %d rows, want 2", len(media))
	}

	byName := mediaItemsByName(media)
	for _, name := range []string{"aurora.jpg", "three wise men.jpeg"} {
		item, ok := byName[name]
		if !ok {
			t.Errorf("media item %q was not imported", name)

			continue
		}

		assertImportedMedia(t, item)
	}
}

func TestMediaAndCalendarsMigrationImportsPool(t *testing.T) {
	db, _, _ := importFixture(t)

	calendarID, _, _, _, _ := queryCalendar(t, db)
	byName := mediaItemsByName(queryMediaItems(t, db))

	// The pool holds the imported images in sorted filename order.
	pool := queryPool(t, db, calendarID)
	wantPool := []string{byName["aurora.jpg"].id, byName["three wise men.jpeg"].id}
	if len(pool) != len(wantPool) {
		t.Fatalf("pool holds %d rows, want %d", len(pool), len(wantPool))
	}
	for i, id := range pool {
		if id != wantPool[i] {
			t.Errorf("pool position %d = %q, want %q", i, id, wantPool[i])
		}
	}
}

func TestMediaAndCalendarsMigrationImportsEntries(t *testing.T) {
	db, year, _ := importFixture(t)

	calendarID, _, _, _, _ := queryCalendar(t, db)
	wiseMenID := mediaItemsByName(queryMediaItems(t, db))["three wise men.jpeg"].id

	// The YAML entry with a matching image keeps its media link, and the
	// message-only entry keeps its message with no media link.
	entryDates, entryMedia, entryMessages := queryEntries(t, db, calendarID)
	if len(entryDates) != 2 {
		t.Fatalf("calendar_entries holds %d rows, want 2", len(entryDates))
	}
	if entryDates[0] != fmt.Sprintf("%d-12-01", year) ||
		entryMedia[0].Valid ||
		entryMessages[0] != "First of December" {
		t.Errorf(
			"entry %s: media=%v message=%q, want no media and %q",
			entryDates[0], entryMedia[0].Valid, entryMessages[0], "First of December",
		)
	}
	if entryDates[1] != fmt.Sprintf("%d-12-25", year) ||
		!entryMedia[1].Valid ||
		entryMedia[1].String != wiseMenID ||
		entryMessages[1] != "Wisemen" {
		t.Errorf(
			"entry %s: media=%v %q message=%q, want media %q and message %q",
			entryDates[1], entryMedia[1].Valid, entryMedia[1].String, entryMessages[1],
			wiseMenID, "Wisemen",
		)
	}
}

func TestMediaAndCalendarsMigrationImportsAssignments(t *testing.T) {
	db, year, _ := importFixture(t)

	calendarID, _, _, _, _ := queryCalendar(t, db)
	auroraID := mediaItemsByName(queryMediaItems(t, db))["aurora.jpg"].id

	// The current season's ledger imported with its media link; the
	// assignment naming a missing file was skipped.
	assignDates, assignMedia := queryAssignments(t, db, calendarID)
	if len(assignDates) != 1 ||
		assignDates[0] != fmt.Sprintf("%d-12-14", year) ||
		assignMedia[0] != auroraID {
		t.Errorf(
			"assignments = %v of %v, want [%s] of [%s]",
			assignDates, assignMedia, fmt.Sprintf("%d-12-14", year), auroraID,
		)
	}

	// Referenced media is protected: the database refuses the delete.
	if _, err := db.ExecContext(context.Background(), `DELETE FROM media_items WHERE id = ?`, auroraID); err == nil {
		t.Error("deleting referenced media item succeeded, want foreign key refusal")
	}
}

func TestMediaAndCalendarsMigrationRerunIsNoOp(t *testing.T) {
	db, _, paths := importFixture(t)

	// The import is a no-op once rows exist: a second run leaves the
	// tables untouched.
	if err := applyMigrations(db); err != nil {
		t.Fatalf("applyMigrations (second run): %v", err)
	}
	if err := seedDatabase(context.Background(), db, paths); err != nil {
		t.Fatalf("seedDatabase (second run): %v", err)
	}
	var count int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM media_items`).Scan(&count); err != nil {
		t.Fatalf("counting media after re-run: %v", err)
	}
	if count != 2 {
		t.Errorf("media_items holds %d rows after re-run, want 2", count)
	}
}

func TestMediaAndCalendarsMigrationDown(t *testing.T) {
	dataDir := t.TempDir()
	imageDir := t.TempDir()
	year := time.Now().Year()

	writeTestJPEG(t, filepath.Join(imageDir, "santa.jpeg"), 640, 360)

	configPath := calendarConfigPath(dataDir)
	ledgerPath := filepath.Join(calendarLedgerDir(dataDir), fmt.Sprintf("%d.json", year))

	if err := os.MkdirAll(filepath.Dir(ledgerPath), 0o750); err != nil {
		t.Fatalf("creating ledger dir: %v", err)
	}

	configBefore := fmt.Sprintf("advent:\n  active: [%d-12-01, %d-12-24]\n", year, year)
	writeCalendarImportFile(t, dataDir, configBefore)

	ledgerBefore := fmt.Sprintf(`{"season": "%d", "assignments": {}}`, year)
	if err := os.WriteFile(ledgerPath, []byte(ledgerBefore), 0o600); err != nil {
		t.Fatalf("writing ledger: %v", err)
	}

	db := openImportTestDB(t, dataDir)
	defer func() { _ = db.Close() }()

	if err := applyMigrations(db); err != nil {
		t.Fatalf("applyMigrations: %v", err)
	}
	if err := seedDatabase(context.Background(), db, importTestPaths(dataDir)); err != nil {
		t.Fatalf("seedDatabase: %v", err)
	}

	m := newMigrator(t, db)
	if err := m.Migrate(10); err != nil {
		t.Fatalf("migrating down to version 10: %v", err)
	}

	for _, table := range []string{
		"media_items",
		"calendars",
		"calendar_pool",
		"calendar_entries",
		"calendar_assignments",
		"calendar_settings",
	} {
		if tableExists(t, db, table) {
			t.Errorf("table %s still exists after down migration", table)
		}
	}

	// The import only reads the YAML and ledger files: both are untouched,
	// and the source images stay in place.
	configAfter, err := os.ReadFile(configPath) // #nosec G304 -- config under the test's temp data dir.
	if err != nil {
		t.Fatalf("reading calendar config after down: %v", err)
	}
	if string(configAfter) != configBefore {
		t.Errorf("calendar config after down = %q, want %q", configAfter, configBefore)
	}

	ledgerAfter, err := os.ReadFile(ledgerPath) // #nosec G304 -- ledger under the test's temp data dir.
	if err != nil {
		t.Fatalf("reading ledger after down: %v", err)
	}
	if string(ledgerAfter) != ledgerBefore {
		t.Errorf("ledger after down = %q, want %q", ledgerAfter, ledgerBefore)
	}

	if _, err := os.Stat(filepath.Join(imageDir, "santa.jpeg")); err != nil {
		t.Errorf("source image missing after down: %v", err)
	}
}

func TestMediaAndCalendarsImportDefaults(t *testing.T) {
	db, err := New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	// With no calendar files, the import still creates the Advent
	// calendar with the default December 1-24 range and the advent type.
	_, name, calendarType, start, end := queryCalendar(t, db.DB)
	if name != "Advent" {
		t.Errorf("calendar name = %q, want %q", name, "Advent")
	}
	if calendarType != "advent" {
		t.Errorf("calendar type = %q, want %q", calendarType, "advent")
	}

	year := time.Now().Year()
	if want := fmt.Sprintf("%d-12-01", year); start != want {
		t.Errorf("calendar start = %q, want %q", start, want)
	}
	if want := fmt.Sprintf("%d-12-24", year); end != want {
		t.Errorf("calendar end = %q, want %q", end, want)
	}

	var count int
	if err := db.DB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM media_items`).Scan(&count); err != nil {
		t.Fatalf("counting media: %v", err)
	}
	if count != 0 {
		t.Errorf("media_items holds %d rows, want 0", count)
	}
}

type testMediaItem struct {
	id       string
	name     string
	filePath string
	thumb    string
	byteSize int64
}

func importTestPaths(dataDir string) migrationPaths {
	return migrationPaths{
		boardTimeline:     boardTimelinePath(dataDir),
		calendarConfig:    calendarConfigPath(dataDir),
		calendarLedgerDir: calendarLedgerDir(dataDir),
		mediaDir:          mediaDataDir(dataDir),
	}
}

func openImportTestDB(t *testing.T, dataDir string) *sql.DB {
	t.Helper()

	db, err := OpenSQLite(context.Background(), filepath.Join(dataDir, "alarms.db"))
	if err != nil {
		t.Fatalf("opening database: %v", err)
	}

	return db
}

func writeCalendarImportFile(t *testing.T, dataDir, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(dataDir, "calendar"), 0o750); err != nil {
		t.Fatalf("creating calendar dir: %v", err)
	}

	if err := os.WriteFile(
		calendarConfigPath(dataDir),
		[]byte(content),
		0o600,
	); err != nil {
		t.Fatalf("writing calendar config: %v", err)
	}
}

func writeLedgerImportFile(t *testing.T, dataDir string, year int, content string) {
	t.Helper()

	if err := os.MkdirAll(calendarLedgerDir(dataDir), 0o750); err != nil {
		t.Fatalf("creating ledger dir: %v", err)
	}

	path := filepath.Join(calendarLedgerDir(dataDir), fmt.Sprintf("%d.json", year))
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing ledger: %v", err)
	}
}

// writeTestJPEG writes a solid-colour JPEG of the given dimensions.
func writeTestJPEG(t *testing.T, path string, width, height int) {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 128, A: 255})
		}
	}

	file, err := os.Create(path) // #nosec G304 -- creates an image fixture under t.TempDir().
	if err != nil {
		t.Fatalf("creating %s: %v", path, err)
	}
	defer func() { _ = file.Close() }()

	if err := jpeg.Encode(file, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encoding %s: %v", path, err)
	}
}

func decodeTestImage(t *testing.T, path string) (int, int) {
	t.Helper()

	file, err := os.Open(path) // #nosec G304 -- opens an image fixture under t.TempDir().
	if err != nil {
		t.Fatalf("opening %s: %v", path, err)
	}
	defer func() { _ = file.Close() }()

	img, _, err := image.Decode(file)
	if err != nil {
		t.Fatalf("decoding %s: %v", path, err)
	}

	return img.Bounds().Dx(), img.Bounds().Dy()
}

func queryCalendar(t *testing.T, db *sql.DB) (id, name, calendarType, start, end string) {
	t.Helper()

	err := db.QueryRowContext(context.Background(),
		`SELECT id, name, type, start_date, end_date FROM calendars`,
	).Scan(&id, &name, &calendarType, &start, &end)
	if err != nil {
		t.Fatalf("querying calendar: %v", err)
	}

	return id, name, calendarType, start, end
}

func queryMediaItems(t *testing.T, db *sql.DB) []testMediaItem {
	t.Helper()

	rows, err := db.QueryContext(context.Background(),
		`SELECT id, name, file_path, thumb_path, byte_size FROM media_items ORDER BY name`,
	)
	if err != nil {
		t.Fatalf("querying media items: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var items []testMediaItem
	for rows.Next() {
		var item testMediaItem
		var thumb sql.NullString

		if err := rows.Scan(
			&item.id, &item.name, &item.filePath, &thumb, &item.byteSize,
		); err != nil {
			t.Fatalf("reading media item: %v", err)
		}

		item.thumb = thumb.String
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("reading media items: %v", err)
	}

	return items
}

func queryPool(t *testing.T, db *sql.DB, calendarID string) []string {
	t.Helper()

	rows, err := db.QueryContext(context.Background(),
		`SELECT media_id FROM calendar_pool WHERE calendar_id = ? ORDER BY position`,
		calendarID,
	)
	if err != nil {
		t.Fatalf("querying pool: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("reading pool row: %v", err)
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("reading pool: %v", err)
	}

	return ids
}

func queryEntries(t *testing.T, db *sql.DB, calendarID string) ([]string, []sql.NullString, []string) {
	t.Helper()

	rows, err := db.QueryContext(context.Background(),
		`SELECT date, media_id, message FROM calendar_entries
		  WHERE calendar_id = ? ORDER BY date`,
		calendarID,
	)
	if err != nil {
		t.Fatalf("querying entries: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var dates []string
	var media []sql.NullString
	var messages []string

	for rows.Next() {
		var date string
		var mediaID sql.NullString
		var message string

		if err := rows.Scan(&date, &mediaID, &message); err != nil {
			t.Fatalf("reading entry: %v", err)
		}

		dates = append(dates, date)
		media = append(media, mediaID)
		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("reading entries: %v", err)
	}

	return dates, media, messages
}

func queryAssignments(t *testing.T, db *sql.DB, calendarID string) ([]string, []string) {
	t.Helper()

	rows, err := db.QueryContext(context.Background(),
		`SELECT date, media_id FROM calendar_assignments
		  WHERE calendar_id = ? ORDER BY date`,
		calendarID,
	)
	if err != nil {
		t.Fatalf("querying assignments: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var dates []string
	var media []string

	for rows.Next() {
		var date, mediaID string
		if err := rows.Scan(&date, &mediaID); err != nil {
			t.Fatalf("reading assignment: %v", err)
		}
		dates = append(dates, date)
		media = append(media, mediaID)
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("reading assignments: %v", err)
	}

	return dates, media
}
