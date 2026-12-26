package weather

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// fakeTransport returns a canned response or error for every request.
type fakeTransport struct {
	statusCode int
	body       string
	err        error
	lastURL    string
}

func (f *fakeTransport) Do(req *http.Request) (*http.Response, error) {
	f.lastURL = req.URL.String()

	if f.err != nil {
		return nil, f.err
	}

	return &http.Response{
		StatusCode: f.statusCode,
		Status:     http.StatusText(f.statusCode),
		Body:       io.NopCloser(strings.NewReader(f.body)),
		Header:     make(http.Header),
	}, nil
}

const validOpenMeteoResponse = `{
	"timezone": "Europe/Dublin",
	"utc_offset_seconds": 3600,
	"current": {
		"time": "2026-01-15T08:00",
		"temperature_2m": 4.5,
		"apparent_temperature": 1.2,
		"weather_code": 3,
		"wind_speed_10m": 12.0
	},
	"hourly": {
		"time": ["2026-01-15T08:00", "2026-01-15T09:00"],
		"temperature_2m": [4.5, 5.0],
		"precipitation_probability": [10, 20],
		"weather_code": [3, 61]
	}
}`

func TestWeatherServiceValidCoordinates(t *testing.T) {
	_, err := NewWeatherService(53.3498, -6.2603)
	if err != nil {
		t.Fatalf("NewWeatherService: %v", err)
	}
}

func TestWeatherServiceRejectsInvalidCoordinates(t *testing.T) {
	tests := []struct {
		name      string
		latitude  float64
		longitude float64
	}{
		{"latitude too high", 91, 0},
		{"latitude too low", -91, 0},
		{"longitude too high", 0, 181},
		{"longitude too low", 0, -181},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewWeatherService(tt.latitude, tt.longitude)
			if err == nil {
				t.Fatal("expected an error for invalid coordinates")
			}
		})
	}
}

func TestWeatherFetchParsesValidResponse(t *testing.T) {
	transport := &fakeTransport{
		statusCode: http.StatusOK,
		body:       validOpenMeteoResponse,
	}

	client, err := NewWeatherServiceWithClient(53.3498, -6.2603, transport)
	if err != nil {
		t.Fatalf("NewWeatherServiceWithClient: %v", err)
	}

	forecast, err := client.Forecast(context.Background())
	if err != nil {
		t.Fatalf("Forecast: %v", err)
	}

	if forecast.Current.Temperature != 4.5 {
		t.Errorf("temperature = %f, want 4.5", forecast.Current.Temperature)
	}

	if forecast.Current.FeelsLike != 1.2 {
		t.Errorf("feels like = %f, want 1.2", forecast.Current.FeelsLike)
	}

	if forecast.Current.Code != 3 {
		t.Errorf("code = %d, want 3", forecast.Current.Code)
	}

	if len(forecast.Hourly) != 2 {
		t.Fatalf("hourly entries = %d, want 2", len(forecast.Hourly))
	}

	if forecast.Hourly[0].Precipitation != 10 {
		t.Errorf("hourly[0] precipitation = %d, want 10", forecast.Hourly[0].Precipitation)
	}

	if forecast.Hourly[1].Code != 61 {
		t.Errorf("hourly[1] code = %d, want 61", forecast.Hourly[1].Code)
	}

	// The request URL carries the configured coordinates.
	if !strings.Contains(transport.lastURL, "latitude=53.3498") {
		t.Errorf("URL missing latitude: %s", transport.lastURL)
	}
	if !strings.Contains(transport.lastURL, "longitude=-6.2603") {
		t.Errorf("URL missing longitude: %s", transport.lastURL)
	}
}

func TestWeatherFetchRejectsMalformedJSON(t *testing.T) {
	transport := &fakeTransport{
		statusCode: http.StatusOK,
		body:       `not valid json`,
	}

	client, err := NewWeatherServiceWithClient(53.3498, -6.2603, transport)
	if err != nil {
		t.Fatalf("NewWeatherServiceWithClient: %v", err)
	}

	_, err = client.Forecast(context.Background())
	if err == nil {
		t.Fatal("expected an error for malformed JSON")
	}

	if !strings.Contains(err.Error(), "decoding") {
		t.Errorf("error = %q, want it to name the decoding failure", err.Error())
	}
}

func TestWeatherFetchRejectsNonOKStatus(t *testing.T) {
	transport := &fakeTransport{
		statusCode: http.StatusInternalServerError,
		body:       `{"error":true}`,
	}

	client, err := NewWeatherServiceWithClient(53.3498, -6.2603, transport)
	if err != nil {
		t.Fatalf("NewWeatherServiceWithClient: %v", err)
	}

	_, err = client.Forecast(context.Background())
	if err == nil {
		t.Fatal("expected an error for a 500 status")
	}

	if !strings.Contains(err.Error(), "status") {
		t.Errorf("error = %q, want it to name the status failure", err.Error())
	}
}

func TestWeatherFetchPropagatesTransportError(t *testing.T) {
	transport := &fakeTransport{
		err: errors.New("connection refused"),
	}

	client, err := NewWeatherServiceWithClient(53.3498, -6.2603, transport)
	if err != nil {
		t.Fatalf("NewWeatherServiceWithClient: %v", err)
	}

	_, err = client.Forecast(context.Background())
	if err == nil {
		t.Fatal("expected an error for a transport failure")
	}

	if !strings.Contains(err.Error(), "requesting weather") {
		t.Errorf("error = %q, want it to name the request failure", err.Error())
	}
}

func TestWeatherFetchRejectsMissingHourlyData(t *testing.T) {
	transport := &fakeTransport{
		statusCode: http.StatusOK,
		body: `{
			"timezone": "Europe/Dublin",
			"utc_offset_seconds": 3600,
			"current": {
				"time": "2026-01-15T08:00",
				"temperature_2m": 4.5,
				"apparent_temperature": 1.2,
				"weather_code": 3,
				"wind_speed_10m": 12.0
			},
			"hourly": { "time": [] }
		}`,
	}

	client, err := NewWeatherServiceWithClient(53.3498, -6.2603, transport)
	if err != nil {
		t.Fatalf("NewWeatherServiceWithClient: %v", err)
	}

	_, err = client.Forecast(context.Background())
	if err == nil {
		t.Fatal("expected an error for empty hourly data")
	}

	if !strings.Contains(err.Error(), "no hourly data") {
		t.Errorf("error = %q, want it to name the missing hourly data", err.Error())
	}
}

func TestWeatherFetchRejectsBadCurrentTime(t *testing.T) {
	transport := &fakeTransport{
		statusCode: http.StatusOK,
		body: `{
			"timezone": "Europe/Dublin",
			"utc_offset_seconds": 3600,
			"current": {
				"time": "not-a-time",
				"temperature_2m": 4.5,
				"apparent_temperature": 1.2,
				"weather_code": 3,
				"wind_speed_10m": 12.0
			},
			"hourly": {
				"time": ["2026-01-15T08:00"],
				"temperature_2m": [4.5],
				"precipitation_probability": [10],
				"weather_code": [3]
			}
		}`,
	}

	client, err := NewWeatherServiceWithClient(53.3498, -6.2603, transport)
	if err != nil {
		t.Fatalf("NewWeatherServiceWithClient: %v", err)
	}

	_, err = client.Forecast(context.Background())
	if err == nil {
		t.Fatal("expected an error for a bad current time")
	}

	if !strings.Contains(err.Error(), "parsing current time") {
		t.Errorf("error = %q, want it to name the time parse failure", err.Error())
	}
}

func TestWeatherCacheServesWithinTTL(t *testing.T) {
	transport := &fakeTransport{
		statusCode: http.StatusOK,
		body:       validOpenMeteoResponse,
	}

	client, err := NewWeatherServiceWithClient(53.3498, -6.2603, transport)
	if err != nil {
		t.Fatalf("NewWeatherServiceWithClient: %v", err)
	}

	// First call fetches.
	if _, err := client.Forecast(context.Background()); err != nil {
		t.Fatalf("first Forecast: %v", err)
	}

	firstURL := transport.lastURL

	// Second call within the TTL serves from cache — the transport is
	// not consulted again.
	transport.lastURL = ""

	if _, err := client.Forecast(context.Background()); err != nil {
		t.Fatalf("second Forecast: %v", err)
	}

	if transport.lastURL != "" {
		t.Error("second call hit the transport — cache was not used")
	}

	_ = firstURL
}

func TestWeatherCacheFallsBackToStaleOnError(t *testing.T) {
	transport := &fakeTransport{
		statusCode: http.StatusOK,
		body:       validOpenMeteoResponse,
	}

	client, err := NewWeatherServiceWithClient(53.3498, -6.2603, transport)
	if err != nil {
		t.Fatalf("NewWeatherServiceWithClient: %v", err)
	}

	// Prime the cache.
	if _, err := client.Forecast(context.Background()); err != nil {
		t.Fatalf("prime Forecast: %v", err)
	}

	// Expire the cache and fail the next fetch.
	client.cacheMu.Lock()
	client.cachedAt = time.Now().Add(-cacheTTL - time.Minute)
	client.cacheMu.Unlock()

	transport.err = errors.New("network down")
	transport.statusCode = 0
	transport.body = ""

	// The stale cache is returned despite the fetch failure.
	forecast, err := client.Forecast(context.Background())
	if err != nil {
		t.Fatalf("Forecast with stale fallback: %v", err)
	}

	if forecast.Current.Temperature != 4.5 {
		t.Errorf("stale temperature = %f, want 4.5", forecast.Current.Temperature)
	}
}

func TestWeatherNilClientReturnsNotConfigured(t *testing.T) {
	var client *Client

	_, err := client.Forecast(context.Background())
	if !errors.Is(err, ErrNotConfigured) {
		t.Errorf("error = %v, want ErrNotConfigured", err)
	}
}
