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

	if *minutes < 1 {
		log.Fatalf("-minutes must be at least 1")
	}

	if err := run(*minutes, *stop, *order, *video, *date); err != nil {
		log.Fatalf("board preview failed: %v", err)
	}
}

func run(minutes int, stop string, order string, video string, date string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading configuration: %w", err)
	}

	if stop == "" {
		stop = cfg.BusStopNumber
	}

	ctx := context.Background()

	timetable, err := loadTimetable(ctx, cfg.DataDir, stop)
	if err != nil {
		log.Printf("Bus timetable unavailable: %v", err)
	}

	timeline, catalog, err := board.OpenBoardTimeline(cfg.DataDir, cfg.BoardSchedule)
	if err != nil {
		log.Printf("Board timeline config invalid, using built-in default: %v", err)

		timeline, catalog = nil, nil
	}

	if order != "" {
		if catalog == nil {
			catalog = board.DefaultTimelineCatalog()
		}

		resolved, err := catalog.Resolve(order)
		if err != nil {
			return fmt.Errorf("resolving -order: %w", err)
		}

		timeline = resolved
	}

	if stop == "" {
		log.Printf("No bus stop configured; bus panels render empty")
	}

	boardsRoot := filepath.Join(cfg.DataDir, "boards")

	// Convert a nil concrete timetable to a nil port interface so the
	// board service's nil checks work correctly.
	var timetablePort board.BoardTimetable
	if timetable != nil {
		timetablePort = timetable
	}

	boardSvc := board.NewBoardService(
		boardsRoot,
		timetablePort,
		bus.NewRealtimeService(realtimeClient(cfg)),
		board.BoardTimelineConfig{
			Timeline:     timeline,
			Catalog:      catalog,
			TimelinePath: filepath.Join(cfg.DataDir, "board-timeline.yml"),
		},
	)

	// Calendar content resolves from the calendar rows, so the preview
	// opens the same database the API server runs against; without it the
	// board falls back to its off-season calendar renders.
	calendarSvc := calendar.NewService(cfg.DataDir)

	if db, err := database.New(ctx, cfg.DataDir); err != nil {
		log.Printf("Calendar content unavailable: %v", err)
	} else {
		defer db.Close()

		calendarSvc = calendar.NewServiceWithContent(
			cfg.DataDir,
			calendar.NewRepositoryPort(db.CalendarRepository),
			calendar.NewContentPort(db.MediaRepository),
		)
	}

	boardSvc.SetCalendar(calendarSvc)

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

	renderer, err := display.NewBoardRenderer(
		weatherClient,
		basemapProvider,
	)
	if err != nil {
		return fmt.Errorf("creating board renderer: %w", err)
	}

	// The base URL is only used in the URLs that would be handed to a
	// Chromecast; nothing fetches it here.
	boardSvc.Configure(renderer, "http://preview.invalid/display/boards")

	if timeline == nil {
		timeline, _ = board.DefaultTimelineCatalog().Resolve("")
	}

	if video != "" {
		return renderVideoClip(ctx, boardSvc, cfg.DataDir, video, date)
	}

	start := sessionStart(date)
	end := start.Add(time.Duration(minutes) * time.Minute)

	fmt.Printf("Rendering %d minutes to %s\n", minutes, boardsRoot)

	renderAt := start
	for renderAt.Before(end) {
		slot := timeline.At(start, renderAt)

		_, err := boardSvc.BoardURL(ctx, start, renderAt, stop)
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

		renderAt = timeline.NextBoundary(start, renderAt)
	}

	session := start.Format("20060102T1504")

	fmt.Printf("Session written to %s\n", filepath.Join(boardsRoot, session))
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
	boardSvc *board.BoardService,
	dataDir string,
	video string,
	date string,
) error {
	panel, err := display.ParsePanel(video)
	if err != nil {
		return fmt.Errorf("-video: %w", err)
	}

	at := sessionStart(date)
	if date == "" {
		at = time.Now().Truncate(time.Minute)
	}

	url, err := boardSvc.RenderPreviewVideo(ctx, "", panel, at)
	if err != nil {
		return fmt.Errorf("rendering %s: %w", video, err)
	}

	key := strings.TrimSuffix(path.Base(url), ".mp4")
	target := filepath.Join(dataDir, "boards", "videos", key+".mp4")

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
		datasetPath,
		filepath.Join(dataDir, "bus", "timetable.cache"),
		location,
		focusStopNumber,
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

	return bus.NewRealtimeClient(cfg.BusRealtimeURL, cfg.BusRealtimeAPIKey)
}
