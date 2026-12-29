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

	"github.com/johndennehy101/pi-alarm-clock/server/internal/api"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/auth"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/config"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/scheduler"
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
	defer func() { _ = app.db.Close() }()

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

	bundle := newServices(ctx, cfg, db, timetable)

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

	return shutdownServers(ctx, apiServer, mediaServer)
}

func shutdownServers(ctx context.Context, servers ...*http.Server) error {
	// The parent ctx is already cancelled on the shutdown path, so the
	// grace period derives from its values but not its cancellation.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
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
