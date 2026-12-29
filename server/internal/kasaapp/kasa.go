package kasaapp

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
)

// kasaClient is the client-facing behaviour the Kasa service needs from
// the internal/kasa adapter: LAN discovery and relay switching. The
// service depends on this interface instead of the concrete adapter so
// service tests run without hardware; in production the real
// *kasa.Client satisfies it (asserted below).
type kasaClient interface {
	// Discover broadcasts the legacy UDP 9999 probe and returns the
	// plugs that answered, ordered by ID.
	Discover(ctx context.Context) ([]kasa.Plug, error)

	// SetRelayState switches the named plug on or off over a fresh
	// TCP 9999 connection.
	SetRelayState(ctx context.Context, plug kasa.Plug, on bool) error
}

// Compile-time check that the real adapter satisfies the interface.
var _ kasaClient = (*kasa.Client)(nil)

// ErrKasaPlugNotFound is returned when a switch request names a plug
// the service has not discovered. The device API maps it to a 404.
var ErrKasaPlugNotFound = errors.New("Kasa plug not found")

// KasaStatus reports the Kasa service's state through the device API,
// mirroring HueStatus.
type KasaStatus struct {
	Available bool   `json:"available"`
	Connected bool   `json:"connected"`
	Error     string `json:"error,omitempty"`
}

// KasaService discovers Kasa smart plugs on the LAN and switches them,
// holding the discovered-plug cache behind a mutex (mirroring
// HueService). Alarms reference plugs by the stable deviceId that
// discovery returns.
type KasaService struct {
	mu sync.RWMutex

	client kasaClient

	plugs     []kasa.Plug
	available bool
	lastError string
}

func NewKasaService(client kasaClient) *KasaService {
	return &KasaService{client: client}
}

// Discover replaces the discovered-plug cache with a fresh discovery.
// A successful discovery marks the service available and clears the
// last error; a failed discovery marks it unavailable and records the
// error without touching the cache, so the last known plug list
// survives a transient network failure. The returned error wraps the
// client's for callers that need to distinguish causes.
func (s *KasaService) Discover(ctx context.Context) error {
	plugs, err := s.client.Discover(ctx)
	if err != nil {
		s.mu.Lock()
		s.available = false
		s.lastError = err.Error()
		s.mu.Unlock()

		return fmt.Errorf("discovering Kasa plugs: %w", err)
	}

	s.mu.Lock()
	s.plugs = plugs
	s.available = true
	s.lastError = ""
	s.mu.Unlock()

	return nil
}

// Status reports availability, connection, and the last discovery
// error, for the device API's status endpoint.
func (s *KasaService) Status() KasaStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return KasaStatus{
		Available: s.available,
		Connected: s.client != nil,
		Error:     s.lastError,
	}
}

// Plugs returns a copy of the plugs found by the last successful
// Discover, ordered by ID.
func (s *KasaService) Plugs() []kasa.Plug {
	s.mu.RLock()
	defer s.mu.RUnlock()

	plugs := make([]kasa.Plug, len(s.plugs))
	copy(plugs, s.plugs)

	return plugs
}

// SwitchOn switches the named plug on. Unknown IDs fail with
// ErrKasaPlugNotFound.
func (s *KasaService) SwitchOn(ctx context.Context, plugID string) error {
	return s.switchPlug(ctx, plugID, true)
}

// SwitchOff switches the named plug off. Unknown IDs fail with
// ErrKasaPlugNotFound.
func (s *KasaService) SwitchOff(ctx context.Context, plugID string) error {
	return s.switchPlug(ctx, plugID, false)
}

// switchPlug finds the named plug in the cache and switches it over
// the client. The cache lock is released before the network call so a
// slow plug never blocks a concurrent rediscovery. After a successful
// switch the cached plug's On is updated in place, so a plugs read
// taken without an intervening rediscovery reflects the new state.
func (s *KasaService) switchPlug(
	ctx context.Context,
	plugID string,
	on bool,
) error {
	target, found := s.findPlug(plugID)
	if !found {
		return fmt.Errorf("switching Kasa plug %s: %w", plugID, ErrKasaPlugNotFound)
	}

	if err := s.client.SetRelayState(ctx, target, on); err != nil {
		return fmt.Errorf("switching Kasa plug %s: %w", plugID, err)
	}

	s.markPlugState(plugID, on)

	return nil
}

// findPlug looks up a plug in the discovered cache, answering false
// when the ID is unknown.
func (s *KasaService) findPlug(plugID string) (kasa.Plug, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, plug := range s.plugs {
		if plug.ID == plugID {
			return plug, true
		}
	}

	return kasa.Plug{}, false
}

// markPlugState updates a cached plug's On after a successful switch.
func (s *KasaService) markPlugState(plugID string, on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, plug := range s.plugs {
		if plug.ID == plugID {
			s.plugs[i].On = on
			break
		}
	}
}
