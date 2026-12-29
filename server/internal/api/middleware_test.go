package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/auth"
)

func newTestAuthStore(t *testing.T) *auth.Store {
	t.Helper()

	store, err := auth.OpenStore(t.TempDir() + "/devices.json")
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}

	return store
}

// okHandler is a stand-in protected handler that reports the device ID
// the middleware placed in the request context.
func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"deviceId": deviceIDFromContext(r.Context()),
		})
	})
}

func TestAuthMiddlewareMissingBearerToken(t *testing.T) {
	store := newTestAuthStore(t)
	handler := authMiddleware(okHandler(), store)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/health", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if body.Error != "missing bearer token" {
		t.Errorf("error = %q, want %q", body.Error, "missing bearer token")
	}
}

func TestAuthMiddlewareInvalidBearerToken(t *testing.T) {
	store := newTestAuthStore(t)
	handler := authMiddleware(okHandler(), store)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/health", nil)
	req.Header.Set("Authorization", "Bearer not-a-real-token")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}

	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if body.Error != "invalid bearer token" {
		t.Errorf("error = %q, want %q", body.Error, "invalid bearer token")
	}
}

func TestAuthMiddlewareValidTokenPassesDeviceID(t *testing.T) {
	store := newTestAuthStore(t)

	device, token, err := store.Pair("test-phone")
	if err != nil {
		t.Fatalf("Pair: %v", err)
	}

	handler := authMiddleware(okHandler(), store)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/health", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}

	var body struct {
		DeviceID string `json:"deviceId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("parse: %v", err)
	}

	if body.DeviceID != device.ID {
		t.Errorf("deviceId = %q, want %q", body.DeviceID, device.ID)
	}
}

func TestAuthMiddlewareRevokedTokenRejected(t *testing.T) {
	store := newTestAuthStore(t)

	device, token, err := store.Pair("test-phone")
	if err != nil {
		t.Fatalf("Pair: %v", err)
	}

	if !store.Revoke(device.ID) {
		t.Fatal("Revoke failed")
	}

	handler := authMiddleware(okHandler(), store)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/health", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 after revocation", rec.Code)
	}
}
