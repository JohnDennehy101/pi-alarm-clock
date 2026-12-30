package chromecastapp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecast"
)

// fakeDeviceDialer implements the deviceDialer port for tests. It
// returns scripted devices and errors, and records connect targets so
// tests assert the service dialed the right device without hardware.
type fakeDeviceDialer struct {
	discoverResult []chromecast.Device
	discoverErr    error

	findErr error

	connectResult boardSessionClient
	connectErr    error

	connectedDevices []chromecast.Device
}

func (f *fakeDeviceDialer) DiscoverDevices(ctx context.Context) ([]chromecast.Device, error) {
	if f.discoverErr != nil {
		return nil, f.discoverErr
	}
	return f.discoverResult, nil
}

func (f *fakeDeviceDialer) FindDevice(devices []chromecast.Device, deviceID string) (chromecast.Device, error) {
	if f.findErr != nil {
		return chromecast.Device{}, f.findErr
	}
	for _, d := range devices {
		if d.ID == deviceID {
			return d, nil
		}
	}
	return chromecast.Device{}, errors.New("not found")
}

func (f *fakeDeviceDialer) Connect(ctx context.Context, device chromecast.Device) (boardSessionClient, error) {
	if f.connectErr != nil {
		return nil, f.connectErr
	}
	f.connectedDevices = append(f.connectedDevices, device)
	if f.connectResult != nil {
		return f.connectResult, nil
	}
	return &fakeBoardSessionClient{}, nil
}

func testDevices() []chromecast.Device {
	return []chromecast.Device{
		{ID: "device-1", Name: "Living Room", IP: "10.0.0.21", Port: 8009},
		{ID: "device-2", Name: "Bedroom", IP: "10.0.0.22", Port: 8009},
	}
}

// Discover stores the dialed devices and marks the service available.
func TestDiscoverStoresDevices(t *testing.T) {
	dialer := &fakeDeviceDialer{discoverResult: testDevices()}
	s := NewChromecastServiceWithDialer("", dialer)

	devices, err := s.Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	if len(devices) != 2 {
		t.Fatalf("devices = %d, want 2", len(devices))
	}

	status := s.Status()
	if !status.Available {
		t.Error("available = false, want true after discovery")
	}
	if status.Error != "" {
		t.Errorf("error = %q, want empty", status.Error)
	}
}

// A discovery failure records the error and leaves the service
// unavailable.
func TestDiscoverFailureRecordsError(t *testing.T) {
	dialer := &fakeDeviceDialer{discoverErr: errors.New("network unreachable")}
	s := NewChromecastServiceWithDialer("", dialer)

	_, err := s.Discover(context.Background())
	if err == nil {
		t.Fatal("Discover succeeded, want error")
	}

	status := s.Status()
	if status.Available {
		t.Error("available = true, want false after failed discovery")
	}
	if status.Error == "" {
		t.Error("error = empty, want the discovery failure recorded")
	}
}

// Connect dials the device through the dialer, marks the service
// connected, and persists the selection.
func TestConnectDialsAndPersists(t *testing.T) {
	persistPath := filepath.Join(t.TempDir(), "cast-selection.json")
	dialer := &fakeDeviceDialer{discoverResult: testDevices()}
	s := NewChromecastServiceWithDialer(persistPath, dialer)

	if _, err := s.Discover(context.Background()); err != nil {
		t.Fatalf("Discover: %v", err)
	}

	if err := s.Connect(context.Background(), "device-1"); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	status := s.Status()
	if !status.Connected {
		t.Error("connected = false, want true")
	}
	if status.SelectedDeviceID != "device-1" {
		t.Errorf("selectedDeviceId = %q, want device-1", status.SelectedDeviceID)
	}

	if len(dialer.connectedDevices) != 1 || dialer.connectedDevices[0].ID != "device-1" {
		t.Errorf("dialed devices = %+v, want [device-1]", dialer.connectedDevices)
	}

	// The selection is persisted for the next Restore.
	if _, err := os.Stat(persistPath); err != nil {
		t.Errorf("persisted selection not written: %v", err)
	}
}

// Connect with a device ID not in the cached list falls back to
// discovery, then finds the device in the fresh results.
func TestConnectFallsBackToDiscovery(t *testing.T) {
	dialer := &fakeDeviceDialer{discoverResult: testDevices()}
	s := NewChromecastServiceWithDialer("", dialer)

	// No prior Discover — the device cache is empty, so Connect must
	// discover first.
	if err := s.Connect(context.Background(), "device-2"); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	if s.SelectedDevice() != "device-2" {
		t.Errorf("selectedDevice = %q, want device-2", s.SelectedDevice())
	}
}

// Connect fails when the dialer cannot reach the device.
func TestConnectDialFailure(t *testing.T) {
	dialer := &fakeDeviceDialer{
		discoverResult: testDevices(),
		connectErr:     errors.New("connection refused"),
	}
	s := NewChromecastServiceWithDialer("", dialer)

	if _, err := s.Discover(context.Background()); err != nil {
		t.Fatalf("Discover: %v", err)
	}

	err := s.Connect(context.Background(), "device-1")
	if err == nil {
		t.Fatal("Connect succeeded, want dial failure")
	}

	status := s.Status()
	if status.Connected {
		t.Error("connected = true, want false after dial failure")
	}
}

// Restore with no persisted selection just discovers devices.
func TestRestoreWithoutPersistedSelectionDiscovers(t *testing.T) {
	dialer := &fakeDeviceDialer{discoverResult: testDevices()}
	s := NewChromecastServiceWithDialer("", dialer)

	if err := s.Restore(context.Background()); err != nil {
		t.Fatalf("Restore: %v", err)
	}

	status := s.Status()
	if !status.Available {
		t.Error("available = false, want true after restore")
	}
	if status.Connected {
		t.Error("connected = true, want false (no persisted selection)")
	}
}

// Restore with a persisted selection verifies the connection through
// the dialer and marks the service connected.
func TestRestoreWithPersistedSelectionVerifiesConnection(t *testing.T) {
	persistPath := filepath.Join(t.TempDir(), "cast-selection.json")

	// First service: connect and persist.
	dialer := &fakeDeviceDialer{discoverResult: testDevices()}
	s1 := NewChromecastServiceWithDialer(persistPath, dialer)
	if _, err := s1.Discover(context.Background()); err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if err := s1.Connect(context.Background(), "device-1"); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	// Second service: restore from the persisted selection.
	dialer2 := &fakeDeviceDialer{discoverResult: testDevices()}
	s2 := NewChromecastServiceWithDialer(persistPath, dialer2)

	if err := s2.Restore(context.Background()); err != nil {
		t.Fatalf("Restore: %v", err)
	}

	status := s2.Status()
	if !status.Connected {
		t.Error("connected = false, want true after restore")
	}
	if status.SelectedDeviceID != "device-1" {
		t.Errorf("selectedDeviceId = %q, want device-1", status.SelectedDeviceID)
	}

	// The dialer was asked to verify the persisted device.
	if len(dialer2.connectedDevices) == 0 {
		t.Error("dialer never asked to connect during restore")
	}
}

// Restore falls back to discovery and reconnect when the persisted
// device fails verification (e.g. it changed IP while the server was
// down).
func TestRestoreFallsBackWhenVerificationFails(t *testing.T) {
	persistPath := filepath.Join(t.TempDir(), "cast-selection.json")

	// First service: connect and persist.
	dialer := &fakeDeviceDialer{discoverResult: testDevices()}
	s1 := NewChromecastServiceWithDialer(persistPath, dialer)
	if _, err := s1.Discover(context.Background()); err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if err := s1.Connect(context.Background(), "device-1"); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	// Second service: the persisted device's IP is stale, so the first
	// verification dial fails. The fallback path discovers and
	// reconnects.
	dialer2 := &fakeDeviceDialer{
		discoverResult: testDevices(),
		connectErr:     errors.New("stale IP"),
	}
	s2 := NewChromecastServiceWithDialer(persistPath, dialer2)

	// Restore should fail because the dialer always fails to connect.
	err := s2.Restore(context.Background())
	if err == nil {
		t.Fatal("Restore succeeded, want failure when dialer always fails")
	}
}

// Restore succeeds on the fallback path when the first verification
// dial fails but the reconnect succeeds.
func TestRestoreFallbackReconnectSucceeds(t *testing.T) {
	persistPath := filepath.Join(t.TempDir(), "cast-selection.json")

	// First service: connect and persist.
	dialer := &fakeDeviceDialer{discoverResult: testDevices()}
	s1 := NewChromecastServiceWithDialer(persistPath, dialer)
	if _, err := s1.Discover(context.Background()); err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if err := s1.Connect(context.Background(), "device-1"); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	// Second service: the first connect attempt fails (stale IP), but
	// the fallback reconnect succeeds.
	dialer2 := &failOnceDialer{
		fakeDeviceDialer: fakeDeviceDialer{discoverResult: testDevices()},
	}
	s2 := NewChromecastServiceWithDialer(persistPath, dialer2)

	if err := s2.Restore(context.Background()); err != nil {
		t.Fatalf("Restore: %v", err)
	}

	status := s2.Status()
	if !status.Connected {
		t.Error("connected = false, want true after fallback reconnect")
	}
}

// failOnceDialer fails the first Connect call and succeeds on
// subsequent calls, simulating a device that was unreachable at its
// persisted address but responds after rediscovery.
type failOnceDialer struct {
	fakeDeviceDialer
	connectCalls int
}

func (f *failOnceDialer) Connect(ctx context.Context, device chromecast.Device) (boardSessionClient, error) {
	f.connectCalls++
	if f.connectCalls == 1 {
		return nil, errors.New("stale IP")
	}
	return f.fakeDeviceDialer.Connect(ctx, device)
}
