package calendar

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"image"
	"log"
	mathrand "math/rand/v2"
	"path/filepath"
	"sync"
	"time"
)

const adventDays = 24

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
func (s *Service) List(ctx context.Context) ([]Calendar, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	return s.repo.List(ctx)
}

// Get returns one calendar by ID with its referencing alarms.
func (s *Service) Get(ctx context.Context, id CalendarID) (Calendar, error) {
	if s.repo == nil {
		return Calendar{}, ErrStoreUnavailable
	}

	return s.repo.Get(ctx, id)
}

// Create stores a new calendar with its pool.
func (s *Service) Create(ctx context.Context, draft CalendarDraft) (Calendar, error) {
	if s.repo == nil {
		return Calendar{}, ErrStoreUnavailable
	}

	return s.repo.Create(ctx, draft)
}

// Update replaces a calendar's name, type, range, and pool.
func (s *Service) Update(ctx context.Context, id CalendarID, draft CalendarDraft) (Calendar, error) {
	if s.repo == nil {
		return Calendar{}, ErrStoreUnavailable
	}

	return s.repo.Update(ctx, id, draft)
}

// Delete removes a calendar and cascades its content.
func (s *Service) Delete(ctx context.Context, id CalendarID) error {
	if s.repo == nil {
		return ErrStoreUnavailable
	}

	return s.repo.Delete(ctx, id)
}

// Pool returns a calendar's pool media IDs in position order.
func (s *Service) Pool(ctx context.Context, calendarID CalendarID) ([]MediaID, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	return s.repo.Pool(ctx, calendarID)
}

// SetEntry pins (or re-pins) the entry for a date.
func (s *Service) SetEntry(ctx context.Context, calendarID CalendarID, date CalendarDate, mediaID MediaID, message string) error {
	if s.repo == nil {
		return ErrStoreUnavailable
	}

	return s.repo.SetEntry(ctx, calendarID, date, mediaID, message)
}

// DeleteEntry unpins the entry for a date.
func (s *Service) DeleteEntry(ctx context.Context, calendarID CalendarID, date CalendarDate) error {
	if s.repo == nil {
		return ErrStoreUnavailable
	}

	return s.repo.DeleteEntry(ctx, calendarID, date)
}

// ListAssignments returns a calendar's assignments ordered by date.
func (s *Service) ListAssignments(ctx context.Context, calendarID CalendarID) ([]Assignment, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	return s.repo.ListAssignments(ctx, calendarID)
}

// ReplaceAssignments swaps a calendar's whole assignment set in one write.
func (s *Service) ReplaceAssignments(ctx context.Context, calendarID CalendarID, assignments map[CalendarDate]MediaID) error {
	if s.repo == nil {
		return ErrStoreUnavailable
	}

	return s.repo.ReplaceAssignments(ctx, calendarID, assignments)
}

// --- Day-content resolution ---

// addressedCalendar looks the addressed calendar up by ID. An empty or
// unknown reference resolves to no calendar: the panels render their
// off-season fallbacks.
func (s *Service) addressedCalendar(ctx context.Context, calendarID CalendarID) (Calendar, bool) {
	if s.repo == nil || calendarID == "" {
		return Calendar{}, false
	}

	cal, err := s.repo.Get(ctx, calendarID)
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
func (s *Service) adventActive(ctx context.Context, calendarID CalendarID, now time.Time) bool {
	if cal, ok := s.addressedCalendar(ctx, calendarID); ok {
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
	ctx context.Context,
	calendarID CalendarID,
	date CalendarDate,
) (Calendar, *dayChoice, error) {
	cal, ok := s.addressedCalendar(ctx, calendarID)
	if !ok {
		return Calendar{}, nil, nil
	}

	if !dateInRange(cal, date) {
		return cal, nil, nil
	}

	resolution, err := s.repo.DayResolution(ctx, cal.ID, date)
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
	chosen := available[int(sumHash(string(cal.ID)+string(date))%uint64(len(available)))] // #nosec G115 -- modulo in uint64 space bounds the result below len(available)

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

	cal, choice, err := s.resolveDay(ctx, calendarID, date)
	if err != nil || choice == nil {
		return nil, err
	}

	if choice.drawn {
		if err := s.repo.SetAssignment(ctx, cal.ID, date, choice.mediaID); err != nil {
			return nil, err
		}
	}

	return s.contentFor(ctx, now, choice.message, choice.mediaID)
}

// DayContentTransient resolves the same content DayContent answers for
// "now" against the addressed calendar — pinned entry, recorded
// assignment, then the deterministic draw — without recording a drawn
// choice, so previewing a date never mutates the ledger.
func (s *Service) DayContentTransient(
	ctx context.Context,
	calendarID CalendarID,
	now time.Time,
) (*DayContent, error) {
	_, choice, err := s.resolveDay(ctx, calendarID, CalendarDate(now.Format("2006-01-02")))
	if err != nil || choice == nil {
		return nil, err
	}

	return s.contentFor(ctx, now, choice.message, choice.mediaID)
}

// WouldDraw answers the media item the pool draw would pick for an
// in-range date that carries no entry and no assignment, without
// recording the draw — the day endpoint's would-draw answer. Empty
// when the date is outside the calendar's range, already carries an
// entry or assignment, or the pool is exhausted.
func (s *Service) WouldDraw(ctx context.Context, calendarID CalendarID, date CalendarDate) (MediaID, error) {
	_, choice, err := s.resolveDay(ctx, calendarID, date)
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
func (s *Service) DayView(ctx context.Context, calendarID CalendarID, date CalendarDate) (*DayResult, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	cal, err := s.repo.Get(ctx, calendarID)
	if err != nil {
		return nil, err
	}

	resolution, err := s.repo.DayResolution(ctx, cal.ID, date)
	if err != nil {
		return nil, err
	}

	result := dayResultFor(cal, date, resolution)

	if needsWouldDraw(cal, date, result) {
		if err := s.addWouldDraw(ctx, result, cal.ID, date); err != nil {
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
func (s *Service) addWouldDraw(ctx context.Context, result *DayResult, calendarID CalendarID, date CalendarDate) error {
	mediaID, err := s.WouldDraw(ctx, calendarID, date)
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
func (s *Service) RandomAssignments(ctx context.Context, calendarID CalendarID) (map[CalendarDate]MediaID, error) {
	if s.repo == nil {
		return nil, ErrStoreUnavailable
	}

	cal, err := s.repo.Get(ctx, calendarID)
	if err != nil {
		return nil, fmt.Errorf("reading calendar %q: %w", calendarID, err)
	}

	pool, err := s.repo.Pool(ctx, cal.ID)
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

	// #nosec G404 -- the PCG is seeded from crypto/rand on every call
	// (see the rand.Read above); the shuffle itself needs no crypto
	// strength.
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
func (s *Service) contentKeyFor(ctx context.Context, calendarID CalendarID, date CalendarDate) string {
	cal, ok := s.addressedCalendar(ctx, calendarID)
	if !ok {
		return ""
	}

	if !dateInRange(cal, date) {
		return ""
	}

	resolution, err := s.repo.DayResolution(ctx, cal.ID, date)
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
func (s *Service) ContentKeyFor(ctx context.Context, calendarID CalendarID, date CalendarDate) string {
	return s.contentKeyFor(ctx, calendarID, date)
}

// contentKeyTransientFor mirrors contentKeyFor for a workbench
// preview: it answers the transient resolution's chosen media — the
// deterministic draw's item for an unassigned in-range date — so the
// preview clip's cache key reflects the content its frames carry
// without an assignment row existing. Empty when the date resolves to
// no content.
func (s *Service) contentKeyTransientFor(ctx context.Context, calendarID CalendarID, date CalendarDate) string {
	_, choice, err := s.resolveDay(ctx, calendarID, date)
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
func (s *Service) ContentKeyTransientFor(ctx context.Context, calendarID CalendarID, date CalendarDate) string {
	return s.contentKeyTransientFor(ctx, calendarID, date)
}

func (s *Service) contentFor(
	ctx context.Context,
	now time.Time,
	message string,
	mediaID MediaID,
) (*DayContent, error) {
	content := &DayContent{Title: ordinalDay(now), Message: message}

	if mediaID == "" {
		return content, nil
	}

	img, err := s.mediaImage(ctx, mediaID)
	if err != nil {
		return nil, err
	}

	content.Image = img

	return content, nil
}

// mediaImage decodes a library media item's stored original through the
// normalised board-canvas cache.
func (s *Service) mediaImage(ctx context.Context, mediaID MediaID) (image.Image, error) {
	if s.content == nil {
		return nil, errors.New("content store unavailable")
	}

	original, _, err := s.content.StoredPaths(ctx, mediaID)
	if err != nil {
		return nil, fmt.Errorf("media item %q: %w", mediaID, err)
	}

	return s.normalisedImage(original)
}
