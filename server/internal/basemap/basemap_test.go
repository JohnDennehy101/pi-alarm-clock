package basemap

import (
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

// testBasemapRequest is the request every FetchBasemap test shares: a
// Dublin city-centre fix at zoom 14, rendered at 256x256.
func testBasemapRequest() display.BasemapRequest {
	return display.BasemapRequest{
		Center: display.MapPoint{Lat: 53.35, Lon: -6.26},
		Zoom:   14.0,
		Width:  256,
		Height: 256,
	}
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// fakeHTTPClient returns a client whose transport delegates to fn.
func fakeHTTPClient(fn roundTripFunc) *http.Client {
	return &http.Client{Transport: fn}
}

// encodeTestPNG renders a small solid-colour PNG in memory.
func encodeTestPNG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 8, 8))

	var buf strings.Builder
	_ = buf

	pw := &pngWriter{buf: make([]byte, 0)}
	if err := png.Encode(pw, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}

	return pw.buf
}

type pngWriter struct {
	buf []byte
}

func (w *pngWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	return len(p), nil
}

func TestFetchBasemapDecodesValidPNG(t *testing.T) {
	pngData := encodeTestPNG(t)

	client := fakeHTTPClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       io.NopCloser(strings.NewReader(string(pngData))),
			Header:     make(http.Header),
		}, nil
	})

	provider := NewMapboxProviderWithClient("test-token", t.TempDir(), client)

	img, err := provider.FetchBasemap(context.Background(), testBasemapRequest())
	if err != nil {
		t.Fatalf("FetchBasemap: %v", err)
	}

	if img == nil {
		t.Fatal("image is nil")
	}

	bounds := img.Bounds()
	if bounds.Dx() != 8 || bounds.Dy() != 8 {
		t.Errorf("image size = %dx%d, want 8x8", bounds.Dx(), bounds.Dy())
	}
}

func TestFetchBasemapRejectsNonOKStatus(t *testing.T) {
	client := fakeHTTPClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusForbidden,
			Status:     "403 Forbidden",
			Body:       io.NopCloser(strings.NewReader("denied")),
			Header:     make(http.Header),
		}, nil
	})

	provider := NewMapboxProviderWithClient("test-token", t.TempDir(), client)

	_, err := provider.FetchBasemap(context.Background(), testBasemapRequest())
	if err == nil {
		t.Fatal("expected an error for a 403 status")
	}

	if !strings.Contains(err.Error(), "status") {
		t.Errorf("error = %q, want it to name the status", err.Error())
	}
}

func TestFetchBasemapPropagatesNetworkError(t *testing.T) {
	client := fakeHTTPClient(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})

	provider := NewMapboxProviderWithClient("test-token", t.TempDir(), client)

	_, err := provider.FetchBasemap(context.Background(), testBasemapRequest())
	if err == nil {
		t.Fatal("expected an error for a network failure")
	}
}

func TestFetchBasemapRejectsInvalidImageData(t *testing.T) {
	client := fakeHTTPClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       io.NopCloser(strings.NewReader("not a png")),
			Header:     make(http.Header),
		}, nil
	})

	provider := NewMapboxProviderWithClient("test-token", t.TempDir(), client)

	_, err := provider.FetchBasemap(context.Background(), testBasemapRequest())
	if err == nil {
		t.Fatal("expected an error for invalid image data")
	}

	if !strings.Contains(err.Error(), "decoding") {
		t.Errorf("error = %q, want it to name the decoding failure", err.Error())
	}
}

func TestFetchBasemapServesFromDiskCache(t *testing.T) {
	cacheDir := t.TempDir()
	pngData := encodeTestPNG(t)

	// Pre-seed the disk cache with a fresh file.
	key := "mapbox-dark-53.35000--6.26000-14.0-256x256.png"
	if err := os.WriteFile(filepath.Join(cacheDir, key), pngData, 0o600); err != nil {
		t.Fatalf("seeding cache: %v", err)
	}

	// The transport fails — the disk cache should be served instead.
	client := fakeHTTPClient(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})

	provider := NewMapboxProviderWithClient("test-token", cacheDir, client)

	img, err := provider.FetchBasemap(context.Background(), testBasemapRequest())
	if err != nil {
		t.Fatalf("FetchBasemap from disk cache: %v", err)
	}

	if img == nil {
		t.Fatal("image is nil")
	}
}

func TestFetchBasemapServesFromMemoryCache(t *testing.T) {
	pngData := encodeTestPNG(t)

	callCount := 0
	client := fakeHTTPClient(func(req *http.Request) (*http.Response, error) {
		callCount++
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       io.NopCloser(strings.NewReader(string(pngData))),
			Header:     make(http.Header),
		}, nil
	})

	provider := NewMapboxProviderWithClient("test-token", t.TempDir(), client)

	// First call fetches from the network.
	if _, err := provider.FetchBasemap(context.Background(), testBasemapRequest()); err != nil {
		t.Fatalf("first FetchBasemap: %v", err)
	}

	// Second call serves from the in-memory cache.
	if _, err := provider.FetchBasemap(context.Background(), testBasemapRequest()); err != nil {
		t.Fatalf("second FetchBasemap: %v", err)
	}

	if callCount != 1 {
		t.Errorf("transport calls = %d, want 1 (memory cache hit on second call)", callCount)
	}
}

func TestFetchBasemapFallsBackToStaleDiskCache(t *testing.T) {
	cacheDir := t.TempDir()
	pngData := encodeTestPNG(t)

	// Seed a stale disk cache entry (older than cacheMaxAge).
	key := "mapbox-dark-53.35000--6.26000-14.0-256x256.png"
	path := filepath.Join(cacheDir, key)
	if err := os.WriteFile(path, pngData, 0o600); err != nil {
		t.Fatalf("seeding cache: %v", err)
	}

	// Backdate the file beyond the cache TTL.
	stale := time.Now().Add(-cacheMaxAge - time.Hour)
	if err := os.Chtimes(path, stale, stale); err != nil {
		t.Fatalf("backdating cache: %v", err)
	}

	// The transport fails — the stale disk cache is the fallback.
	client := fakeHTTPClient(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("network down")
	})

	provider := NewMapboxProviderWithClient("test-token", cacheDir, client)

	img, err := provider.FetchBasemap(context.Background(), testBasemapRequest())
	if err != nil {
		t.Fatalf("FetchBasemap with stale fallback: %v", err)
	}

	if img == nil {
		t.Fatal("image is nil")
	}
}

func TestFetchBasemapWritesToDiskCache(t *testing.T) {
	cacheDir := t.TempDir()
	pngData := encodeTestPNG(t)

	client := fakeHTTPClient(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Body:       io.NopCloser(strings.NewReader(string(pngData))),
			Header:     make(http.Header),
		}, nil
	})

	provider := NewMapboxProviderWithClient("test-token", cacheDir, client)

	if _, err := provider.FetchBasemap(context.Background(), testBasemapRequest()); err != nil {
		t.Fatalf("FetchBasemap: %v", err)
	}

	// The fetched image should now be on disk.
	key := "mapbox-dark-53.35000--6.26000-14.0-256x256.png"
	if _, err := os.Stat(filepath.Join(cacheDir, key)); err != nil {
		t.Errorf("cache file not written: %v", err)
	}
}

func TestFormatCoord(t *testing.T) {
	if got := formatCoord(53.3498); got != "53.34980" {
		t.Errorf("formatCoord(53.3498) = %q, want 53.34980", got)
	}

	if got := formatCoord(-6.2603); got != "-6.26030" {
		t.Errorf("formatCoord(-6.2603) = %q, want -6.26030", got)
	}
}
