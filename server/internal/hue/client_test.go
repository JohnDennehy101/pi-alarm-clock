package hue

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/openhue/openhue-go"
)

func TestBridgeCallRetriesOnce(t *testing.T) {
	client := newTestClient(nil)

	var calls int32

	err := client.bridgeCall(context.Background(), func() error {
		if atomic.AddInt32(&calls, 1) == 1 {
			return errors.New("bridge busy")
		}

		return nil
	})
	if err != nil {
		t.Fatalf("bridgeCall: %v", err)
	}

	if calls != 2 {
		t.Fatalf("calls = %d, want 2 (one failure, one retry)", calls)
	}
}

func TestBridgeCallGivesUpAfterRetry(t *testing.T) {
	client := newTestClient(nil)

	var calls int32

	err := client.bridgeCall(context.Background(), func() error {
		atomic.AddInt32(&calls, 1)

		return errors.New("bridge unreachable")
	})
	if err == nil {
		t.Fatal("bridgeCall: expected an error after the retry")
	}

	if calls != 2 {
		t.Fatalf("calls = %d, want exactly 2 attempts", calls)
	}
}

func TestBridgeCallSkipsRetryWhenContextCancelled(t *testing.T) {
	client := newTestClient(nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var calls int32

	_ = client.bridgeCall(ctx, func() error {
		atomic.AddInt32(&calls, 1)

		return errors.New("bridge busy")
	})

	if calls != 1 {
		t.Fatalf("calls = %d, want 1 (no retry after cancellation)", calls)
	}
}

func TestBridgeCallSerialisesConcurrentRequests(t *testing.T) {
	client := newTestClient(nil)

	var (
		mu       sync.Mutex
		inFlight int
		maxSeen  int
	)

	var wg sync.WaitGroup

	for range 5 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_ = client.bridgeCall(context.Background(), func() error {
				mu.Lock()
				inFlight++
				if inFlight > maxSeen {
					maxSeen = inFlight
				}
				mu.Unlock()

				time.Sleep(10 * time.Millisecond)

				mu.Lock()
				inFlight--
				mu.Unlock()

				return nil
			})
		}()
	}

	wg.Wait()

	if maxSeen != 1 {
		t.Fatalf("max concurrent bridge requests = %d, want 1", maxSeen)
	}
}

// fakeBridge is a test double for the hueBridge interface.
type fakeBridge struct {
	mu             sync.Mutex
	lights         map[string]openhue.LightGet
	getLightsErr   error
	updateLightErr error
	updates        []lightUpdate
}

type lightUpdate struct {
	lightID string
	body    openhue.LightPut
}

func (f *fakeBridge) GetLights(ctx context.Context) (map[string]openhue.LightGet, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.getLightsErr != nil {
		return nil, f.getLightsErr
	}

	return f.lights, nil
}

func (f *fakeBridge) UpdateLight(ctx context.Context, lightID string, body openhue.LightPut) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.updateLightErr != nil {
		return f.updateLightErr
	}

	f.updates = append(f.updates, lightUpdate{lightID: lightID, body: body})
	return nil
}

func (f *fakeBridge) lastUpdate() (lightUpdate, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if len(f.updates) == 0 {
		return lightUpdate{}, false
	}

	return f.updates[len(f.updates)-1], true
}

func TestSetLightPowerTurnsOn(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	if err := client.SetLightPower(context.Background(), "light-1", true); err != nil {
		t.Fatalf("SetLightPower: %v", err)
	}

	update, ok := bridge.lastUpdate()
	if !ok {
		t.Fatal("no update recorded")
	}

	if update.lightID != "light-1" {
		t.Errorf("lightID = %q, want light-1", update.lightID)
	}

	if update.body.On == nil || !update.body.On.On {
		t.Error("expected On.On = true")
	}
}

func TestSetLightPowerTurnsOff(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	if err := client.SetLightPower(context.Background(), "light-1", false); err != nil {
		t.Fatalf("SetLightPower: %v", err)
	}

	update, ok := bridge.lastUpdate()
	if !ok {
		t.Fatal("no update recorded")
	}

	if update.body.On == nil || update.body.On.On {
		t.Error("expected On.On = false")
	}
}

func TestSetLightPowerRejectsEmptyLightID(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	err := client.SetLightPower(context.Background(), "", true)
	if err == nil {
		t.Fatal("expected an error for empty light ID")
	}

	if len(bridge.updates) != 0 {
		t.Error("no bridge call should have been made")
	}
}

func TestSetLightPowerPropagatesBridgeError(t *testing.T) {
	bridge := &fakeBridge{updateLightErr: errors.New("bridge timeout")}
	client := newTestClient(bridge)

	err := client.SetLightPower(context.Background(), "light-1", true)
	if err == nil {
		t.Fatal("expected an error from the bridge")
	}
}

func TestSetLightBrightnessValidRange(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	if err := client.SetLightBrightness(context.Background(), "light-1", 75); err != nil {
		t.Fatalf("SetLightBrightness: %v", err)
	}

	update, ok := bridge.lastUpdate()
	if !ok {
		t.Fatal("no update recorded")
	}

	if update.body.On == nil || !update.body.On.On {
		t.Error("expected On.On = true for brightness > 0")
	}

	if update.body.Dimming == nil || update.body.Dimming.Brightness != 75 {
		t.Errorf("brightness = %v, want 75", update.body.Dimming)
	}
}

func TestSetLightBrightnessZeroTurnsOff(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	if err := client.SetLightBrightness(context.Background(), "light-1", 0); err != nil {
		t.Fatalf("SetLightBrightness: %v", err)
	}

	update, ok := bridge.lastUpdate()
	if !ok {
		t.Fatal("no update recorded")
	}

	if update.body.On == nil || update.body.On.On {
		t.Error("expected On.On = false for brightness 0")
	}
}

func TestSetLightBrightnessRejectsOutOfRange(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	for _, brightness := range []int{-1, 101} {
		err := client.SetLightBrightness(context.Background(), "light-1", brightness)
		if err == nil {
			t.Errorf("expected an error for brightness %d", brightness)
		}
	}

	if len(bridge.updates) != 0 {
		t.Error("no bridge call should have been made")
	}
}

func TestSetLightColourTemperatureValid(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	if err := client.SetLightColourTemperature(context.Background(), "light-1", 4000); err != nil {
		t.Fatalf("SetLightColourTemperature: %v", err)
	}

	update, ok := bridge.lastUpdate()
	if !ok {
		t.Fatal("no update recorded")
	}

	if update.body.ColorTemperature == nil || update.body.ColorTemperature.Mirek == nil {
		t.Fatal("expected a colour temperature update")
	}

	// 1000000 / 4000 = 250 mirek.
	if *update.body.ColorTemperature.Mirek != 250 {
		t.Errorf("mirek = %d, want 250", *update.body.ColorTemperature.Mirek)
	}
}

func TestSetLightColourTemperatureRejectsOutOfRange(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	for _, temp := range []int{1999, 6501} {
		err := client.SetLightColourTemperature(context.Background(), "light-1", temp)
		if err == nil {
			t.Errorf("expected an error for temperature %d", temp)
		}
	}
}

func TestSetLightColourXYValid(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	if err := client.SetLightColourXY(context.Background(), "light-1", ColourPoint{X: 0.5, Y: 0.4}, 80); err != nil {
		t.Fatalf("SetLightColourXY: %v", err)
	}

	update, ok := bridge.lastUpdate()
	if !ok {
		t.Fatal("no update recorded")
	}

	if update.body.On == nil || !update.body.On.On {
		t.Error("expected On.On = true")
	}

	if update.body.Color == nil {
		t.Fatal("expected a colour update")
	}

	if update.body.Color.Xy.X != 0.5 || update.body.Color.Xy.Y != 0.4 {
		t.Errorf("xy = (%f, %f), want (0.5, 0.4)",
			update.body.Color.Xy.X, update.body.Color.Xy.Y)
	}

	if update.body.Dimming == nil || update.body.Dimming.Brightness != 80 {
		t.Errorf("brightness = %v, want 80", update.body.Dimming)
	}
}

func TestSetLightColourXYZeroBrightnessOmitsDimming(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	if err := client.SetLightColourXY(context.Background(), "light-1", ColourPoint{X: 0.5, Y: 0.4}, 0); err != nil {
		t.Fatalf("SetLightColourXY: %v", err)
	}

	update, ok := bridge.lastUpdate()
	if !ok {
		t.Fatal("no update recorded")
	}

	if update.body.Dimming != nil {
		t.Error("expected no dimming for brightness 0")
	}
}

func TestGetLightsReturnsBridgeResult(t *testing.T) {
	bridge := &fakeBridge{
		lights: map[string]openhue.LightGet{
			"light-1": {Id: "light-1"},
			"light-2": {Id: "light-2"},
		},
	}
	client := newTestClient(bridge)

	lights, err := client.GetLights(context.Background())
	if err != nil {
		t.Fatalf("GetLights: %v", err)
	}

	if len(lights) != 2 {
		t.Errorf("lights = %d, want 2", len(lights))
	}
}

func TestGetLightsPropagatesBridgeError(t *testing.T) {
	bridge := &fakeBridge{getLightsErr: errors.New("bridge unreachable")}
	client := newTestClient(bridge)

	_, err := client.GetLights(context.Background())
	if err == nil {
		t.Fatal("expected an error from the bridge")
	}
}

func TestTurnOnSwitchesAllLights(t *testing.T) {
	bridge := &fakeBridge{
		lights: map[string]openhue.LightGet{
			"light-1": {Id: "light-1"},
			"light-2": {Id: "light-2"},
		},
	}
	client := newTestClient(bridge)

	if err := client.TurnOn(context.Background()); err != nil {
		t.Fatalf("TurnOn: %v", err)
	}

	if len(bridge.updates) != 2 {
		t.Fatalf("updates = %d, want 2", len(bridge.updates))
	}

	for _, update := range bridge.updates {
		if update.body.On == nil || !update.body.On.On {
			t.Errorf("light %s: expected On.On = true", update.lightID)
		}
	}
}

func TestTurnOffSwitchesAllLights(t *testing.T) {
	bridge := &fakeBridge{
		lights: map[string]openhue.LightGet{
			"light-1": {Id: "light-1"},
		},
	}
	client := newTestClient(bridge)

	if err := client.TurnOff(context.Background()); err != nil {
		t.Fatalf("TurnOff: %v", err)
	}

	if len(bridge.updates) != 1 {
		t.Fatalf("updates = %d, want 1", len(bridge.updates))
	}

	if bridge.updates[0].body.On == nil || bridge.updates[0].body.On.On {
		t.Error("expected On.On = false")
	}
}

func TestSetBrightnessAppliesToAllLights(t *testing.T) {
	bridge := &fakeBridge{
		lights: map[string]openhue.LightGet{
			"light-1": {Id: "light-1"},
			"light-2": {Id: "light-2"},
		},
	}
	client := newTestClient(bridge)

	if err := client.SetBrightness(context.Background(), 50); err != nil {
		t.Fatalf("SetBrightness: %v", err)
	}

	if len(bridge.updates) != 2 {
		t.Fatalf("updates = %d, want 2", len(bridge.updates))
	}

	for _, update := range bridge.updates {
		if update.body.Dimming == nil || update.body.Dimming.Brightness != 50 {
			t.Errorf("light %s: brightness = %v, want 50",
				update.lightID, update.body.Dimming)
		}
	}
}

func TestSetBrightnessRejectsOutOfRange(t *testing.T) {
	bridge := &fakeBridge{}
	client := newTestClient(bridge)

	for _, brightness := range []int{0, 101} {
		err := client.SetBrightness(context.Background(), brightness)
		if err == nil {
			t.Errorf("expected an error for brightness %d", brightness)
		}
	}
}
