package board

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	calpkg "github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

func writeTestJPEG(t *testing.T, path string, w, h int) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("creating image dir: %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 90, A: 255})
		}
	}

	file, err := os.Create(path) // #nosec G304 -- creates a fixture under t.TempDir().
	if err != nil {
		t.Fatalf("creating %s: %v", path, err)
	}
	defer func() { _ = file.Close() }()

	if err := jpeg.Encode(file, img, nil); err != nil {
		t.Fatalf("encoding %s: %v", path, err)
	}
}

func writeCalendarConfig(t *testing.T, dataDir, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(filepath.Join(dataDir, "calendar", "calendar.yml")), 0o750); err != nil {
		t.Fatalf("creating calendar dir: %v", err)
	}

	if err := os.WriteFile(
		filepath.Join(dataDir, "calendar", "calendar.yml"),
		[]byte(content),
		0o600,
	); err != nil {
		t.Fatalf("writing calendar config: %v", err)
	}
}

// contentCalendarService builds a calendar service against a fresh
// database: content resolves from the calendar rows, not the YAML file.
func contentCalendarService(t *testing.T) (*calpkg.Service, *database.Database) {
	t.Helper()

	dataDir := t.TempDir()

	db, err := database.New(context.Background(), dataDir)
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	service := calpkg.NewServiceWithContent(
		dataDir,
		calpkg.NewRepositoryPort(db.CalendarRepository),
		calpkg.NewContentPort(db.MediaRepository),
	)

	return service, db
}

// dayContentTransientOK answers one transient day content read,
// failing the test on error.
func dayContentTransientOK(t *testing.T, service *calpkg.Service, calendarID string, now time.Time) *calpkg.DayContent {
	t.Helper()

	content, err := service.DayContentTransient(context.Background(), calpkg.CalendarID(calendarID), now)
	if err != nil {
		t.Fatalf("transient day content: %v", err)
	}

	return content
}

// dayContentOK answers one recording day content read, failing the
// test on error.
func dayContentOK(t *testing.T, service *calpkg.Service, calendarID string, now time.Time) *calpkg.DayContent {
	t.Helper()

	content, err := service.DayContent(context.Background(), calpkg.CalendarID(calendarID), now)
	if err != nil {
		t.Fatalf("recording day content: %v", err)
	}

	return content
}

// wouldDrawOK answers the pool draw for one date, failing the test on
// error.
func wouldDrawOK(t *testing.T, service *calpkg.Service, calendarID, date string) calpkg.MediaID {
	t.Helper()

	mediaID, err := service.WouldDraw(
		context.Background(),
		calpkg.CalendarID(calendarID),
		calpkg.CalendarDate(date),
	)
	if err != nil {
		t.Fatalf("would draw: %v", err)
	}

	return mediaID
}

// listAssignmentsOK answers the calendar's recorded assignments,
// failing the test on error.
func listAssignmentsOK(t *testing.T, db *database.Database, calendarID string) []database.CalendarAssignment {
	t.Helper()

	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), calendarID)
	if err != nil {
		t.Fatalf("listing assignments: %v", err)
	}

	return assignments
}

// insertTestMedia stores a generated JPEG in the media library.
func insertTestMedia(
	t *testing.T,
	db *database.Database,
	name string,
	w, h int,
) database.MediaItem {
	t.Helper()

	var buf bytes.Buffer

	img := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 90, A: 255})
		}
	}

	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encoding %s: %v", name, err)
	}

	item, err := db.MediaRepository.Insert(context.Background(), name, buf.Bytes())
	if err != nil {
		t.Fatalf("inserting %s: %v", name, err)
	}

	return item
}

// calendarSpec describes a calendar a test wants created; the type is
// always standard.
type calendarSpec struct {
	name       string
	start, end string
	pool       []string
}

// createCalendar creates a calendar with the given spec; content
// resolution addresses it by ID, so nothing activates it.
func createCalendar(t *testing.T, db *database.Database, spec calendarSpec) database.Calendar {
	t.Helper()

	calendar, err := db.CalendarRepository.Create(context.Background(), database.CalendarDraft{
		Name:      spec.name,
		Type:      database.CalendarTypeStandard,
		StartDate: spec.start,
		EndDate:   spec.end,
		Pool:      spec.pool,
	})
	if err != nil {
		t.Fatalf("creating calendar %q: %v", spec.name, err)
	}

	return calendar
}

// imageFingerprint hashes a decoded image's pixels, so two resolutions
// of the same media item can be compared exactly.
func imageFingerprint(img image.Image) uint64 {
	var sum uint64

	bounds := img.Bounds()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, blue, a := img.At(x, y).RGBA()
			sum = sum*31 + uint64(r) + uint64(g)<<8 + uint64(blue)<<16 + uint64(a)<<24
		}
	}

	return sum
}

func TestCalendarPinnedEntryWins(t *testing.T) {
	service, db := contentCalendarService(t)

	pinned := insertTestMedia(t, db, "pinned.jpg", 320, 240)
	other := insertTestMedia(t, db, "other.jpg", 320, 240)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: []string{other.ID}})

	if err := db.CalendarRepository.SetEntry(context.Background(),
		calendar.ID, "2025-12-07", pinned.ID, "christmas number one",
	); err != nil {
		t.Fatalf("pinning entry: %v", err)
	}

	// A message-only entry (no media link) keeps its message.
	if err := db.CalendarRepository.SetEntry(context.Background(),
		calendar.ID, "2025-12-08", "", "words only",
	); err != nil {
		t.Fatalf("pinning message-only entry: %v", err)
	}

	now := time.Date(2025, 12, 7, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), calpkg.CalendarID(calendar.ID), now)
	if err != nil {
		t.Fatalf("day content: %v", err)
	}

	if content == nil {
		t.Fatal("expected content for the pinned day")
	}

	if content.Message != "christmas number one" {
		t.Fatalf("message = %q, want the pinned entry message", content.Message)
	}

	if content.Image == nil {
		t.Fatal("expected the pinned entry's media")
	}

	wordsOnly, err := service.DayContent(
		context.Background(),
		calpkg.CalendarID(calendar.ID),
		time.Date(2025, 12, 8, 7, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("message-only day content: %v", err)
	}

	if wordsOnly == nil || wordsOnly.Message != "words only" {
		t.Fatalf("message-only entry = %+v, want the message with no image", wordsOnly)
	}

	if wordsOnly.Image != nil {
		t.Fatal("message-only entry rendered an image")
	}
}

// The first resolution of a date draws from the pool and records the
// assignment; a re-read (even from a fresh service over the same rows)
// returns the same content and records nothing further.
func TestCalendarDrawnAssignmentRecordedOnce(t *testing.T) {
	service, db := contentCalendarService(t)

	a := insertTestMedia(t, db, "a.jpg", 320, 240)
	b := insertTestMedia(t, db, "b.jpg", 320, 240)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: []string{a.ID, b.ID}})

	now := time.Date(2025, 12, 3, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), calpkg.CalendarID(calendar.ID), now)
	if err != nil {
		t.Fatalf("day content: %v", err)
	}

	if content == nil || content.Image == nil {
		t.Fatal("expected content with an image on the drawn day")
	}

	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), calendar.ID)
	if err != nil {
		t.Fatalf("listing assignments: %v", err)
	}

	if len(assignments) != 1 || assignments[0].Date != "2025-12-03" {
		t.Fatalf("assignments = %+v, want exactly the one drawn assignment", assignments)
	}

	// A second service over the same rows re-reads the assignment.
	reread := calpkg.NewServiceWithContent(
		t.TempDir(),
		calpkg.NewRepositoryPort(db.CalendarRepository),
		calpkg.NewContentPort(db.MediaRepository),
	)

	again, err := reread.DayContent(context.Background(), calpkg.CalendarID(calendar.ID), now)
	if err != nil {
		t.Fatalf("re-read day content: %v", err)
	}

	if again == nil || again.Image == nil {
		t.Fatal("expected content on the re-read")
	}

	if imageFingerprint(again.Image) != imageFingerprint(content.Image) {
		t.Fatal("re-read drew different content than the recorded assignment")
	}

	after, err := db.CalendarRepository.ListAssignments(context.Background(), calendar.ID)
	if err != nil {
		t.Fatalf("listing assignments after re-read: %v", err)
	}

	if len(after) != 1 {
		t.Fatalf("assignments after re-read = %+v, want still exactly one", after)
	}
}

// The transient draw answers the same choice the recording draw would
// without writing: repeated transient reads of an unassigned in-range
// date agree on the drawn media, the would-draw answer names that
// media, the ledger stays empty, and the recording draw afterwards
// records the same draw.
func TestCalendarTransientDrawRecordsNothing(t *testing.T) {
	service, db := contentCalendarService(t)

	a := insertTestMedia(t, db, "a.jpg", 320, 240)
	b := insertTestMedia(t, db, "b.jpg", 320, 240)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: []string{a.ID, b.ID}})

	now := time.Date(2025, 12, 3, 7, 0, 0, 0, time.UTC)

	transient := dayContentTransientOK(t, service, calendar.ID, now)
	if transient == nil || transient.Image == nil {
		t.Fatal("expected content with an image on the transiently drawn day")
	}

	again := dayContentTransientOK(t, service, calendar.ID, now)
	if again == nil || imageFingerprint(again.Image) != imageFingerprint(transient.Image) {
		t.Fatal("repeated transient reads resolved different choices")
	}

	wouldDraw := wouldDrawOK(t, service, calendar.ID, "2025-12-03")
	if wouldDraw != calpkg.MediaID(a.ID) && wouldDraw != calpkg.MediaID(b.ID) {
		t.Fatalf("would draw = %q, want a pool item", wouldDraw)
	}

	assignments := listAssignmentsOK(t, db, calendar.ID)
	if len(assignments) != 0 {
		t.Fatalf("assignments = %+v, want none: the transient draw must not record", assignments)
	}

	recorded := dayContentOK(t, service, calendar.ID, now)
	if recorded == nil || recorded.Image == nil {
		t.Fatal("expected content from the recording draw")
	}

	assignments = listAssignmentsOK(t, db, calendar.ID)
	if len(assignments) != 1 || assignments[0].Date != "2025-12-03" || assignments[0].MediaID != string(wouldDraw) {
		t.Fatalf(
			"assignments = %+v, want the one draw the transient reads answered",
			assignments,
		)
	}
}

// WouldDraw answers only an in-range date with no entry and no
// assignment: an out-of-range date, a pinned entry, and a recorded
// assignment all resolve to no would-draw, while an unassigned date
// draws from the pool's still-unused items.
func TestCalendarWouldDrawGating(t *testing.T) {
	service, db := contentCalendarService(t)

	a := insertTestMedia(t, db, "a.jpg", 320, 240)
	b := insertTestMedia(t, db, "b.jpg", 320, 240)
	c := insertTestMedia(t, db, "c.jpg", 320, 240)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: []string{a.ID, b.ID, c.ID}})

	// The entry's media does not consume the pool; the assignment's
	// media does.
	if err := db.CalendarRepository.SetEntry(context.Background(),
		calendar.ID, "2025-12-05", a.ID, "pinned",
	); err != nil {
		t.Fatalf("pinning entry: %v", err)
	}

	if err := db.CalendarRepository.SetAssignment(context.Background(),
		calendar.ID, "2025-12-06", b.ID,
	); err != nil {
		t.Fatalf("recording assignment: %v", err)
	}

	unassigned, err := service.WouldDraw(context.Background(), calpkg.CalendarID(calendar.ID), "2025-12-07")
	if err != nil {
		t.Fatalf("unassigned day: %v", err)
	}

	if unassigned != calpkg.MediaID(a.ID) && unassigned != calpkg.MediaID(c.ID) {
		t.Fatalf("unassigned would draw = %q, want the unused pool item", unassigned)
	}

	for _, test := range []struct {
		name string
		date string
	}{
		{"pinned entry", "2025-12-05"},
		{"recorded assignment", "2025-12-06"},
		{"before the range", "2025-11-30"},
		{"after the range", "2025-12-25"},
	} {
		got, err := service.WouldDraw(context.Background(), calpkg.CalendarID(calendar.ID), calpkg.CalendarDate(test.date))
		if err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}

		if got != "" {
			t.Errorf("%s: would draw = %q, want none", test.name, got)
		}
	}
}

func TestCalendarDrawsNeverRepeat(t *testing.T) {
	service, db := contentCalendarService(t)

	pool := make([]string, 0, 3)
	for _, name := range []string{"a.jpg", "b.jpg", "c.jpg"} {
		item := insertTestMedia(t, db, name, 320, 240)
		pool = append(pool, item.ID)
	}

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: pool})

	drawn := map[string]bool{}

	for day := 1; day <= 3; day++ {
		now := time.Date(2025, 12, day, 7, 0, 0, 0, time.UTC)

		if _, err := service.DayContent(context.Background(), calpkg.CalendarID(calendar.ID), now); err != nil {
			t.Fatalf("day %d: %v", day, err)
		}
	}

	assignments, err := db.CalendarRepository.ListAssignments(context.Background(), calendar.ID)
	if err != nil {
		t.Fatalf("listing assignments: %v", err)
	}

	if len(assignments) != 3 {
		t.Fatalf("assignments = %+v, want one per drawn day", assignments)
	}

	for _, assignment := range assignments {
		if drawn[assignment.MediaID] {
			t.Fatalf("media %s drawn twice across the season", assignment.MediaID)
		}
		drawn[assignment.MediaID] = true
	}
}

// Once every pool item sits in an assignment, a further date has nothing
// left to draw and resolves to no content.
func TestCalendarPoolExhaustedResolvesWithoutContent(t *testing.T) {
	service, db := contentCalendarService(t)

	only := insertTestMedia(t, db, "only.jpg", 320, 240)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: []string{only.ID}})

	first, err := service.DayContent(
		context.Background(),
		calpkg.CalendarID(calendar.ID),
		time.Date(2025, 12, 1, 7, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("first day: %v", err)
	}

	if first == nil {
		t.Fatal("expected content on the first drawn day")
	}

	second, err := service.DayContent(
		context.Background(),
		calpkg.CalendarID(calendar.ID),
		time.Date(2025, 12, 2, 7, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("second day: %v", err)
	}

	if second != nil {
		t.Fatalf("expected no content once the pool is exhausted, got %+v", second)
	}
}

func TestCalendarOutsideRangeResolvesWithoutContent(t *testing.T) {
	service, db := contentCalendarService(t)

	only := insertTestMedia(t, db, "a.jpg", 320, 240)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: []string{only.ID}})

	tests := []time.Time{
		time.Date(2025, 7, 4, 7, 0, 0, 0, time.UTC),
		time.Date(2025, 11, 30, 7, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 25, 7, 0, 0, 0, time.UTC),
	}

	for _, now := range tests {
		content, err := service.DayContent(context.Background(), calpkg.CalendarID(calendar.ID), now)
		if err != nil {
			t.Fatalf("day content %s: %v", now, err)
		}

		if content != nil {
			t.Fatalf("expected no content on %s, got %+v", now, content)
		}
	}
}

// DayContent follows the calendar it addresses: the same service
// resolves each addressed calendar by ID, its range gating the content,
// and an empty or unknown reference resolves to no content.
func TestCalendarDayContentResolvesAgainstAddressedCalendar(t *testing.T) {
	service, db := contentCalendarService(t)

	north := createCalendar(t, db, calendarSpec{name: "North", start: "2025-12-01", end: "2025-12-24", pool: nil})
	south := createCalendar(t, db, calendarSpec{name: "South", start: "2026-01-01", end: "2026-01-31", pool: nil})

	if err := db.CalendarRepository.SetEntry(context.Background(),
		north.ID, "2025-12-07", "", "north pole",
	); err != nil {
		t.Fatalf("pinning north entry: %v", err)
	}

	if err := db.CalendarRepository.SetEntry(context.Background(),
		south.ID, "2026-01-15", "", "south pole",
	); err != nil {
		t.Fatalf("pinning south entry: %v", err)
	}

	december := time.Date(2025, 12, 7, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), calpkg.CalendarID(north.ID), december)
	if err != nil {
		t.Fatalf("north day content: %v", err)
	}

	if content == nil || content.Message != "north pole" {
		t.Fatalf("north day content = %+v, want the north entry", content)
	}

	// The same December date falls outside South's range.
	content, err = service.DayContent(context.Background(), calpkg.CalendarID(south.ID), december)
	if err != nil {
		t.Fatalf("south day content: %v", err)
	}

	if content != nil {
		t.Fatalf("expected no content under the south calendar in December, got %+v", content)
	}

	january := time.Date(2026, 1, 15, 7, 0, 0, 0, time.UTC)

	content, err = service.DayContent(context.Background(), calpkg.CalendarID(south.ID), january)
	if err != nil {
		t.Fatalf("south january content: %v", err)
	}

	if content == nil || content.Message != "south pole" {
		t.Fatalf("south january content = %+v, want the south entry", content)
	}

	// An empty or unknown reference resolves to no content.
	content, err = service.DayContent(context.Background(), "", january)
	if err != nil {
		t.Fatalf("unaddressed day content: %v", err)
	}

	if content != nil {
		t.Fatalf("expected no content without an addressed calendar, got %+v", content)
	}

	content, err = service.DayContent(context.Background(), "no-such-id", january)
	if err != nil {
		t.Fatalf("unknown-reference day content: %v", err)
	}

	if content != nil {
		t.Fatalf("expected no content under an unknown reference, got %+v", content)
	}
}

func TestCalendarNormalisesImages(t *testing.T) {
	service, db := contentCalendarService(t)

	item := insertTestMedia(t, db, "wide.jpg", 640, 360)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: []string{item.ID}})

	now := time.Date(2025, 12, 9, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), calpkg.CalendarID(calendar.ID), now)
	if err != nil {
		t.Fatalf("day content: %v", err)
	}

	if content == nil || content.Image == nil {
		t.Fatal("expected content with an image")
	}

	bounds := content.Image.Bounds()
	if bounds.Dx() != display.BoardWidth || bounds.Dy() != display.BoardHeight {
		t.Fatalf(
			"normalised size = %dx%d, want %dx%d",
			bounds.Dx(),
			bounds.Dy(),
			display.BoardWidth,
			display.BoardHeight,
		)
	}
}

func TestCalendarNormalisationLetterboxesPortraitImages(t *testing.T) {
	// A 300x400 portrait photo: contain-fit must keep the whole image and
	// letterbox the sides with the board background instead of cropping.
	service, db := contentCalendarService(t)

	item := insertTestMedia(t, db, "portrait.jpg", 300, 400)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: []string{item.ID}})

	now := time.Date(2025, 12, 9, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), calpkg.CalendarID(calendar.ID), now)
	if err != nil {
		t.Fatalf("day content: %v", err)
	}

	if content == nil || content.Image == nil {
		t.Fatal("expected content with an image")
	}

	img := content.Image
	bounds := img.Bounds()
	if bounds.Dx() != display.BoardWidth || bounds.Dy() != display.BoardHeight {
		t.Fatalf(
			"normalised size = %dx%d, want %dx%d",
			bounds.Dx(),
			bounds.Dy(),
			display.BoardWidth,
			display.BoardHeight,
		)
	}

	// 300x400 contained into 1280x720 scales to 540x720: side bars of 370px.
	// JPEG is lossy, so allow a small tolerance around the board background.
	r32, g32, b32, _ := img.At(5, 5).RGBA()
	if r, g, b := int(r32>>8), int(g32>>8), int(b32>>8); !nearColour([3]int{r, g, b}, [3]int{13, 15, 20}, 24) {
		t.Fatalf("letterbox bar = %d,%d,%d, want the board background", r, g, b)
	}

	cr32, cg32, cb32, _ := img.At(display.BoardWidth/2, display.BoardHeight/2).RGBA()
	cr, cg, cb := int(cr32>>8), int(cg32>>8), int(cb32>>8)
	if nearColour([3]int{cr, cg, cb}, [3]int{13, 15, 20}, 24) {
		t.Fatal("image centre is letterbox background; the photo did not survive normalisation")
	}
}

func nearColour(got, want [3]int, tolerance int) bool {
	return abs(got[0]-want[0]) <= tolerance &&
		abs(got[1]-want[1]) <= tolerance &&
		abs(got[2]-want[2]) <= tolerance
}

func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

// Without a content store the doors grid keeps its historic December
// default: doors inside December 1-24, month outside.
func TestCalendarGridStyleByMonth(t *testing.T) {
	service := calpkg.NewService(t.TempDir())

	january := service.GridData(context.Background(), "", time.Date(2026, 1, 14, 7, 0, 0, 0, time.UTC))
	if january.Style != display.CalendarGridMonth {
		t.Errorf("january style = %v, want month", january.Style)
	}

	december := service.GridData(context.Background(), "", time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC))
	if december.Style != display.CalendarGridDoors {
		t.Errorf("december style = %v, want doors", december.Style)
	}
}

// A calendar whose range reaches outside December serves content and the
// doors grid inside its own range.
func TestCalendarGridDoorsInsideCalendarRange(t *testing.T) {
	service, db := contentCalendarService(t)

	item := insertTestMedia(t, db, "hot chocolate.jpeg", 400, 300)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter", start: "2026-11-20", end: "2026-12-27", pool: []string{item.ID}})

	november := time.Date(2026, 11, 30, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), calpkg.CalendarID(calendar.ID), november)
	if err != nil {
		t.Fatalf("november day content: %v", err)
	}

	if content == nil || content.Image == nil {
		t.Fatal("expected content inside the calendar's range")
	}

	if grid := service.GridData(context.Background(), calpkg.CalendarID(calendar.ID), november); grid.Style != display.CalendarGridDoors {
		t.Fatalf("november grid style = %v, want doors inside the range", grid.Style)
	}
}

// renderRevealFrame renders one still frame of the reveal panel through
// the board service — the frame the cast actually receives — and decodes
// it back from disk.
func renderRevealFrame(
	t *testing.T,
	calendar *calpkg.Service,
	timeline *Timeline,
	start, render time.Time,
) image.Image {
	t.Helper()

	board := NewBoardService(
		filepath.Join(t.TempDir(), "boards"),
		nil,
		nil,
		BoardTimelineConfig{Timeline: &Timeline{}},
	)

	renderer, err := display.NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}

	const baseURL = "http://boards.local/display/boards"

	board.Configure(renderer, baseURL)
	board.SetCalendar(calendar)

	url, err := board.BoardURLForTimeline(context.Background(), BoardRenderRequest{
		SessionStart: start,
		RenderTime:   render,
		Timeline:     timeline,
	}, "")
	if err != nil {
		t.Fatalf("board render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(
		board.boardsRoot,
		strings.TrimPrefix(url, baseURL+"/"),
	))
	if err != nil {
		t.Fatalf("reading rendered frame: %v", err)
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decoding rendered frame: %v", err)
	}

	return img
}

// A board render addresses no calendar, so the reveal panel renders the
// no-content fallback even when a calendar row carries content: the
// content only reaches the frame through a render that addresses the
// calendar. The styling-only control at the same moment renders the same
// fallback, so the two frames must agree.
func TestRevealPanelRendersNoContentWithoutAddressedCalendar(t *testing.T) {
	service, db := contentCalendarService(t)

	pinned := insertTestMedia(t, db, "pinned.jpg", 320, 240)

	calendar := createCalendar(t, db, calendarSpec{name: "Winter Advent", start: "2025-12-01", end: "2025-12-24", pool: nil})

	if err := db.CalendarRepository.SetEntry(context.Background(),
		calendar.ID, "2025-12-07", pinned.ID, "christmas number one",
	); err != nil {
		t.Fatalf("pinning entry: %v", err)
	}

	timeline := &Timeline{Steps: []TimelineStep{
		{Panel: display.PanelCalendarReveal, Duration: 2 * time.Minute},
	}}

	start := time.Date(2025, 12, 7, 7, 0, 0, 0, time.UTC)
	render := start.Add(25 * time.Second)

	frame := renderRevealFrame(t, service, timeline, start, render)

	control := renderRevealFrame(
		t,
		calpkg.NewService(t.TempDir()),
		timeline,
		start,
		render,
	)

	if imageFingerprint(control) != imageFingerprint(frame) {
		t.Fatal(
			"the content-backed service rendered content through an unaddressed board render",
		)
	}
}

func TestCalendarThemeActiveRange(t *testing.T) {
	dataDir := t.TempDir()
	writeCalendarConfig(t, dataDir, `
themes:
  christmas:
    active: [2025-11-25, 2025-12-27]
    accent: "#ff0000"
`)

	service := calpkg.NewService(dataDir)

	december := service.ThemeFor(time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC))
	if december.Accent.R != 255 || december.Accent.G != 0 {
		t.Fatalf(
			"december accent = %+v, want the christmas red",
			december.Accent,
		)
	}

	june := service.ThemeFor(time.Date(2026, 6, 1, 7, 0, 0, 0, time.UTC))
	if june.Accent.R == 255 && june.Accent.G == 0 {
		t.Fatal("june picked up the christmas accent outside its active range")
	}
}

func TestCalendarThemeStyleResolution(t *testing.T) {
	dataDir := t.TempDir()
	writeCalendarConfig(t, dataDir, `
themes:
  christmas:
    active: [2025-11-25, 2025-12-27]
    accent: "#e6b93c"
    style: christmas
`)

	service := calpkg.NewService(dataDir)

	december := service.ThemeFor(time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC))
	if december.Style != display.CalendarStyleChristmas {
		t.Fatalf("december style = %v, want christmas", december.Style)
	}

	june := service.ThemeFor(time.Date(2026, 6, 1, 7, 0, 0, 0, time.UTC))
	if june.Style != display.CalendarStylePlain {
		t.Fatalf("june style = %v, want plain outside the active range", june.Style)
	}

	grid := service.GridView(context.Background(), "", time.Date(2025, 12, 14, 7, 0, 13, 0, time.UTC))
	if grid.Phase <= 0 {
		t.Fatalf("grid view phase = %v, want a wall-clock decoration phase", grid.Phase)
	}
}

func TestCalendarThemeStyleInvalid(t *testing.T) {
	dataDir := t.TempDir()
	writeCalendarConfig(t, dataDir, `
themes:
  summer:
    active: [2026-06-01, 2026-08-31]
    style: halloween
`)

	service := calpkg.NewService(dataDir)

	theme := service.ThemeFor(time.Date(2026, 7, 1, 7, 0, 0, 0, time.UTC))
	if theme.Style != display.CalendarStylePlain {
		t.Fatalf("style = %v, want plain fallback for an unknown style", theme.Style)
	}
}
