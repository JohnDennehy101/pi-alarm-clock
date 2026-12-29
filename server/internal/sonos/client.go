package sonos

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/huin/goupnp"
	"github.com/huin/goupnp/dcps/av1"
)

const (
	sonosDeviceType = "urn:schemas-upnp-org:device:ZonePlayer:1"

	deviceDescriptionPath = "/xml/device_description.xml"

	devicePropertiesPath = "/DeviceProperties/Control"

	devicePropertiesSOAPAction = `"urn:schemas-upnp-org:service:DeviceProperty:1#GetZoneAttributes"`

	instanceID uint32 = 0
	channel           = "Master"

	sonosHTTPTimeout = 2 * time.Second
)

var sonosHTTPClient = &http.Client{
	Timeout: sonosHTTPTimeout,
}

// httpDoer is the subset of http.Client used by the Sonos SOAP calls, so
// tests can inject a fake transport.
type httpDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// soapClient performs the raw HTTP SOAP calls against a speaker. The
// package-level sonosHTTPClient is the production default; tests inject
// a fake via the package-level setter or by calling the parse functions
// directly.
var soapHTTPClient httpDoer = sonosHTTPClient

type Speaker struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	IP               string `json:"ip"`
	Manufacturer     string `json:"manufacturer,omitempty"`
	ModelName        string `json:"modelName,omitempty"`
	ModelNumber      string `json:"modelNumber,omitempty"`
	ModelDescription string `json:"modelDescription,omitempty"`
}

type Client struct {
	avTransport *av1.AVTransport1
	rendering   *av1.RenderingControl1
	contentDir  *av1.ContentDirectory1
}

type GetZoneAttributesResponse struct {
	Body struct {
		Response struct {
			CurrentZoneName string `xml:"CurrentZoneName"`
		} `xml:"GetZoneAttributesResponse"`
	} `xml:"Body"`
}

func DiscoverSpeakers(ctx context.Context) ([]Speaker, error) {
	devices, err := goupnp.DiscoverDevicesCtx(ctx, sonosDeviceType)
	if err != nil {
		return nil, fmt.Errorf("discovering Sonos speakers: %w", err)
	}

	speakersByID := make(map[string]Speaker)

	for _, device := range devices {
		speaker, ok := parseDevice(ctx, device)
		if !ok {
			continue
		}

		speakersByID[speaker.ID] = speaker
	}

	speakers := make([]Speaker, 0, len(speakersByID))
	for _, speaker := range speakersByID {
		speakers = append(speakers, speaker)
	}

	if len(speakers) == 0 {
		return nil, errors.New("no Sonos speakers found")
	}

	sort.Slice(speakers, func(i, j int) bool {
		nameI := strings.ToLower(speakers[i].Name)
		nameJ := strings.ToLower(speakers[j].Name)

		if nameI == nameJ {
			return speakers[i].ID < speakers[j].ID
		}

		return nameI < nameJ
	})

	return speakers, nil
}

func parseDevice(
	ctx context.Context,
	device goupnp.MaybeRootDevice,
) (Speaker, bool) {
	udn, ok := deviceUDN(device)
	if !ok {
		return Speaker{}, false
	}

	upnpDevice := device.Root.Device

	ipStr, ok := resolveHostIP(ctx, device.Location.Hostname())
	if !ok {
		return Speaker{}, false
	}

	return Speaker{
		ID:               udn,
		Name:             sonosRoomName(ctx, ipStr, upnpDevice.FriendlyName),
		IP:               ipStr,
		Manufacturer:     upnpDevice.Manufacturer,
		ModelName:        upnpDevice.ModelName,
		ModelNumber:      upnpDevice.ModelNumber,
		ModelDescription: upnpDevice.ModelDescription,
	}, true
}

// deviceUDN answers the device's UDN when the discovery answer is
// usable, or false when it errored, lacks a root device or location,
// or carries no UDN.
func deviceUDN(device goupnp.MaybeRootDevice) (string, bool) {
	if device.Err != nil {
		return "", false
	}

	if device.Root == nil || device.Location == nil {
		return "", false
	}

	udn := device.Root.Device.UDN
	if udn == "" {
		return "", false
	}

	return udn, true
}

// resolveHostIP answers the host's IP as a string, resolving via DNS
// when the host is not already a literal IP. It answers false when
// the host cannot be resolved.
func resolveHostIP(ctx context.Context, host string) (string, bool) {
	ip := net.ParseIP(host)
	if ip == nil {
		resolved, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil || len(resolved) == 0 {
			return "", false
		}

		ip = resolved[0].IP
	}

	return ip.String(), true
}

// sonosRoomName answers the speaker's zone name, falling back to the
// UPnP friendly name when the zone attributes call fails or returns
// an empty name.
func sonosRoomName(ctx context.Context, ip, friendlyName string) string {
	roomName, err := getSonosRoomName(ctx, ip)
	if err != nil || roomName == "" {
		return friendlyName
	}

	return roomName
}

func NewClient(ctx context.Context, speakerIP string) (*Client, error) {
	deviceURL, err := parseDeviceURL(speakerIP)
	if err != nil {
		return nil, err
	}

	rootDevice, err := goupnp.DeviceByURLCtx(ctx, deviceURL)
	if err != nil {
		return nil, fmt.Errorf("connecting to Sonos speaker: %w", err)
	}

	avTransport, err := initServiceClient(av1.NewAVTransport1ClientsFromRootDevice, rootDevice, deviceURL)
	if err != nil {
		return nil, fmt.Errorf("finding AVTransport service: %w", err)
	}

	contentDir, err := initServiceClient(av1.NewContentDirectory1ClientsFromRootDevice, rootDevice, deviceURL)
	if err != nil {
		return nil, fmt.Errorf("finding ContentDirectory service: %w", err)
	}

	rendering, err := initServiceClient(av1.NewRenderingControl1ClientsFromRootDevice, rootDevice, deviceURL)
	if err != nil {
		return nil, fmt.Errorf("finding RenderingControl service: %w", err)
	}

	return &Client{
		avTransport: avTransport,
		rendering:   rendering,
		contentDir:  contentDir,
	}, nil
}

func initServiceClient[T any](
	fetcher func(*goupnp.RootDevice, *url.URL) ([]T, error),
	rootDevice *goupnp.RootDevice,
	deviceURL *url.URL,
) (T, error) {
	clients, err := fetcher(rootDevice, deviceURL)
	if err != nil {
		var zero T
		return zero, err
	}

	if len(clients) == 0 {
		var zero T
		return zero, errors.New("speaker does not expose service")
	}

	return clients[0], nil
}

func parseDeviceURL(speakerIP string) (*url.URL, error) {
	if net.ParseIP(speakerIP) == nil {
		return nil, fmt.Errorf("invalid speaker IP address: %s", speakerIP)
	}

	return url.Parse(
		fmt.Sprintf(
			"http://%s%s",
			net.JoinHostPort(speakerIP, "1400"),
			deviceDescriptionPath,
		),
	)
}

func NewDiscoveredClient(
	ctx context.Context,
	speakerID string,
) (*Client, error) {
	speakers, err := DiscoverSpeakers(ctx)
	if err != nil {
		return nil, err
	}

	speaker, err := FindSpeaker(speakers, speakerID)
	if err != nil {
		return nil, err
	}

	return NewClient(ctx, speaker.IP)
}

func (c *Client) PlayURI(
	ctx context.Context,
	uri string,
	metadata string,
) error {
	if uri == "" {
		return errors.New("audio URI cannot be empty")
	}

	if err := c.avTransport.SetAVTransportURICtx(
		ctx,
		instanceID,
		uri,
		metadata,
	); err != nil {
		return fmt.Errorf("setting playback URI: %w", err)
	}

	if err := c.avTransport.PlayCtx(
		ctx,
		instanceID,
		"1",
	); err != nil {
		return fmt.Errorf("starting playback: %w", err)
	}

	return nil
}

func (c *Client) SetVolume(
	ctx context.Context,
	volume int,
) error {
	if volume < 0 || volume > 100 {
		return errors.New("volume must be between 0 and 100")
	}

	return c.rendering.SetVolumeCtx(
		ctx,
		instanceID,
		channel,
		uint16(volume),
	)
}

func (c *Client) GetVolume(ctx context.Context) (int, error) {
	volume, err := c.rendering.GetVolumeCtx(ctx, instanceID, channel)
	if err != nil {
		return 0, fmt.Errorf("getting volume: %w", err)
	}

	return int(volume), nil
}

func (c *Client) Stop(ctx context.Context) error {
	if err := c.avTransport.StopCtx(ctx, instanceID); err != nil {
		return fmt.Errorf("stopping playback: %w", err)
	}

	return nil
}

func getSonosRoomName(ctx context.Context, ip string) (string, error) {
	endpoint := fmt.Sprintf(
		"http://%s%s",
		net.JoinHostPort(ip, "1400"),
		devicePropertiesPath,
	)

	soapBody := `<?xml version="1.0"?>` +
		`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">` +
		`<s:Body>` +
		`<u:GetZoneAttributes xmlns:u="urn:schemas-upnp-org:service:DeviceProperties:1"></u:GetZoneAttributes>` +
		`</s:Body>` +
		`</s:Envelope>`

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		strings.NewReader(soapBody),
	)

	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "text/xml; charset=\"utf-8\"")
	req.Header.Set("SOAPAction", devicePropertiesSOAPAction)

	resp, err := soapHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("calling GetZoneAttributes: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("soap status code: %d", resp.StatusCode)
	}

	var soapResp GetZoneAttributesResponse
	if err := xml.NewDecoder(resp.Body).Decode(&soapResp); err != nil {
		return "", err
	}

	roomName := strings.TrimSpace(
		soapResp.Body.Response.CurrentZoneName,
	)

	if roomName == "" {
		return "", errors.New("empty zone name returned")
	}

	return roomName, nil
}

func NewGroupClient(
	ctx context.Context,
	group Group,
	speakers []Speaker,
) (*Client, error) {
	coordinator, err := FindSpeaker(speakers, group.CoordinatorID)
	if err != nil {
		return nil, fmt.Errorf(
			"finding coordinator for group %q: %w",
			group.ID,
			err,
		)
	}

	return NewClient(ctx, coordinator.IP)
}

func FindSpeaker(
	speakers []Speaker,
	speakerID string,
) (Speaker, error) {
	for _, speaker := range speakers {
		if speaker.ID == speakerID {
			return speaker, nil
		}
	}

	return Speaker{}, fmt.Errorf(
		"sonos speaker %q not found",
		speakerID,
	)
}
