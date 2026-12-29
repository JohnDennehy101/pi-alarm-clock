package kasa

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/cB-Sigma/tplink-sim/sim"
)

const (
	// testDiscoveryWait keeps the discovery window short: the sim
	// answers in milliseconds.
	testDiscoveryWait = 300 * time.Millisecond
)

// startKasaPlug starts a simulated legacy Kasa plug: TCP and UDP on
// one loopback port, answering get_sysinfo and set_relay_state the
// way a real plug does. Its UDP answer carries the full sysinfo, so
// discovery needs no second round trip. Close stops it.
func startKasaPlug(t *testing.T, sysinfo map[string]any) *sim.Kasa {
	t.Helper()

	device, err := sim.StartKasa(sysinfo, nil)
	if err != nil {
		t.Fatalf("starting simulated plug: %v", err)
	}

	return device
}

// plugSysinfo is a plug that starts off, as a real plug does.
func plugSysinfo(deviceID, alias, mac string) map[string]any {
	return map[string]any{
		"deviceId":    deviceID,
		"alias":       alias,
		"model":       "HS110(EU)",
		"mac":         mac,
		"mic_type":    "IOT.SMARTPLUGSWITCH",
		"relay_state": 0.0,
	}
}

func testClient(discoveryTarget string) *Client {
	return &Client{
		discoveryTarget: discoveryTarget,
		discoveryWait:   testDiscoveryWait,
	}
}

func TestDiscoverReadsIdentityAndRelayFromAnswer(t *testing.T) {
	device := startKasaPlug(t,
		plugSysinfo("8006A1BCE4F0", "Office Lamp", "C6-52-A1-00-00-01"))
	defer device.Close()

	// The sim listens on an ephemeral loopback port; point the
	// discovery target straight at it.
	plugs, err := testClient(device.Addr()).Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	if len(plugs) != 1 {
		t.Fatalf("discovered %d plugs, want 1", len(plugs))
	}

	plug := plugs[0]

	if plug.ID != "8006A1BCE4F0" {
		t.Errorf("ID = %q, want 8006A1BCE4F0", plug.ID)
	}
	if plug.Alias != "Office Lamp" {
		t.Errorf("Alias = %q, want Office Lamp", plug.Alias)
	}
	if plug.Model != "HS110(EU)" {
		t.Errorf("Model = %q, want HS110(EU)", plug.Model)
	}
	if plug.IP != "127.0.0.1" {
		t.Errorf("IP = %q, want 127.0.0.1", plug.IP)
	}
	if plug.On {
		t.Error("On = true, want false for a plug that starts off")
	}
}

func TestDiscoverSortsByDeviceID(t *testing.T) {
	// Legacy discovery keys answers by source address, so two
	// devices cannot share one loopback target; the sort is
	// verified directly on the collector.
	plugs := sortedPlugs(map[string]Plug{
		"8006A1BCEF12": {ID: "8006A1BCEF12"},
		"8006A1BCE4F0": {ID: "8006A1BCE4F0"},
	})

	if len(plugs) != 2 {
		t.Fatalf("sorted %d plugs, want 2", len(plugs))
	}

	if plugs[0].ID != "8006A1BCE4F0" || plugs[1].ID != "8006A1BCEF12" {
		t.Errorf("plugs not sorted by ID: %q then %q", plugs[0].ID, plugs[1].ID)
	}
}

func TestDiscoverDeduplicatesByDeviceID(t *testing.T) {
	device := startKasaPlug(t,
		plugSysinfo("8006A1BCE4F0", "Office Lamp", "C6-52-A1-00-00-01"))
	defer device.Close()

	// Discovery probes more than once inside its window; the
	// library keys answers by source address, but the adapter must
	// collapse repeats per device as well.
	one, err := (&Client{discoveryTarget: device.Addr(),
		discoveryWait: testDiscoveryWait}).Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	two, err := (&Client{discoveryTarget: device.Addr(),
		discoveryWait: testDiscoveryWait}).Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	if len(one) != 1 || len(two) != 1 {
		t.Fatalf("discovered %d then %d plugs, want 1 each", len(one), len(two))
	}
}

func TestSetRelayStateOnThenOff(t *testing.T) {
	device := startKasaPlug(t,
		plugSysinfo("8006A1BCE4F0", "Office Lamp", "C6-52-A1-00-00-01"))
	defer device.Close()

	ctx := context.Background()
	client := testClient(device.Addr())

	discovered, err := client.Discover(ctx)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	target := discovered[0]

	if err := client.SetRelayState(ctx, target, true); err != nil {
		t.Fatalf("SetRelayState on: %v", err)
	}
	if state := device.Get("relay_state"); state != 1.0 {
		t.Fatalf("relay_state = %v after switching on, want 1", state)
	}

	// The next discovery must reflect the new relay state.
	discovered, err = client.Discover(ctx)
	if err != nil {
		t.Fatalf("Discover after switching on: %v", err)
	}
	if !discovered[0].On {
		t.Error("On = false after switching on")
	}

	if err := client.SetRelayState(ctx, target, false); err != nil {
		t.Fatalf("SetRelayState off: %v", err)
	}
	if state := device.Get("relay_state"); state != 0.0 {
		t.Fatalf("relay_state = %v after switching off, want 0", state)
	}
}

func TestDiscoverSilentTarget(t *testing.T) {
	// A loopback UDP socket that swallows probes without answering:
	// discovery must fail rather than report an empty list.
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatalf("listening on loopback: %v", err)
	}
	defer func() { _ = conn.Close() }()

	go func() {
		buf := make([]byte, 4096)
		for {
			if _, _, err := conn.ReadFromUDP(buf); err != nil {
				return
			}
		}
	}()

	_, err = testClient(conn.LocalAddr().String()).Discover(context.Background())
	if err == nil {
		t.Fatal("Discover with nothing answering: expected an error")
	}
}

func TestSetRelayStateWithoutIP(t *testing.T) {
	err := (&Client{}).SetRelayState(context.Background(), Plug{ID: "8006A1BCE4F0"}, true)
	if err == nil {
		t.Fatal("SetRelayState on a plug without an IP: expected an error")
	}
}

func TestIsKasaPlugSkipsBulbs(t *testing.T) {
	tests := []struct {
		name    string
		sysinfo map[string]any
		want    bool
	}{
		{"plug", plugSysinfo("8006A1BCE4F0", "A", "C6-52-A1-00-00-01"), true},
		{"no mic_type", map[string]any{"deviceId": "8006A1BCE4F0"}, true},
		{"bulb", map[string]any{"mic_type": "IOT.SMARTBULB"}, false},
		{"light strip", map[string]any{"mic_type": "IOT.SMARTLIGHTSTRIP"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isKasaPlug(tt.sysinfo); got != tt.want {
				t.Errorf("isKasaPlug(%v) = %v, want %v", tt.sysinfo, got, tt.want)
			}
		})
	}
}
