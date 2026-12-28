package board

import (
	"context"
	"fmt"
	"log"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
)

const (
	boardDeparturesShown       = 5
	boardScheduleDefault       = "weather:5,bus:15"
	boardMapWindowMinutes      = 15
	boardProgressWindowMinutes = 25
)

type BoardSegment struct {
	Panel   display.Panel
	Minutes int
}

type BoardSchedule []BoardSegment

func ParseBoardSchedule(spec string) (BoardSchedule, error) {
	if strings.TrimSpace(spec) == "" {
		spec = boardScheduleDefault
	}

	var schedule BoardSchedule

	for _, entry := range splitScheduleEntries(spec) {
		segments, err := parseScheduleEntry(entry)
		if err != nil {
			return nil, err
		}

		schedule = append(schedule, segments...)
	}

	return schedule, nil
}

func splitScheduleEntries(spec string) []string {
	var entries []string

	depth := 0
	start := 0

	for i, r := range spec {
		switch r {
		case '{':
			depth++
		case '}':
			depth--
		case ',':
			if depth == 0 {
				entries = append(entries, spec[start:i])
				start = i + 1
			}
		}
	}

	if depth != 0 {
		return []string{spec}
	}

	return append(entries, spec[start:])
}

func parseScheduleEntry(entry string) ([]BoardSegment, error) {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		return nil, fmt.Errorf("invalid board schedule entry %q", entry)
	}

	if strings.Contains(entry, "{") {
		return parseViewGroupEntry(entry)
	}

	name, minutesValue, found := strings.Cut(entry, ":")
	if !found {
		return nil, fmt.Errorf("invalid board schedule entry %q", entry)
	}

	panel, err := parsePanelName(name)
	if err != nil {
		return nil, err
	}

	minutes, err := parsePositiveMinutes(minutesValue)
	if err != nil {
		return nil, err
	}

	return []BoardSegment{{Panel: panel, Minutes: minutes}}, nil
}

// panelAliases maps every accepted panel name (lower-case, trimmed) to
// its panel. An empty name means weather. It mirrors the name mappings
// the display package's ParsePanel accepts so existing BOARD_SCHEDULE
// values keep working.
var panelAliases = map[string]display.Panel{
	"":                   display.PanelWeather,
	"weather":            display.PanelWeather,
	"bus":                display.PanelBus,
	"buses":              display.PanelBus,
	"schedule":           display.PanelBus,
	"map":                display.PanelBusMap,
	"bus-map":            display.PanelBusMap,
	"position":           display.PanelBusMap,
	"progress":           display.PanelBusProgress,
	"track":              display.PanelBusProgress,
	"calendar":           display.PanelCalendarGrid,
	"grid":               display.PanelCalendarGrid,
	"calendar.grid":      display.PanelCalendarGrid,
	"calendar.countdown": display.PanelCalendarCountdown,
	"countdown":          display.PanelCalendarCountdown,
	"calendar.reveal":    display.PanelCalendarReveal,
	"reveal":             display.PanelCalendarReveal,
	"calendar.content":   display.PanelCalendarContent,
	"content":            display.PanelCalendarContent,
}

// parsePanelName resolves a legacy schedule entry's view name to a
// panel. It lives in the board package so the application layer owns
// its parsing logic rather than depending on the display
// infrastructure package.
func parsePanelName(value string) (display.Panel, error) {
	panel, ok := panelAliases[strings.ToLower(strings.TrimSpace(value))]
	if !ok {
		return display.PanelWeather, fmt.Errorf("unknown board panel %q", value)
	}

	return panel, nil
}

var boardGroupViews = map[string]func(name string) (display.Panel, error){
	"bus":      ParseBusView,
	"calendar": ParseCalendarView,
}

func ParseCalendarView(name string) (display.Panel, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "grid":
		return display.PanelCalendarGrid, nil
	case "countdown":
		return display.PanelCalendarCountdown, nil
	case "reveal":
		return display.PanelCalendarReveal, nil
	case "content":
		return display.PanelCalendarContent, nil
	default:
		return display.PanelWeather, fmt.Errorf("unknown calendar board view %q", name)
	}
}

func parseViewGroupEntry(entry string) ([]BoardSegment, error) {
	open := strings.Index(entry, "{")
	if open < 0 || !strings.HasSuffix(entry, "}") {
		return nil, fmt.Errorf("invalid board schedule entry %q", entry)
	}

	parse, err := parseViewGroupHeader(entry[:open], entry)
	if err != nil {
		return nil, err
	}

	views := strings.TrimSuffix(entry[open+1:], "}")
	var segments []BoardSegment

	for _, view := range splitScheduleEntries(views) {
		seg, err := parseViewGroupView(entry, view, parse)
		if err != nil {
			return nil, err
		}

		segments = append(segments, seg)
	}

	if len(segments) == 0 {
		return nil, fmt.Errorf("empty board view group %q", entry)
	}

	return segments, nil
}

func parseViewGroupHeader(prefix, fullEntry string) (func(string) (display.Panel, error), error) {
	name, remainder, found := strings.Cut(prefix, ":")
	if !found || strings.TrimSpace(remainder) != "" {
		return nil, fmt.Errorf("invalid board schedule entry %q", fullEntry)
	}

	name = strings.TrimSpace(name)
	parse, ok := boardGroupViews[name]
	if !ok {
		return nil, fmt.Errorf(
			"unknown board view group %q (supported: bus, calendar)",
			name,
		)
	}

	return parse, nil
}

func parseViewGroupView(
	entry, view string,
	parse func(string) (display.Panel, error),
) (BoardSegment, error) {
	viewName, minutesValue, found := strings.Cut(view, ":")
	if !found {
		return BoardSegment{}, fmt.Errorf("invalid board schedule entry %q", entry)
	}

	panel, err := parse(viewName)
	if err != nil {
		return BoardSegment{}, err
	}

	minutes, err := parsePositiveMinutes(minutesValue)
	if err != nil {
		return BoardSegment{}, err
	}

	return BoardSegment{
		Panel:   panel,
		Minutes: minutes,
	}, nil
}

func parsePositiveMinutes(raw string) (int, error) {
	minutes, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || minutes < 1 {
		return 0, fmt.Errorf("invalid board schedule duration %q", raw)
	}

	return minutes, nil
}

func ParseBusView(name string) (display.Panel, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "schedule", "timetable":
		return display.PanelBus, nil
	case "map", "position":
		return display.PanelBusMap, nil
	case "progress", "track":
		return display.PanelBusProgress, nil
	default:
		return display.PanelWeather, fmt.Errorf("unknown bus board view %q", name)
	}
}

func (s BoardSchedule) PanelAt(minute int) display.Panel {
	if len(s) == 0 {
		return display.PanelWeather
	}

	total := 0
	for _, segment := range s {
		total += segment.Minutes
	}

	if total > 0 {
		minute %= total
	}

	for _, segment := range s {
		if minute < segment.Minutes {
			return segment.Panel
		}

		minute -= segment.Minutes
	}

	return s[len(s)-1].Panel
}

type BoardService struct {
	mu sync.Mutex

	renderer   BoardRenderer
	boardsRoot string
	baseURL    string
	// previewBaseURL is the media server's base URL without a path
	// suffix; preview URLs for the single-panel render endpoint are
	// built from it.
	previewBaseURL string
	calendar       BoardCalendarView
	video          *videoStore

	timetable    BoardTimetable
	realtime     BoardRealtime
	stopNumber   string
	timeline     *Timeline
	catalog      *TimelineCatalog
	timelinePath string
	presets      BoardPresetStore
}

type BoardProvider interface {
	ResolveTimeline(order string) (*Timeline, error)
	ResolveTimelineForCast(order, intro string, introDuration *time.Duration) (*Timeline, error)
	ResolvePresetTimelineForCast(preset, intro string, introDuration *time.Duration) (*Timeline, error)
	BoardURLForTimeline(context.Context, BoardRenderRequest, string) (string, error)
	BoardVideoURLForTimeline(context.Context, BoardRenderRequest) (string, error)
	PrewarmVideoForTimeline(context.Context, BoardRenderRequest) error
}

type BoardTimelineConfig struct {
	Timeline     *Timeline
	Catalog      *TimelineCatalog
	TimelinePath string
	Presets      BoardPresetStore
}

// boardIntroDuration converts an alarm's stored intro duration (whole
// seconds, nullable) to the duration form the timeline resolution takes.
func boardIntroDuration(settings alarm.ChromecastSettings) *time.Duration {
	if settings.BoardIntroDuration == nil {
		return nil
	}

	seconds := time.Duration(*settings.BoardIntroDuration) * time.Second

	return &seconds
}

func NewBoardService(
	boardsRoot string,
	timetable BoardTimetable,
	realtime BoardRealtime,
	cfg BoardTimelineConfig,
) *BoardService {
	timeline := cfg.Timeline
	if timeline == nil {
		timeline, _ = DefaultTimelineCatalog().Resolve("")
	}

	return &BoardService{
		boardsRoot:   boardsRoot,
		timetable:    timetable,
		realtime:     realtime,
		timeline:     timeline,
		catalog:      cfg.Catalog,
		timelinePath: cfg.TimelinePath,
		presets:      cfg.Presets,
		video:        newVideoStore(),
	}
}

func (b *BoardService) ResolveTimeline(order string) (*Timeline, error) {
	b.mu.Lock()
	catalog := b.catalog
	timeline := b.timeline
	b.mu.Unlock()

	if strings.TrimSpace(order) == "" || catalog == nil {
		return timeline, nil
	}

	return catalog.Resolve(order)
}

func (b *BoardService) ResolveTimelineForCast(
	order, intro string,
	introDuration *time.Duration,
) (*Timeline, error) {
	b.mu.Lock()
	catalog := b.catalog
	timeline := b.timeline
	b.mu.Unlock()

	order = strings.TrimSpace(order)
	intro = strings.TrimSpace(intro)

	if catalog == nil {
		if order == "" && intro == "" {
			return timeline, nil
		}

		catalog = DefaultTimelineCatalog()
	}

	return catalog.ResolveForCast(order, intro, introDuration)
}

// ResolvePresetTimelineForCast resolves an alarm's stored preset
// reference: the preset's composition is read from the board_presets
// table and parsed as a timeline expression, so the cast follows the
// preset the reference names without name-matching an order expression.
// The intro keeps its expression semantics, including preset name
// matching, and an optional intro duration rescales the resolved intro
// steps so the intro totals it.
func (b *BoardService) ResolvePresetTimelineForCast(
	preset, intro string,
	introDuration *time.Duration,
) (*Timeline, error) {
	b.mu.Lock()
	catalog := b.catalog
	store := b.presets
	b.mu.Unlock()

	entries, err := loadPresetEntries(store, preset)
	if err != nil {
		return nil, err
	}

	if catalog == nil {
		catalog = DefaultTimelineCatalog()
	}

	return catalog.buildForCast(entries, intro, introDuration)
}

// loadPresetEntries resolves a preset reference to its composition
// entries: the name is normalized, the row read from the store, and the
// stored composition parsed.
func loadPresetEntries(store BoardPresetStore, preset string) ([]viewEntry, error) {
	normalizedName, err := normalizePresetName(strings.TrimSpace(preset))
	if err != nil {
		return nil, err
	}

	if store == nil {
		return nil, fmt.Errorf("board preset store is not configured")
	}

	row, err := store.Get(normalizedName)
	if err != nil {
		return nil, err
	}

	entries, err := entriesFromStrings(strings.Split(row.Composition, ","))
	if err != nil {
		return nil, fmt.Errorf("preset %q: parsing composition: %w", row.Name, err)
	}

	return entries, nil
}

func (b *BoardService) SetRenderer(renderer BoardRenderer) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.renderer = renderer
}

func (b *BoardService) SetCalendar(calendar BoardCalendarView) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.calendar = calendar
}

func (b *BoardService) Configure(renderer BoardRenderer, baseURL string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.renderer = renderer
	b.baseURL = baseURL
}

// SetBaseURL records the media server's base URL (no path suffix) and
// derives both the board-render URL base and the single-panel render
// preview base from it.
func (b *BoardService) SetBaseURL(mediaBaseURL string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.baseURL = mediaBaseURL + "/display/boards"
	b.previewBaseURL = mediaBaseURL
}

// Renderer returns the board renderer, or nil when none is configured.
// The transport layer uses this to construct the display handler.
func (b *BoardService) Renderer() BoardRenderer {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.renderer
}

// BoardsRoot returns the root directory for stored board files. The
// transport layer uses this to construct the display handler.
func (b *BoardService) BoardsRoot() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.boardsRoot
}

func (b *BoardService) BoardURL(
	ctx context.Context,
	sessionStart time.Time,
	renderTime time.Time,
	stopNumber string,
) (string, error) {
	return b.BoardURLForTimeline(ctx, BoardRenderRequest{
		SessionStart: sessionStart,
		RenderTime:   renderTime,
		Timeline:     nil,
	}, stopNumber)
}

type boardRenderState struct {
	renderer   BoardRenderer
	baseURL    string
	boardsRoot string
	timeline   *Timeline
}

type BoardRenderRequest struct {
	SessionStart time.Time
	RenderTime   time.Time
	Timeline     *Timeline
	// CalendarID addresses the calendar the board renders; an empty
	// reference renders the calendar panels' no-content state.
	CalendarID string
	// Preview marks a workbench render: the day content resolves
	// transiently (no assignment is recorded) and the clip is keyed
	// into the preview namespace, so an alarm cast never reuses it.
	Preview bool
}

func (b *BoardService) BoardURLForTimeline(
	ctx context.Context,
	req BoardRenderRequest,
	stopNumber string,
) (string, error) {
	state, err := b.loadRenderState(req.Timeline)
	if err != nil {
		return "", err
	}

	renderTime := req.RenderTime.Truncate(time.Second)
	sessionStart := req.SessionStart.Truncate(time.Minute)

	if err := ctx.Err(); err != nil {
		return "", err
	}

	if renderTime.Before(sessionStart) {
		return "", fmt.Errorf("render time is before board session start")
	}

	view, err := b.buildBoardView(ctx, BoardRenderRequest{
		SessionStart: sessionStart,
		RenderTime:   renderTime,
		Timeline:     state.timeline,
		CalendarID:   req.CalendarID,
	}, stopNumber)
	if err != nil {
		return "", err
	}

	image, err := state.renderer.RenderBoard(ctx, renderTime, view)
	if err != nil {
		return "", fmt.Errorf("rendering board: %w", err)
	}

	session := sessionStart.Format("20060102T1504")
	sessionDir := filepath.Join(state.boardsRoot, session)
	name := fmt.Sprintf("frame-%d.png", renderTime.Unix())

	if err := saveBoardImage(sessionDir, name, image); err != nil {
		return "", err
	}

	pruneOldSessions(state.boardsRoot)

	return fmt.Sprintf("%s/%s/%s", state.baseURL, session, name), nil
}

func (b *BoardService) loadRenderState(timeline *Timeline) (boardRenderState, error) {
	b.mu.Lock()
	state := boardRenderState{
		renderer:   b.renderer,
		baseURL:    b.baseURL,
		boardsRoot: b.boardsRoot,
		timeline:   timeline,
	}
	if state.timeline == nil {
		state.timeline = b.timeline
	}
	b.mu.Unlock()

	if state.renderer == nil {
		return boardRenderState{}, fmt.Errorf("board renderer is not configured")
	}

	if state.baseURL == "" {
		return boardRenderState{}, fmt.Errorf("board URL is not configured")
	}

	return state, nil
}

func (b *BoardService) loadTimelineState(timeline *Timeline) (boardRenderState, error) {
	b.mu.Lock()
	state := boardRenderState{
		boardsRoot: b.boardsRoot,
		baseURL:    b.baseURL,
		timeline:   timeline,
	}
	if state.timeline == nil {
		state.timeline = b.timeline
	}
	b.mu.Unlock()

	if state.timeline == nil {
		return boardRenderState{}, fmt.Errorf("board timeline is not configured")
	}

	return state, nil
}

func (b *BoardService) buildBoardView(
	ctx context.Context,
	req BoardRenderRequest,
	stopNumber string,
) (display.BoardView, error) {
	slot := req.Timeline.At(req.SessionStart, req.RenderTime)

	view := display.BoardView{Panel: slot.Panel}

	switch slot.Panel {
	case display.PanelBus, display.PanelBusMap, display.PanelBusProgress:
		if err := b.populateBusView(ctx, &view, req, stopNumber); err != nil {
			return display.BoardView{}, err
		}
	case display.PanelCalendarCountdown, display.PanelCalendarGrid,
		display.PanelCalendarReveal, display.PanelCalendarContent:
		b.populateCalendarView(ctx, &view, req)
	}

	return view, nil
}

// populateBusView fills the bus panels of a board view: departures,
// map, and progress.
func (b *BoardService) populateBusView(
	ctx context.Context,
	view *display.BoardView,
	req BoardRenderRequest,
	stopNumber string,
) error {
	slot := req.Timeline.At(req.SessionStart, req.RenderTime)

	switch view.Panel {
	case display.PanelBus:
		departures, err := b.loadBusDepartures(ctx, stopNumber, req.RenderTime)
		if err != nil {
			return fmt.Errorf("loading bus departures: %w", err)
		}
		view.Departures = departures
	case display.PanelBusMap:
		mapBoard, err := b.loadBusMap(stopNumber, req.RenderTime)
		if err != nil {
			return fmt.Errorf("loading bus map: %w", err)
		}
		view.Map = mapBoard
	case display.PanelBusProgress:
		progress, err := b.loadBusProgress(stopNumber, req.RenderTime, slot.Tick)
		if err != nil {
			return fmt.Errorf("loading bus progress: %w", err)
		}
		view.Progress = progress
	}

	return nil
}

// populateCalendarView fills the calendar panels of a board view when
// a calendar source is configured; without one the panels keep their
// zero value.
func (b *BoardService) populateCalendarView(
	ctx context.Context,
	view *display.BoardView,
	req BoardRenderRequest,
) {
	if b.calendar == nil {
		return
	}

	slot := req.Timeline.At(req.SessionStart, req.RenderTime)

	switch view.Panel {
	case display.PanelCalendarCountdown:
		remaining := req.Timeline.StepRemaining(req.SessionStart, req.RenderTime, slot)
		view.Calendar = b.calendar.CountdownView(req.CalendarID, req.RenderTime, remaining)
	case display.PanelCalendarGrid:
		view.Calendar = b.calendar.GridView(req.CalendarID, req.RenderTime)
	case display.PanelCalendarReveal:
		stage := min(
			int(req.Timeline.StepElapsed(req.SessionStart, req.RenderTime, slot)/degradedVideoRefresh),
			calendarRevealStages-1,
		)
		view.Calendar = b.calendar.RevealView(ctx, req.CalendarID, req.RenderTime, stage)
	case display.PanelCalendarContent:
		view.Calendar = b.calendar.ContentView(ctx, req.CalendarID, req.RenderTime)
	}
}

const calendarRevealStages = 4

func (b *BoardService) approachingTrips(
	stopNumber string,
	renderTime time.Time,
	windowMinutes int,
) ([]bus.MapTrip, error) {
	if b.timetable == nil || stopNumber == "" {
		return nil, fmt.Errorf("bus timetable is not configured")
	}

	return b.timetable.MapTrips(
		stopNumber,
		renderTime,
		windowMinutes,
		b.realtime.Updates(),
	)
}

func (b *BoardService) loadBusProgress(
	stopNumber string,
	renderTime time.Time,
	tick int,
) (*display.BusProgress, error) {
	trips, err := b.approachingTrips(
		stopNumber,
		renderTime,
		boardProgressWindowMinutes,
	)
	if err != nil {
		return nil, err
	}

	if len(trips) == 0 {
		return &display.BusProgress{StopNumber: stopNumber}, nil
	}

	trip := trips[tick%len(trips)]

	return &display.BusProgress{
		Route:            trip.Route,
		Destination:      trip.Destination,
		StopNumber:       stopNumber,
		ProgressFraction: trip.ProgressFraction,
		PreviousFraction: trip.PreviousFraction,
		StopFractions:    trip.StopFractions,
		StopsRemaining:   trip.StopsRemaining,
		ExpectedArrival:  trip.Arrival,
		ScheduledArrival: trip.ScheduledArrival,
		IsRealtime:       trip.IsRealtime,
	}, nil
}

func (b *BoardService) loadBusMap(
	stopNumber string,
	renderTime time.Time,
) (*display.MapBoard, error) {
	if b.timetable == nil || stopNumber == "" {
		return nil, fmt.Errorf("bus timetable is not configured")
	}

	position, err := b.timetable.StopPosition(stopNumber)
	if err != nil {
		return nil, err
	}

	trips, err := b.approachingTrips(
		stopNumber,
		renderTime,
		boardMapWindowMinutes,
	)
	if err != nil {
		return nil, err
	}

	mapBoard := &display.MapBoard{
		StopNumber: stopNumber,
		StopPosition: display.MapPoint{
			Lat: position.Lat,
			Lon: position.Lon,
		},
		Trips: make([]display.MapTrip, 0, len(trips)),
	}

	for _, trip := range trips {
		mapBoard.Trips = append(mapBoard.Trips, display.MapTrip{
			Route:            trip.Route,
			Destination:      trip.Destination,
			ShapeID:          trip.ShapeID,
			Position:         display.MapPoint{Lat: trip.Lat, Lon: trip.Lon},
			Previous:         display.MapPoint{Lat: trip.PrevLat, Lon: trip.PrevLon},
			MinutesToStop:    trip.MinutesToStop,
			IsRealtime:       trip.IsRealtime,
			Arrival:          trip.Arrival,
			ScheduledArrival: trip.ScheduledArrival,
			Polyline:         mapCoordinates(trip.Polyline),
			Stops:            mapCoordinates(trip.Stops),
		})
	}

	return mapBoard, nil
}

func mapCoordinates(coords []bus.MapCoordinate) []display.MapPoint {
	points := make([]display.MapPoint, len(coords))
	for i, coord := range coords {
		points[i] = display.MapPoint{Lat: coord.Lat, Lon: coord.Lon}
	}

	return points
}

// SetBusStopNumber records the configured bus stop the live preview
// render loads its panels' data for.
func (b *BoardService) SetBusStopNumber(stopNumber string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.stopNumber = stopNumber
}

// LiveBusView loads one bus panel's payload for the media server's live
// board endpoint, through the same loaders the cast path uses, with the
// configured bus stop, so bus previews show what the board renders. With
// no stop configured — or a load failure — the panel's payload stays zero
// and it renders its no-data state instead of the request failing.
func (b *BoardService) LiveBusView(
	ctx context.Context,
	now time.Time,
	panel display.Panel,
) ([]display.BusDeparture, *display.MapBoard, *display.BusProgress) {
	b.mu.Lock()
	stopNumber := b.stopNumber
	b.mu.Unlock()

	switch panel {
	case display.PanelBus:
		departures, err := b.loadBusDepartures(ctx, stopNumber, now)
		if err != nil {
			log.Printf("Bus departures preview load failed: %v", err)
			return nil, nil, nil
		}

		return departures, nil, nil
	case display.PanelBusMap:
		mapBoard, err := b.loadBusMap(stopNumber, now)
		if err != nil {
			log.Printf("Bus map preview load failed: %v", err)
			return nil, nil, nil
		}

		return nil, mapBoard, nil
	case display.PanelBusProgress:
		progress, err := b.loadBusProgress(stopNumber, now, 0)
		if err != nil {
			log.Printf("Bus progress preview load failed: %v", err)
			return nil, nil, nil
		}

		return nil, nil, progress
	default:
		return nil, nil, nil
	}
}

func (b *BoardService) loadBusDepartures(
	ctx context.Context,
	stopNumber string,
	now time.Time,
) ([]display.BusDeparture, error) {
	if b.timetable == nil || stopNumber == "" {
		return nil, nil
	}

	if b.realtime != nil {
		if err := b.realtime.Refresh(ctx, stopNumber); err != nil {
			log.Printf("Bus realtime refresh for stop %s failed: %v", stopNumber, err)
		}
	}

	scheduled, err := b.timetable.GetDepartures(stopNumber, now, boardDeparturesShown)
	if err != nil {
		return nil, err
	}

	enriched := b.realtime.Enrich(scheduled)

	departures := make([]display.BusDeparture, 0, len(enriched))
	for _, departure := range enriched {
		departures = append(departures, display.BusDeparture{
			Route:         departure.Route,
			Destination:   departure.Destination,
			ScheduledTime: departure.ScheduledTime,
			ExpectedTime:  departure.ExpectedTime,
			MinutesAway:   minutesAway(departure.ExpectedTime, now),
			IsRealtime:    departure.IsRealtime,
		})
	}

	return departures, nil
}

func minutesAway(at time.Time, now time.Time) int {
	remaining := at.Sub(now)
	if remaining <= 0 {
		return 0
	}

	return int(math.Ceil(remaining.Minutes()))
}
