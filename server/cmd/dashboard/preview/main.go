// Command preview renders an entire board session of PNG images
// straight to the data directory, one per minute, without contacting
// any Chromecast device. It exists solely for development testing:
// in normal operation boards are rendered and cast by the API
// server.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/basemap"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/config"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/weather"
)

func main() {
	minutes := flag.Int("minutes", 60, "number of minutes to render")
	stop := flag.String(
		"stop",
		"",
		"bus stop number (defaults to BUS_STOP_NUMBER)",
	)
	order := flag.String(
		"order",
		"",
		"board timeline to render: preset name or comma-separated view list",
	)
	video := flag.String(
		"video",
		"",
		"render a calendar video clip (calendar.reveal or calendar.countdown) "+
			"instead of the frame walk",
	)
	date := flag.String(
		"date",
		"",
		"render as if it were this date (YYYY-MM-DD); December dates exercise "+
			"the advent content",
	)
	flag.Parse()

	opts := previewOptions{
		minutes: *minutes,
		stop:    *stop,
		order:   *order,
		video:   *video,
		date:    *date,
	}

	if opts.minutes < 1 {
		log.Fatalf("-minutes must be at least 1")
	}

	if err := run(opts); err != nil {
		log.Fatalf("board preview failed: %v", err)
	}
}

// previewOptions carries the command-line flag values through the setup
// and render phases as a single value, avoiding long parameter lists.
type previewOptions struct {
	minutes int
	stop    string
	order   string
	video   string
	date    string
}

// previewSetup groups the constructed services and resolved configuration
// that the frame walk and video render modes share. Building them in one
// place keeps run focused on mode dispatch.
type previewSetup struct {
	cfg        *config.Config
	boardSvc   *board.BoardService
	timeline   *board.Timeline
	boardsRoot string
	stop       string
}

func run(opts previewOptions) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading configuration: %w", err)
	}

	ctx := context.Background()

	setup, err := setupPreview(ctx, cfg, opts)
	if err != nil {
		return err
	}

	if opts.video != "" {
		return renderVideoClip(ctx, setup, opts)
	}

	return walkFrames(ctx, setup, opts)
}

// setupPreview constructs the board service, calendar content, and
// renderer that both the frame walk and video render modes need.
// Failures in optional integrations (timetable, weather, calendar
// content, basemap) degrade gracefully; a renderer creation failure is
// fatal since nothing can render without it.
func setupPreview(
	ctx context.Context,
	cfg *config.Config,
	opts previewOptions,
) (*previewSetup, error) {
	stop := opts.stop
	if stop == "" {
		stop = cfg.BusStopNumber
	}

	timetable, err := loadTimetable(ctx, cfg.DataDir, stop)
	if err != nil {
		log.Printf("Bus timetable unavailable: %v", err)
	}

	timeline, catalog, err := loadPreviewTimeline(cfg, opts.order)
	if err != nil {
		return nil, err
	}

	if stop == "" {
		log.Printf("No bus stop configured; bus panels render empty")
	}

	boardsRoot := filepath.Join(cfg.DataDir, "boards")

	boardSvc := board.NewBoardService(
		boardsRoot,
		timetablePort(timetable),
		bus.NewRealtimeService(realtimeClient(cfg)),
		board.BoardTimelineConfig{
			Timeline:     timeline,
			Catalog:      catalog,
			TimelinePath: filepath.Join(cfg.DataDir, "board-timeline.yml"),
		},
	)

	boardSvc.SetCalendar(setupPreviewCalendar(ctx, cfg))

	renderer, err := setupPreviewRenderer(cfg)
	if err != nil {
		return nil, err
	}

	// The base URL is only used in the URLs that would be handed to a
	// Chromecast; nothing fetches it here.
	boardSvc.Configure(renderer, "http://preview.invalid/display/boards")

	if timeline == nil {
		timeline, _ = board.DefaultTimelineCatalog().Resolve("")
	}

	return &previewSetup{
		cfg:        cfg,
		boardSvc:   boardSvc,
		timeline:   timeline,
		boardsRoot: boardsRoot,
		stop:       stop,
	}, nil
}

// loadPreviewTimeline loads the board timeline configuration and
// resolves the -order flag against the catalog when one is provided.
func loadPreviewTimeline(
	cfg *config.Config,
	order string,
) (*board.Timeline, *board.TimelineCatalog, error) {
	timeline, catalog, err := board.OpenBoardTimeline(cfg.DataDir, cfg.BoardSchedule)
	if err != nil {
		log.Printf("Board timeline config invalid, using built-in default: %v", err)

		timeline, catalog = nil, nil
	}

	if order == "" {
		return timeline, catalog, nil
	}

	if catalog == nil {
		catalog = board.DefaultTimelineCatalog()
	}

	resolved, err := catalog.Resolve(order)
	if err != nil {
		return nil, nil, fmt.Errorf("resolving -order: %w", err)
	}

	return resolved, catalog, nil
}

// setupPreviewCalendar builds the calendar service with database-backed
// content when the database opens successfully, falling back to the
// filesystem-only service otherwise. Calendar content resolves from the
// calendar rows, so the preview opens the same database the API server
// runs against; without it the board falls back to its off-season
// calendar renders.
func setupPreviewCalendar(ctx context.Context, cfg *config.Config) *calendar.Service {
	db, err := database.New(ctx, cfg.DataDir)
	if err != nil {
		log.Printf("Calendar content unavailable: %v", err)
		return calendar.NewService(cfg.DataDir)
	}
	defer func() { _ = db.Close() }()

	return calendar.NewServiceWithContent(
		cfg.DataDir,
		calendar.NewRepositoryPort(db.CalendarRepository),
		calendar.NewContentPort(db.MediaRepository),
	)
}

// setupPreviewRenderer creates the board renderer with weather and
// basemap sources. A missing Mapbox token or weather service degrades
// gracefully; a renderer creation failure is returned as an error.
func setupPreviewRenderer(cfg *config.Config) (*display.BoardRenderer, error) {
	var basemapProvider display.BasemapProvider
	if cfg.MapboxToken != "" {
		basemapProvider = basemap.NewMapboxProvider(
			cfg.MapboxToken,
			filepath.Join(cfg.DataDir, "basemap"),
		)
	} else {
		log.Printf("No MAPBOX_TOKEN configured; map panels render without a basemap")
	}

	weatherClient, err := weather.NewWeatherService(cfg.WeatherLatitude, cfg.WeatherLongitude)
	if err != nil {
		log.Printf("Weather unavailable: %v", err)
		weatherClient = nil
	}

	renderer, err := display.NewBoardRenderer(weatherClient, basemapProvider)
	if err != nil {
		return nil, fmt.Errorf("creating board renderer: %w", err)
	}

	return renderer, nil
}

// walkFrames renders one PNG per timeline boundary across the requested
// minute window, writing frames into the session directory under
// boardsRoot.
func walkFrames(
	ctx context.Context,
	setup *previewSetup,
	opts previewOptions,
) error {
	start := sessionStart(opts.date)
	end := start.Add(time.Duration(opts.minutes) * time.Minute)

	fmt.Printf("Rendering %d minutes to %s\n", opts.minutes, setup.boardsRoot)

	renderAt := start
	for renderAt.Before(end) {
		slot := setup.timeline.At(start, renderAt)

		_, err := setup.boardSvc.BoardURL(ctx, start, renderAt, setup.stop)
		if err != nil {
			log.Printf("Rendering frame at %s failed: %v", renderAt.Format("15:04:05"), err)
		} else {
			fmt.Printf(
				"  frame-%d.png  %s  panel=%s  step=%d  tick=%d\n",
				renderAt.Unix(),
				renderAt.Format("15:04:05"),
				slot.Panel,
				slot.Step,
				slot.Tick,
			)
		}

		renderAt = setup.timeline.NextBoundary(start, renderAt)
	}

	session := start.Format("20060102T1504")

	fmt.Printf("Session written to %s\n", filepath.Join(setup.boardsRoot, session))
	fmt.Println("No Chromecast devices were contacted.")

	return nil
}

func sessionStart(date string) time.Time {
	if date == "" {
		return time.Now().Truncate(time.Minute)
	}

	parsed, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		log.Fatalf("-date must be YYYY-MM-DD")
	}

	return parsed.Add(7 * time.Hour).Truncate(time.Minute)
}

func renderVideoClip(
	ctx context.Context,
	setup *previewSetup,
	opts previewOptions,
) error {
	panel, err := display.ParsePanel(opts.video)
	if err != nil {
		return fmt.Errorf("-video: %w", err)
	}

	at := sessionStart(opts.date)
	if opts.date == "" {
		at = time.Now().Truncate(time.Minute)
	}

	url, err := setup.boardSvc.RenderPreviewVideo(ctx, "", panel, at)
	if err != nil {
		return fmt.Errorf("rendering %s: %w", opts.video, err)
	}

	key := strings.TrimSuffix(path.Base(url), ".mp4")
	target := filepath.Join(setup.cfg.DataDir, "boards", "videos", key+".mp4")

	fmt.Printf("Clip rendered: %s\n", target)
	fmt.Println("No Chromecast devices were contacted.")

	return nil
}

func loadTimetable(
	ctx context.Context,
	dataDir string,
	focusStopNumber string,
) (*bus.Timetable, error) {
	datasetPath, err := bus.NewDatasetManager(
		filepath.Join(dataDir, "bus"),
	).Ensure(ctx)
	if err != nil && datasetPath == "" {
		return nil, fmt.Errorf("ensuring bus dataset: %w", err)
	}

	if err != nil {
		log.Printf("Bus timetable refresh failed; using cached dataset: %v", err)
	}

	location, err := time.LoadLocation("Europe/Dublin")
	if err != nil {
		return nil, fmt.Errorf("loading Dublin timezone: %w", err)
	}

	timetable, err := bus.OpenTimetable(
		string(datasetPath),
		filepath.Join(dataDir, "bus", "timetable.cache"),
		location,
		bus.StopNumber(focusStopNumber),
	)
	if err != nil {
		return nil, fmt.Errorf("loading bus timetable: %w", err)
	}

	return timetable, nil
}

func realtimeClient(cfg *config.Config) *bus.RealtimeClient {
	if cfg.BusRealtimeAPIKey == "" {
		return nil
	}

	return bus.NewRealtimeClient(bus.RealtimeConfig{
		URL:    cfg.BusRealtimeURL,
		APIKey: cfg.BusRealtimeAPIKey,
	})
}

// timetablePort converts a nil *bus.Timetable to a nil BoardTimetable
// interface. A typed nil pointer stored in an interface is non-nil, which
// would defeat the board service's nil checks.
func timetablePort(timetable *bus.Timetable) board.BoardTimetable {
	if timetable == nil {
		return nil
	}

	return timetable
}
