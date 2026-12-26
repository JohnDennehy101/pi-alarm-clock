package media

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestHandlerServesOriginal(t *testing.T) {
	dir := t.TempDir()
	origPath := filepath.Join(dir, "original.jpg")
	if err := os.WriteFile(origPath, []byte("image data"), 0o644); err != nil {
		t.Fatal(err)
	}

	repo := &fakeRepository{
		paths: map[string][2]string{
			"item-1": {origPath, ""},
		},
	}

	handler := NewHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "image data" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "image data")
	}
}

func TestHandlerServesThumbnail(t *testing.T) {
	dir := t.TempDir()
	thumbPath := filepath.Join(dir, "thumb.jpg")
	if err := os.WriteFile(thumbPath, []byte("thumb data"), 0o644); err != nil {
		t.Fatal(err)
	}

	repo := &fakeRepository{
		paths: map[string][2]string{
			"item-1": {"/original.jpg", thumbPath},
		},
	}

	handler := NewHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/thumbs/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "thumb data" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "thumb data")
	}
}

func TestHandlerUnknownIDAnswers404(t *testing.T) {
	repo := &fakeRepository{paths: map[string][2]string{}}
	handler := NewHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/unknown.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandlerMissingThumbnailAnswers404(t *testing.T) {
	repo := &fakeRepository{
		paths: map[string][2]string{
			"item-1": {"/original.jpg", ""},
		},
	}
	handler := NewHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/thumbs/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandlerRejectsNonGet(t *testing.T) {
	repo := &fakeRepository{}
	handler := NewHandler(repo)

	req := httptest.NewRequest(http.MethodPost, "/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow = %q, want %q", allow, "GET, HEAD")
	}
}

func TestHandlerHeadOmitsBody(t *testing.T) {
	dir := t.TempDir()
	origPath := filepath.Join(dir, "original.jpg")
	if err := os.WriteFile(origPath, []byte("image data"), 0o644); err != nil {
		t.Fatal(err)
	}

	repo := &fakeRepository{
		paths: map[string][2]string{
			"item-1": {origPath, ""},
		},
	}
	handler := NewHandler(repo)

	req := httptest.NewRequest(http.MethodHead, "/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body length = %d, want 0 for HEAD", rec.Body.Len())
	}
}
