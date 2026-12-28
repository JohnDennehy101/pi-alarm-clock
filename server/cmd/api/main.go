package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/api"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/audio"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/auth"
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
	"github.com/johndennehy101/pi-alarm-clock/server/internal/scheduler"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/weather"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Application error: %v", err)
	}
}

type application struct {
	cfg          *config.Config
	router       http.Handler
	mediaHandler http.Handler
	certFile     string
	keyFile      string
	pin          string
	fingerprint  string
	db           *database.Database
	scheduler    *scheduler.Scheduler
	prewarmer    *board.BoardPrewarmer
	timetable    *bus.Timetable
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	app, err := newApplication(ctx, cfg)
	if err != nil {
		return err
	}
	defer app.db.Close()

	app.logStartup()

	return serve(ctx, app)
}

func newApplication(ctx context.Context, cfg *config.Config) (*application, error) {
	db, err := database.New(ctx, cfg.DataDir)
	if err != nil {
		return nil, fmt.Errorf("initialising database: %w", err)
	}

	timetable, err := loadBusTimetable(ctx, cfg.DataDir, cfg.BusStopNumber)
	if err != nil {
		log.Printf("Bus timetable unavailable: %v", err)
	}

	bundle, err := newServices(ctx, cfg, db, timetable)
	if err != nil {
		return nil, fmt.Errorf("initialising services: %w", err)
	}

	alarmScheduler := scheduler.New(
		bundle.alarm,
		bundle.executor,
		time.Local,
	)

	// Overnight (lookahead) prewarming of the calendar clips each alarm's
	// board session will play, so the alarm never races an encode.
	var prewarmer *board.BoardPrewarmer
	if cfg.ChromecastEnabled {
		prewarmer = board.NewBoardPrewarmer(bundle.alarm, bundle.board, time.Local)
	}

	deviceStore, err := auth.OpenStore(filepath.Join(cfg.DataDir, "devices.json"))
	if err != nil {
		return nil, fmt.Errorf("opening device store: %w", err)
	}

	certFile, keyFile, fingerprint, err := auth.EnsureServerCert(cfg.DataDir, cfg.ServerHostname)
	if err != nil {
		return nil, fmt.Errorf("preparing TLS certificate: %w", err)
	}

	pin := auth.NewPIN()
	pairing := api.NewPairingHandler(pin, deviceStore)

	return &application{
		cfg:          cfg,
		router:       api.NewRouter(bundle.api, deviceStore, pairing),
		mediaHandler: newMediaHandler(bundle.renderer, bundle.board.BoardsRoot(), bundle.api.MediaService),
		certFile:     certFile,
		keyFile:      keyFile,
		pin:          pin,
		fingerprint:  fingerprint,
		db:           db,
		scheduler:    alarmScheduler,
		prewarmer:    prewarmer,
		timetable:    timetable,
	}, nil
}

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

func loadBusTimetable(
	ctx context.Context,
	dataDir string,
	focusStopNumber string,
) (*bus.Timetable, error) {
	datasetManager := bus.NewDatasetManager(
		filepath.Join(dataDir, "bus"),
	)

	datasetPath, err := datasetManager.Ensure(ctx)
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

func newMediaHandler(renderer *display.BoardRenderer, boardsRoot string, mediaSvc api.MediaLibrary) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/audio/", http.StripPrefix("/audio/", audio.Handler()))
	mux.Handle(
		"/display/",
		display.Handler(renderer, boardsRoot),
	)

	if mediaSvc != nil {
		mux.Handle(
			"/media/",
			http.StripPrefix("/media/", api.NewMediaHandler(mediaSvc)),
		)
	}

	return mux
}

func (a *application) logStartup() {
	log.Println("================================================")
	log.Printf("  Pairing PIN:      %s", a.pin)
	log.Printf("  Cert SHA-256:     %s", a.fingerprint)
	log.Println("================================================")
}

func serve(ctx context.Context, app *application) error {
	apiServer := newServer(app.cfg.HTTPPort, app.router)
	mediaServer := newServer(app.cfg.MediaPort, app.mediaHandler)

	serverErrors := make(chan error, 2)

	schedulerCtx, cancelScheduler := context.WithCancel(ctx)
	schedulerDone := make(chan struct{})

	go func() {
		defer close(schedulerDone)
		app.scheduler.Run(schedulerCtx)
	}()

	if app.prewarmer != nil {
		go func() {
			app.prewarmer.Run(schedulerCtx)
		}()
	}

	defer func() {
		cancelScheduler()
		<-schedulerDone
	}()

	go func() {
		log.Printf("HTTPS API listening on port %d", app.cfg.HTTPPort)
		if err := apiServer.ListenAndServeTLS(app.certFile, app.keyFile); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- fmt.Errorf("API server failed: %w", err)
		}
	}()

	go func() {
		log.Printf("HTTP media listening on port %d", app.cfg.MediaPort)
		if err := mediaServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- fmt.Errorf("media server failed: %w", err)
		}
	}()

	log.Println("Application started successfully")

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErrors:
		return err
	}

	return shutdownServers(apiServer, mediaServer)
}

func shutdownServers(servers ...*http.Server) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, server := range servers {
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Graceful shutdown failed: %v", err)

			if closeErr := server.Close(); closeErr != nil {
				return fmt.Errorf("closing server: %w", closeErr)
			}
		}
	}

	log.Println("Application stopped")
	return nil
}

func newServer(port int, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
