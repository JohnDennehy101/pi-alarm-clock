package calendar

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	mathrand "math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"gopkg.in/yaml.v3"
)

const adventDays = 24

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

// SumHash computes a simple string hash used for deterministic pool draws
// and cache keys. Exported for the board video pipeline and festive lighting.
func SumHash(value string) uint64 {
	return sumHash(value)
}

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

// Service is the calendar application service: CRUD, day-content
// resolution, validation, and view construction. It depends on
// consumer-owned ports for storage and content.
type Service struct {
	configPath string
	cacheDir   string

	// repo and content are the consumer-owned ports; a nil repo
	// resolves every date to no content.
	repo    Repository
	content ContentStore

	mu       sync.Mutex
	config   *file
	modTime  time.Time
	resolved *resolvedCalendar

	// drawMu serialises the pool draw and its assignment recording.
	drawMu sync.Mutex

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
	GridStyle display.CalendarGridStyle
	Accent    color.RGBA
}

// NewService builds the styling-only calendar service: themes, grid
// style, and Hue lighting resolve from the YAML file, while content
// resolution finds no active calendar and every date resolves to no
// content. Use NewServiceWithContent to resolve content against the
// repository and content ports.
func NewService(dataDir string) *Service {
	return &Service{
		configPath:      filepath.Join(dataDir, "calendar", "calendar.yml"),
		cacheDir:        filepath.Join(dataDir, "calendar", "cache", "media"),
		backgroundCache: map[string]*backgroundEntry{},
		mediaByID:       map[string]*mediaEntry{},
	}
}

// ConfigPath returns the path to the calendar YAML config file.
// Exposed for test introspection.
func (s *Service) ConfigPath() string {
	return s.configPath
}

// NewServiceWithContent builds the calendar service against the
// repository and content ports: day content resolves from the active
// calendar's rows.
func NewServiceWithContent(
	dataDir string,
	repo Repository,
	content ContentStore,
) *Service {
	service := NewService(dataDir)
	service.repo = repo
	service.content = content

	return service
}

// --- CRUD use cases ---

// List returns every calendar ordered by name.
func (s *Service) List() ([]Calendar, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	return s.repo.List()
}

// Get returns one calendar by ID with its referencing alarms.
func (s *Service) Get(id CalendarID) (Calendar, error) {
	if s.repo == nil {
		return Calendar{}, ErrStoreUnavailable
	}

	return s.repo.Get(id)
}

// Create stores a new calendar with its pool.
func (s *Service) Create(draft CalendarDraft) (Calendar, error) {
	if s.repo == nil {
		return Calendar{}, ErrStoreUnavailable
	}

	return s.repo.Create(draft)
}

// Update replaces a calendar's name, type, range, and pool.
func (s *Service) Update(id CalendarID, draft CalendarDraft) (Calendar, error) {
	if s.repo == nil {
		return Calendar{}, ErrStoreUnavailable
	}

	return s.repo.Update(id, draft)
}

// Delete removes a calendar and cascades its content.
func (s *Service) Delete(id CalendarID) error {
	if s.repo == nil {
		return ErrStoreUnavailable
	}

	return s.repo.Delete(id)
}

// Pool returns a calendar's pool media IDs in position order.
func (s *Service) Pool(calendarID CalendarID) ([]MediaID, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	return s.repo.Pool(calendarID)
}

// SetEntry pins (or re-pins) the entry for a date.
func (s *Service) SetEntry(calendarID CalendarID, date CalendarDate, mediaID MediaID, message string) error {
	if s.repo == nil {
		return ErrStoreUnavailable
	}

	return s.repo.SetEntry(calendarID, date, mediaID, message)
}

// DeleteEntry unpins the entry for a date.
func (s *Service) DeleteEntry(calendarID CalendarID, date CalendarDate) error {
	if s.repo == nil {
		return ErrStoreUnavailable
	}

	return s.repo.DeleteEntry(calendarID, date)
}

// ListAssignments returns a calendar's assignments ordered by date.
func (s *Service) ListAssignments(calendarID CalendarID) ([]Assignment, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	return s.repo.ListAssignments(calendarID)
}

// ReplaceAssignments swaps a calendar's whole assignment set in one write.
func (s *Service) ReplaceAssignments(calendarID CalendarID, assignments map[CalendarDate]MediaID) error {
	if s.repo == nil {
		return ErrStoreUnavailable
	}

	return s.repo.ReplaceAssignments(calendarID, assignments)
}

// --- Day-content resolution ---

// addressedCalendar looks the addressed calendar up by ID. An empty or
// unknown reference resolves to no calendar: the panels render their
// off-season fallbacks.
func (s *Service) addressedCalendar(calendarID CalendarID) (Calendar, bool) {
	if s.repo == nil || calendarID == "" {
		return Calendar{}, false
	}

	cal, err := s.repo.Get(calendarID)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			log.Printf("Calendar: reading calendar %q: %v", calendarID, err)
		}

		return Calendar{}, false
	}

	return cal, true
}

// adventActive reports whether "now" falls inside the addressed
// calendar's range, so the doors grid frames the season. With no
// addressed calendar it keeps the historic December 1-24 default, so
// the doors grid still frames the season even before any calendar is
// addressed.
func (s *Service) adventActive(calendarID CalendarID, now time.Time) bool {
	if cal, ok := s.addressedCalendar(calendarID); ok {
		today := CalendarDate(now.Format("2006-01-02"))

		return dateInRange(cal, today)
	}

	return now.Month() == time.December && now.Day() <= adventDays
}

// dayChoice is the one content choice a date resolves to against the
// addressed calendar: a pinned entry's message and media, a recorded
// assignment's media, or the deterministic no-repeat draw's media.
// drawn marks a choice the recording variant stores as an assignment.
type dayChoice struct {
	message string
	mediaID MediaID
	drawn   bool
}

// resolveDay answers the addressed calendar's one choice for a date —
// its pinned entry first, then its recorded assignment, then the
// deterministic no-repeat draw from the unused pool — and returns the
// calendar alongside the choice so the recording variant can record a
// drawn one. It writes nothing. A nil choice means the date resolves
// to no content: an empty or unknown reference, a date outside the
// calendar's range, or an exhausted pool.
func (s *Service) resolveDay(
	calendarID CalendarID,
	date CalendarDate,
) (Calendar, *dayChoice, error) {
	cal, ok := s.addressedCalendar(calendarID)
	if !ok {
		return Calendar{}, nil, nil
	}

	if !dateInRange(cal, date) {
		return cal, nil, nil
	}

	resolution, err := s.repo.DayResolution(cal.ID, date)
	if err != nil {
		return cal, nil, fmt.Errorf(
			"resolving calendar %q day %s: %w", cal.Name, date, err,
		)
	}

	return cal, choiceForResolution(cal, date, resolution), nil
}

// dateInRange reports whether date falls inside the calendar's
// inclusive range.
func dateInRange(cal Calendar, date CalendarDate) bool {
	return date >= cal.StartDate && date <= cal.EndDate
}

// choiceForResolution maps a loaded day resolution to the date's one
// content choice: the pinned entry first, then the recorded
// assignment, then the deterministic no-repeat draw. A nil choice
// means the date resolves to no content.
func choiceForResolution(cal Calendar, date CalendarDate, resolution DayResolution) *dayChoice {
	if resolution.HasEntry {
		return entryChoice(resolution.Entry)
	}

	if resolution.HasAssignment {
		return &dayChoice{mediaID: resolution.Assignment.MediaID}
	}

	return drawFromPool(cal, date, resolution)
}

// entryChoice maps a pinned entry to its choice: the entry's message,
// and its media only when the entry carries a media link.
func entryChoice(entry Entry) *dayChoice {
	var mediaID MediaID
	if entry.HasMedia {
		mediaID = entry.MediaID
	}

	return &dayChoice{message: entry.Message, mediaID: mediaID}
}

// drawFromPool picks the deterministic no-repeat draw from the
// resolution's unused pool items. An exhausted pool logs and resolves
// to no content.
func drawFromPool(cal Calendar, date CalendarDate, resolution DayResolution) *dayChoice {
	available := make([]MediaID, 0, len(resolution.Pool))
	for _, mediaID := range resolution.Pool {
		if !resolution.Used[mediaID] {
			available = append(available, mediaID)
		}
	}

	if len(available) == 0 {
		log.Printf(
			"Calendar: content pool exhausted for calendar %q on %s; no content",
			cal.Name, date,
		)

		return nil
	}

	// Modulo in uint64 space: the hash of a calendar ID and date can
	// exceed the signed int range.
	chosen := available[int(sumHash(string(cal.ID)+string(date))%uint64(len(available)))]

	return &dayChoice{mediaID: chosen, drawn: true}
}

// DayContent resolves what the board panels show for "now" against the
// addressed calendar: its pinned entry first, then its recorded
// assignment, then a no-repeat shuffle draw from its pool recorded as
// an assignment row. A date outside the addressed calendar's range —
// or an empty or unknown reference — resolves to no content, so the
// panels render their off-season fallbacks.
func (s *Service) DayContent(
	ctx context.Context,
	calendarID CalendarID,
	now time.Time,
) (*DayContent, error) {
	// The mutex keeps resolveDay's read of the used set and the
	// recording of the draw atomic, so concurrent renders never draw
	// the same date twice.
	s.drawMu.Lock()
	defer s.drawMu.Unlock()

	date := CalendarDate(now.Format("2006-01-02"))

	cal, choice, err := s.resolveDay(calendarID, date)
	if err != nil || choice == nil {
		return nil, err
	}

	if choice.drawn {
		if err := s.repo.SetAssignment(cal.ID, date, choice.mediaID); err != nil {
			return nil, err
		}
	}

	return s.contentFor(now, choice.message, choice.mediaID)
}

// DayContentTransient resolves the same content DayContent answers for
// "now" against the addressed calendar — pinned entry, recorded
// assignment, then the deterministic draw — without recording a drawn
// choice, so previewing a date never mutates the ledger.
func (s *Service) DayContentTransient(
	calendarID CalendarID,
	now time.Time,
) (*DayContent, error) {
	_, choice, err := s.resolveDay(calendarID, CalendarDate(now.Format("2006-01-02")))
	if err != nil || choice == nil {
		return nil, err
	}

	return s.contentFor(now, choice.message, choice.mediaID)
}

// WouldDraw answers the media item the pool draw would pick for an
// in-range date that carries no entry and no assignment, without
// recording the draw — the day endpoint's would-draw answer. Empty
// when the date is outside the calendar's range, already carries an
// entry or assignment, or the pool is exhausted.
func (s *Service) WouldDraw(calendarID CalendarID, date CalendarDate) (MediaID, error) {
	_, choice, err := s.resolveDay(calendarID, date)
	if !drawnChoice(choice, err) {
		return "", err
	}

	return choice.mediaID, nil
}

// drawnChoice reports whether the day's resolution produced a
// pool-drawn choice worth answering: no error, a choice exists, and
// the choice came from the draw rather than a pinned entry or a
// recorded assignment.
func drawnChoice(choice *dayChoice, err error) bool {
	return err == nil && choice != nil && choice.drawn
}

// DayView resolves the addressed calendar's content for one date: the
// pinned entry wins over the recorded assignment, and an in-range date
// with neither reports the pool draw's would-pick without recording
// it.
func (s *Service) DayView(calendarID CalendarID, date CalendarDate) (*DayResult, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	cal, err := s.repo.Get(calendarID)
	if err != nil {
		return nil, err
	}

	resolution, err := s.repo.DayResolution(cal.ID, date)
	if err != nil {
		return nil, err
	}

	result := dayResultFor(cal, date, resolution)

	if needsWouldDraw(cal, date, result) {
		if err := s.addWouldDraw(result, cal.ID, date); err != nil {
			return nil, err
		}
	}

	return result, nil
}

// needsWouldDraw reports whether the day reports the pool draw's
// would-pick: the date falls inside the calendar's range and carries
// neither a pinned entry nor a recorded assignment.
func needsWouldDraw(cal Calendar, date CalendarDate, result *DayResult) bool {
	return dateInRange(cal, date) && result.Entry == nil && result.Assignment == nil
}

// dayResultFor builds the day's result from the loaded calendar and
// resolution: the calendar's range, the pinned entry, and the recorded
// assignment.
func dayResultFor(cal Calendar, date CalendarDate, resolution DayResolution) *DayResult {
	result := &DayResult{
		CalendarID: cal.ID,
		Date:       date,
		StartDate:  cal.StartDate,
		EndDate:    cal.EndDate,
	}

	if resolution.HasEntry {
		result.Entry = &DayEntry{
			MediaID: resolution.Entry.MediaID,
			Message: resolution.Entry.Message,
		}
	}

	if resolution.HasAssignment {
		result.Assignment = &DayAssignment{
			MediaID: resolution.Assignment.MediaID,
		}
	}

	return result
}

// addWouldDraw records the pool draw's would-pick on the result when
// the draw names a media item, without recording the draw itself.
func (s *Service) addWouldDraw(result *DayResult, calendarID CalendarID, date CalendarDate) error {
	mediaID, err := s.WouldDraw(calendarID, date)
	if err != nil {
		return err
	}

	if mediaID != "" {
		result.WouldDraw = &DayAssignment{MediaID: mediaID}
	}

	return nil
}

// RandomAssignments proposes a date-to-media mapping for the addressed
// calendar: every date in the calendar's range draws from the pool
// without repeats until the pool is exhausted, leftover dates stay
// unassigned. Nothing is recorded — applying the proposal is a
// client-side decision. The pool is re-seeded per call, so two calls
// for the same calendar produce different mappings.
func (s *Service) RandomAssignments(calendarID CalendarID) (map[CalendarDate]MediaID, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	cal, err := s.repo.Get(calendarID)
	if err != nil {
		return nil, fmt.Errorf("reading calendar %q: %w", calendarID, err)
	}

	pool, err := s.repo.Pool(cal.ID)
	if err != nil {
		return nil, fmt.Errorf(
			"reading pool for calendar %q: %w", cal.Name, err,
		)
	}

	dates, err := datesInRange(cal.StartDate, cal.EndDate)
	if err != nil {
		return nil, fmt.Errorf(
			"ranging calendar %q: %w", cal.Name, err,
		)
	}

	// Seeded from the crypto source per call: two proposals for the
	// same calendar must differ.
	seed := make([]byte, 8)
	if _, err := rand.Read(seed); err != nil {
		return nil, fmt.Errorf("seeding random sweep: %w", err)
	}

	shuffled := make([]MediaID, len(pool))
	copy(shuffled, pool)

	rng := mathrand.New(mathrand.NewPCG(0, seedUint64(seed)))
	rng.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	proposal := make(map[CalendarDate]MediaID, len(dates))
	for _, date := range dates {
		if len(shuffled) == 0 {
			break
		}

		proposal[date] = shuffled[0]
		shuffled = shuffled[1:]
	}

	return proposal, nil
}

// contentKeyFor reports the identity of the content a date resolves to
// against the addressed calendar, for the video cache key: the pinned
// entry's media and message, or the assignment's media. Call it after
// DayContent so any pool draw for the date is already recorded. Empty
// when the date resolves to no content.
func (s *Service) contentKeyFor(calendarID CalendarID, date CalendarDate) string {
	cal, ok := s.addressedCalendar(calendarID)
	if !ok {
		return ""
	}

	if !dateInRange(cal, date) {
		return ""
	}

	resolution, err := s.repo.DayResolution(cal.ID, date)
	if err != nil {
		log.Printf(
			"Calendar: resolving content key for %s: %v", date, err,
		)

		return ""
	}

	switch {
	case resolution.HasEntry:
		return string(resolution.Entry.MediaID) + "|" + resolution.Entry.Message
	case resolution.HasAssignment:
		return string(resolution.Assignment.MediaID)
	default:
		return ""
	}
}

// ContentKeyFor reports the identity of the content a date resolves to
// for the video cache key. Exported for the board video pipeline.
func (s *Service) ContentKeyFor(calendarID CalendarID, date CalendarDate) string {
	return s.contentKeyFor(calendarID, date)
}

// contentKeyTransientFor mirrors contentKeyFor for a workbench
// preview: it answers the transient resolution's chosen media — the
// deterministic draw's item for an unassigned in-range date — so the
// preview clip's cache key reflects the content its frames carry
// without an assignment row existing. Empty when the date resolves to
// no content.
func (s *Service) contentKeyTransientFor(calendarID CalendarID, date CalendarDate) string {
	_, choice, err := s.resolveDay(calendarID, date)
	if err != nil || choice == nil {
		return ""
	}

	if choice.message != "" {
		return string(choice.mediaID) + "|" + choice.message
	}

	return string(choice.mediaID)
}

// ContentKeyTransientFor mirrors ContentKeyFor for a workbench preview.
// Exported for the board video pipeline.
func (s *Service) ContentKeyTransientFor(calendarID CalendarID, date CalendarDate) string {
	return s.contentKeyTransientFor(calendarID, date)
}

func (s *Service) contentFor(
	now time.Time,
	message string,
	mediaID MediaID,
) (*DayContent, error) {
	content := &DayContent{Title: ordinalDay(now), Message: message}

	if mediaID == "" {
		return content, nil
	}

	img, err := s.mediaImage(mediaID)
	if err != nil {
		return nil, err
	}

	content.Image = img

	return content, nil
}

// mediaImage decodes a library media item's stored original through the
// normalised board-canvas cache.
func (s *Service) mediaImage(mediaID MediaID) (image.Image, error) {
	if s.content == nil {
		return nil, errors.New("content store unavailable")
	}

	original, _, err := s.content.StoredPaths(mediaID)
	if err != nil {
		return nil, fmt.Errorf("media item %q: %w", mediaID, err)
	}

	return s.normalisedImage(original)
}

// --- View construction ---

// calendarPhase is the stills-side decoration clock: themed decorations
// (twinkle, snowfall) advance once per rendered board.
func calendarPhase(now time.Time) float64 {
	return float64(now.Unix() % 3600)
}

// GridView builds the calendar grid view for the addressed calendar.
func (s *Service) GridView(calendarID CalendarID, now time.Time) *display.CalendarView {
	grid := s.gridData(calendarID, now)

	return &display.CalendarView{
		Grid:  grid,
		Phase: calendarPhase(now),
		Theme: s.themeFor(now),
	}
}

// GridData builds the calendar grid data for the addressed calendar.
// Exported for the board video pipeline.
func (s *Service) GridData(calendarID CalendarID, now time.Time) *display.CalendarGrid {
	return s.gridData(calendarID, now)
}

func (s *Service) gridData(calendarID CalendarID, now time.Time) *display.CalendarGrid {
	grid := &display.CalendarGrid{
		Year:  now.Year(),
		Month: now.Month(),
		Today: now.Day(),
		Style: display.CalendarGridMonth,
	}

	if resolved, err := s.resolve(); err == nil {
		grid.Style = resolved.GridStyle
	}

	if s.adventActive(calendarID, now) && grid.Style != display.CalendarGridMonth {
		grid.Style = display.CalendarGridDoors
	} else if !s.adventActive(calendarID, now) && grid.Style == display.CalendarGridDoors {
		grid.Style = display.CalendarGridMonth
	}

	return grid
}

// CountdownView builds the calendar countdown view.
func (s *Service) CountdownView(
	calendarID CalendarID,
	now time.Time,
	remaining time.Duration,
) *display.CalendarView {
	grid := s.gridData(calendarID, now)

	return &display.CalendarView{
		Countdown: &display.CalendarCountdown{
			Grid:    *grid,
			Seconds: int(remaining.Seconds()),
		},
		Phase: calendarPhase(now),
		Theme: s.themeFor(now),
	}
}

// RevealView builds the calendar reveal view at the given stage.
func (s *Service) RevealView(
	ctx context.Context,
	calendarID CalendarID,
	now time.Time,
	stage int,
) *display.CalendarView {
	grid := s.gridData(calendarID, now)

	reveal := &display.CalendarReveal{
		Grid:  *grid,
		Stage: stage,
	}

	if content, err := s.DayContent(ctx, calendarID, now); err != nil {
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

// ContentView builds the calendar content view.
func (s *Service) ContentView(
	ctx context.Context,
	calendarID CalendarID,
	now time.Time,
) *display.CalendarView {
	content, err := s.DayContent(ctx, calendarID, now)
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

// ThemeFor returns the active calendar theme for the given time.
// Exported for the board video pipeline.
func (s *Service) ThemeFor(now time.Time) *display.CalendarTheme {
	return s.themeFor(now)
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
	if !validHexColourShape(value) {
		return color.RGBA{}, fmt.Errorf("invalid colour %q", value)
	}

	if len(value) == 7 {
		r, g, b, err := scanRGB(value)
		if err != nil {
			return color.RGBA{}, err
		}

		return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}, nil
	}

	r, g, b, a, err := scanRGBA(value)
	if err != nil {
		return color.RGBA{}, err
	}

	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}, nil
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

// --- Media normalisation ---

// fresh reports whether the cached entry still matches the source
// file's current version: the same modification time and size.
func (e *mediaEntry) fresh(info os.FileInfo) bool {
	return e.modTime == info.ModTime() && e.size == info.Size()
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

	if err := os.MkdirAll(s.cacheDir, 0o755); err != nil {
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

// --- Pure helpers ---

// datesInRange lists every date from start to end inclusive, one per
// day, in "2006-01-02" form.
func datesInRange(start, end CalendarDate) ([]CalendarDate, error) {
	from, err := time.Parse("2006-01-02", string(start))
	if err != nil {
		return nil, fmt.Errorf("parsing start date %q: %w", start, err)
	}

	to, err := time.Parse("2006-01-02", string(end))
	if err != nil {
		return nil, fmt.Errorf("parsing end date %q: %w", end, err)
	}

	var dates []CalendarDate
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		dates = append(dates, CalendarDate(day.Format("2006-01-02")))
	}

	return dates, nil
}

func seedUint64(seed []byte) uint64 {
	var value uint64
	for _, b := range seed {
		value = value<<8 | uint64(b)
	}

	return value
}

// ordinalDay renders a date's day-of-month as its board title, with the
// English ordinal suffix ("December 7th").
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

	return fmt.Sprintf("%s %d%s", now.Format("January"), day, suffix)
}

func sumHash(value string) uint64 {
	var sum uint64

	for i := 0; i < len(value); i++ {
		sum = sum*31 + uint64(value[i])
	}

	return sum
}
