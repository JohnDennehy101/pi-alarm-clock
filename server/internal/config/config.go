package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort          int
	MediaPort         int
	DataDir           string
	ServerHostname    string
	SonosEnabled      bool
	HueAPIKey         string
	ChromecastEnabled bool
	WeatherLatitude   float64
	WeatherLongitude  float64
	BusStopNumber     string
	BusRealtimeURL    string
	BusRealtimeAPIKey string
	BoardSchedule     string
	MapboxToken       string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		DataDir:           dataDirEnv(),
		ServerHostname:    serverHostnameEnv(),
		HueAPIKey:         os.Getenv("HUE_API_KEY"),
		BoardSchedule:     os.Getenv("BOARD_SCHEDULE"),
		BusStopNumber:     strings.TrimSpace(os.Getenv("BUS_STOP_NUMBER")),
		BusRealtimeURL:    strings.TrimSpace(os.Getenv("BUS_REALTIME_URL")),
		BusRealtimeAPIKey: strings.TrimSpace(os.Getenv("BUS_REALTIME_API_KEY")),
		MapboxToken:       strings.TrimSpace(os.Getenv("MAPBOX_TOKEN")),
	}

	if err := cfg.loadPorts(); err != nil {
		return nil, err
	}

	if err := cfg.loadSwitches(); err != nil {
		return nil, err
	}

	if err := cfg.loadWeather(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadPorts reads HTTP_PORT and MEDIA_PORT, rejecting a media port that
// collides with the HTTP port.
func (c *Config) loadPorts() error {
	port, err := getEnvAsInt("HTTP_PORT", 8080, 1, 65535)
	if err != nil {
		return err
	}

	mediaPort, err := mediaPortEnv()
	if err != nil {
		return err
	}

	if mediaPort == port {
		return fmt.Errorf("MEDIA_PORT (%d) must differ from HTTP_PORT (%d)", mediaPort, port)
	}

	c.HTTPPort = port
	c.MediaPort = mediaPort

	return nil
}

// loadSwitches reads the SONOS_ENABLED and CHROMECAST_ENABLED toggles.
func (c *Config) loadSwitches() error {
	sonosEnabled, err := getEnvAsBool("SONOS_ENABLED", true)
	if err != nil {
		return err
	}

	chromecastEnabled, err := getEnvAsBool("CHROMECAST_ENABLED", true)
	if err != nil {
		return err
	}

	c.SonosEnabled = sonosEnabled
	c.ChromecastEnabled = chromecastEnabled

	return nil
}

// loadWeather reads the WEATHER_LATITUDE and WEATHER_LONGITUDE coordinates.
func (c *Config) loadWeather() error {
	latitude, err := getEnvAsFloat("WEATHER_LATITUDE", 0, -90, 90)
	if err != nil {
		return err
	}

	longitude, err := getEnvAsFloat("WEATHER_LONGITUDE", 0, -180, 180)
	if err != nil {
		return err
	}

	c.WeatherLatitude = latitude
	c.WeatherLongitude = longitude

	return nil
}

func dataDirEnv() string {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		return "data"
	}

	return dataDir
}

// serverHostnameEnv reads SERVER_HOSTNAME, the hostname clients use to
// reach the server (the mDNS-advertised name); it becomes a SAN on the
// TLS certificate. The deploy script sets it to the Pi's hostname —
// inside Docker the container's own hostname is the container ID, so the
// os.Hostname fallback only applies to native runs.
func serverHostnameEnv() string {
	serverHostname := strings.TrimSpace(os.Getenv("SERVER_HOSTNAME"))
	if serverHostname == "" {
		serverHostname, _ = os.Hostname()
	}

	return serverHostname
}

// mediaPortEnv reads MEDIA_PORT, falling back to AUDIO_PORT — the
// deprecated pre-rename spelling — so existing deployments keep working.
func mediaPortEnv() (int, error) {
	if os.Getenv("MEDIA_PORT") != "" {
		return getEnvAsInt("MEDIA_PORT", 8081, 1, 65535)
	}

	return getEnvAsInt("AUDIO_PORT", 8081, 1, 65535)
}

func getEnvAsInt(key string, defaultVal, min, max int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return defaultVal, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %q (must be an integer)", key, value)
	}

	if parsed < min {
		return 0, fmt.Errorf("invalid %s: %d (must be >= %d)", key, parsed, min)
	}

	if parsed > max {
		return 0, fmt.Errorf("invalid %s: %d (must be <= %d)", key, parsed, max)
	}

	return parsed, nil
}

func getEnvAsBool(key string, defaultVal bool) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return defaultVal, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s: %w", key, err)
	}

	return parsed, nil
}

func getEnvAsFloat(key string, defaultVal, min, max float64) (float64, error) {
	value := os.Getenv(key)
	if value == "" {
		return defaultVal, nil
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %q (must be a number)", key, value)
	}

	if parsed < min || parsed > max {
		return 0, fmt.Errorf("invalid %s: %v (must be between %g and %g)", key, parsed, min, max)
	}

	return parsed, nil
}
