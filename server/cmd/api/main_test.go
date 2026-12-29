package main

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/config"
)

// listenAndServe starts the server on an ephemeral port and returns the
// listener so tests can close it.
func listenAndServe(srv *http.Server) (net.Listener, error) {
	var lc net.ListenConfig
	listener, err := lc.Listen(context.Background(), "tcp", srv.Addr)
	if err != nil {
		return nil, err
	}

	go func() {
		_ = srv.Serve(listener)
	}()

	return listener, nil
}

func TestNewServerTimeouts(t *testing.T) {
	handler := http.NewServeMux()
	srv := newServer(8080, handler)

	if srv.Addr != ":8080" {
		t.Errorf("Addr = %q, want %q", srv.Addr, ":8080")
	}
	if srv.ReadHeaderTimeout != 5*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, want 5s", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout != 10*time.Second {
		t.Errorf("ReadTimeout = %v, want 10s", srv.ReadTimeout)
	}
	if srv.WriteTimeout != 30*time.Second {
		t.Errorf("WriteTimeout = %v, want 30s", srv.WriteTimeout)
	}
	if srv.IdleTimeout != 60*time.Second {
		t.Errorf("IdleTimeout = %v, want 60s", srv.IdleTimeout)
	}
}

func TestNewBasemapProviderNoToken(t *testing.T) {
	cfg := &config.Config{MapboxToken: ""}
	provider := newBasemapProvider(cfg)
	if provider != nil {
		t.Error("expected nil provider when MapboxToken is empty")
	}
}

func TestNewBasemapProviderWithToken(t *testing.T) {
	cfg := &config.Config{
		MapboxToken: "test-token",
		DataDir:     t.TempDir(),
	}
	provider := newBasemapProvider(cfg)
	if provider == nil {
		t.Error("expected non-nil provider when MapboxToken is set")
	}
}

func TestShutdownServersGraceful(t *testing.T) {
	srv := newServer(0, http.NewServeMux())

	// Start the server on an ephemeral port.
	listener, err := listenAndServe(srv)
	if err != nil {
		t.Fatalf("starting server: %v", err)
	}
	defer func() { _ = listener.Close() }()

	// Shutdown should complete without error.
	if err := shutdownServers(srv); err != nil {
		t.Errorf("shutdownServers: %v", err)
	}
}

func TestShutdownServersMultiple(t *testing.T) {
	srv1 := newServer(0, http.NewServeMux())
	srv2 := newServer(0, http.NewServeMux())

	l1, err := listenAndServe(srv1)
	if err != nil {
		t.Fatalf("starting server 1: %v", err)
	}
	defer func() { _ = l1.Close() }()

	l2, err := listenAndServe(srv2)
	if err != nil {
		t.Fatalf("starting server 2: %v", err)
	}
	defer func() { _ = l2.Close() }()

	if err := shutdownServers(srv1, srv2); err != nil {
		t.Errorf("shutdownServers: %v", err)
	}
}

func TestShutdownServersAlreadyClosed(t *testing.T) {
	srv := newServer(0, http.NewServeMux())

	// Shutdown a server that was never started — should not panic.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_ = ctx // shutdownServers uses its own context
	if err := shutdownServers(srv); err != nil {
		// Shutting down a non-started server may return ErrServerClosed
		// wrapped or nil depending on Go version; both are acceptable.
		t.Logf("shutdown of non-started server returned: %v", err)
	}
}
