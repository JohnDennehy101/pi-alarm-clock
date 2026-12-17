package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/app"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
)

func newMediaTestAPI(t *testing.T) (http.Handler, *database.Database) {
	t.Helper()

	db, err := database.New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}

	t.Cleanup(func() { db.Close() })

	a := &API{services: &app.Services{Media: db.MediaRepository}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/media", a.listMedia)

	return mux, db
}

// encodeMediaTestJPEG renders a solid-colour JPEG in memory, standing
// in for a library image.
func encodeMediaTestJPEG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 64, 64))

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encoding test JPEG: %v", err)
	}

	return buf.Bytes()
}

type mediaListingItem struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	ByteSize     int64    `json:"byteSize"`
	URL          string   `json:"url"`
	PreviewURL   string   `json:"previewUrl"`
	ReferencedBy []string `json:"referencedBy"`
}

func TestMediaListAPI(t *testing.T) {
	handler, db := newMediaTestAPI(t)

	santa, err := db.MediaRepository.Insert("santa.jpg", encodeMediaTestJPEG(t))
	if err != nil {
		t.Fatalf("Insert santa: %v", err)
	}

	aurora, err := db.MediaRepository.Insert("aurora.jpg", encodeMediaTestJPEG(t))
	if err != nil {
		t.Fatalf("Insert aurora: %v", err)
	}

	if _, err := db.CalendarRepository.Create(
		"Summer", "2026-06-01", "2026-06-30", []string{santa.ID},
	); err != nil {
		t.Fatalf("Create Summer: %v", err)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/media", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("list = %d: %s", rec.Code, rec.Body)
	}

	var listing struct {
		Items []mediaListingItem `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listing); err != nil {
		t.Fatalf("list parse: %v", err)
	}

	if len(listing.Items) != 2 {
		t.Fatalf("items = %d, want 2: %+v", len(listing.Items), listing.Items)
	}

	byID := map[string]mediaListingItem{}
	for _, item := range listing.Items {
		byID[item.ID] = item
	}

	santaItem, ok := byID[santa.ID]
	if !ok {
		t.Fatalf("listing lacks santa: %+v", listing.Items)
	}

	if len(santaItem.ReferencedBy) != 1 || santaItem.ReferencedBy[0] != "Summer" {
		t.Errorf("santa referencedBy = %v, want [Summer]", santaItem.ReferencedBy)
	}

	if !strings.HasSuffix(santaItem.PreviewURL, "/media/thumbs/"+santa.ID+".jpg") {
		t.Errorf("santa previewUrl = %q", santaItem.PreviewURL)
	}

	if !strings.HasSuffix(santaItem.URL, "/media/"+santa.ID+".jpg") {
		t.Errorf("santa url = %q", santaItem.URL)
	}

	auroraItem, ok := byID[aurora.ID]
	if !ok {
		t.Fatalf("listing lacks aurora: %+v", listing.Items)
	}

	if len(auroraItem.ReferencedBy) != 0 {
		t.Errorf("aurora referencedBy = %v, want none", auroraItem.ReferencedBy)
	}
}

func TestMediaServingAPI(t *testing.T) {
	_, db := newMediaTestAPI(t)

	item, err := db.MediaRepository.Insert("santa.jpg", encodeMediaTestJPEG(t))
	if err != nil {
		t.Fatalf("Insert santa: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle(
		"/media/",
		http.StripPrefix("/media/", app.NewMediaHandler(db.MediaRepository)),
	)

	original := httptest.NewRecorder()
	mux.ServeHTTP(original, httptest.NewRequest(
		http.MethodGet, "/media/"+item.ID+".jpg", nil,
	))
	if original.Code != http.StatusOK {
		t.Fatalf("original = %d: %s", original.Code, original.Body)
	}

	if int64(original.Body.Len()) != item.ByteSize {
		t.Errorf(
			"original length = %d, want %d",
			original.Body.Len(), item.ByteSize,
		)
	}

	thumbnail := httptest.NewRecorder()
	mux.ServeHTTP(thumbnail, httptest.NewRequest(
		http.MethodGet, "/media/thumbs/"+item.ID+".jpg", nil,
	))
	if thumbnail.Code != http.StatusOK {
		t.Fatalf("thumbnail = %d: %s", thumbnail.Code, thumbnail.Body)
	}

	if thumbnail.Body.Len() == 0 {
		t.Error("thumbnail body is empty")
	}

	missing := httptest.NewRecorder()
	mux.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/media/missing.jpg", nil))
	if missing.Code != http.StatusNotFound {
		t.Errorf("missing = %d, want 404", missing.Code)
	}

	post := httptest.NewRecorder()
	mux.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/media/"+item.ID+".jpg", nil))
	if post.Code != http.StatusMethodNotAllowed {
		t.Errorf("post = %d, want 405", post.Code)
	}
}

// TestMediaServingImportedOriginalAPI covers the case the repository
// lookup exists for: an imported item's original is the user's own
// advent file, outside the media data directory, and still fetchable.
func TestMediaServingImportedOriginalAPI(t *testing.T) {
	dataDir := t.TempDir()

	imageDir := filepath.Join(dataDir, "advent_images")
	if err := os.MkdirAll(imageDir, 0o755); err != nil {
		t.Fatalf("images dir: %v", err)
	}

	if err := os.WriteFile(
		filepath.Join(imageDir, "a.jpg"), encodeMediaTestJPEG(t), 0o644,
	); err != nil {
		t.Fatalf("writing a.jpg: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dataDir, "calendar"), 0o755); err != nil {
		t.Fatalf("calendar dir: %v", err)
	}

	config := "images:\n  advent: " + imageDir + "\n"
	if err := os.WriteFile(
		filepath.Join(dataDir, "calendar", "calendar.yml"),
		[]byte(config), 0o644,
	); err != nil {
		t.Fatalf("writing calendar.yml: %v", err)
	}

	db, err := database.New(context.Background(), dataDir)
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer db.Close()

	items, err := db.MediaRepository.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(items) != 1 || items[0].Name != "a.jpg" {
		t.Fatalf("imported items = %+v, want one a.jpg", items)
	}

	mux := http.NewServeMux()
	mux.Handle(
		"/media/",
		http.StripPrefix("/media/", app.NewMediaHandler(db.MediaRepository)),
	)

	for _, path := range []string{
		"/media/" + items[0].ID + ".jpg",
		"/media/thumbs/" + items[0].ID + ".jpg",
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

		if rec.Code != http.StatusOK {
			t.Errorf("%s = %d: %s", path, rec.Code, rec.Body)
		}
	}
}
