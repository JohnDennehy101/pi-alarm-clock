package chromecastapp

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecast"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/fsutil"
)

type persistedCastSelection struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name,omitempty"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
}

func (s *ChromecastService) Restore(ctx context.Context) error {
	persisted := s.readPersistedSelection()
	if persisted == nil {
		_, err := s.Discover(ctx)
		return err
	}

	device := s.seedRestoredDevice(persisted)

	if err := s.verifyConnection(ctx, device); err == nil {
		return s.markRestoredConnected(ctx, device)
	}

	return s.restoreUnverified(ctx, device)
}

// seedRestoredDevice rebuilds the persisted selection as a Device and
// seeds it as the only known device, so verification and connection
// can address it before rediscovery.
func (s *ChromecastService) seedRestoredDevice(persisted *persistedCastSelection) chromecast.Device {
	device := chromecast.Device{
		ID:   persisted.DeviceID,
		Name: persisted.Name,
		IP:   persisted.IP,
		Port: persisted.Port,
	}

	s.mu.Lock()
	s.devices = []chromecast.Device{device}
	s.mu.Unlock()

	return device
}

// markRestoredConnected records the verified device as the connected
// selection and refreshes the device list, logging a refresh failure
// without failing the restore.
func (s *ChromecastService) markRestoredConnected(ctx context.Context, device chromecast.Device) error {
	s.mu.Lock()
	s.selectedDeviceID = device.ID
	s.connected = true
	s.available = true
	s.lastError = ""
	s.mu.Unlock()

	if _, listErr := s.Discover(ctx); listErr != nil {
		log.Printf("Chromecast: refreshing device list failed: %v", listErr)
	}

	return nil
}

// restoreUnverified refreshes the device list after a failed
// verification, then connects to the persisted device by ID so the
// dial resolves through the freshly discovered address.
func (s *ChromecastService) restoreUnverified(ctx context.Context, device chromecast.Device) error {
	if _, err := s.Discover(ctx); err != nil {
		return err
	}

	return s.Connect(ctx, device.ID)
}

func (s *ChromecastService) readPersistedSelection() *persistedCastSelection {
	if s.persistPath == "" {
		return nil
	}

	data, err := os.ReadFile(s.persistPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("Chromecast: reading persisted selection: %v", err)
		}

		return nil
	}

	var persisted persistedCastSelection

	if err := json.Unmarshal(data, &persisted); err != nil {
		log.Printf("Chromecast: parsing persisted selection: %v", err)
		return nil
	}

	if !persisted.usable() {
		return nil
	}

	return &persisted
}

// usable reports whether a persisted selection carries everything a
// restore needs: a device ID, an address, and a port.
func (p persistedCastSelection) usable() bool {
	return p.DeviceID != "" && p.IP != "" && p.Port != 0
}

func (s *ChromecastService) persistSelection(device chromecast.Device) {
	if s.persistPath == "" {
		return
	}

	data, err := json.Marshal(persistedCastSelection{
		DeviceID: device.ID,
		Name:     device.Name,
		IP:       device.IP,
		Port:     device.Port,
	})
	if err != nil {
		log.Printf("Chromecast: encoding persisted selection: %v", err)
		return
	}

	if err := fsutil.WriteFileAtomic(s.persistPath, data, 0o600); err != nil {
		log.Printf("Chromecast: saving persisted selection: %v", err)
	}
}
