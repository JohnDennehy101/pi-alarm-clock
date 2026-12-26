package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/app"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasaapp"
)

// fakeKasaClient implements the app package's kasaClient interface
// (structurally: Go interfaces are satisfied by method sets, so this
// package can inject a fake into kasaapp.NewKasaService without seeing
// the unexported interface type). It records switch calls so handler
// tests can assert dispatch without hardware.
type fakeKasaClient struct {
	plugs    []kasa.Plug
	discover error

	switchedOn  []string
	switchedOff []string
	setError    error
}

func (f *fakeKasaClient) Discover(ctx context.Context) ([]kasa.Plug, error) {
	if f.discover != nil {
		return nil, f.discover
	}

	return f.plugs, nil
}

func (f *fakeKasaClient) SetRelayState(
	ctx context.Context,
	plug kasa.Plug,
	on bool,
) error {
	if f.setError != nil {
		return f.setError
	}

	if on {
		f.switchedOn = append(f.switchedOn, plug.ID)
	} else {
		f.switchedOff = append(f.switchedOff, plug.ID)
	}

	return nil
}

func newKasaTestAPI(t *testing.T, client *fakeKasaClient) (*kasaapp.KasaService, http.Handler) {
	t.Helper()

	service := kasaapp.NewKasaService(client)
	a := &API{services: &app.Services{Kasa: service}}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/devices/kasa", a.getKasa)
	mux.HandleFunc("POST /api/v1/devices/kasa/connect", a.connectKasa)
	mux.HandleFunc("GET /api/v1/devices/kasa/plugs", a.getKasaPlugs)
	mux.HandleFunc("POST /api/v1/devices/kasa/plugs/on", a.turnKasaPlugOn)
	mux.HandleFunc("POST /api/v1/devices/kasa/plugs/off", a.turnKasaPlugOff)

	return service, mux
}

func performJSONRequest(
	t *testing.T,
	handler http.Handler,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestKasaAPIStatus(t *testing.T) {
	client := &fakeKasaClient{}
	_, handler := newKasaTestAPI(t, client)

	// Before any discovery: not available, but the client exists.
	rec := performJSONRequest(
		t, handler, http.MethodGet, "/api/v1/devices/kasa", "",
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, body %s", rec.Code, rec.Body)
	}

	var status kasaapp.KasaStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status: %v", err)
	}

	if status.Available || !status.Connected || status.Error != "" {
		t.Errorf("fresh status = %+v, want unavailable, connected, no error", status)
	}

	// A failed discovery marks the service unavailable with the error.
	client.discover = errors.New("network unreachable")
	rec = performJSONRequest(
		t, handler, http.MethodPost, "/api/v1/devices/kasa/connect", "",
	)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("failed connect = %d, body %s", rec.Code, rec.Body)
	}

	rec = performJSONRequest(
		t, handler, http.MethodGet, "/api/v1/devices/kasa", "",
	)

	var failedStatus kasaapp.KasaStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &failedStatus); err != nil {
		t.Fatalf("decode status: %v", err)
	}

	if failedStatus.Available {
		t.Errorf("status after failed discovery = %+v, want unavailable", failedStatus)
	}

	if !strings.Contains(failedStatus.Error, "network unreachable") {
		t.Errorf("status error = %q, want it to mention the discovery failure", failedStatus.Error)
	}

	// A successful discovery marks the service available and clears
	// the error. Decode into a fresh variable: the error field is
	// omitempty, so Unmarshal would not clear a stale one.
	client.discover = nil
	rec = performJSONRequest(
		t, handler, http.MethodPost, "/api/v1/devices/kasa/connect", "",
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("connect = %d, body %s", rec.Code, rec.Body)
	}

	var connectedStatus kasaapp.KasaStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &connectedStatus); err != nil {
		t.Fatalf("decode status: %v", err)
	}

	if !connectedStatus.Available || connectedStatus.Error != "" {
		t.Errorf("status after discovery = %+v, want available with no error", connectedStatus)
	}
}

func TestKasaAPIPlugs(t *testing.T) {
	client := &fakeKasaClient{
		plugs: []kasa.Plug{
			{ID: "plug-1", Alias: "Christmas Lights", Model: "HS100", IP: "10.0.0.11", On: true},
			{ID: "plug-2", Alias: "Bedroom TV", Model: "HS110", IP: "10.0.0.12"},
		},
	}
	service, handler := newKasaTestAPI(t, client)

	// Seed the service cache through the service itself, the same
	// path the connect endpoint takes.
	if err := service.Discover(context.Background()); err != nil {
		t.Fatalf("seed discovery failed: %v", err)
	}

	rec := performJSONRequest(t, handler, http.MethodGet, "/api/v1/devices/kasa/plugs", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET plugs = %d, body %s", rec.Code, rec.Body)
	}

	var plugs []kasaPlugResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &plugs); err != nil {
		t.Fatalf("decode plugs: %v", err)
	}

	if len(plugs) != 2 {
		t.Fatalf("plug list = %+v, want 2 plugs", plugs)
	}

	if plugs[0].ID != "plug-1" || plugs[0].Alias != "Christmas Lights" ||
		plugs[0].Model != "HS100" || plugs[0].IP != "10.0.0.11" || !plugs[0].On {
		t.Errorf("plug 0 = %+v, want the discovered Christmas Lights", plugs[0])
	}

	if plugs[1].ID != "plug-2" || plugs[1].On {
		t.Errorf("plug 1 = %+v, want the discovered Bedroom TV, off", plugs[1])
	}

	// With no discovery yet, the list is empty and not an error.
	_, fresh := newKasaTestAPI(t, &fakeKasaClient{})
	rec = performJSONRequest(t, fresh, http.MethodGet, "/api/v1/devices/kasa/plugs", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET empty plugs = %d, body %s", rec.Code, rec.Body)
	}

	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("empty plug list = %s, want []", rec.Body)
	}
}

func TestKasaAPISwitchOnOff(t *testing.T) {
	client := &fakeKasaClient{
		plugs: []kasa.Plug{
			{ID: "plug-1", Alias: "Christmas Lights", Model: "HS100", IP: "10.0.0.11"},
		},
	}
	service, handler := newKasaTestAPI(t, client)

	if err := service.Discover(context.Background()); err != nil {
		t.Fatalf("seed discovery failed: %v", err)
	}

	rec := performJSONRequest(
		t, handler, http.MethodPost, "/api/v1/devices/kasa/plugs/on",
		`{"plugId":"plug-1"}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("switch on = %d, body %s", rec.Code, rec.Body)
	}

	rec = performJSONRequest(
		t, handler, http.MethodPost, "/api/v1/devices/kasa/plugs/off",
		`{"plugId":"plug-1"}`,
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("switch off = %d, body %s", rec.Code, rec.Body)
	}

	if len(client.switchedOn) != 1 || client.switchedOn[0] != "plug-1" {
		t.Errorf("switchedOn = %v, want [plug-1]", client.switchedOn)
	}

	if len(client.switchedOff) != 1 || client.switchedOff[0] != "plug-1" {
		t.Errorf("switchedOff = %v, want [plug-1]", client.switchedOff)
	}
}

func TestKasaAPISwitchUnknownPlug(t *testing.T) {
	client := &fakeKasaClient{
		plugs: []kasa.Plug{
			{ID: "plug-1", Alias: "Christmas Lights", Model: "HS100", IP: "10.0.0.11"},
		},
	}
	service, handler := newKasaTestAPI(t, client)

	if err := service.Discover(context.Background()); err != nil {
		t.Fatalf("seed discovery failed: %v", err)
	}

	for _, path := range []string{
		"/api/v1/devices/kasa/plugs/on",
		"/api/v1/devices/kasa/plugs/off",
	} {
		rec := performJSONRequest(
			t, handler, http.MethodPost, path, `{"plugId":"plug-404"}`,
		)

		if rec.Code != http.StatusNotFound {
			t.Errorf("POST %s with unknown plug = %d, body %s",
				path, rec.Code, rec.Body)
		}
	}

	if len(client.switchedOn) != 0 || len(client.switchedOff) != 0 {
		t.Errorf("unknown plug reached the client: on=%v off=%v",
			client.switchedOn, client.switchedOff)
	}

	// A switch failure other than not-found surfaces as 503, like the
	// Hue handlers report unreachable devices.
	client.setError = errors.New("connection refused")
	rec := performJSONRequest(
		t, handler, http.MethodPost, "/api/v1/devices/kasa/plugs/on",
		`{"plugId":"plug-1"}`,
	)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("switch on with client failure = %d, body %s", rec.Code, rec.Body)
	}

	// An empty plug ID is a malformed request, not a missing plug.
	rec = performJSONRequest(
		t, handler, http.MethodPost, "/api/v1/devices/kasa/plugs/on",
		`{"plugId":""}`,
	)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("switch on with empty plugId = %d, body %s", rec.Code, rec.Body)
	}
}
