package basemap

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

const (
	cacheMaxAge   = 6 * time.Hour
	imageMaxBytes = 8 << 20
)

// cacheKey identifies one cached basemap image: the style, centre,
// zoom, and pixel size rendered into a filename-safe string. Typing it
// keeps cache keys distinct from paths and URLs at call sites.
type cacheKey string

// newCacheKey builds the cache key for a basemap request. The format
// is stable: existing on-disk cache entries must keep matching.
func newCacheKey(req display.BasemapRequest) cacheKey {
	return cacheKey(fmt.Sprintf(
		"mapbox-dark-%.5f-%.5f-%.1f-%dx%d.png",
		req.Center.Lat,
		req.Center.Lon,
		req.Zoom,
		req.Width,
		req.Height,
	))
}

type MapboxProvider struct {
	token    string
	cacheDir string
	client   *http.Client

	mu     sync.Mutex
	memory map[cacheKey][]byte
}

func NewMapboxProvider(token, cacheDir string) *MapboxProvider {
	return NewMapboxProviderWithClient(
		token,
		cacheDir,
		&http.Client{Timeout: 15 * time.Second},
	)
}

// NewMapboxProviderWithClient constructs a provider with an injectable
// HTTP client, so tests can stub the Mapbox static-image API.
func NewMapboxProviderWithClient(token, cacheDir string, client *http.Client) *MapboxProvider {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}

	return &MapboxProvider{
		token:    token,
		cacheDir: cacheDir,
		client:   client,
		memory:   make(map[cacheKey][]byte),
	}
}

func (p *MapboxProvider) FetchBasemap(
	ctx context.Context,
	req display.BasemapRequest,
) (image.Image, error) {
	data, err := p.load(ctx, req)
	if err != nil {
		return nil, err
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decoding basemap image: %w", err)
	}

	return img, nil
}

// imageURL builds the Mapbox static-image URL for a basemap request.
func (p *MapboxProvider) imageURL(req display.BasemapRequest) string {
	return fmt.Sprintf(
		"https://api.mapbox.com/styles/v1/mapbox/dark-v11/static/"+
			"%s,%s,%s/%dx%d?access_token=%s",
		formatCoord(req.Center.Lon),
		formatCoord(req.Center.Lat),
		strconv.FormatFloat(req.Zoom, 'f', 1, 64),
		req.Width,
		req.Height,
		p.token,
	)
}

// load returns the basemap image for the request, resolving through
// the caches before fetching: in-memory cache, fresh disk cache, then
// the network. A network failure falls back to a stale disk cache
// entry; a cache write failure never fails the load.
func (p *MapboxProvider) load(ctx context.Context, req display.BasemapRequest) ([]byte, error) {
	key := newCacheKey(req)

	if data, ok := p.cachedMemory(key); ok {
		return data, nil
	}

	path := filepath.Join(p.cacheDir, string(key))

	if data, ok := freshDiskCache(path); ok {
		p.cacheInMemory(key, data)

		return data, nil
	}

	data, err := p.fetch(ctx, p.imageURL(req))
	if err != nil {
		return staleDiskFallback(path, err)
	}

	if p.storeDiskCache(path, data) {
		p.cacheInMemory(key, data)
	}

	return data, nil
}

// cachedMemory returns the in-memory cache entry for key.
func (p *MapboxProvider) cachedMemory(key cacheKey) ([]byte, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	data, ok := p.memory[key]

	return data, ok
}

// freshDiskCache returns the cached file at path when it exists and is
// within cacheMaxAge.
func freshDiskCache(path string) ([]byte, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, false
	}

	// #nosec G304 -- path is the configured cache dir joined with a
	// numeric-only key (lat/lon/zoom/size formatted); no request text
	// reaches it.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}

	if time.Since(info.ModTime()) > cacheMaxAge {
		return nil, false
	}

	return data, true
}

// staleDiskFallback answers a failed fetch with the stale disk cache
// entry at path when one exists, otherwise the fetch error.
func staleDiskFallback(path string, fetchErr error) ([]byte, error) {
	// #nosec G304 -- same configured cache dir and numeric-only key as
	// freshDiskCache.
	if stale, err := os.ReadFile(path); err == nil {
		return stale, nil
	}

	return nil, fetchErr
}

// storeDiskCache writes the fetched image to the disk cache on a
// best-effort basis, so a cache write failure never fails the load. It
// reports whether the write completed, which is also when the entry is
// worth caching in memory.
func (p *MapboxProvider) storeDiskCache(path string, data []byte) bool {
	if err := os.MkdirAll(p.cacheDir, 0o750); err != nil {
		return false
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return false
	}

	return true
}

func (p *MapboxProvider) cacheInMemory(key cacheKey, data []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.memory[key] = data
}

// fetch downloads the image at url, capping the response at
// imageMaxBytes.
func (p *MapboxProvider) fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating basemap request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requesting basemap: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("basemap request returned status %s", resp.Status)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, imageMaxBytes))
	if err != nil {
		return nil, fmt.Errorf("reading basemap image: %w", err)
	}

	return data, nil
}

func formatCoord(value float64) string {
	return strconv.FormatFloat(value, 'f', 5, 64)
}
