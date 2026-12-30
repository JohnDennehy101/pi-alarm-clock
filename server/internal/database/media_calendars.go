package database

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/files"
	"gopkg.in/yaml.v3"
)

var (
	// errCalendarConfigAbsent signals that no calendar import config
	// file exists, so the import runs with the built-in defaults.
	errCalendarConfigAbsent = errors.New("calendar import config absent")

	// errLedgerAbsent signals that no season ledger file exists for the
	// current year, so there are no ledger assignments to import.
	errLedgerAbsent = errors.New("advent ledger absent")
)

const (
	// thumbnailWidth and thumbnailHeight size the library-grid preview:
	// the board's 16:9 canvas at a small scale.
	thumbnailWidth  = 320
	thumbnailHeight = 180

	// thumbnailQuality is the JPEG quality for generated thumbnails,
	// matching the board panel renders.
	thumbnailQuality = 85

	// defaultAdventImageDir mirrors the app's default advent image
	// directory (relative to the process working directory, like the app
	// resolves it).
	defaultAdventImageDir = "media/images/advent_calendar"
)

// calendarImportFile is the part of calendar.yml the media and calendar
// import reads; the remaining sections (themes, grid) are display
// styling the app keeps.
type calendarImportFile struct {
	Advent struct {
		Active []string `yaml:"active"`
	} `yaml:"advent"`
	Images struct {
		Advent string `yaml:"advent"`
	} `yaml:"images"`
	Entries map[string]calendarImportEntry `yaml:"entries"`
}

type calendarImportEntry struct {
	Image   string `yaml:"image"`
	Message string `yaml:"message"`
}

// adventLedgerImport is a season ledger file's shape; the used list is
// not imported — no-repeat draws derive the used set from assignment
// rows instead.
type adventLedgerImport struct {
	Season      string            `json:"season"`
	Assignments map[string]string `json:"assignments"`
}

// importMediaAndCalendars imports the file-based advent state as rows:
// every jpeg under the resolved advent image directory becomes a media
// item with a generated thumbnail, an "Advent" calendar is created with
// the configured (or default December 1-24) range, the advent type, and
// the imported images as its pool, and the YAML entries and the current
// season's ledger are imported with references to matching media rows
// (an entry naming a missing file keeps its message with no media link).
// It runs after every migration and is a no-op once calendars holds
// rows, so a failed import leaves the tables empty and retries on the
// next start. The calendar YAML and the ledger files are only read,
// never written.
func importMediaAndCalendars(ctx context.Context, db *sql.DB, paths migrationPaths) error {
	imported, err := calendarsHoldRows(ctx, db)
	if err != nil {
		return err
	}

	if imported {
		return nil
	}

	file, err := loadCalendarImportFile(paths.calendarConfig)
	if err != nil && !errors.Is(err, errCalendarConfigAbsent) {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning calendar import: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := importAdventContent(ctx, tx, paths, file); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing calendar import: %w", err)
	}

	return nil
}

// calendarsHoldRows reports whether the calendars table already holds
// rows, so the import is a no-op once it has run.
func calendarsHoldRows(ctx context.Context, db *sql.DB) (bool, error) {
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM calendars`).Scan(&count); err != nil {
		return false, fmt.Errorf("counting calendars: %w", err)
	}

	return count > 0, nil
}

// importAdventContent imports the media files, the Advent calendar with
// its pool, the YAML entries, and the season ledger inside the
// transaction.
func importAdventContent(ctx context.Context, tx *sql.Tx, paths migrationPaths, file *calendarImportFile) error {
	media, err := importMediaFiles(ctx, tx, paths.mediaDir, adventImageDir(file))
	if err != nil {
		return err
	}

	calendarID, err := insertAdventCalendar(ctx, tx, file, media)
	if err != nil {
		return err
	}

	if err := importCalendarEntries(ctx, tx, calendarID, file, media.byFile); err != nil {
		return err
	}

	return importLedgerAssignments(ctx, tx, calendarID, paths.calendarLedgerDir, media.byFile)
}

// insertAdventCalendar inserts the Advent calendar row with the resolved
// range and the imported media as its pool, returning the new calendar
// id.
func insertAdventCalendar(ctx context.Context, tx *sql.Tx, file *calendarImportFile, media importedMedia) (string, error) {
	start, end, err := adventRange(file)
	if err != nil {
		return "", err
	}

	calendarID, err := newID()
	if err != nil {
		return "", fmt.Errorf("generating calendar id: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO calendars (id, name, start_date, end_date, type)
		 VALUES (?, 'Advent', ?, ?, 'advent')`,
		calendarID, start, end,
	); err != nil {
		return "", fmt.Errorf("inserting advent calendar: %w", err)
	}

	for position, mediaID := range media.order {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO calendar_pool (calendar_id, media_id, position) VALUES (?, ?, ?)`,
			calendarID, mediaID, position,
		); err != nil {
			return "", fmt.Errorf("importing pool position %d: %w", position, err)
		}
	}

	return calendarID, nil
}

// importedMedia maps a source filename to its media row id and lists
// the ids in pool order (sorted filenames).
type importedMedia struct {
	byFile map[string]string
	order  []string
}

// importMediaFiles registers every jpeg under imageDir as a media item
// with a generated thumbnail under mediaDir/thumbs. A file that cannot
// be decoded is skipped with a log line: entries and ledger rows naming
// it keep their text with no media link, as the app does for a missing
// file.
func importMediaFiles(ctx context.Context, tx *sql.Tx, mediaDir, imageDir string) (importedMedia, error) {
	imported := importedMedia{byFile: map[string]string{}}

	names, err := adventImageNames(imageDir)
	if err != nil {
		return imported, err
	}

	thumbDir := filepath.Join(mediaDir, "thumbs")

	for _, name := range names {
		id, err := importMediaFile(ctx, tx, thumbDir, imageDir, name)
		if err != nil {
			return imported, err
		}

		if id == "" {
			continue
		}

		imported.byFile[name] = id
		imported.order = append(imported.order, id)
	}

	return imported, nil
}

// adventImageNames lists the jpeg filenames under imageDir in sorted
// order, returning nil when the directory does not exist.
func adventImageNames(imageDir string) ([]string, error) {
	entries, err := os.ReadDir(imageDir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading advent image dir %s: %w", imageDir, err)
	}

	return sortedJPEGNames(entries), nil
}

// sortedJPEGNames filters directory entries to jpeg filenames in sorted
// order.
func sortedJPEGNames(entries []os.DirEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if isJPEGFile(entry) {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	return names
}

// isJPEGFile reports whether a directory entry is a jpeg file.
func isJPEGFile(entry os.DirEntry) bool {
	if entry.IsDir() {
		return false
	}

	ext := strings.ToLower(filepath.Ext(entry.Name()))

	return ext == ".jpg" || ext == ".jpeg"
}

// importMediaFile registers one image as a media item with its
// thumbnail, returning the new media id. A file that cannot be decoded
// is skipped with a log line and returns an empty id, leaving entries
// and ledger rows naming it with no media link.
func importMediaFile(ctx context.Context, tx *sql.Tx, thumbDir, imageDir, name string) (string, error) {
	source, err := filepath.Abs(filepath.Join(imageDir, name))
	if err != nil {
		return "", fmt.Errorf("resolving advent image %q: %w", name, err)
	}

	info, err := os.Stat(source)
	if err != nil {
		return "", fmt.Errorf("statting advent image %q: %w", name, err)
	}

	img, err := decodeImportImage(source)
	if err != nil {
		log.Printf("database: skipping advent image %s: %v", source, err)

		return "", nil
	}

	id, err := newID()
	if err != nil {
		return "", fmt.Errorf("generating media id: %w", err)
	}

	thumbPath := filepath.Join(thumbDir, id+".jpg")

	if err := os.MkdirAll(thumbDir, 0o750); err != nil {
		return "", fmt.Errorf("creating thumbnail dir: %w", err)
	}

	if err := writeThumbnail(img, thumbPath); err != nil {
		return "", err
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO media_items (id, name, file_path, thumb_path, byte_size, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		id, name, source, thumbPath, info.Size(),
		time.Now().UTC().Format(time.RFC3339Nano),
	); err != nil {
		return "", fmt.Errorf("importing media %q: %w", name, err)
	}

	return id, nil
}

func importCalendarEntries(
	ctx context.Context,
	tx *sql.Tx,
	calendarID string,
	file *calendarImportFile,
	mediaByFile map[string]string,
) error {
	if file == nil {
		return nil
	}

	for _, date := range sortedKeys(file.Entries) {
		entry, err := calendarEntryImport(date, file.Entries[date], mediaByFile)
		if err != nil {
			return err
		}

		if err := insertCalendarEntry(ctx, tx, calendarID, entry); err != nil {
			return err
		}
	}

	return nil
}

// sortedKeys lists a string-keyed map's keys in sorted order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	return keys
}

// calendarEntryImport builds the row for one YAML entry: its normalized
// date, its message, and the media link its image resolves to.
func calendarEntryImport(date string, entry calendarImportEntry, mediaByFile map[string]string) (CalendarEntry, error) {
	normalized, err := normalizeImportDate("calendar entry", date)
	if err != nil {
		return CalendarEntry{}, err
	}

	mediaID, hasMedia := entryMediaLink(entry.Image, mediaByFile)

	return CalendarEntry{
		Date:     normalized,
		MediaID:  mediaID,
		HasMedia: hasMedia,
		Message:  entry.Message,
	}, nil
}

// entryMediaLink resolves an entry image's media link: the registered id
// and true, or empty and false when the entry names no image or the
// import did not register it.
func entryMediaLink(image string, mediaByFile map[string]string) (string, bool) {
	if image == "" {
		return "", false
	}

	id, ok := mediaByFile[image]

	return id, ok
}

// insertCalendarEntry inserts one imported entry row, storing no media
// link when the entry has none.
func insertCalendarEntry(ctx context.Context, tx *sql.Tx, calendarID string, entry CalendarEntry) error {
	var mediaID any
	if entry.HasMedia {
		mediaID = entry.MediaID
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO calendar_entries (calendar_id, date, media_id, message)
		 VALUES (?, ?, ?, ?)`,
		calendarID, entry.Date, mediaID, entry.Message,
	); err != nil {
		return fmt.Errorf("importing entry %s: %w", entry.Date, err)
	}

	return nil
}

// importLedgerAssignments imports the current season's ledger file. An
// assignment naming an image the import did not register is skipped
// with a log line: an assignment row needs a media reference.
func importLedgerAssignments(
	ctx context.Context,
	tx *sql.Tx,
	calendarID, ledgerDir string,
	mediaByFile map[string]string,
) error {
	ledger, err := loadLedgerImport(ledgerDir)
	if errors.Is(err, errLedgerAbsent) {
		return nil
	}

	if err != nil {
		return err
	}

	for _, date := range sortedKeys(ledger.Assignments) {
		assignment, ok, err := ledgerAssignmentImport(date, ledger.Assignments[date], mediaByFile)
		if err != nil {
			return err
		}

		if !ok {
			continue
		}

		if err := insertCalendarAssignment(ctx, tx, calendarID, assignment); err != nil {
			return err
		}
	}

	return nil
}

// loadLedgerImport reads the current season's ledger file, returning
// errLedgerAbsent when it does not exist.
func loadLedgerImport(ledgerDir string) (*adventLedgerImport, error) {
	season := strconv.Itoa(time.Now().Year())

	// #nosec G304 -- ledgerDir is the configured data dir; the filename
	// is the current year.
	data, err := os.ReadFile(filepath.Join(ledgerDir, season+".json"))
	if os.IsNotExist(err) {
		return nil, errLedgerAbsent
	}
	if err != nil {
		return nil, fmt.Errorf("reading advent ledger for %s: %w", season, err)
	}

	var ledger adventLedgerImport
	if err := json.Unmarshal(data, &ledger); err != nil {
		return nil, fmt.Errorf("reading advent ledger for %s: %w", season, err)
	}

	return &ledger, nil
}

// ledgerAssignmentImport builds the row for one ledger assignment: its
// normalized date and its image's media id. An assignment naming an
// image the import did not register is skipped with a log line and
// ok=false: an assignment row needs a media reference.
func ledgerAssignmentImport(date, name string, mediaByFile map[string]string) (CalendarAssignment, bool, error) {
	normalized, err := normalizeImportDate("ledger assignment", date)
	if err != nil {
		return CalendarAssignment{}, false, err
	}

	mediaID, ok := mediaByFile[name]
	if !ok {
		log.Printf(
			"database: ledger assignment %s names unknown image %q; skipping",
			normalized, name,
		)

		return CalendarAssignment{}, false, nil
	}

	return CalendarAssignment{Date: normalized, MediaID: mediaID}, true, nil
}

// insertCalendarAssignment inserts one imported assignment row.
func insertCalendarAssignment(ctx context.Context, tx *sql.Tx, calendarID string, assignment CalendarAssignment) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO calendar_assignments (calendar_id, date, media_id) VALUES (?, ?, ?)`,
		calendarID, assignment.Date, assignment.MediaID,
	); err != nil {
		return fmt.Errorf("importing assignment %s: %w", assignment.Date, err)
	}

	return nil
}

func loadCalendarImportFile(path string) (*calendarImportFile, error) {
	// #nosec G304 -- path is the configured calendar import file under
	// the data dir.
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errCalendarConfigAbsent
		}

		return nil, fmt.Errorf("reading calendar config: %w", err)
	}

	var file calendarImportFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing calendar config: %w", err)
	}

	return &file, nil
}

// adventImageDir resolves the configured advent image directory, falling
// back to the app's default.
func adventImageDir(file *calendarImportFile) string {
	if file != nil && file.Images.Advent != "" {
		return file.Images.Advent
	}

	return defaultAdventImageDir
}

// adventRange resolves the configured inclusive advent range, falling
// back to December 1-24 of the current year.
func adventRange(file *calendarImportFile) (string, string, error) {
	if file != nil && len(file.Advent.Active) == 2 {
		start, err := normalizeImportDate("advent start", file.Advent.Active[0])
		if err != nil {
			return "", "", err
		}

		end, err := normalizeImportDate("advent end", file.Advent.Active[1])
		if err != nil {
			return "", "", err
		}

		return start, end, nil
	}

	year := time.Now().Year()

	return fmt.Sprintf("%d-12-01", year), fmt.Sprintf("%d-12-24", year), nil
}

func normalizeImportDate(what, value string) (string, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return "", fmt.Errorf("calendar import: %s %q: expected date YYYY-MM-DD", what, value)
	}

	return parsed.Format("2006-01-02"), nil
}

func decodeImportImage(path string) (image.Image, error) {
	// #nosec G304 -- path joins the configured import dir with a
	// filename from the operator's import YAML.
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	img, _, err := image.Decode(file)

	return img, err
}

// writeThumbnail encodes img as a contain-fit thumbnail JPEG written
// atomically.
func writeThumbnail(img image.Image, target string) error {
	var buf bytes.Buffer

	if err := jpeg.Encode(
		&buf,
		display.ContainFit(img, thumbnailWidth, thumbnailHeight),
		&jpeg.Options{Quality: thumbnailQuality},
	); err != nil {
		return fmt.Errorf("encoding thumbnail %s: %w", target, err)
	}

	return files.WriteFileAtomic(target, buf.Bytes(), 0o600)
}
