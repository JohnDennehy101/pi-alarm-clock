package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/media"
)

// fakeMediaRepository is a minimal media.Repository fake for handler
// tests. Only StoredPaths is exercised by the serving handler.
type fakeMediaRepository struct {
	paths map[string][2]string
}

func (f *fakeMediaRepository) List(ctx context.Context) ([]media.Item, error) {
	return nil, nil
}

func (f *fakeMediaRepository) Insert(ctx context.Context, name string, source []byte) (media.Item, error) {
	return media.Item{}, nil
}

func (f *fakeMediaRepository) Delete(ctx context.Context, id string) error {
	return nil
}

func (f *fakeMediaRepository) CalendarsReferencingMedia(ctx context.Context, id string) ([]string, error) {
	return nil, nil
}

func (f *fakeMediaRepository) StoredPaths(ctx context.Context, id string) (string, string, error) {
	paths, ok := f.paths[id]
	if !ok {
		return "", "", media.ErrNotFound
	}

	return paths[0], paths[1], nil
}

func TestMediaHandlerServesOriginal(t *testing.T) {
	dir := t.TempDir()
	origPath := filepath.Join(dir, "original.jpg")
	if err := os.WriteFile(origPath, []byte("image data"), 0o600); err != nil {
		t.Fatal(err)
	}

	repo := &fakeMediaRepository{
		paths: map[string][2]string{
			"item-1": {origPath, ""},
		},
	}

	handler := NewMediaHandler(repo)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "image data" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "image data")
	}
}

func TestMediaHandlerServesThumbnail(t *testing.T) {
	dir := t.TempDir()
	thumbPath := filepath.Join(dir, "thumb.jpg")
	if err := os.WriteFile(thumbPath, []byte("thumb data"), 0o600); err != nil {
		t.Fatal(err)
	}

	repo := &fakeMediaRepository{
		paths: map[string][2]string{
			"item-1": {"/original.jpg", thumbPath},
		},
	}

	handler := NewMediaHandler(repo)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/thumbs/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "thumb data" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "thumb data")
	}
}

func TestMediaHandlerUnknownIDAnswers404(t *testing.T) {
	repo := &fakeMediaRepository{paths: map[string][2]string{}}
	handler := NewMediaHandler(repo)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/unknown.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestMediaHandlerMissingThumbnailAnswers404(t *testing.T) {
	repo := &fakeMediaRepository{
		paths: map[string][2]string{
			"item-1": {"/original.jpg", ""},
		},
	}
	handler := NewMediaHandler(repo)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/thumbs/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestMediaHandlerRejectsNonGet(t *testing.T) {
	repo := &fakeMediaRepository{}
	handler := NewMediaHandler(repo)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow = %q, want %q", allow, "GET, HEAD")
	}
}

func TestMediaHandlerHeadOmitsBody(t *testing.T) {
	dir := t.TempDir()
	origPath := filepath.Join(dir, "original.jpg")
	if err := os.WriteFile(origPath, []byte("image data"), 0o600); err != nil {
		t.Fatal(err)
	}

	repo := &fakeMediaRepository{
		paths: map[string][2]string{
			"item-1": {origPath, ""},
		},
	}
	handler := NewMediaHandler(repo)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodHead, "/item-1.jpg", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("body length = %d, want 0 for HEAD", rec.Body.Len())
	}
}
