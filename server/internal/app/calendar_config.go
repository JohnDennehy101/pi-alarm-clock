package app

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"gopkg.in/yaml.v3"
)

type calendarHueConfig struct {
	Lights     []string `yaml:"lights"`
	Brightness int      `yaml:"brightness"`
}

type calendarThemeConfig struct {
	Active     []string           `yaml:"active"`
	Background string             `yaml:"background"`
	Accent     string             `yaml:"accent"`
	Style      string             `yaml:"style"`
	Grid       string             `yaml:"grid"`
	Hue        *calendarHueConfig `yaml:"hue"`
}

type calendarAdventConfig struct {
	// Active overrides the advent season date range (inclusive). Defaults
	// to December 1-24, which keeps the real season untouched; setting a
	// wider range lets the full flow be tested outside December.
	Active []string `yaml:"active"`
}

type calendarGridConfig struct {
	Style string `yaml:"style"`
}

type calendarImagesConfig struct {
	Advent string `yaml:"advent"`
}

type calendarEntryConfig struct {
	Image   string `yaml:"image"`
	Message string `yaml:"message"`
}

type calendarFile struct {
	Themes  map[string]calendarThemeConfig `yaml:"themes"`
	Grid    calendarGridConfig             `yaml:"grid"`
	Advent  calendarAdventConfig           `yaml:"advent"`
	Images  calendarImagesConfig           `yaml:"images"`
	Entries map[string]calendarEntryConfig `yaml:"entries"`
}

type CalendarEntry struct {
	Date    string `json:"date"`
	Image   string `json:"image"`
	Message string `json:"message"`
}

type CalendarService struct {
	configPath string
	adventDir  string
	cacheDir   string

	mu       sync.Mutex
	config   *calendarFile
	modTime  time.Time
	resolved *resolvedCalendar

	ledgerMu sync.Mutex
	ledger   *adventLedger

	mediaMu   sync.Mutex
	mediaByID map[string]*mediaEntry

	backgroundMu    sync.Mutex
	backgroundCache map[string]*backgroundEntry
}

type mediaEntry struct {
	path    string
	modTime time.Time
	size    int64
}

type backgroundEntry struct {
	image   image.Image
	modTime time.Time
}

type resolvedCalendar struct {
	AdventDir string
	GridStyle display.CalendarGridStyle
	Accent    color.RGBA
	Entries   map[string]calendarEntryConfig
}

func NewCalendarService(dataDir string) *CalendarService {
	return &CalendarService{
		configPath:      filepath.Join(dataDir, "calendar", "calendar.yml"),
		adventDir:       filepath.Join(dataDir, "calendar", "advent"),
		cacheDir:        filepath.Join(dataDir, "calendar", "cache", "media"),
		backgroundCache: map[string]*backgroundEntry{},
		mediaByID:       map[string]*mediaEntry{},
	}
}

func (s *CalendarService) resolve() (*resolvedCalendar, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	info, err := os.Stat(s.configPath)

	switch {
	case err == nil:
		if s.config != nil && s.resolved != nil && !info.ModTime().After(s.modTime) {
			return s.resolved, nil
		}

		data, err := os.ReadFile(s.configPath)
		if err != nil {
			return nil, err
		}

		var file calendarFile
		if err := yaml.Unmarshal(data, &file); err != nil {
			return nil, fmt.Errorf("parsing calendar config: %w", err)
		}

		s.config = &file
		s.modTime = info.ModTime()
	case os.IsNotExist(err):
		s.config = nil
		s.modTime = time.Time{}
	default:
		return nil, err
	}

	resolved, err := buildResolvedCalendar(s.config)
	if err != nil {
		return nil, err
	}

	s.resolved = resolved

	return resolved, nil
}

func buildResolvedCalendar(file *calendarFile) (*resolvedCalendar, error) {
	resolved := &resolvedCalendar{
		AdventDir: "media/images/advent_calendar",
		Accent:    display.DefaultCalendarAccent(),
		Entries:   map[string]calendarEntryConfig{},
	}

	if file == nil {
		return resolved, nil
	}

	for date, entry := range file.Entries {
		normalized, err := normalizeDateKey(date)
		if err != nil {
			return nil, err
		}

		resolved.Entries[normalized] = entry
	}

	if file.Grid.Style != "" {
		style, err := display.ParseCalendarGridStyle(file.Grid.Style)
		if err != nil {
			return nil, err
		}

		resolved.GridStyle = style
	}

	if file.Images.Advent != "" {
		resolved.AdventDir = file.Images.Advent
	}

	return resolved, nil
}

func normalizeDateKey(value string) (string, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return "", fmt.Errorf("calendar entry %q: expected date YYYY-MM-DD", value)
	}

	return parsed.Format("2006-01-02"), nil
}

func (s *CalendarService) themeFor(now time.Time) *display.CalendarTheme {
	resolved, err := s.resolve()
	if err != nil {
		log.Printf("Calendar: resolving config: %v", err)

		return &display.CalendarTheme{Accent: display.DefaultCalendarAccent()}
	}

	theme := &display.CalendarTheme{Accent: resolved.Accent}

	s.mu.Lock()
	config := s.config
	s.mu.Unlock()

	if config != nil {
		for name, entry := range config.Themes {
			if !themeActive(entry.Active, now) {
				continue
			}

			if entry.Accent != "" {
				if accent, err := parseHexColour(entry.Accent); err == nil {
					theme.Accent = accent
				} else {
					log.Printf("Calendar: theme %q: %v", name, err)
				}
			}

			if entry.Style != "" {
				if style, err := display.ParseCalendarThemeStyle(entry.Style); err == nil {
					theme.Style = style
				} else {
					log.Printf("Calendar: theme %q: %v", name, err)
				}
			}

			if entry.Background != "" {
				theme = s.withBackground(theme, entry.Background)
			}

			break
		}
	}

	return theme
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
func (s *CalendarService) FestiveLightingFor(now time.Time) ([]string, int, bool) {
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

func (s *CalendarService) withBackground(theme *display.CalendarTheme, path string) *display.CalendarTheme {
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

func decodeImageFile(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)

	return img, err
}

func parseHexColour(value string) (color.RGBA, error) {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "#") || (len(value) != 7 && len(value) != 9) {
		return color.RGBA{}, fmt.Errorf("invalid colour %q", value)
	}

	var r, g, b, a uint64
	var err error

	if len(value) == 7 {
		if _, err = fmt.Sscanf(value, "#%02x%02x%02x", &r, &g, &b); err != nil {
			return color.RGBA{}, err
		}

		a = 255
	} else {
		if _, err = fmt.Sscanf(value, "#%02x%02x%02x%02x", &r, &g, &b, &a); err != nil {
			return color.RGBA{}, err
		}
	}

	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}, nil
}
