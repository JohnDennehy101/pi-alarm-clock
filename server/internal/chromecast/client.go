package chromecast

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/vishen/go-chromecast/application"
	pb "github.com/vishen/go-chromecast/cast/proto"
	"github.com/vishen/go-chromecast/dns"
)

const (
	// discoveryTimeout bounds how long mDNS discovery listens for cast
	// devices before giving up.
	discoveryTimeout = 5 * time.Second

	// connectionRetries limits how often the cast connection is retried
	// when the device is unreachable (each retry waits 2 seconds).
	connectionRetries = 2
)

type Device struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	IP   string `json:"ip"`
	Port int    `json:"port"`
}

func DiscoverDevices(ctx context.Context) ([]Device, error) {
	ctx, cancel := context.WithTimeout(ctx, discoveryTimeout)
	defer cancel()

	entries, err := dns.DiscoverCastDNSEntries(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("discovering Chromecast devices: %w", err)
	}

	return collectDevices(entries)
}

// collectDevices drains the discovered mDNS entries into the sorted
// device list, deduplicating by ID and skipping incomplete entries.
func collectDevices(entries <-chan dns.CastEntry) ([]Device, error) {
	devicesByID := make(map[string]Device)

	for entry := range entries {
		device := deviceFromEntry(entry)
		if !usableDevice(device) {
			continue
		}

		devicesByID[device.ID] = device
	}

	devices := make([]Device, 0, len(devicesByID))
	for _, device := range devicesByID {
		devices = append(devices, device)
	}

	if len(devices) == 0 {
		return nil, errors.New("no Chromecast devices found")
	}

	sortDevices(devices)

	return devices, nil
}

// deviceFromEntry maps one mDNS entry to a Device.
func deviceFromEntry(entry dns.CastEntry) Device {
	return Device{
		ID:   entry.GetUUID(),
		Name: entry.GetName(),
		IP:   entry.GetAddr(),
		Port: entry.GetPort(),
	}
}

// usableDevice reports whether a discovered device carries everything
// a connection needs: an ID, an address, and a port.
func usableDevice(device Device) bool {
	return device.ID != "" && device.IP != "" && device.Port != 0
}

// sortDevices orders devices by lower-case name, breaking ties by ID.
func sortDevices(devices []Device) {
	sort.Slice(devices, func(i, j int) bool {
		nameI := strings.ToLower(devices[i].Name)
		nameJ := strings.ToLower(devices[j].Name)

		if nameI == nameJ {
			return devices[i].ID < devices[j].ID
		}

		return nameI < nameJ
	})
}

func FindDevice(devices []Device, deviceID string) (Device, error) {
	for _, device := range devices {
		if device.ID == deviceID {
			return device, nil
		}
	}

	return Device{}, fmt.Errorf("chromecast device %q not found", deviceID)
}

type Client struct {
	app *application.Application
}

type receiverAppState struct {
	mu      sync.Mutex
	lastApp string
}

func (s *receiverAppState) handleStatus(payload []byte) {
	var status struct {
		Status struct {
			Applications []struct {
				AppID       string `json:"appId"`
				DisplayName string `json:"displayName"`
			} `json:"applications"`
		} `json:"status"`
	}
	if err := json.Unmarshal(payload, &status); err != nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if len(status.Status.Applications) == 0 {
		if s.lastApp != "" {
			log.Printf("Chromecast: receiver has no running app (backdrop)")
			s.lastApp = ""
		}
		return
	}

	// Match the library: take the last application in the list.
	app := status.Status.Applications[len(status.Status.Applications)-1]

	if app.AppID != s.lastApp {
		log.Printf(
			"Chromecast: receiver app is %q (%q)",
			app.AppID,
			app.DisplayName,
		)
		s.lastApp = app.AppID
	}
}

func parseCastMessageType(msg *pb.CastMessage) (payload []byte, msgType string, ok bool) {
	if msg == nil || msg.PayloadUtf8 == nil {
		return nil, "", false
	}

	payload = []byte(*msg.PayloadUtf8)

	var header struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(payload, &header); err != nil || header.Type == "" {
		return nil, "", false
	}

	return payload, header.Type, true
}

func newReceiverEventWatcher() application.CastMessageFunc {
	state := &receiverAppState{}

	return func(msg *pb.CastMessage) {
		payload, msgType, ok := parseCastMessageType(msg)
		if !ok {
			return
		}

		switch msgType {
		case "CLOSE":
			log.Printf("Chromecast: receiver closed the app session")
		case "LOAD_FAILED", "LOAD_CANCELLED":
			log.Printf("Chromecast: receiver reported %s for a media load", msgType)
		case "RECEIVER_STATUS":
			state.handleStatus(payload)
		}
	}
}

func Connect(ctx context.Context, device Device) (*Client, error) {
	if net.ParseIP(device.IP) == nil {
		return nil, fmt.Errorf("invalid Chromecast IP address: %s", device.IP)
	}

	if device.Port <= 0 {
		return nil, fmt.Errorf("invalid Chromecast port: %d", device.Port)
	}

	app := application.NewApplication(
		application.WithCacheDisabled(true),
		application.WithConnectionRetries(connectionRetries),
	)

	app.AddMessageFunc(newReceiverEventWatcher())

	if err := app.Start(device.IP, device.Port); err != nil {
		_ = app.Close(false)
		return nil, fmt.Errorf("connecting to Chromecast %q: %w", device.Name, err)
	}

	return &Client{app: app}, nil
}

// boardFramePlaybackDuration is how long one frame queue item plays
// before REPEAT_ALL restarts it. The repeat keeps the media session
// PLAYING between frame refreshes, so the device's backdrop timer
// never arms even if a refresh is late.
const boardFramePlaybackDuration = time.Minute

// LoadImage loads a board frame as a repeating slideshow-queue item
// rather than a plain media LOAD. The Default Media Receiver parks
// plain image LOADs in a PAUSED media session, which lets the device's
// backdrop timer arm and drop the board mid-window; a repeating queue
// item reports PLAYING, so the receiver holds the frame for the whole
// display window. Board frames are PNGs rendered by the board service.
func (c *Client) LoadImage(ctx context.Context, uri string) error {
	return c.loadMedia(ctx, uri, "image", func() error {
		return c.app.QueueLoadURL(uri, "image/png", boardFramePlaybackDuration)
	})
}

// LoadVideo plays a silent mp4 clip through the Default Media Receiver,
// mirroring LoadVideo duration handling in the board cast loop.
func (c *Client) LoadVideo(ctx context.Context, uri string) error {
	return c.loadMedia(ctx, uri, "video", func() error {
		return c.app.Load(uri, 0, "video/mp4", false, true, false)
	})
}

// loadMedia runs one media load behind the shared guards: the URI must
// be non-empty, the context must not be cancelled, and a load failure
// wraps with the media kind's message.
func (c *Client) loadMedia(ctx context.Context, uri, kind string, load func() error) error {
	if uri == "" {
		return fmt.Errorf("%s URI cannot be empty", kind)
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	if err := load(); err != nil {
		return fmt.Errorf("loading %s on Chromecast: %w", kind, err)
	}

	return nil
}

func (c *Client) Stop() error {
	if err := c.app.Stop(); err != nil {
		return fmt.Errorf("stopping Chromecast: %w", err)
	}

	return nil
}

func (c *Client) Close() error {
	return c.app.Close(false)
}
