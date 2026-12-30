package chromecastapp

import (
	"context"
	"fmt"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/board"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/chromecast"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/hueapp"
)

type ChromecastStatus struct {
	Available        bool   `json:"available"`
	Connected        bool   `json:"connected"`
	SelectedDeviceID string `json:"selectedDeviceId,omitempty"`
	Error            string `json:"error,omitempty"`
}

type ChromecastService struct {
	mu sync.Mutex

	devices          []chromecast.Device
	selectedDeviceID string
	connected        bool
	available        bool
	lastError        string
	persistPath      string

	// dialer abstracts the chromecast adapter's discovery, lookup, and
	// dial functions so tests inject a fake without hardware.
	dialer deviceDialer

	boardProvider board.BoardProvider
	busStopNumber string

	hue           *hueapp.HueService
	festiveLights func(time.Time) ([]string, int, bool)

	// resumeBoardSession reconnects and reloads a frame after a load
	// failure, relaunching the receiver app on the fresh connection.
	// Defaults to connectBoardRetry (bounded retries); tests replace it.
	resumeBoardSession func(ctx context.Context, deviceID, imageURL string) (boardSessionClient, error)

	clipCast clipCast
}

func NewChromecastService(persistPath string) *ChromecastService {
	s := &ChromecastService{
		persistPath: persistPath,
		dialer:      adapterDialer{},
	}

	// The production backend casts through this same service.
	s.clipCast = serviceClipCast{service: s}
	s.resumeBoardSession = func(
		ctx context.Context,
		deviceID, imageURL string,
	) (boardSessionClient, error) {
		return s.connectBoardRetry(ctx, deviceID, imageURL)
	}

	return s
}

// NewChromecastServiceWithDialer wires a device dialer into the service
// so tests drive discovery, lookup, and connect through a fake without
// hardware. The interface is unexported; Go's structural interfaces let
// a fake defined outside the package satisfy it.
func NewChromecastServiceWithDialer(
	persistPath string,
	dialer deviceDialer,
) *ChromecastService {
	s := NewChromecastService(persistPath)
	s.dialer = dialer

	return s
}

// NewChromecastServiceWithClipCast wires a clip-cast backend into the
// service so tests record the cast target without hardware. The
// interface is unexported; Go's structural interfaces let a fake defined
// outside the package satisfy it, mirroring NewKasaService's injection.
func NewChromecastServiceWithClipCast(
	persistPath string,
	cast clipCast,
) *ChromecastService {
	s := NewChromecastService(persistPath)
	s.clipCast = cast

	return s
}

func (s *ChromecastService) SetBoardProvider(provider board.BoardProvider) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.boardProvider = provider
}

func (s *ChromecastService) SetBusStopNumber(stopNumber string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.busStopNumber = stopNumber
}

func (s *ChromecastService) Discover(
	ctx context.Context,
) ([]chromecast.Device, error) {
	devices, err := s.dialer.DiscoverDevices(ctx)
	if err != nil {
		s.mu.Lock()
		s.lastError = err.Error()
		s.mu.Unlock()

		return nil, fmt.Errorf("discovering Chromecast devices: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.devices = devices
	s.available = true
	s.lastError = ""

	return append([]chromecast.Device(nil), devices...), nil
}

func (s *ChromecastService) Devices() []chromecast.Device {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]chromecast.Device(nil), s.devices...)
}

func (s *ChromecastService) Connect(
	ctx context.Context,
	deviceID string,
) error {
	device, err := s.device(ctx, deviceID)
	if err != nil {
		return err
	}

	if err := s.verifyConnection(ctx, device); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.selectedDeviceID = device.ID
	s.connected = true
	s.lastError = ""

	s.persistSelection(device)

	return nil
}

func (s *ChromecastService) verifyConnection(
	ctx context.Context,
	device chromecast.Device,
) error {
	client, err := s.dialer.Connect(ctx, device)
	if err != nil {
		s.mu.Lock()
		s.lastError = err.Error()
		s.mu.Unlock()

		return err
	}

	defer func() { _ = client.Close() }()

	return nil
}

func (s *ChromecastService) SelectedDevice() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.selectedDeviceID
}

func (s *ChromecastService) Status() ChromecastStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	return ChromecastStatus{
		Available:        s.available,
		Connected:        s.connected,
		SelectedDeviceID: s.selectedDeviceID,
		Error:            s.lastError,
	}
}

func recoverCastPanic(scope string) {
	if r := recover(); r != nil {
		// The stack is the only way to localise a cast panic: the cast
		// client and the forked go-chromecast library both hide
		// failures behind a bare recovered error otherwise.
		log.Printf("Chromecast: recovered from panic in %s: %v\n%s", scope, r, debug.Stack())
	}
}

// deviceDialer abstracts the chromecast adapter's discovery, lookup, and
// dial functions so tests inject a fake without hardware. The production
// implementation (adapterDialer) delegates to the chromecast package.
type deviceDialer interface {
	DiscoverDevices(ctx context.Context) ([]chromecast.Device, error)
	FindDevice(devices []chromecast.Device, deviceID string) (chromecast.Device, error)
	Connect(ctx context.Context, device chromecast.Device) (boardSessionClient, error)
}

// adapterDialer is the production deviceDialer: it delegates to the
// chromecast adapter package.
type adapterDialer struct{}

func (adapterDialer) DiscoverDevices(ctx context.Context) ([]chromecast.Device, error) {
	return chromecast.DiscoverDevices(ctx)
}

func (adapterDialer) FindDevice(devices []chromecast.Device, deviceID string) (chromecast.Device, error) {
	return chromecast.FindDevice(devices, deviceID)
}

func (adapterDialer) Connect(ctx context.Context, device chromecast.Device) (boardSessionClient, error) {
	return chromecast.Connect(ctx, device)
}

func (s *ChromecastService) connectBoard(
	ctx context.Context,
	deviceID string,
) (boardSessionClient, error) {
	device, err := s.device(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	return s.dialer.Connect(ctx, device)
}

func (s *ChromecastService) device(
	ctx context.Context,
	deviceID string,
) (chromecast.Device, error) {
	s.mu.Lock()
	devices := append([]chromecast.Device(nil), s.devices...)
	s.mu.Unlock()

	device, err := s.dialer.FindDevice(devices, deviceID)
	if err == nil {
		return device, nil
	}

	devices, err = s.Discover(ctx)
	if err != nil {
		return chromecast.Device{}, fmt.Errorf(
			"chromecast device %q not found: %w",
			deviceID,
			err,
		)
	}

	return s.dialer.FindDevice(devices, deviceID)
}
