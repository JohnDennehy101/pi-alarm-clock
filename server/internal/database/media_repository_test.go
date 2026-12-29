package database

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"testing"
)

// encodeTestJPEG renders a solid-colour JPEG of the given dimensions
// in memory, standing in for an uploaded image.
func encodeTestJPEG(t *testing.T, width, height int) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 128, A: 255})
		}
	}

	var buf bytes.Buffer

	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encoding test JPEG: %v", err)
	}

	return buf.Bytes()
}

func TestMediaRepositoryRoundTrip(t *testing.T) {
	db, err := New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := db.MediaRepository

	aurora, err := repo.Insert(context.Background(), "aurora.jpg", encodeTestJPEG(t, 1920, 1080))
	if err != nil {
		t.Fatalf("Insert aurora: %v", err)
	}

	santa, err := repo.Insert(context.Background(), "santa.jpg", encodeTestJPEG(t, 400, 800))
	if err != nil {
		t.Fatalf("Insert santa: %v", err)
	}

	// The stored original is normalised to the board canvas and the
	// thumbnail to the library-grid size, both on disk.
	for _, item := range []MediaItem{aurora, santa} {
		info, err := os.Stat(item.FilePath)
		if err != nil {
			t.Errorf("media %q file %q missing: %v", item.Name, item.FilePath, err)

			continue
		}

		if item.ByteSize != info.Size() {
			t.Errorf("media %q byte size = %d, want stored file size %d", item.Name, item.ByteSize, info.Size())
		}

		width, height := decodeTestImage(t, item.FilePath)
		if width != 1280 || height != 720 {
			t.Errorf("media %q original = %dx%d, want 1280x720", item.Name, width, height)
		}

		width, height = decodeTestImage(t, item.ThumbPath)
		if width != thumbnailWidth || height != thumbnailHeight {
			t.Errorf(
				"media %q thumbnail = %dx%d, want %dx%d",
				item.Name, width, height, thumbnailWidth, thumbnailHeight,
			)
		}

		if item.CreatedAt.IsZero() {
			t.Errorf("media %q has no created_at", item.Name)
		}
	}

	// Both items list with no referencing calendars.
	items, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("List holds %d items, want 2", len(items))
	}
	for _, item := range items {
		if len(item.ReferencedBy) != 0 {
			t.Errorf("media %q references %v, want none", item.Name, item.ReferencedBy)
		}
	}

	// A calendar referencing an item shows up in its link state.
	calendar, err := db.CalendarRepository.Create(context.Background(), CalendarDraft{
		Name:      "Winter",
		Type:      CalendarTypeStandard,
		StartDate: "2026-12-01",
		EndDate:   "2026-12-24",
		Pool:      []string{aurora.ID},
	})
	if err != nil {
		t.Fatalf("Create calendar: %v", err)
	}

	items, err = repo.List(context.Background())
	if err != nil {
		t.Fatalf("List after reference: %v", err)
	}
	for _, item := range items {
		switch item.Name {
		case "aurora.jpg":
			if len(item.ReferencedBy) != 1 || item.ReferencedBy[0] != "Winter" {
				t.Errorf("aurora referenced by %v, want [Winter]", item.ReferencedBy)
			}
		case "santa.jpg":
			if len(item.ReferencedBy) != 0 {
				t.Errorf("santa referenced by %v, want none", item.ReferencedBy)
			}
		}
	}

	// The database refuses deleting referenced media, and the refusal
	// names the referencing calendar.
	if err := repo.Delete(context.Background(), aurora.ID); !errors.Is(err, ErrMediaInUse) {
		t.Errorf("Delete referenced media = %v, want ErrMediaInUse", err)
	}

	names, err := repo.CalendarsReferencingMedia(context.Background(), aurora.ID)
	if err != nil {
		t.Fatalf("CalendarsReferencingMedia: %v", err)
	}
	if len(names) != 1 || names[0] != "Winter" {
		t.Errorf("calendars referencing aurora = %v, want [Winter]", names)
	}

	// The unreferenced item deletes; the referenced one remains.
	if err := repo.Delete(context.Background(), santa.ID); err != nil {
		t.Fatalf("Delete unreferenced media: %v", err)
	}

	items, err = repo.List(context.Background())
	if err != nil {
		t.Fatalf("List after delete: %v", err)
	}
	if len(items) != 1 || items[0].Name != "aurora.jpg" {
		t.Fatalf("List after delete holds %v, want only aurora.jpg", items)
	}

	// Deleting a calendar leaves its media in the library, unreferenced.
	if err := db.CalendarRepository.Delete(context.Background(), calendar.ID); err != nil {
		t.Fatalf("Delete calendar: %v", err)
	}

	items, err = repo.List(context.Background())
	if err != nil {
		t.Fatalf("List after calendar delete: %v", err)
	}
	if len(items) != 1 || len(items[0].ReferencedBy) != 0 {
		t.Errorf("aurora after calendar delete = %+v, want no references", items[0])
	}

	// Unknown items and undecodable sources are refused.
	if err := repo.Delete(context.Background(), "no-such-id"); !errors.Is(err, ErrMediaNotFound) {
		t.Errorf("Delete unknown media = %v, want ErrMediaNotFound", err)
	}
	if _, err := repo.CalendarsReferencingMedia(context.Background(), "no-such-id"); !errors.Is(err, ErrMediaNotFound) {
		t.Errorf("CalendarsReferencingMedia unknown = %v, want ErrMediaNotFound", err)
	}
	if _, err := repo.Insert(context.Background(), "bad.jpg", []byte("not an image")); err == nil {
		t.Error("Insert of undecodable source succeeded, want error")
	}
}
