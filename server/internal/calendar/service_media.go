package calendar

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

const (
	// normalisedQuality is the JPEG quality used for the cached board
	// panel renders.
	normalisedQuality = 85

	// mediaCacheMaxAge bounds the normalised media cache: entries keyed by
	// an old source file version age out instead of accumulating forever.
	mediaCacheMaxAge = 30 * 24 * time.Hour
)

// NormaliserVersion changes the normalised media cache key whenever the
// normalisation output changes shape, so stale cached JPEGs regenerate.
// Exported for the board video cache key.
const NormaliserVersion = "contain-v1"

// normaliserVersion is the internal alias.
const normaliserVersion = NormaliserVersion

type mediaEntry struct {
	path    string
	modTime time.Time
	size    int64
}

// --- Media normalisation ---

// fresh reports whether the cached entry still matches the source
// file's current version: the same modification time and size.
func (e *mediaEntry) fresh(info os.FileInfo) bool {
	return e.modTime.Equal(info.ModTime()) && e.size == info.Size()
}

// normalisedImage returns the media file decoded as a 1280x720
// contain-fit (letterboxed) JPEG, converting once per file version into a
// disk cache.
func (s *Service) normalisedImage(path string) (image.Image, error) {
	s.mediaMu.Lock()
	defer s.mediaMu.Unlock()

	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("media image %q: %w", path, err)
	}

	key := mediaCacheKey(path, info)

	cached, ok := s.mediaByID[key]
	if ok && cached.fresh(info) {
		return decodeImageFile(cached.path)
	}

	if err := os.MkdirAll(s.cacheDir, 0o750); err != nil {
		return nil, err
	}

	pruneMediaCache(s.cacheDir)

	target := filepath.Join(s.cacheDir, key)

	if _, err := os.Stat(target); err != nil {
		if err := normaliseMediaFile(path, target); err != nil {
			return nil, err
		}
	}

	s.mediaByID[key] = &mediaEntry{
		path:    target,
		modTime: info.ModTime(),
		size:    info.Size(),
	}

	return decodeImageFile(target)
}

// pruneMediaCache removes normalised cache files older than the retention
// window. Entries are small and few (one per source image version), so the
// scan is cheap to run on the normalisation path.
func pruneMediaCache(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	cutoff := time.Now().Add(-mediaCacheMaxAge)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil || !info.ModTime().Before(cutoff) {
			continue
		}

		_ = os.Remove(filepath.Join(dir, entry.Name()))
	}
}

func mediaCacheKey(name string, info os.FileInfo) string {
	base := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	unsafe := sanitizeCacheName(base)

	return fmt.Sprintf(
		"%s-%d-%d-%s.jpg",
		unsafe,
		info.Size(),
		info.ModTime().Unix(),
		normaliserVersion,
	)
}

func sanitizeCacheName(name string) string {
	var b strings.Builder

	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}

	return b.String()
}

func normaliseMediaFile(source, target string) error {
	img, err := decodeImageFile(source)
	if err != nil {
		return fmt.Errorf("decoding %s: %w", source, err)
	}

	normalised := display.ContainFit(img, display.BoardWidth, display.BoardHeight)

	tmp := target + ".tmp"

	// #nosec G304 -- target is the configured cache dir joined with a
	// sanitized key (alphanumeric allowlist plus size/mtime).
	file, err := os.Create(tmp)
	if err != nil {
		return err
	}

	if err := jpeg.Encode(file, normalised, &jpeg.Options{Quality: normalisedQuality}); err != nil {
		_ = file.Close()
		_ = os.Remove(tmp)

		return err
	}

	if err := file.Close(); err != nil {
		_ = os.Remove(tmp)

		return err
	}

	return os.Rename(tmp, target)
}

func decodeImageFile(path string) (image.Image, error) {
	// #nosec G304 -- callers pass stored media paths from parameterized
	// DB lookups or sanitized cache targets; no request input reaches
	// the path.
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	img, _, err := image.Decode(file)

	return img, err
}
