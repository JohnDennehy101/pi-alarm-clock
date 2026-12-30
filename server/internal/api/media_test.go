package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/media"
)

func newMediaTestAPI(t *testing.T) (http.Handler, *database.Database) {
	t.Helper()

	db, err := database.New(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	a := &API{services: &Services{
		MediaService: media.NewService(media.NewRepositoryPort(db.MediaRepository)),
	}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/media", a.listMedia)
	mux.HandleFunc("POST /api/v1/media", a.uploadMedia)
	mux.HandleFunc("DELETE /api/v1/media/{id}", a.deleteMedia)
	mux.Handle(
		"/media/",
		http.StripPrefix("/media/", NewMediaHandler(media.NewRepositoryPort(db.MediaRepository))),
	)

	return mux, db
}

// multipartImageUpload builds a multipart body carrying content in the
// "file" field, returning the body with its content type.
func multipartImageUpload(t *testing.T, filename string, content []byte) (*bytes.Buffer, string) {
	t.Helper()

	var body bytes.Buffer

	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}

	if _, err := part.Write(content); err != nil {
		t.Fatalf("writing part: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("closing multipart writer: %v", err)
	}

	return &body, writer.FormDataContentType()
}

func postMediaUpload(t *testing.T, handler http.Handler, body *bytes.Buffer, contentType string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/media", body)
	req.Header.Set("Content-Type", contentType)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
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

	santa, err := db.MediaRepository.Insert(context.Background(), "santa.jpg", encodeMediaTestJPEG(t))
	if err != nil {
		t.Fatalf("Insert santa: %v", err)
	}

	aurora, err := db.MediaRepository.Insert(context.Background(), "aurora.jpg", encodeMediaTestJPEG(t))
	if err != nil {
		t.Fatalf("Insert aurora: %v", err)
	}

	if _, err := db.CalendarRepository.Create(context.Background(), database.CalendarDraft{
		Name:      "Summer",
		Type:      "standard",
		StartDate: "2026-06-01",
		EndDate:   "2026-06-30",
		Pool:      []string{santa.ID},
	}); err != nil {
		t.Fatalf("Create Summer: %v", err)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/media", nil))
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

	item, err := db.MediaRepository.Insert(context.Background(), "santa.jpg", encodeMediaTestJPEG(t))
	if err != nil {
		t.Fatalf("Insert santa: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle(
		"/media/",
		http.StripPrefix("/media/", NewMediaHandler(media.NewRepositoryPort(db.MediaRepository))),
	)

	original := httptest.NewRecorder()
	mux.ServeHTTP(original, httptest.NewRequestWithContext(context.Background(),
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
	mux.ServeHTTP(thumbnail, httptest.NewRequestWithContext(context.Background(),
		http.MethodGet, "/media/thumbs/"+item.ID+".jpg", nil,
	))
	if thumbnail.Code != http.StatusOK {
		t.Fatalf("thumbnail = %d: %s", thumbnail.Code, thumbnail.Body)
	}

	if thumbnail.Body.Len() == 0 {
		t.Error("thumbnail body is empty")
	}

	missing := httptest.NewRecorder()
	mux.ServeHTTP(missing, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/media/missing.jpg", nil))
	if missing.Code != http.StatusNotFound {
		t.Errorf("missing = %d, want 404", missing.Code)
	}

	post := httptest.NewRecorder()
	mux.ServeHTTP(post, httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/media/"+item.ID+".jpg", nil))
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
	if err := os.MkdirAll(imageDir, 0o750); err != nil {
		t.Fatalf("images dir: %v", err)
	}

	if err := os.WriteFile(
		filepath.Join(imageDir, "a.jpg"), encodeMediaTestJPEG(t), 0o600,
	); err != nil {
		t.Fatalf("writing a.jpg: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dataDir, "calendar"), 0o750); err != nil {
		t.Fatalf("calendar dir: %v", err)
	}

	config := "images:\n  advent: " + imageDir + "\n"
	if err := os.WriteFile(
		filepath.Join(dataDir, "calendar", "calendar.yml"),
		[]byte(config), 0o600,
	); err != nil {
		t.Fatalf("writing calendar.yml: %v", err)
	}

	db, err := database.New(context.Background(), dataDir)
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	items, err := db.MediaRepository.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(items) != 1 || items[0].Name != "a.jpg" {
		t.Fatalf("imported items = %+v, want one a.jpg", items)
	}

	mux := http.NewServeMux()
	mux.Handle(
		"/media/",
		http.StripPrefix("/media/", NewMediaHandler(media.NewRepositoryPort(db.MediaRepository))),
	)

	for _, path := range []string{
		"/media/" + items[0].ID + ".jpg",
		"/media/thumbs/" + items[0].ID + ".jpg",
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil))

		if rec.Code != http.StatusOK {
			t.Errorf("%s = %d: %s", path, rec.Code, rec.Body)
		}
	}
}

func TestMediaUploadAPI(t *testing.T) {
	handler, db := newMediaTestAPI(t)

	body, contentType := multipartImageUpload(t, "santa.jpg", encodeMediaTestJPEG(t))

	rec := postMediaUpload(t, handler, body, contentType)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload = %d: %s", rec.Code, rec.Body)
	}

	var uploaded mediaListingItem
	if err := json.Unmarshal(rec.Body.Bytes(), &uploaded); err != nil {
		t.Fatalf("upload parse: %v", err)
	}

	if uploaded.ID == "" || uploaded.Name != "santa.jpg" {
		t.Fatalf("uploaded item = %+v", uploaded)
	}

	listing := httptest.NewRecorder()
	handler.ServeHTTP(listing, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/media", nil))
	if listing.Code != http.StatusOK {
		t.Fatalf("list = %d: %s", listing.Code, listing.Body)
	}

	var afterUpload struct {
		Items []mediaListingItem `json:"items"`
	}
	if err := json.Unmarshal(listing.Body.Bytes(), &afterUpload); err != nil {
		t.Fatalf("list parse: %v", err)
	}

	if len(afterUpload.Items) != 1 || afterUpload.Items[0].ID != uploaded.ID {
		t.Fatalf("listing = %+v, want the uploaded item", afterUpload.Items)
	}

	preview := httptest.NewRecorder()
	handler.ServeHTTP(preview, httptest.NewRequestWithContext(context.Background(),
		http.MethodGet, "/media/thumbs/"+uploaded.ID+".jpg", nil,
	))
	if preview.Code != http.StatusOK {
		t.Fatalf("preview = %d: %s", preview.Code, preview.Body)
	}

	if preview.Body.Len() == 0 {
		t.Error("preview body is empty")
	}

	items, err := db.MediaRepository.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(items) != 1 || items[0].ByteSize != uploaded.ByteSize || items[0].ByteSize == 0 {
		t.Fatalf("stored items = %+v, want the uploaded item", items)
	}
}

func TestMediaUploadRejectsUnsupported(t *testing.T) {
	handler, _ := newMediaTestAPI(t)

	body, contentType := multipartImageUpload(t, "notes.txt", []byte("not an image"))

	rec := postMediaUpload(t, handler, body, contentType)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("upload = %d: %s", rec.Code, rec.Body)
	}

	var failure struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &failure); err != nil {
		t.Fatalf("error parse: %v", err)
	}

	if !strings.Contains(failure.Error, "unsupported") {
		t.Errorf("error = %q, want it to name the unsupported format", failure.Error)
	}

	listing := httptest.NewRecorder()
	handler.ServeHTTP(listing, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/media", nil))

	var after struct {
		Items []mediaListingItem `json:"items"`
	}
	if err := json.Unmarshal(listing.Body.Bytes(), &after); err != nil {
		t.Fatalf("list parse: %v", err)
	}

	if len(after.Items) != 0 {
		t.Errorf("listing = %+v, want nothing stored", after.Items)
	}
}

func TestMediaUploadRejectsOversized(t *testing.T) {
	handler, _ := newMediaTestAPI(t)

	body, contentType := multipartImageUpload(
		t, "huge.jpg", make([]byte, maxMediaUploadBytes+1),
	)

	rec := postMediaUpload(t, handler, body, contentType)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("upload = %d: %s", rec.Code, rec.Body)
	}

	var failure struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &failure); err != nil {
		t.Fatalf("error parse: %v", err)
	}

	if !strings.Contains(failure.Error, "upload limit") {
		t.Errorf("error = %q, want it to name the size limit", failure.Error)
	}

	listing := httptest.NewRecorder()
	handler.ServeHTTP(listing, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/media", nil))

	var after struct {
		Items []mediaListingItem `json:"items"`
	}
	if err := json.Unmarshal(listing.Body.Bytes(), &after); err != nil {
		t.Fatalf("list parse: %v", err)
	}

	if len(after.Items) != 0 {
		t.Errorf("listing = %+v, want nothing stored", after.Items)
	}
}

// deleteMediaItem issues a DELETE against the library endpoint.
func deleteMediaItem(t *testing.T, handler http.Handler, id string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodDelete, "/api/v1/media/"+id, nil))

	return rec
}

func TestMediaDeleteUnusedItem(t *testing.T) {
	handler, db := newMediaTestAPI(t)

	item, err := db.MediaRepository.Insert(context.Background(), "santa.jpg", encodeMediaTestJPEG(t))
	if err != nil {
		t.Fatalf("Insert santa: %v", err)
	}

	original, thumbnail, err := db.MediaRepository.StoredPaths(context.Background(), item.ID)
	if err != nil {
		t.Fatalf("StoredPaths: %v", err)
	}

	rec := deleteMediaItem(t, handler, item.ID)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d: %s", rec.Code, rec.Body)
	}

	items, err := db.MediaRepository.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("items after delete = %+v, want none", items)
	}

	for _, path := range []string{original, thumbnail} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("file %s still exists after delete (stat: %v)", path, err)
		}
	}
}

func TestMediaDeleteReferencedItem(t *testing.T) {
	handler, db := newMediaTestAPI(t)

	item, err := db.MediaRepository.Insert(context.Background(), "santa.jpg", encodeMediaTestJPEG(t))
	if err != nil {
		t.Fatalf("Insert santa: %v", err)
	}

	if _, err := db.CalendarRepository.Create(context.Background(), database.CalendarDraft{
		Name:      "Summer",
		Type:      "standard",
		StartDate: "2026-06-01",
		EndDate:   "2026-06-30",
		Pool:      []string{item.ID},
	}); err != nil {
		t.Fatalf("Create Summer: %v", err)
	}

	rec := deleteMediaItem(t, handler, item.ID)
	if rec.Code != http.StatusConflict {
		t.Fatalf("delete = %d: %s", rec.Code, rec.Body)
	}

	var failure struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &failure); err != nil {
		t.Fatalf("error parse: %v", err)
	}

	if !strings.Contains(failure.Error, "Summer") {
		t.Errorf("error = %q, want it to name the referencing calendar", failure.Error)
	}

	items, err := db.MediaRepository.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 1 || items[0].ID != item.ID {
		t.Fatalf("items after refused delete = %+v, want the item kept", items)
	}

	original, thumbnail, err := db.MediaRepository.StoredPaths(context.Background(), item.ID)
	if err != nil {
		t.Fatalf("StoredPaths: %v", err)
	}
	for _, path := range []string{original, thumbnail} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("file %s missing after refused delete: %v", path, err)
		}
	}
}

func TestMediaDeleteUnknownItem(t *testing.T) {
	handler, _ := newMediaTestAPI(t)

	rec := deleteMediaItem(t, handler, "no-such-id")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete = %d: %s", rec.Code, rec.Body)
	}
}

func TestMediaUploadWithoutFileField(t *testing.T) {
	handler, _ := newMediaTestAPI(t)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("note", "no image here"); err != nil {
		t.Fatalf("WriteField: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("closing multipart writer: %v", err)
	}

	rec := postMediaUpload(t, handler, &body, writer.FormDataContentType())
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("upload = %d: %s", rec.Code, rec.Body)
	}
}
