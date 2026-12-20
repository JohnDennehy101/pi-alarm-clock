package display

import (
	"sync"
	"time"
)

// PreviewCacheTTL is how long a rendered single-panel preview is served
// from the cache before the next request re-renders it.
const PreviewCacheTTL = 5 * time.Minute

// PreviewCache stores rendered single-panel PNGs for a short TTL, keyed by
// panel and calendar reference, so repeated builder fetches neither
// re-render on the Pi nor repeat the upstream weather and bus calls. The
// calendar reference keeps different calendars' previews apart; time-varying
// data (weather, bus departures) stays fresh within the TTL's bound.
type PreviewCache struct {
	mu      sync.Mutex
	ttl     time.Duration
	now     func() time.Time
	entries map[previewCacheKey]previewCacheEntry
}

type previewCacheKey struct {
	panel      Panel
	calendarID string
}

type previewCacheEntry struct {
	png      []byte
	storedAt time.Time
}

// NewPreviewCache builds a cache serving entries for ttl; now supplies the
// clock — time.Now in production, a fake in tests.
func NewPreviewCache(ttl time.Duration, now func() time.Time) *PreviewCache {
	return &PreviewCache{
		ttl:     ttl,
		now:     now,
		entries: map[previewCacheKey]previewCacheEntry{},
	}
}

// lookup answers the stored PNG for the panel and calendar reference when
// an entry exists and is still within the TTL. An expired entry is evicted
// and answers a miss, so the first request after expiry re-renders.
func (c *PreviewCache) lookup(panel Panel, calendarID string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := previewCacheKey{panel: panel, calendarID: calendarID}
	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}

	if c.now().Sub(entry.storedAt) >= c.ttl {
		delete(c.entries, key)
		return nil, false
	}

	return entry.png, true
}

// store records a rendered PNG under the panel and calendar reference.
func (c *PreviewCache) store(panel Panel, calendarID string, png []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[previewCacheKey{panel: panel, calendarID: calendarID}] = previewCacheEntry{
		png:      png,
		storedAt: c.now(),
	}
}
