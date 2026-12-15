package app

import (
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

func writeTestJPEG(t *testing.T, path string, w, h int) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating image dir: %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 90, A: 255})
		}
	}

	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("creating %s: %v", path, err)
	}
	defer file.Close()

	if err := jpeg.Encode(file, img, nil); err != nil {
		t.Fatalf("encoding %s: %v", path, err)
	}
}

func calendarServiceWithImages(t *testing.T, names ...string) (*CalendarService, string) {
	t.Helper()

	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images", "advent_calendar")

	for _, name := range names {
		writeTestJPEG(t, filepath.Join(imagesDir, name), 400, 300)
	}

	writeCalendarConfig(t, dataDir, `
images:
  advent: `+imagesDir+`
`)

	return NewCalendarService(dataDir), imagesDir
}

func writeCalendarConfig(t *testing.T, dataDir, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(filepath.Join(dataDir, "calendar", "calendar.yml")), 0o755); err != nil {
		t.Fatalf("creating calendar dir: %v", err)
	}

	if err := os.WriteFile(
		filepath.Join(dataDir, "calendar", "calendar.yml"),
		[]byte(content),
		0o644,
	); err != nil {
		t.Fatalf("writing calendar config: %v", err)
	}
}

// The app's first load races the day call that warms the config cache,
// so ConfigSettings must resolve the file itself and always project an
// entries list, never null.
func TestCalendarConfigSettingsColdCache(t *testing.T) {
	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images", "advent_calendar")

	writeCalendarConfig(t, dataDir, "images:\n  advent: "+imagesDir+"\n")

	configured := NewCalendarService(dataDir)

	settings, err := configured.ConfigSettings()
	if err != nil {
		t.Fatalf("ConfigSettings: %v", err)
	}

	if settings.Advent != imagesDir {
		t.Errorf("adventImages = %q, want the configured %q", settings.Advent, imagesDir)
	}

	fresh := NewCalendarService(t.TempDir())

	freshSettings, err := fresh.ConfigSettings()
	if err != nil {
		t.Fatalf("ConfigSettings on a fresh service: %v", err)
	}

	data, err := json.Marshal(freshSettings)
	if err != nil {
		t.Fatalf("marshaling settings: %v", err)
	}

	var decoded struct {
		Entries *[]CalendarEntry `json:"entries"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshaling settings: %v", err)
	}

	if decoded.Entries == nil {
		t.Errorf("entries = null, want an empty list: %s", data)
	}
}

func TestCalendarAdventAssignmentsNeverRepeat(t *testing.T) {
	service, _ := calendarServiceWithImages(t, "a.jpg", "b.jpg", "c.jpg")

	seen := map[string]bool{}

	for day := 1; day <= 3; day++ {
		now := time.Date(2025, 12, day, 7, 0, 0, 0, time.UTC)

		content, err := service.DayContent(context.Background(), now)
		if err != nil {
			t.Fatalf("day %d: %v", day, err)
		}

		if content == nil {
			t.Fatalf("day %d: expected content", day)
		}

		if seen[content.Title] {
			t.Fatalf("content repeated on day %d", day)
		}

		seen[content.Title] = true
	}

	ledgerData, err := os.ReadFile(
		filepath.Join(service.adventDir, "2025.json"),
	)
	if err != nil {
		t.Fatalf("reading ledger: %v", err)
	}

	if !strings.Contains(string(ledgerData), `"assignments"`) {
		t.Fatalf("ledger %s does not contain assignments", ledgerData)
	}
}

func TestCalendarAdventAssignmentsSurviveRestart(t *testing.T) {
	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images", "advent_calendar")

	for _, name := range []string{"a.jpg", "b.jpg"} {
		writeTestJPEG(t, filepath.Join(imagesDir, name), 320, 240)
	}

	writeCalendarConfig(t, dataDir, `images:
  advent: `+imagesDir)

	now := time.Date(2025, 12, 7, 7, 0, 0, 0, time.UTC)

	first := NewCalendarService(dataDir)
	contentA, err := first.DayContent(context.Background(), now)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}

	second := NewCalendarService(dataDir)
	contentB, err := second.DayContent(context.Background(), now)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}

	if contentA.Title != contentB.Title {
		t.Fatalf(
			"assignment changed across restart: %s vs %s",
			contentA.Title,
			contentB.Title,
		)
	}
}

func TestCalendarPinnedEntryWins(t *testing.T) {
	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images", "advent_calendar")

	writeTestJPEG(t, filepath.Join(imagesDir, "a.jpg"), 320, 240)
	writeTestJPEG(t, filepath.Join(imagesDir, "b.jpg"), 320, 240)

	writeCalendarConfig(t, dataDir, `
images:
  advent: `+imagesDir+`
entries:
  "2025-12-07":
    message: christmas number one
`)

	service := NewCalendarService(dataDir)

	now := time.Date(2025, 12, 7, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), now)
	if err != nil {
		t.Fatalf("day content: %v", err)
	}

	if content == nil {
		t.Fatal("expected content for the pinned day")
	}

	if content.Message != "christmas number one" {
		t.Fatalf("message = %q, want the pinned entry message", content.Message)
	}
}

func TestCalendarOutsideAdvent(t *testing.T) {
	service, _ := calendarServiceWithImages(t, "a.jpg")

	tests := []time.Time{
		time.Date(2025, 7, 4, 7, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 26, 7, 0, 0, 0, time.UTC),
	}

	for _, now := range tests {
		content, err := service.DayContent(context.Background(), now)
		if err != nil {
			t.Fatalf("day content %s: %v", now, err)
		}

		if content != nil {
			t.Fatalf("expected no content on %s, got %+v", now, content)
		}
	}
}

func TestCalendarNormalisesImages(t *testing.T) {
	service, _ := calendarServiceWithImages(t, "wide.jpg")

	now := time.Date(2025, 12, 9, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), now)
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
	service, imagesDir := calendarServiceWithImages(t, "portrait.jpg")

	// calendarServiceWithImages writes 400x300; replace with a portrait.
	writeTestJPEG(t, filepath.Join(imagesDir, "portrait.jpg"), 300, 400)

	now := time.Date(2025, 12, 9, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), now)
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
	if r, g, b := int(r32>>8), int(g32>>8), int(b32>>8); !nearColour(r, g, b, 13, 15, 20, 24) {
		t.Fatalf("letterbox bar = %d,%d,%d, want the board background", r, g, b)
	}

	cr32, cg32, cb32, _ := img.At(display.BoardWidth/2, display.BoardHeight/2).RGBA()
	cr, cg, cb := int(cr32>>8), int(cg32>>8), int(cb32>>8)
	if nearColour(cr, cg, cb, 13, 15, 20, 24) {
		t.Fatal("image centre is letterbox background; the photo did not survive normalisation")
	}
}

func nearColour(r, g, b, wantR, wantG, wantB, tolerance int) bool {
	return abs(r-wantR) <= tolerance && abs(g-wantG) <= tolerance && abs(b-wantB) <= tolerance
}

func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

func TestCalendarGridStyleByMonth(t *testing.T) {
	service, _ := calendarServiceWithImages(t, "a.jpg")

	january := service.gridData(time.Date(2026, 1, 14, 7, 0, 0, 0, time.UTC))
	if january.Style != display.CalendarGridMonth {
		t.Errorf("january style = %v, want month", january.Style)
	}

	december := service.gridData(time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC))
	if december.Style != display.CalendarGridDoors {
		t.Errorf("december style = %v, want doors", december.Style)
	}
}

func TestCalendarReassignReturnsImageToPool(t *testing.T) {
	service, _ := calendarServiceWithImages(t, "a.jpg", "b.jpg")

	day1 := time.Date(2025, 12, 1, 7, 0, 0, 0, time.UTC)

	if _, err := service.DayContent(context.Background(), day1); err != nil {
		t.Fatalf("day 1: %v", err)
	}

	first, ok := service.assignmentFor("2025-12-01")
	if !ok {
		t.Fatal("day 1 was never assigned")
	}

	replacement := "b.jpg"
	if first == "b.jpg" {
		replacement = "a.jpg"
	}

	previous, err := service.ReassignAdventImage("2025-12-01", replacement)
	if err != nil {
		t.Fatalf("reassign: %v", err)
	}

	if previous != first {
		t.Fatalf("previous = %q, want %q", previous, first)
	}

	if assigned, _ := service.assignmentFor("2025-12-01"); assigned != replacement {
		t.Fatalf("day 1 = %q, want %q", assigned, replacement)
	}

	day2 := time.Date(2025, 12, 2, 7, 0, 0, 0, time.UTC)

	if _, err := service.DayContent(context.Background(), day2); err != nil {
		t.Fatalf("day 2: %v", err)
	}

	if assigned, _ := service.assignmentFor("2025-12-02"); assigned != first {
		t.Fatalf(
			"day 2 = %q, want the released image %q back in the pool",
			assigned,
			first,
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

	service := NewCalendarService(dataDir)

	december := service.themeFor(time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC))
	if december.Accent.R != 255 || december.Accent.G != 0 {
		t.Fatalf(
			"december accent = %+v, want the christmas red",
			december.Accent,
		)
	}

	june := service.themeFor(time.Date(2026, 6, 1, 7, 0, 0, 0, time.UTC))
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

	service := NewCalendarService(dataDir)

	december := service.themeFor(time.Date(2025, 12, 14, 7, 0, 0, 0, time.UTC))
	if december.Style != display.CalendarStyleChristmas {
		t.Fatalf("december style = %v, want christmas", december.Style)
	}

	june := service.themeFor(time.Date(2026, 6, 1, 7, 0, 0, 0, time.UTC))
	if june.Style != display.CalendarStylePlain {
		t.Fatalf("june style = %v, want plain outside the active range", june.Style)
	}

	grid := service.GridView(time.Date(2025, 12, 14, 7, 0, 13, 0, time.UTC))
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

	service := NewCalendarService(dataDir)

	theme := service.themeFor(time.Date(2026, 7, 1, 7, 0, 0, 0, time.UTC))
	if theme.Style != display.CalendarStylePlain {
		t.Fatalf("style = %v, want plain fallback for an unknown style", theme.Style)
	}
}

func TestAdventSeasonConfigurableRange(t *testing.T) {
	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images", "advent_calendar")
	writeTestJPEG(t, filepath.Join(imagesDir, "hot chocolate.jpeg"), 400, 300)

	writeCalendarConfig(t, dataDir, `
advent:
  active: [2026-11-20, 2026-12-27]
images:
  advent: `+imagesDir+`
`)

	service := NewCalendarService(dataDir)

	// November 30 is inside the configured range: the full flow serves
	// content and the doors grid, instead of the December-only default.
	november := time.Date(2026, 11, 30, 7, 0, 0, 0, time.UTC)

	content, err := service.DayContent(context.Background(), november)
	if err != nil {
		t.Fatalf("november day content: %v", err)
	}

	if content == nil || content.Image == nil {
		t.Fatal("expected content inside the configured advent range")
	}

	if grid := service.gridData(november); grid.Style != display.CalendarGridDoors {
		t.Fatalf("november grid style = %v, want doors inside the season", grid.Style)
	}
}

func TestAdventSeasonDefaultIsDecember(t *testing.T) {
	service, _ := calendarServiceWithImages(t, "a.jpg")

	november := time.Date(2026, 11, 30, 7, 0, 0, 0, time.UTC)
	content, err := service.DayContent(context.Background(), november)
	if err != nil {
		t.Fatalf("november day content: %v", err)
	}

	if content != nil {
		t.Fatal("expected no content in November without a configured season range")
	}

	december := time.Date(2026, 12, 14, 7, 0, 0, 0, time.UTC)
	content, err = service.DayContent(context.Background(), december)
	if err != nil {
		t.Fatalf("december day content: %v", err)
	}

	if content == nil || content.Image == nil {
		t.Fatal("expected content on a default December advent day")
	}
}

func TestAdventSeasonConfiguredRangeExcludes(t *testing.T) {
	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "images", "advent_calendar")
	writeTestJPEG(t, filepath.Join(imagesDir, "a.jpg"), 400, 300)

	writeCalendarConfig(t, dataDir, `
advent:
  active: [2026-12-01, 2026-12-24]
images:
  advent: `+imagesDir+`
`)

	service := NewCalendarService(dataDir)

	// Christmas Day falls outside the configured range: no content.
	content, err := service.DayContent(
		context.Background(),
		time.Date(2026, 12, 25, 7, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("day after season end content: %v", err)
	}

	if content != nil {
		t.Fatal("expected no content after the configured season end")
	}
}
