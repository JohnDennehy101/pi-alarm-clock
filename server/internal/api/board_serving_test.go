package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// newBoardServingHandler builds the display.Handler the way cmd/api
// mounts it: a live renderer plus a boards file root.
func newBoardServingHandler(t *testing.T) (http.Handler, string) {
	t.Helper()

	renderer, err := display.NewBoardRenderer(nil, nil)
	if err != nil {
		t.Fatalf("NewBoardRenderer: %v", err)
	}

	boardsRoot := t.TempDir()

	return display.Handler(renderer, boardsRoot), boardsRoot
}

func TestBoardServingLivePanelRendersPNG(t *testing.T) {
	handler, _ := newBoardServingHandler(t)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/display/board.png?panel=weather", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", ct)
	}

	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}

	if rec.Body.Len() == 0 {
		t.Error("body is empty")
	}
}

func TestBoardServingLivePanelDefaultsToWeather(t *testing.T) {
	handler, _ := newBoardServingHandler(t)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/display/board.png", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestBoardServingRejectsUnknownPanel(t *testing.T) {
	handler, _ := newBoardServingHandler(t)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/display/board.png?panel=not-a-panel", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "unknown board panel") {
		t.Errorf("body = %q, want it to name the unknown panel", rec.Body.String())
	}
}

func TestBoardServingRejectsNonGetMethods(t *testing.T) {
	handler, _ := newBoardServingHandler(t)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/display/board.png", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}

	if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Errorf("Allow = %q, want %q", allow, "GET, HEAD")
	}
}

func TestBoardServingHeadOmitsBody(t *testing.T) {
	handler, _ := newBoardServingHandler(t)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodHead, "/display/board.png?panel=weather", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	if rec.Body.Len() != 0 {
		t.Errorf("HEAD body length = %d, want 0", rec.Body.Len())
	}

	if cl := rec.Header().Get("Content-Length"); cl == "" || cl == "0" {
		t.Errorf("Content-Length = %q, want the would-be body length", cl)
	}
}

func TestBoardServingStoredBoardFile(t *testing.T) {
	handler, boardsRoot := newBoardServingHandler(t)

	// Seed a stored board file the file server should serve.
	png := []byte("fake-png-bytes")
	if err := os.WriteFile(filepath.Join(boardsRoot, "session-1.png"), png, 0o600); err != nil {
		t.Fatalf("seeding board file: %v", err)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/display/boards/session-1.png", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}

	if rec.Body.String() != string(png) {
		t.Errorf("body = %q, want the stored bytes", rec.Body.String())
	}
}

func TestBoardServingUnknownStoredBoard(t *testing.T) {
	handler, _ := newBoardServingHandler(t)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/display/boards/missing.png", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestBoardServingNilRendererAndRoot(t *testing.T) {
	// With no renderer and no boards root the handler serves nothing.
	handler := display.Handler(nil, "")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/display/board.png", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 when nothing is mounted", rec.Code)
	}
}
