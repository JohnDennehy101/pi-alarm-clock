package app

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"golang.org/x/image/draw"
)

const (
	// normalisedQuality is the JPEG quality used for the cached board
	// panel renders.
	normalisedQuality = 85

	// mediaCacheMaxAge bounds the normalised media cache: entries keyed by
	// an old source file version age out instead of accumulating forever.
	mediaCacheMaxAge = 30 * 24 * time.Hour
)

// normalisedImage returns the advent image decoded as a 1280x720
// contain-fit (letterboxed) JPEG, converting once per file version into a
// disk cache.
func (s *CalendarService) normalisedImage(name string) (image.Image, error) {
	s.mediaMu.Lock()
	defer s.mediaMu.Unlock()

	resolved, err := s.resolve()
	if err != nil {
		return nil, err
	}

	source := filepath.Join(resolved.AdventDir, name)

	info, err := os.Stat(source)
	if err != nil {
		return nil, fmt.Errorf("advent image %q: %w", name, err)
	}

	key := mediaCacheKey(name, info)

	cached, ok := s.mediaByID[key]
	if ok && cached.modTime == info.ModTime() && cached.size == info.Size() {
		return decodeImageFile(cached.path)
	}

	if err := os.MkdirAll(s.cacheDir, 0o755); err != nil {
		return nil, err
	}

	pruneMediaCache(s.cacheDir)

	target := filepath.Join(s.cacheDir, key)

	if _, err := os.Stat(target); err != nil {
		if err := normaliseAdventImage(source, target); err != nil {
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

// normaliserVersion changes the normalised media cache key whenever the
// normalisation output changes shape, so stale cached JPEGs regenerate.
const normaliserVersion = "contain-v1"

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

func normaliseAdventImage(source, target string) error {
	img, err := decodeImageFile(source)
	if err != nil {
		return fmt.Errorf("decoding %s: %w", source, err)
	}

	normalised := containFit(img, display.BoardWidth, display.BoardHeight)

	tmp := target + ".tmp"

	file, err := os.Create(tmp)
	if err != nil {
		return err
	}

	if err := jpeg.Encode(file, normalised, &jpeg.Options{Quality: normalisedQuality}); err != nil {
		file.Close()
		_ = os.Remove(tmp)

		return err
	}

	if err := file.Close(); err != nil {
		_ = os.Remove(tmp)

		return err
	}

	return os.Rename(tmp, target)
}

// containFit scales src to fit entirely inside width x height, centred on a
// board-dark canvas. Unlike a cover crop, no part of the source image is
// lost: off-aspect sources letterbox instead.
func containFit(src image.Image, width, height int) image.Image {
	if src == nil {
		return nil
	}

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(
		dst,
		dst.Bounds(),
		image.NewUniform(color.RGBA{R: 13, G: 15, B: 20, A: 255}),
		image.Point{},
		draw.Src,
	)

	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	if srcW <= 0 || srcH <= 0 {
		return dst
	}

	scale := float64(width) / float64(srcW)
	if float64(height)/float64(srcH) < scale {
		scale = float64(height) / float64(srcH)
	}

	dstW := int(float64(srcW)*scale + 0.5)
	dstH := int(float64(srcH)*scale + 0.5)

	if dstW < 1 {
		dstW = 1
	}

	if dstH < 1 {
		dstH = 1
	}

	dstRect := image.Rect(
		(width-dstW)/2,
		(height-dstH)/2,
		(width-dstW)/2+dstW,
		(height-dstH)/2+dstH,
	)

	draw.ApproxBiLinear.Scale(dst, dstRect, src, srcBounds, draw.Over, nil)

	return dst
}
