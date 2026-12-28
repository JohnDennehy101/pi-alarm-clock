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

// deviceServices groups the four device integration services that are
// constructed, cross-wired, restored, and injected into the API
// container together. Grouping them avoids passing four separate
// parameters through every function that touches them.
type deviceServices struct {
	sonos      *sonosapp.SonosService
	hue        *hueapp.HueService
	kasa       *kasaapp.KasaService
	chromecast *chromecastapp.ChromecastService
}

func newDeviceServices(cfg *config.Config) deviceServices {
	return deviceServices{
		sonos:      sonosapp.NewSonosService(filepath.Join(cfg.DataDir, "sonos.json")),
		hue:        hueapp.NewHueService(cfg.HueAPIKey),
		kasa:       kasaapp.NewKasaService(&kasa.Client{}),
		chromecast: chromecastapp.NewChromecastService(filepath.Join(cfg.DataDir, "chromecast.json")),
	}
}

// executor builds the alarm firing executor over the device services.
func (d deviceServices) executor() *alarmapp.Executor {
	return alarmapp.NewExecutor(d.sonos, d.hue, d.kasa, d.chromecast)
}

// restore runs each device service's startup lifecycle: restore
// persisted connections (Sonos, Chromecast), connect (Hue), and discover
// (Kasa). Each integration is conditional on its configuration; failures
// are logged and the service reports itself unavailable rather than
// preventing startup.
func (d deviceServices) restore(ctx context.Context, cfg *config.Config) {
	if cfg.SonosEnabled {
		if err := d.sonos.Restore(ctx); err != nil {
			log.Printf("Sonos unavailable at startup: %v", err)
		}
	} else {
		log.Println("Sonos integration disabled")
	}

	if cfg.HueAPIKey != "" {
		if err := d.hue.Connect(ctx); err != nil {
			log.Printf("Hue unavailable at startup: %v", err)
		}
	} else {
		log.Println("Hue not configured: no API key provided")
	}

	// Kasa discovery is always attempted: legacy plugs need no
	// configuration or credentials. Failure marks the service unavailable
	// in the status endpoint (the connect endpoint rediscovers on demand)
	// and never exits.
	if err := d.kasa.Discover(ctx); err != nil {
		log.Printf("Kasa unavailable at startup: %v", err)
	} else {
		log.Printf("Kasa: discovered %d plug(s) at startup", len(d.kasa.Plugs()))
	}

	if cfg.ChromecastEnabled {
		if err := d.chromecast.Restore(ctx); err != nil {
			log.Printf("Chromecast unavailable at startup: %v", err)
		}
	} else {
		log.Println("Chromecast integration disabled")
	}
}

// newServices constructs and wires all services, then starts the
// lifecycle (network discovery, restoration, renderer/audio setup).
// Every failure is handled by degrading gracefully — logging and
// continuing with the affected integration disabled — so the function
// never returns an error.
func newServices(
	ctx context.Context,
	cfg *config.Config,
	db *database.Database,
	timetable *bus.Timetable,
) *serviceBundle {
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

	boardSvc := board.NewBoardService(
		filepath.Join(cfg.DataDir, "boards"),
		timetablePort(timetable),
		bus.NewRealtimeService(realtimeClient),
		board.BoardTimelineConfig{
			Timeline:     boardTimeline,
			Catalog:      boardCatalog,
			TimelinePath: filepath.Join(cfg.DataDir, "board-timeline.yml"),
			Presets:      db.BoardPresetRepository,
		},
	)

	devices := newDeviceServices(cfg)

	alarmSvc := alarmapp.NewService(
		db.AlarmRepository,
		alarmapp.NewBoardPresetStorePort(db.BoardPresetRepository),
		alarmapp.NewCalendarStorePort(db.CalendarRepository),
	)

	executor := devices.executor()

	// Cross-wire services using concrete types.
	boardSvc.SetCalendar(calendarSvc)
	devices.chromecast.SetBusStopNumber(cfg.BusStopNumber)
	boardSvc.SetBusStopNumber(cfg.BusStopNumber)
	devices.chromecast.SetFestiveLighting(devices.hue, calendarSvc.FestiveLightingFor)
	devices.chromecast.SetBoardProvider(boardSvc)

	// Lifecycle startup: audio manager, board renderer, media base URL,
	// and device service restore/connect/discover.
	audioManager := setupAudioManager(cfg)

	boardRenderer := setupBoardRenderer(cfg, boardSvc, weatherClient)

	mediaBaseURL := setupMediaBaseURL(cfg, boardSvc)

	devices.restore(ctx, cfg)

	// Construct the API dependency container with port interfaces.
	services := &api.Services{
		Sonos:      devices.sonos,
		Hue:        devices.hue,
		Kasa:       devices.kasa,
		Chromecast: devices.chromecast,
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
	}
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
