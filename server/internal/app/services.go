package app

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/audio"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecastapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hueapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/media"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/weather"
)

type Services struct {
	Sonos        *sonosapp.SonosService
	Hue          *hueapp.HueService
	Kasa         *kasaapp.KasaService
	Chromecast   *chromecastapp.ChromecastService
	Board        *board.BoardService
	Calendar     *CalendarService
	MediaService *media.Service
	Audio        *audio.AudioManager
	Alarm        *AlarmService
	Executor     *AlarmExecutor

	// weatherClient is retained for the Start lifecycle to configure the
	// board renderer's forecast source.
	weatherClient *weather.Client

	// config is retained for the Start lifecycle.
	config ServicesConfig

	// mediaBaseURL is the media server's base URL, used to build the
	// absolute library-media URLs the listing answers.
	mediaBaseURL string
}

type DeviceConfig struct {
	SonosEnabled      bool
	HueAPIKey         string
	ChromecastEnabled bool
}

type LocationConfig struct {
	Latitude  float64
	Longitude float64
}

type BusBoardConfig struct {
	Timetable         *bus.Timetable
	StopNumber        string
	RealtimeURL       string
	RealtimeAPIKey    string
	BoardScheduleSpec string
	BasemapProvider   display.BasemapProvider
}

type ServicesConfig struct {
	DataDir            string
	MediaPort          int
	AlarmRepository    alarm.Repository
	BoardPresets       *database.BoardPresetRepository
	MediaRepository    *database.MediaRepository
	CalendarRepository *database.CalendarRepository
	Devices            DeviceConfig
	Location           LocationConfig
	BusBoard           BusBoardConfig
}

// NewServices constructs all services without starting network discovery
// or restoration. Call Start to begin the lifecycle.
func NewServices(
	cfg ServicesConfig,
) (*Services, error) {
	var realtimeClient *bus.RealtimeClient
	if cfg.BusBoard.RealtimeAPIKey != "" {
		realtimeClient = bus.NewRealtimeClient(
			cfg.BusBoard.RealtimeURL,
			cfg.BusBoard.RealtimeAPIKey,
		)
	}

	boardTimeline, boardCatalog, err := board.OpenBoardTimeline(
		cfg.DataDir,
		cfg.BusBoard.BoardScheduleSpec,
	)
	if err != nil {
		log.Printf("Board timeline config invalid, using built-in default: %v", err)

		boardTimeline = nil
		boardCatalog = nil
	}

	weatherClient, err := weather.NewWeatherService(cfg.Location.Latitude, cfg.Location.Longitude)
	if err != nil {
		log.Printf("Weather unavailable at startup: %v", err)
		weatherClient = nil
	}

	calendar := NewCalendarServiceWithContent(
		cfg.DataDir,
		cfg.CalendarRepository,
		cfg.MediaRepository,
	)

	services := &Services{
		Sonos:      sonosapp.NewSonosService(filepath.Join(cfg.DataDir, "sonos.json")),
		Hue:        hueapp.NewHueService(cfg.Devices.HueAPIKey),
		Kasa:       kasaapp.NewKasaService(&kasa.Client{}),
		Chromecast: chromecastapp.NewChromecastService(filepath.Join(cfg.DataDir, "chromecast.json")),
		Board: board.NewBoardService(
			filepath.Join(cfg.DataDir, "boards"),
			cfg.BusBoard.Timetable,
			bus.NewRealtimeService(realtimeClient),
			board.BoardTimelineConfig{
				Timeline:     boardTimeline,
				Catalog:      boardCatalog,
				TimelinePath: filepath.Join(cfg.DataDir, "board-timeline.yml"),
				Presets:      cfg.BoardPresets,
			},
		),
		Calendar: calendar,
		Alarm: NewAlarmService(
			cfg.AlarmRepository,
			NewBoardPresetStorePort(cfg.BoardPresets),
			NewCalendarStorePort(cfg.CalendarRepository),
		),
		weatherClient: weatherClient,
		config:        cfg,
	}

	if cfg.MediaRepository != nil {
		services.MediaService = media.NewService(newMediaRepositoryAdapter(cfg.MediaRepository))
	}

	services.Board.SetCalendar(calendar)
	services.Chromecast.SetBusStopNumber(cfg.BusBoard.StopNumber)
	services.Board.SetBusStopNumber(cfg.BusBoard.StopNumber)
	services.Chromecast.SetFestiveLighting(services.Hue, calendar.FestiveLightingFor)
	services.Chromecast.SetBoardProvider(services.Board)

	services.Executor = NewAlarmExecutor(
		services.Sonos,
		services.Hue,
		services.Kasa,
		services.Chromecast,
	)

	return services, nil
}

// Start begins the service lifecycle: network discovery, restoration, and
// renderer/audio setup. Construction (NewServices) performs no network I/O;
// Start is the explicit lifecycle boundary.
func (s *Services) Start(ctx context.Context) {
	cfg := s.config

	s.startMedia(ctx)
	s.startBoardURL()

	if cfg.Devices.SonosEnabled {
		if err := s.Sonos.Restore(ctx); err != nil {
			log.Printf("Sonos unavailable at startup: %v", err)
		}
	} else {
		log.Println("Sonos integration disabled")
	}

	if cfg.Devices.HueAPIKey != "" {
		if err := s.Hue.Connect(ctx); err != nil {
			log.Printf("Hue unavailable at startup: %v", err)
		}
	} else {
		log.Println("Hue not configured: no API key provided")
	}

	// Kasa discovery is always attempted: legacy plugs need no
	// configuration or credentials. Failure marks the service unavailable
	// in the status endpoint (the connect endpoint rediscovers on demand)
	// and never exits.
	if err := s.Kasa.Discover(ctx); err != nil {
		log.Printf("Kasa unavailable at startup: %v", err)
	} else {
		log.Printf("Kasa: discovered %d plug(s) at startup", len(s.Kasa.Plugs()))
	}

	if cfg.Devices.ChromecastEnabled {
		if err := s.Chromecast.Restore(ctx); err != nil {
			log.Printf("Chromecast unavailable at startup: %v", err)
		}
	} else {
		log.Println("Chromecast integration disabled")
	}
}

// startMedia sets up the audio manager and board renderer.
func (s *Services) startMedia(ctx context.Context) {
	cfg := s.config

	audioManager, err := audio.NewAudioManager(cfg.MediaPort)
	if err != nil {
		log.Printf("Audio manager unavailable at startup: %v", err)
	} else {
		s.Audio = audioManager
	}

	var forecastSource display.WeatherService
	if s.weatherClient != nil {
		forecastSource = s.weatherClient
	}

	boardRenderer, err := display.NewBoardRenderer(forecastSource, cfg.BusBoard.BasemapProvider)
	if err != nil {
		log.Printf("Board renderer unavailable at startup: %v", err)
		return
	}

	s.Board.SetRenderer(boardRenderer)
	boardRenderer.SetCalendarSource(s.Board.LiveCalendarView)
	boardRenderer.SetBusSource(s.Board.LiveBusView)
	boardRenderer.SetPreviewCache(display.NewPreviewCache(display.PreviewCacheTTL, time.Now))
}

// startBoardURL records the media server's base URL and derives the board
// URLs the Chromecast sessions fetch.
func (s *Services) startBoardURL() {
	ip, err := audio.GetLocalIP()
	if err != nil {
		log.Printf("Board URL unavailable at startup: %v", err)
		return
	}

	s.mediaBaseURL = fmt.Sprintf("http://%s:%d", ip, s.config.MediaPort)
	s.Board.SetBaseURL(s.mediaBaseURL)
}

// MediaURL resolves a media-server path (for example
// "/media/thumbs/<id>.jpg") to an absolute URL clients fetch directly,
// the same way the video endpoints answer. It falls back to the bare
// path when the local IP lookup failed at startup.
func (s *Services) MediaURL(path string) string {
	if s.mediaBaseURL == "" {
		return path
	}

	return s.mediaBaseURL + path
}
