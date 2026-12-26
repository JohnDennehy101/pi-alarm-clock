package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/app"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonos"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/sonosapp"
)

// fakeSonosClient implements the sonosapp package's sonosClient interface
// (structurally: Go interfaces are satisfied by method sets, so this
// package can inject a fake through sonosapp.NewSonosServiceWithClient
// without seeing the unexported interface type). Only the volume read
// matters for the handler test; the other methods satisfy the
// interface.
type fakeSonosClient struct {
	volume int
	err    error
}

func (f *fakeSonosClient) PlayURI(
	ctx context.Context,
	uri string,
	metadata string,
) error {
	return nil
}

func (f *fakeSonosClient) PlayRadioStation(
	ctx context.Context,
	name string,
) error {
	return nil
}

func (f *fakeSonosClient) GetRadioStations(
	ctx context.Context,
) ([]sonos.RadioStation, error) {
	return nil, nil
}

func (f *fakeSonosClient) SetVolume(
	ctx context.Context,
	volume int,
) error {
	return nil
}

func (f *fakeSonosClient) GetVolume(ctx context.Context) (int, error) {
	if f.err != nil {
		return 0, f.err
	}

	return f.volume, nil
}

func (f *fakeSonosClient) Stop(ctx context.Context) error {
	return nil
}

func newAudioTestAPI(service *sonosapp.SonosService) http.Handler {
	a := &API{services: &app.Services{Sonos: service}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/audio/volume", a.getVolume)

	return mux
}

func TestAudioVolumeAPI(t *testing.T) {
	tests := []struct {
		name       string
		service    *sonosapp.SonosService
		wantStatus int
	}{
		{
			name: "returns the speaker's volume",
			service: sonosapp.NewSonosServiceWithClient(
				"", &fakeSonosClient{volume: 42},
			),
			wantStatus: http.StatusOK,
		},
		{
			name:       "no speaker connected",
			service:    sonosapp.NewSonosService(""),
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name: "speaker read failure",
			service: sonosapp.NewSonosServiceWithClient(
				"", &fakeSonosClient{err: errors.New("speaker offline")},
			),
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newAudioTestAPI(tt.service)

			rec := performJSONRequest(
				t, handler, http.MethodGet, "/api/v1/audio/volume", "",
			)

			if rec.Code != tt.wantStatus {
				t.Fatalf("GET volume = %d, body %s", rec.Code, rec.Body)
			}

			var decoded map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			switch tt.wantStatus {
			case http.StatusOK:
				if volume, ok := decoded["volume"].(float64); !ok || volume != 42 {
					t.Errorf("volume = %v, want 42", decoded["volume"])
				}

			case http.StatusServiceUnavailable:
				message, _ := decoded["error"].(string)
				if message == "" {
					t.Errorf("error message missing in %s", rec.Body)
				}
			}
		})
	}
}
