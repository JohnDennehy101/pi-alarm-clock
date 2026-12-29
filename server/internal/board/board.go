package board

import (
	"context"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
)

const (
	boardDeparturesShown       = 5
	boardScheduleDefault       = "weather:5,bus:15"
	boardMapWindowMinutes      = 15
	boardProgressWindowMinutes = 25
)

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
	ResolvePresetTimelineForCast(ctx context.Context, preset, intro string, introDuration *time.Duration) (*Timeline, error)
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
