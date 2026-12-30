// Package kasa is a thin adapter over github.com/cB-Sigma/tplink for
// TP-Link Kasa smart plugs on the legacy port-9999 protocol: UDP 9999
// discovery and TCP 9999 commands, with no account credentials and no
// session (see the add-kasa-plug-control change's design.md). The
// target plugs — an HS100 and an HS110 on firmware 1.2.6 — are
// legacy-only devices, so nothing here hand-rolls the wire format.
package kasa

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cB-Sigma/tplink"
)

const (
	// discoveryTarget is the limited broadcast address legacy plugs
	// answer on. tplink.KasaDiscover also sends the probe to the
	// directed broadcast address of every LAN interface, so a host
	// whose route for 255.255.255.255 is held by a VPN still
	// reaches the plugs.
	discoveryTarget = "255.255.255.255:9999"

	// discoveryTimeout bounds how long Discover waits for responses
	// after the probe goes out: plugs answer within a few
	// milliseconds on a healthy LAN, so this only pads out slow
	// Wi-Fi power save cycles.
	discoveryTimeout = 3 * time.Second

	// commandTimeout bounds one command: plugs are touched only at
	// alarm fire and manual control, so per-command connections
	// with a hard timeout are preferable to a persistent one.
	commandTimeout = 5 * time.Second
)

// Plug is a discovered Kasa smart plug. ID is the stable deviceId
// stored in alarm settings; it survives IP changes but goes stale if
// the plug is factory-reset. Commands go to the plug's IP on the
// port its discovery answer came from (legacy plugs answer from
// KasaPort, 9999).
type Plug struct {
	ID    string
	Alias string
	Model string
	IP    string
	On    bool

	// port is the UDP port the discovery answer came from. Real
	// plugs answer from 9999 so this stays tplink.KasaPort in
	// production; the field exists because the test simulator
	// listens on an ephemeral loopback port.
	port int
}

// Client discovers and switches Kasa plugs. Legacy plugs are
// addressed by IP: no TP-Link account, credentials, or session is
// involved.
type Client struct {
	// discoveryTarget overrides the 9999 broadcast address
	// ("host:port"); tests point it at a loopback simulator.
	discoveryTarget string

	// discoveryWait overrides the discovery window; tests shorten it.
	discoveryWait time.Duration
}

// Discover broadcasts the UDP 9999 probe and collects each plug's
// answer, which carries the full system.get_sysinfo — deviceId,
// alias, model, and relay state — so no per-plug session is needed.
// It fails when nothing answers, so a plug that is off the network
// surfaces as an error rather than a silently empty list.
func (c *Client) Discover(ctx context.Context) ([]Plug, error) {
	target, wait := c.discoveryParams()

	found, err := tplink.KasaDiscover(ctx, target, wait)
	if err != nil {
		return nil, fmt.Errorf("discovering Kasa plugs on %s: %w", target, err)
	}

	plugs := map[string]Plug{}

	for _, device := range found {
		plug, ok := plugFromDevice(device)
		if !ok {
			continue
		}

		// One entry per device: a plug answering several probes
		// collapses to its first reply.
		if _, exists := plugs[plug.ID]; !exists {
			plugs[plug.ID] = plug
		}
	}

	if len(plugs) == 0 {
		return nil, fmt.Errorf(
			"no Kasa plugs responded to discovery on %s; "+
				"check that the plug is powered and on the same network",
			target,
		)
	}

	return sortedPlugs(plugs), nil
}

// discoveryParams resolves the broadcast target and wait window,
// falling back to the package defaults when the client does not
// override them (tests point both at a loopback simulator).
func (c *Client) discoveryParams() (string, time.Duration) {
	target := c.discoveryTarget
	if target == "" {
		target = discoveryTarget
	}

	wait := c.discoveryWait
	if wait == 0 {
		wait = discoveryTimeout
	}

	return target, wait
}

// plugFromDevice converts one discovery answer into a Plug. It
// answers false when the answer is not a plug (a bulb or light
// strip) or carries no deviceId, so the caller skips it.
func plugFromDevice(device tplink.Found) (Plug, bool) {
	if !isKasaPlug(device.Sysinfo) {
		return Plug{}, false
	}

	plug := Plug{
		ID:    jsonString(device.Sysinfo["deviceId"]),
		Alias: jsonString(device.Sysinfo["alias"]),
		Model: jsonString(device.Sysinfo["model"]),
		IP:    hostOf(device.Addr),
		port:  portOf(device.Addr),
	}

	if plug.ID == "" {
		return Plug{}, false
	}

	if state, ok := device.Sysinfo["relay_state"].(float64); ok {
		plug.On = state == 1
	}

	return plug, true
}

// sortedPlugs turns the device-keyed map into a slice ordered by ID,
// so discovery results are stable across runs.
func sortedPlugs(plugs map[string]Plug) []Plug {
	result := make([]Plug, 0, len(plugs))

	for _, plug := range plugs {
		result = append(result, plug)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

// SetRelayState switches the plug on or off
// (system.set_relay_state) over a fresh TCP 9999 connection. The
// plug's own answer errors are wrapped.
func (c *Client) SetRelayState(ctx context.Context, plug Plug, on bool) error {
	device, err := kasaDevice(plug)
	if err != nil {
		return err
	}

	if err := device.SetRelay(ctx, on); err != nil {
		return fmt.Errorf("switching Kasa plug %s: %w", plug.ID, err)
	}

	return nil
}

// Discover lists the Kasa plugs on the local network.
func Discover(ctx context.Context) ([]Plug, error) {
	return (&Client{}).Discover(ctx)
}

// SetRelayState switches the plug on or off.
func SetRelayState(ctx context.Context, plug Plug, on bool) error {
	return (&Client{}).SetRelayState(ctx, plug, on)
}

// kasaDevice builds the library's Kasa device on a fresh legacy
// connection to the plug. No connection is kept between commands:
// plugs are touched only at alarm fire and manual control, so the
// per-command connection setup cost is irrelevant.
func kasaDevice(plug Plug) (*tplink.KasaDevice, error) {
	if plug.IP == "" {
		return nil, fmt.Errorf("kasa plug %s has no IP to talk to", plug.ID)
	}

	port := plug.port
	if port == 0 {
		port = tplink.KasaPort
	}

	return &tplink.KasaDevice{Caller: tplink.KasaConn{
		Addr:    net.JoinHostPort(plug.IP, strconv.Itoa(port)),
		Timeout: commandTimeout,
	}}, nil
}

// isKasaPlug reports whether a discovery answer is a plug rather
// than a bulb or light strip. Answers without a mic_type are
// accepted: only Kasa switch-family devices answer legacy 9999
// discovery, and some old firmware omits the field.
func isKasaPlug(sysinfo map[string]any) bool {
	deviceType := strings.ToUpper(jsonString(sysinfo["mic_type"]))

	return !strings.Contains(deviceType, "BULB") &&
		!strings.Contains(deviceType, "LIGHTSTRIP")
}

// hostOf reads the host part of a "host:port" answer address.
func hostOf(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}

	return host
}

// portOf reads the port part of a "host:port" answer address, or 0.
func portOf(addr string) int {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return 0
	}

	n, err := strconv.Atoi(port)
	if err != nil {
		return 0
	}

	return n
}

// jsonString reads a string field of a sysinfo answer.
func jsonString(value any) string {
	s, _ := value.(string)

	return s
}
