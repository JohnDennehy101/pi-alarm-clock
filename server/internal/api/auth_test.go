package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/auth"
)

// sendPairRequest sends a pairing request from the given remote address.
func sendPairRequest(t *testing.T, handler http.Handler, remoteAddr, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/api/v1/auth/pair", strings.NewReader(body))
	req.RemoteAddr = remoteAddr
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestPairingRejectsNonLocalAddress(t *testing.T) {
	store := newTestAuthStore(t)
	handler := http.HandlerFunc(NewPairingHandler("123456", store).Pair)

	rec := sendPairRequest(t, handler, "203.0.113.10:12345", `{"pin":"123456","deviceName":"phone"}`)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if !strings.Contains(body.Error, "non-local") {
		t.Errorf("error = %q, want it to name the non-local rejection", body.Error)
	}
}

func TestPairingRejectsInvalidJSON(t *testing.T) {
	store := newTestAuthStore(t)
	handler := http.HandlerFunc(NewPairingHandler("123456", store).Pair)

	rec := sendPairRequest(t, handler, "192.168.1.10:12345", `not json`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestPairingRejectsInvalidDeviceName(t *testing.T) {
	store := newTestAuthStore(t)
	handler := http.HandlerFunc(NewPairingHandler("123456", store).Pair)

	// Empty device name.
	rec := sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"123456","deviceName":""}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty name: status = %d, want 400", rec.Code)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !strings.Contains(body.Error, "deviceName") {
		t.Errorf("error = %q, want it to name the deviceName field", body.Error)
	}

	// Over-long device name.
	longName := strings.Repeat("x", 65)
	rec = sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"123456","deviceName":"`+longName+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("long name: status = %d, want 400", rec.Code)
	}
}

func TestPairingRejectsWrongPIN(t *testing.T) {
	store := newTestAuthStore(t)
	handler := http.HandlerFunc(NewPairingHandler("123456", store).Pair)

	rec := sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"000000","deviceName":"phone"}`)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if body.Error != "invalid PIN" {
		t.Errorf("error = %q, want %q", body.Error, "invalid PIN")
	}
}

func TestPairingLockoutAfterMaxFailures(t *testing.T) {
	store := newTestAuthStore(t)
	handler := http.HandlerFunc(NewPairingHandler("123456", store).Pair)

	// The first maxPairFailures-1 wrong attempts answer 401; the
	// maxPairFailures-th wrong attempt trips the lockout and answers 429.
	for i := 0; i < maxPairFailures-1; i++ {
		rec := sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"000000","deviceName":"phone"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: status = %d, want 401", i+1, rec.Code)
		}
	}

	// The final allowed failure locks the address out.
	rec := sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"000000","deviceName":"phone"}`)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("lockout status = %d, want 429", rec.Code)
	}

	// Even the correct PIN is now rejected while locked.
	rec = sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"123456","deviceName":"phone"}`)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("locked status = %d, want 429", rec.Code)
	}

	if retry := rec.Header().Get("Retry-After"); retry == "" {
		t.Error("Retry-After header missing on locked response")
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if !strings.Contains(body.Error, "too many") {
		t.Errorf("error = %q, want it to name the lockout", body.Error)
	}
}

func TestPairingSuccessReturnsDeviceAndToken(t *testing.T) {
	store := newTestAuthStore(t)
	handler := http.HandlerFunc(NewPairingHandler("123456", store).Pair)

	rec := sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"123456","deviceName":"phone"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body)
	}

	var body struct {
		DeviceID string `json:"deviceId"`
		Token    string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if body.DeviceID == "" || body.Token == "" {
		t.Fatalf("body = %+v, want deviceId and token", body)
	}

	// The returned token authenticates against the store.
	if _, ok := store.Verify(body.Token); !ok {
		t.Error("returned token does not verify against the store")
	}
}

func TestPairingSuccessClearsFailures(t *testing.T) {
	store := newTestAuthStore(t)
	handler := http.HandlerFunc(NewPairingHandler("123456", store).Pair)

	// Accumulate some failures, then succeed — the failure count resets.
	for i := 0; i < maxPairFailures-1; i++ {
		sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"000000","deviceName":"phone"}`)
	}

	rec := sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"123456","deviceName":"phone"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}

	// A wrong PIN after the success starts counting from zero again.
	rec = sendPairRequest(t, handler, "192.168.1.10:12345", `{"pin":"000000","deviceName":"phone"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (not locked out)", rec.Code)
	}
}

func TestListDevicesReturnsPairedDevices(t *testing.T) {
	store := newTestAuthStore(t)

	if _, _, err := store.Pair("phone"); err != nil {
		t.Fatalf("Pair: %v", err)
	}
	if _, _, err := store.Pair("tablet"); err != nil {
		t.Fatalf("Pair: %v", err)
	}

	a := &API{devices: store}

	rec := httptest.NewRecorder()
	a.listDevices(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/devices", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var devices []auth.Device
	if err := json.Unmarshal(rec.Body.Bytes(), &devices); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if len(devices) != 2 {
		t.Fatalf("devices = %d, want 2", len(devices))
	}

	for _, d := range devices {
		if d.TokenHash != "" {
			t.Errorf("device %s leaks tokenHash", d.ID)
		}
	}
}

func TestListDevicesEmpty(t *testing.T) {
	store := newTestAuthStore(t)
	a := &API{devices: store}

	rec := httptest.NewRecorder()
	a.listDevices(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/devices", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var devices []auth.Device
	if err := json.Unmarshal(rec.Body.Bytes(), &devices); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if len(devices) != 0 {
		t.Errorf("devices = %d, want 0", len(devices))
	}
}

func TestRevokeDeviceSuccess(t *testing.T) {
	store := newTestAuthStore(t)

	device, token, err := store.Pair("phone")
	if err != nil {
		t.Fatalf("Pair: %v", err)
	}

	a := &API{devices: store}

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v1/devices/{id}", a.revokeDevice)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodDelete, "/api/v1/devices/"+device.ID, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	// The revoked token no longer authenticates.
	if _, ok := store.Verify(token); ok {
		t.Error("revoked token still verifies")
	}
}

func TestRevokeDeviceUnknown(t *testing.T) {
	store := newTestAuthStore(t)
	a := &API{devices: store}

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v1/devices/{id}", a.revokeDevice)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodDelete, "/api/v1/devices/no-such-id", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if body.Error != "unknown device" {
		t.Errorf("error = %q, want %q", body.Error, "unknown device")
	}
}
