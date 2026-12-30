package calendar

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"gopkg.in/yaml.v3"
)

type hueConfig struct {
	Lights     []string `yaml:"lights"`
	Brightness int      `yaml:"brightness"`
}

type themeConfig struct {
	Active     []string   `yaml:"active"`
	Background string     `yaml:"background"`
	Accent     string     `yaml:"accent"`
	Style      string     `yaml:"style"`
	Grid       string     `yaml:"grid"`
	Hue        *hueConfig `yaml:"hue"`
}

type gridConfig struct {
	Style string `yaml:"style"`
}

// file is the display-styling section of the calendar config.
// Content (range, pool, entries, assignments) lives in the calendar
// repository; the file's advent, images, and entries sections are no
// longer read.
type file struct {
	Themes map[string]themeConfig `yaml:"themes"`
	Grid   gridConfig             `yaml:"grid"`
}

type resolvedCalendar struct {
	GridStyle display.CalendarGridStyle
	Accent    color.RGBA
}

type backgroundEntry struct {
	image   image.Image
	modTime time.Time
}

// --- Config / theming ---

func (s *Service) resolve() (*resolvedCalendar, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	info, err := os.Stat(s.configPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	if err == nil {
		if s.cacheFresh(info) {
			return s.resolved, nil
		}

		if err := s.loadConfig(info); err != nil {
			return nil, err
		}
	} else {
		s.clearConfig()
	}

	resolved, err := buildResolvedCalendar(s.config)
	if err != nil {
		return nil, err
	}

	s.resolved = resolved

	return resolved, nil
}

// cacheFresh reports whether the resolved calendar still matches the
// config file on disk: a config was loaded, a resolution exists, and
// the file has not changed since.
func (s *Service) cacheFresh(info os.FileInfo) bool {
	return s.config != nil && s.resolved != nil && !info.ModTime().After(s.modTime)
}

// loadConfig reads and parses the config file, replacing the cached
// config and its modification time.
func (s *Service) loadConfig(info os.FileInfo) error {
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return err
	}

	var f file
	if err := yaml.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("parsing calendar config: %w", err)
	}

	s.config = &f
	s.modTime = info.ModTime()

	return nil
}

// clearConfig drops the cached config when the file is absent.
func (s *Service) clearConfig() {
	s.config = nil
	s.modTime = time.Time{}
}

func buildResolvedCalendar(f *file) (*resolvedCalendar, error) {
	resolved := &resolvedCalendar{
		Accent: display.DefaultCalendarAccent(),
	}

	if f == nil {
		return resolved, nil
	}

	if f.Grid.Style != "" {
		style, err := display.ParseCalendarGridStyle(f.Grid.Style)
		if err != nil {
			return nil, err
		}

		resolved.GridStyle = style
	}

	return resolved, nil
}

func (s *Service) themeFor(now time.Time) *display.CalendarTheme {
	resolved, err := s.resolve()
	if err != nil {
		log.Printf("Calendar: resolving config: %v", err)

		return &display.CalendarTheme{Accent: display.DefaultCalendarAccent()}
	}

	theme := &display.CalendarTheme{Accent: resolved.Accent}

	s.mu.Lock()
	config := s.config
	s.mu.Unlock()

	if name, entry, ok := activeThemeEntry(config, now); ok {
		theme = s.applyThemeEntry(theme, name, entry)
	}

	return theme
}

// activeThemeEntry finds the first theme entry whose active range
// contains now. Map iteration order decides between multiple active
// entries, exactly as the inline scan did; a nil config yields none.
func activeThemeEntry(config *file, now time.Time) (string, themeConfig, bool) {
	if config == nil {
		return "", themeConfig{}, false
	}

	for name, entry := range config.Themes {
		if themeActive(entry.Active, now) {
			return name, entry, true
		}
	}

	return "", themeConfig{}, false
}

// applyThemeEntry overlays one active theme entry onto the theme —
// its accent, style, and background — logging and skipping any value
// that fails to parse.
func (s *Service) applyThemeEntry(theme *display.CalendarTheme, name string, entry themeConfig) *display.CalendarTheme {
	theme.Accent = accentOr(theme.Accent, name, entry.Accent)
	theme.Style = styleOr(theme.Style, name, entry.Style)

	if entry.Background != "" {
		theme = s.withBackground(theme, entry.Background)
	}

	return theme
}

// accentOr parses the entry's accent, keeping the current accent when
// the value is empty or fails to parse — a bad value logs and skips.
func accentOr(current color.RGBA, name, value string) color.RGBA {
	if value == "" {
		return current
	}

	accent, err := parseHexColour(value)
	if err != nil {
		log.Printf("Calendar: theme %q: %v", name, err)

		return current
	}

	return accent
}

// styleOr parses the entry's style, keeping the current style when
// the value is empty or fails to parse — a bad value logs and skips.
func styleOr(current display.CalendarThemeStyle, name, value string) display.CalendarThemeStyle {
	if value == "" {
		return current
	}

	style, err := display.ParseCalendarThemeStyle(value)
	if err != nil {
		log.Printf("Calendar: theme %q: %v", name, err)

		return current
	}

	return style
}

func themeActive(active []string, now time.Time) bool {
	if len(active) != 2 {
		return false
	}

	today := now.Format("2006-01-02")

	return today >= active[0] && today <= active[1]
}

// FestiveLightingFor reports the Hue lights (and brightness) the active
// theme wants glowing during the calendar ceremony. False when no active
// theme configures lights.
func (s *Service) FestiveLightingFor(now time.Time) ([]string, int, bool) {
	if _, err := s.resolve(); err != nil {
		log.Printf("Calendar: resolving config for festive lighting: %v", err)
	}

	s.mu.Lock()
	config := s.config
	s.mu.Unlock()

	if config == nil {
		return nil, 0, false
	}

	for _, entry := range config.Themes {
		if !themeActive(entry.Active, now) || entry.Hue == nil {
			continue
		}

		if len(entry.Hue.Lights) > 0 {
			return entry.Hue.Lights, entry.Hue.Brightness, true
		}
	}

	return nil, 0, false
}

func (s *Service) withBackground(theme *display.CalendarTheme, path string) *display.CalendarTheme {
	s.backgroundMu.Lock()
	defer s.backgroundMu.Unlock()

	info, err := os.Stat(path)
	if err != nil {
		log.Printf("Calendar: background %q unavailable: %v", path, err)

		return theme
	}

	cached, ok := s.backgroundCache[path]
	if ok && !info.ModTime().After(cached.modTime) {
		theme.Background = cached.image

		return theme
	}

	img, err := decodeImageFile(path)
	if err != nil {
		log.Printf("Calendar: decoding background %q: %v", path, err)

		return theme
	}

	s.backgroundCache[path] = &backgroundEntry{
		image:   img,
		modTime: info.ModTime(),
	}

	theme.Background = img

	return theme
}

func parseHexColour(value string) (color.RGBA, error) {
	value = strings.TrimSpace(value)
	if !validHexColourShape(value) {
		return color.RGBA{}, fmt.Errorf("invalid colour %q", value)
	}

	if len(value) == 7 {
		r, g, b, err := scanRGB(value)
		if err != nil {
			return color.RGBA{}, err
		}

		return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}, nil // #nosec G115 -- %02x scanning caps each channel at two hex digits (0-255)
	}

	r, g, b, a, err := scanRGBA(value)
	if err != nil {
		return color.RGBA{}, err
	}

	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}, nil // #nosec G115 -- %02x scanning caps each channel at two hex digits (0-255)
}

// validHexColourShape reports whether value has the shape of a hex
// colour: a leading # followed by six or eight hex digits.
func validHexColourShape(value string) bool {
	if !strings.HasPrefix(value, "#") {
		return false
	}

	return len(value) == 7 || len(value) == 9
}

// scanRGB scans a #rrggbb colour into its red, green, and blue
// channels.
func scanRGB(value string) (r, g, b uint64, err error) {
	_, err = fmt.Sscanf(value, "#%02x%02x%02x", &r, &g, &b)

	return r, g, b, err
}

// scanRGBA scans a #rrggbbaa colour into its red, green, blue, and
// alpha channels.
func scanRGBA(value string) (r, g, b, a uint64, err error) {
	_, err = fmt.Sscanf(value, "#%02x%02x%02x%02x", &r, &g, &b, &a)

	return r, g, b, a, err
}
