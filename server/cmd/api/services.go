package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/api"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/audio"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/basemap"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/calendar"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/config"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hueapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/media"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/weather"
)

// serviceBundle groups the concrete services and containers that
// newServices constructs, so the caller receives a single value instead
// of a long return-value list. The api.Services container serves the
// router; the concrete alarm service, executor, and board service serve
// the scheduler and prewarmer; the board renderer serves the media
// handler.
type serviceBundle struct {
	api      *api.Services
	alarm    *alarmapp.Service
	executor *alarmapp.Executor
	board    *board.BoardService
	renderer *display.BoardRenderer
}

// newServices constructs and wires all services, then starts the
// lifecycle (network discovery, restoration, renderer/audio setup).
func newServices(
	ctx context.Context,
	cfg *config.Config,
	db *database.Database,
	timetable *bus.Timetable,
) (*serviceBundle, error) {
	var realtimeClient *bus.RealtimeClient
	if cfg.BusRealtimeAPIKey != "" {
		realtimeClient = bus.NewRealtimeClient(
			cfg.BusRealtimeURL,
			cfg.BusRealtimeAPIKey,
		)
	}

	boardTimeline, boardCatalog, err := board.OpenBoardTimeline(
		cfg.DataDir,
		cfg.BoardSchedule,
	)
	if err != nil {
		log.Printf("Board timeline config invalid, using built-in default: %v", err)

		boardTimeline = nil
		boardCatalog = nil
	}

	weatherClient, err := weather.NewWeatherService(cfg.WeatherLatitude, cfg.WeatherLongitude)
	if err != nil {
		log.Printf("Weather unavailable at startup: %v", err)
		weatherClient = nil
	}

	calendarSvc := calendar.NewServiceWithContent(
		cfg.DataDir,
		calendar.NewRepositoryPort(db.CalendarRepository),
		calendar.NewContentPort(db.MediaRepository),
	)

	// Convert a nil concrete timetable to a nil port interface so the
	// board service's nil checks work correctly.
	var timetablePort board.BoardTimetable
	if timetable != nil {
		timetablePort = timetable
	}

	boardSvc := board.NewBoardService(
		filepath.Join(cfg.DataDir, "boards"),
		timetablePort,
		bus.NewRealtimeService(realtimeClient),
		board.BoardTimelineConfig{
			Timeline:     boardTimeline,
			Catalog:      boardCatalog,
			TimelinePath: filepath.Join(cfg.DataDir, "board-timeline.yml"),
			Presets:      db.BoardPresetRepository,
		},
	)

	sonosSvc := sonosapp.NewSonosService(filepath.Join(cfg.DataDir, "sonos.json"))
	hueSvc := hueapp.NewHueService(cfg.HueAPIKey)
	kasaSvc := kasaapp.NewKasaService(&kasa.Client{})
	chromecastSvc := chromecastapp.NewChromecastService(filepath.Join(cfg.DataDir, "chromecast.json"))

	alarmSvc := alarmapp.NewService(
		db.AlarmRepository,
		alarmapp.NewBoardPresetStorePort(db.BoardPresetRepository),
		alarmapp.NewCalendarStorePort(db.CalendarRepository),
	)

	executor := alarmapp.NewExecutor(
		sonosSvc,
		hueSvc,
		kasaSvc,
		chromecastSvc,
	)

	// Cross-wire services using concrete types.
	boardSvc.SetCalendar(calendarSvc)
	chromecastSvc.SetBusStopNumber(cfg.BusStopNumber)
	boardSvc.SetBusStopNumber(cfg.BusStopNumber)
	chromecastSvc.SetFestiveLighting(hueSvc, calendarSvc.FestiveLightingFor)
	chromecastSvc.SetBoardProvider(boardSvc)

	// Lifecycle startup: audio manager, board renderer, media base URL,
	// and device service restore/connect/discover.
	audioManager := setupAudioManager(cfg)

	boardRenderer := setupBoardRenderer(cfg, boardSvc, weatherClient)

	mediaBaseURL := setupMediaBaseURL(cfg, boardSvc)

	restoreDevices(ctx, cfg, sonosSvc, hueSvc, kasaSvc, chromecastSvc)

	// Construct the API dependency container with port interfaces.
	services := &api.Services{
		Sonos:      sonosSvc,
		Hue:        hueSvc,
		Kasa:       kasaSvc,
		Chromecast: chromecastSvc,
		Board:      boardSvc,
		Calendar:   calendarSvc,
		Alarm:      alarmSvc,
		Audio:      audioManager,
		Executor:   executor,
	}

	if db.MediaRepository != nil {
		services.MediaService = media.NewService(media.NewRepositoryPort(db.MediaRepository))
	}

	if mediaBaseURL != "" {
		services.SetMediaBaseURL(mediaBaseURL)
	}

	return &serviceBundle{
		api:      services,
		alarm:    alarmSvc,
		executor: executor,
		board:    boardSvc,
		renderer: boardRenderer,
	}, nil
}

// restoreDevices runs each device service's startup lifecycle: restore
// persisted connections (Sonos, Chromecast), connect (Hue), and discover
// (Kasa). Each integration is conditional on its configuration; failures
// are logged and the service reports itself unavailable rather than
// preventing startup.
func restoreDevices(
	ctx context.Context,
	cfg *config.Config,
	sonosSvc *sonosapp.SonosService,
	hueSvc *hueapp.HueService,
	kasaSvc *kasaapp.KasaService,
	chromecastSvc *chromecastapp.ChromecastService,
) {
	if cfg.SonosEnabled {
		if err := sonosSvc.Restore(ctx); err != nil {
			log.Printf("Sonos unavailable at startup: %v", err)
		}
	} else {
		log.Println("Sonos integration disabled")
	}

	if cfg.HueAPIKey != "" {
		if err := hueSvc.Connect(ctx); err != nil {
			log.Printf("Hue unavailable at startup: %v", err)
		}
	} else {
		log.Println("Hue not configured: no API key provided")
	}

	// Kasa discovery is always attempted: legacy plugs need no
	// configuration or credentials. Failure marks the service unavailable
	// in the status endpoint (the connect endpoint rediscovers on demand)
	// and never exits.
	if err := kasaSvc.Discover(ctx); err != nil {
		log.Printf("Kasa unavailable at startup: %v", err)
	} else {
		log.Printf("Kasa: discovered %d plug(s) at startup", len(kasaSvc.Plugs()))
	}

	if cfg.ChromecastEnabled {
		if err := chromecastSvc.Restore(ctx); err != nil {
			log.Printf("Chromecast unavailable at startup: %v", err)
		}
	} else {
		log.Println("Chromecast integration disabled")
	}
}

func newBasemapProvider(cfg *config.Config) display.BasemapProvider {
	if cfg.MapboxToken == "" {
		log.Println("Bus map basemap disabled: no MAPBOX_TOKEN configured")

		return nil
	}

	return basemap.NewMapboxProvider(
		cfg.MapboxToken,
		filepath.Join(cfg.DataDir, "basemap"),
	)
}

// setupBoardRenderer creates the board renderer and wires it to the
// board service and its data sources. Returns nil when the renderer
// cannot be created (e.g. font loading fails); the board service then
// reports "renderer is not configured" on render attempts.
func setupBoardRenderer(
	cfg *config.Config,
	boardSvc *board.BoardService,
	weatherClient *weather.Client,
) *display.BoardRenderer {
	var forecastSource display.WeatherService
	if weatherClient != nil {
		forecastSource = weatherClient
	}

	renderer, err := display.NewBoardRenderer(forecastSource, newBasemapProvider(cfg))
	if err != nil {
		log.Printf("Board renderer unavailable at startup: %v", err)
		return nil
	}

	boardSvc.SetRenderer(renderer)
	renderer.SetCalendarSource(boardSvc.LiveCalendarView)
	renderer.SetBusSource(boardSvc.LiveBusView)
	renderer.SetPreviewCache(display.NewPreviewCache(display.PreviewCacheTTL, time.Now))

	return renderer
}

// setupAudioManager creates the audio manager for the media server.
// Returns nil when the audio device cannot be opened; the API then
// reports the audio service as unavailable.
func setupAudioManager(cfg *config.Config) *audio.AudioManager {
	mgr, err := audio.NewAudioManager(cfg.MediaPort)
	if err != nil {
		log.Printf("Audio manager unavailable at startup: %v", err)
		return nil
	}

	return mgr
}

// setupMediaBaseURL resolves the LAN IP and records the media server's
// base URL on the board service so cast sessions can fetch board frames.
// Returns the base URL, or empty when the local IP cannot be determined.
func setupMediaBaseURL(cfg *config.Config, boardSvc *board.BoardService) string {
	ip, err := audio.GetLocalIP()
	if err != nil {
		log.Printf("Board URL unavailable at startup: %v", err)
		return ""
	}

	mediaBaseURL := fmt.Sprintf("http://%s:%d", ip, cfg.MediaPort)
	boardSvc.SetBaseURL(mediaBaseURL)

	return mediaBaseURL
}
