package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func newAudioTestAPI(sonos *fakeSonosController) http.Handler {
	a := &API{services: &Services{Sonos: sonos}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/audio/volume", a.getVolume)

	return mux
}

type audioVolumeCase struct {
	name       string
	sonos      *fakeSonosController
	wantStatus int
}

func TestAudioVolumeAPI(t *testing.T) {
	tests := []audioVolumeCase{
		{
			name: "returns the speaker's volume",
			sonos: &fakeSonosController{
				volumeResult: 42,
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "no speaker connected",
			sonos: &fakeSonosController{
				volumeErr: errors.New("no speaker connected"),
			},
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name: "speaker read failure",
			sonos: &fakeSonosController{
				volumeErr: errors.New("speaker offline"),
			},
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertAudioVolumeCase(t, tt)
		})
	}
}

func assertAudioVolumeCase(t *testing.T, tt audioVolumeCase) {
	t.Helper()

	handler := newAudioTestAPI(tt.sonos)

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
}
