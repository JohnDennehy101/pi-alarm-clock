package app

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/audio"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/bus"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/database"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/display"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/media"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/weather"
)

type Services struct {
	Sonos        *SonosService
	Hue          *HueService
	Kasa         *KasaService
	Chromecast   *ChromecastService
	Board        *BoardService
	Calendar     *CalendarService
	Calendars    *database.CalendarRepository
	Media        *database.MediaRepository
	MediaService *media.Service
	Audio        *audio.AudioManager
	Alarm        *AlarmService
	Executor     *AlarmExecutor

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

func NewServices(
	ctx context.Context,
	cfg ServicesConfig,
) (*Services, error) {
	var realtimeClient *bus.RealtimeClient
	if cfg.BusBoard.RealtimeAPIKey != "" {
		realtimeClient = bus.NewRealtimeClient(
			cfg.BusBoard.RealtimeURL,
			cfg.BusBoard.RealtimeAPIKey,
		)
	}

	boardTimeline, boardCatalog, err := OpenBoardTimeline(
		cfg.DataDir,
		cfg.BusBoard.BoardScheduleSpec,
	)
	if err != nil {
		log.Printf("Board timeline config invalid, using built-in default: %v", err)

		boardTimeline = nil
		boardCatalog = nil
	}

	services := &Services{
		Sonos:      NewSonosService(filepath.Join(cfg.DataDir, "sonos.json")),
		Hue:        NewHueService(cfg.Devices.HueAPIKey),
		Kasa:       NewKasaService(&kasa.Client{}),
		Chromecast: NewChromecastService(filepath.Join(cfg.DataDir, "chromecast.json")),
		Board: NewBoardService(
			filepath.Join(cfg.DataDir, "boards"),
			cfg.BusBoard.Timetable,
			bus.NewRealtimeService(realtimeClient),
			BoardTimelineConfig{
				Timeline:     boardTimeline,
				Catalog:      boardCatalog,
				TimelinePath: filepath.Join(cfg.DataDir, "board-timeline.yml"),
				Presets:      cfg.BoardPresets,
			},
		),
		Alarm:     NewAlarmService(cfg.AlarmRepository, cfg.BoardPresets, cfg.CalendarRepository),
		Media:     cfg.MediaRepository,
		Calendars: cfg.CalendarRepository,
	}

	if cfg.MediaRepository != nil {
		services.MediaService = media.NewService(newMediaRepositoryAdapter(cfg.MediaRepository))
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
	services.Board.SetCalendar(calendar)
	services.Calendar = calendar

	services.Chromecast.setBusStopNumber(cfg.BusBoard.StopNumber)
	services.Board.setBusStopNumber(cfg.BusBoard.StopNumber)
	services.Chromecast.setFestiveLighting(services.Hue, calendar.FestiveLightingFor)
	services.Chromecast.setBoardProvider(services.Board)

	services.Executor = NewAlarmExecutor(
		services.Sonos,
		services.Hue,
		services.Kasa,
		services.Chromecast,
	)

	services.initMedia(cfg.MediaPort, weatherClient, cfg.BusBoard.BasemapProvider)
	services.initBoardURL(cfg.MediaPort)
	services.initSonos(ctx, cfg.Devices.SonosEnabled)
	services.initHue(ctx, cfg.Devices.HueAPIKey)
	services.initKasa(ctx)
	services.initChromecast(ctx, cfg.Devices.ChromecastEnabled)

	return services, nil
}

func (s *Services) initMedia(
	mediaPort int,
	weatherClient *weather.Client,
	basemapProvider display.BasemapProvider,
) {
	audioManager, err := audio.NewAudioManager(mediaPort)
	if err != nil {
		log.Printf("Audio manager unavailable at startup: %v", err)
	} else {
		s.Audio = audioManager
	}

	var forecastSource display.WeatherService
	if weatherClient != nil {
		forecastSource = weatherClient
	}

	boardRenderer, err := display.NewBoardRenderer(forecastSource, basemapProvider)
	if err != nil {
		log.Printf("Board renderer unavailable at startup: %v", err)
		return
	}

	s.Board.setRenderer(boardRenderer)
	boardRenderer.SetCalendarSource(s.Board.LiveCalendarView)
	boardRenderer.SetBusSource(s.Board.LiveBusView)
	boardRenderer.SetPreviewCache(display.NewPreviewCache(display.PreviewCacheTTL, time.Now))
}

// initBoardURL records the media server's base URL and derives the board
// URLs the Chromecast sessions fetch.
func (s *Services) initBoardURL(mediaPort int) {
	ip, err := audio.GetLocalIP()
	if err != nil {
		log.Printf(
			"Board URL unavailable at startup: %v",
			err,
		)
		return
	}

	s.mediaBaseURL = fmt.Sprintf("http://%s:%d", ip, mediaPort)
	s.Board.setBaseURL(s.mediaBaseURL)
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

func (s *Services) initSonos(ctx context.Context, enabled bool) {
	if !enabled {
		log.Println("Sonos integration disabled")
		return
	}

	if err := s.Sonos.Restore(ctx); err != nil {
		log.Printf("Sonos unavailable at startup: %v", err)
	}
}

func (s *Services) initHue(ctx context.Context, apiKey string) {
	if apiKey == "" {
		log.Println("Hue not configured: no API key provided")
		return
	}

	if err := s.Hue.Connect(ctx); err != nil {
		log.Printf("Hue unavailable at startup: %v", err)
	}
}

// initKasa discovers the Kasa plugs at startup. Legacy plugs need no
// configuration or credentials, so discovery is always attempted;
// failure just marks the service unavailable in the status endpoint
// (the connect endpoint rediscovers on demand) and never exits. The
// startup log records the attempt either way.
func (s *Services) initKasa(ctx context.Context) {
	if err := s.Kasa.Discover(ctx); err != nil {
		log.Printf("Kasa unavailable at startup: %v", err)
		return
	}

	log.Printf(
		"Kasa: discovered %d plug(s) at startup",
		len(s.Kasa.Plugs()),
	)
}

func (s *Services) initChromecast(ctx context.Context, enabled bool) {
	if !enabled {
		log.Println("Chromecast integration disabled")
		return
	}

	if err := s.Chromecast.Restore(ctx); err != nil {
		log.Printf("Chromecast unavailable at startup: %v", err)
	}
}
