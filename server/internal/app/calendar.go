package app

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/jpeg"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"golang.org/x/image/draw"
	"gopkg.in/yaml.v3"
)

const (
	adventDays = 24

	// The calendar normaliser targets the board's native panel size so the
	// render path only ever decodes fixed-size images.
	calendarNormalisedWidth  = 1280
	calendarNormalisedHeight = 720
	normalisedQuality        = 85

	// mediaCacheMaxAge bounds the normalised media cache: entries keyed by
	// an old source file version age out instead of accumulating forever.
	mediaCacheMaxAge = 30 * 24 * time.Hour
)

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

type adventLedger struct {
	Season      string            `json:"season"`
	Assignments map[string]string `json:"assignments"`
	Used        []string          `json:"used"`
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

// calendarPhase is the stills-side decoration clock: themed decorations
// (twinkle, snowfall) advance once per rendered board.
func calendarPhase(now time.Time) float64 {
	return float64(now.Unix() % 3600)
}

func (s *CalendarService) GridView(now time.Time) *display.CalendarView {
	grid := s.gridData(now)

	return &display.CalendarView{
		Grid:  grid,
		Phase: calendarPhase(now),
		Theme: s.themeFor(now),
	}
}

func (s *CalendarService) gridData(now time.Time) *display.CalendarGrid {
	grid := &display.CalendarGrid{
		Year:  now.Year(),
		Month: now.Month(),
		Today: now.Day(),
		Style: display.CalendarGridMonth,
	}

	if resolved, err := s.resolve(); err == nil {
		grid.Style = resolved.GridStyle
	}

	if s.adventActive(now) && grid.Style != display.CalendarGridMonth {
		grid.Style = display.CalendarGridDoors
	} else if !s.adventActive(now) && grid.Style == display.CalendarGridDoors {
		grid.Style = display.CalendarGridMonth
	}

	return grid
}

func (s *CalendarService) CountdownView(
	now time.Time,
	remaining time.Duration,
) *display.CalendarView {
	grid := s.gridData(now)

	return &display.CalendarView{
		Countdown: &display.CalendarCountdown{
			Grid:    *grid,
			Seconds: int(remaining.Seconds()),
		},
		Phase: calendarPhase(now),
		Theme: s.themeFor(now),
	}
}

func (s *CalendarService) RevealView(
	ctx context.Context,
	now time.Time,
	stage int,
) *display.CalendarView {
	grid := s.gridData(now)

	reveal := &display.CalendarReveal{
		Grid:  *grid,
		Stage: stage,
	}

	if content, err := s.DayContent(ctx, now); err != nil {
		log.Printf("Calendar: loading reveal content: %v", err)
	} else if content != nil {
		reveal.Image = content.Image
		reveal.Title = content.Title
		reveal.Message = content.Message
	}

	return &display.CalendarView{
		Reveal: reveal,
		Phase:  calendarPhase(now),
		Theme:  s.themeFor(now),
	}
}

func (s *CalendarService) ContentView(
	ctx context.Context,
	now time.Time,
) *display.CalendarView {
	content, err := s.DayContent(ctx, now)
	if err != nil {
		log.Printf("Calendar: loading day content: %v", err)
		content = nil
	}

	view := &display.CalendarView{Phase: calendarPhase(now), Theme: s.themeFor(now)}

	if content != nil {
		view.Content = &display.CalendarContent{
			Image:   content.Image,
			Title:   content.Title,
			Message: content.Message,
		}
	} else {
		view.Content = &display.CalendarContent{}
	}

	return view
}

type DayContent struct {
	Title   string
	Message string
	Image   image.Image
}

// adventActive reports whether "now" is inside the advent season: the
// configured inclusive date range, defaulting to December 1-24.
func (s *CalendarService) adventActive(now time.Time) bool {
	if _, err := s.resolve(); err != nil {
		log.Printf("Calendar: resolving config for advent season: %v", err)
	}

	s.mu.Lock()
	config := s.config
	s.mu.Unlock()

	if config != nil && len(config.Advent.Active) == 2 {
		today := now.Format("2006-01-02")

		return today >= config.Advent.Active[0] && today <= config.Advent.Active[1]
	}

	return now.Month() == time.December && now.Day() <= adventDays
}

func (s *CalendarService) DayContent(ctx context.Context, now time.Time) (*DayContent, error) {
	if !s.adventActive(now) {
		return nil, nil
	}

	resolved, err := s.resolve()
	if err != nil {
		return nil, err
	}

	date := now.Format("2006-01-02")

	if pinned, ok := resolved.Entries[date]; ok {
		return s.contentFor(now, pinned)
	}

	assignment, err := s.assignAdventImage(resolved.AdventDir, date)
	if err != nil {
		return nil, err
	}

	return s.contentFor(now, calendarEntryConfig{Image: assignment})
}

func (s *CalendarService) contentFor(
	now time.Time,
	entry calendarEntryConfig,
) (*DayContent, error) {
	if entry.Image == "" {
		return &DayContent{Title: ordinalDay(now), Message: entry.Message}, nil
	}

	img, err := s.normalisedImage(entry.Image)
	if err != nil {
		return nil, err
	}

	return &DayContent{
		Title:   ordinalDay(now),
		Message: entry.Message,
		Image:   img,
	}, nil
}

func ordinalDay(now time.Time) string {
	day := now.Day()

	suffix := "th"
	switch {
	case day%10 == 1 && day != 11:
		suffix = "st"
	case day%10 == 2 && day != 12:
		suffix = "nd"
	case day%10 == 3 && day != 13:
		suffix = "rd"
	}

	return fmt.Sprintf("December %d%s", day, suffix)
}

func (s *CalendarService) assignAdventImage(dir, date string) (string, error) {
	s.ledgerMu.Lock()
	defer s.ledgerMu.Unlock()

	seasonKey := date[:4]

	if err := s.loadLedgerLocked(seasonKey); err != nil {
		return "", err
	}

	if assigned, ok := s.ledger.Assignments[date]; ok {
		return assigned, nil
	}

	candidates, err := s.adventCandidates(dir)
	if err != nil {
		return "", err
	}

	used := map[string]bool{}
	for _, name := range s.ledger.Used {
		used[name] = true
	}

	available := make([]string, 0, len(candidates))
	for _, name := range candidates {
		if !used[name] {
			available = append(available, name)
		}
	}

	var chosen string
	switch {
	case len(available) > 0:
		chosen = available[int(sumHash(seasonKey+date))%len(available)]
	case len(candidates) > 0:
		log.Printf(
			"Calendar: advent image pool exhausted for season %s; reusing an image",
			seasonKey,
		)
		chosen = candidates[int(sumHash(date))%len(candidates)]
	default:
		return "", fmt.Errorf("no advent images found in %s", dir)
	}

	if s.ledger.Assignments == nil {
		s.ledger.Assignments = map[string]string{}
	}

	s.ledger.Assignments[date] = chosen
	s.ledger.Used = append(s.ledger.Used, chosen)

	if err := s.saveLedgerLocked(); err != nil {
		return "", err
	}

	return chosen, nil
}

func (s *CalendarService) loadLedgerLocked(seasonKey string) error {
	if s.ledger != nil && s.ledger.Season == seasonKey {
		return nil
	}

	path := filepath.Join(s.adventDir, seasonKey+".json")

	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}

		s.ledger = &adventLedger{
			Season:      seasonKey,
			Assignments: map[string]string{},
		}

		return nil
	}

	var ledger adventLedger
	if err := json.Unmarshal(data, &ledger); err != nil {
		return fmt.Errorf("reading advent ledger for %s: %w", seasonKey, err)
	}

	s.ledger = &ledger

	return nil
}

func (s *CalendarService) saveLedgerLocked() error {
	if err := os.MkdirAll(s.adventDir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(s.adventDir, s.ledger.Season+".json")

	data, err := json.MarshalIndent(s.ledger, "", "  ")
	if err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}

	return os.Rename(tmp, path)
}

func sumHash(value string) uint64 {
	var sum uint64

	for i := 0; i < len(value); i++ {
		sum = sum*31 + uint64(value[i])
	}

	return sum
}

func (s *CalendarService) adventCandidates(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("advent image dir %s does not exist", dir)
		}

		return nil, err
	}

	names := make([]string, 0, len(entries))

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext == ".jpg" || ext == ".jpeg" {
			names = append(names, entry.Name())
		}
	}

	if len(names) == 0 {
		return nil, fmt.Errorf("no jpeg advent images in %s", dir)
	}

	return names, nil
}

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

	normalised := containFit(img, calendarNormalisedWidth, calendarNormalisedHeight)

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
