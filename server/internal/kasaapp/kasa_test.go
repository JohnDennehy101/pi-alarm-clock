package kasaapp

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarm"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/alarmapp"
	"github.com/johndennehy101/pi-alarm-clock/server/internal/kasa"
)

// fakeKasaClient is a hardware-free stand-in for the internal/kasa
// adapter, used by the Kasa service and executor tests. It records the
// calls made through it so tests can assert on them; the mutex guards
// the recorded state against the executor's background goroutine.
type fakeKasaClient struct {
	mu sync.Mutex

	plugs       []kasa.Plug
	discoverErr error
	setRelayErr error
	failPlugIDs map[string]bool

	discovered   int
	relayChanges []string
}

// Compile-time check that the test fake satisfies the same interface
// the real adapter does, so drift in either direction breaks the build.
var _ kasaClient = (*fakeKasaClient)(nil)

func (f *fakeKasaClient) Discover(ctx context.Context) ([]kasa.Plug, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.discovered++

	if f.discoverErr != nil {
		return nil, f.discoverErr
	}

	return slices.Clone(f.plugs), nil
}

func (f *fakeKasaClient) SetRelayState(
	ctx context.Context,
	plug kasa.Plug,
	on bool,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.setRelayErr != nil {
		return f.setRelayErr
	}

	if f.failPlugIDs[plug.ID] {
		return errors.New("plug unreachable")
	}

	state := "off"
	if on {
		state = "on"
	}

	f.relayChanges = append(f.relayChanges, plug.ID+":"+state)

	return nil
}

// changes returns a copy of the recorded relay changes so far.
func (f *fakeKasaClient) changes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()

	return slices.Clone(f.relayChanges)
}

func TestKasaServiceDiscoverReplacesCache(t *testing.T) {
	fake := &fakeKasaClient{
		plugs: []kasa.Plug{{
			ID:    "plug-1",
			Alias: "Christmas Lights",
			Model: "HS100",
			IP:    "127.0.0.1",
		}},
	}

	service := NewKasaService(fake)

	if err := service.Discover(context.Background()); err != nil {
		t.Fatalf("Discover error = %v, want nil", err)
	}

	status := service.Status()
	if !status.Available {
		t.Errorf("Status().Available = false, want true")
	}

	if status.Error != "" {
		t.Errorf("Status().Error = %q, want empty", status.Error)
	}

	plugs := service.Plugs()
	if len(plugs) != 1 || plugs[0].ID != "plug-1" {
		t.Fatalf("Plugs() = %+v, want the one plug discovered", plugs)
	}

	fake.mu.Lock()
	defer fake.mu.Unlock()

	if fake.discovered != 1 {
		t.Errorf("client Discover calls = %d, want 1", fake.discovered)
	}
}

func TestKasaServiceDiscoverFailureLeavesStatusUnavailable(t *testing.T) {
	fake := &fakeKasaClient{discoverErr: errors.New("network unreachable")}
	service := NewKasaService(fake)

	if err := service.Discover(context.Background()); err == nil {
		t.Fatal("Discover error = nil, want the discovery failure")
	}

	status := service.Status()
	if status.Available {
		t.Errorf("Status().Available = true, want false")
	}

	if !strings.Contains(status.Error, "network unreachable") {
		t.Errorf(
			"Status().Error = %q, want it to carry the discovery failure",
			status.Error,
		)
	}

	if plugs := service.Plugs(); len(plugs) != 0 {
		t.Errorf("Plugs() = %+v, want empty after failed discovery", plugs)
	}
}

func TestKasaServiceSwitchUnknownPlugNotFound(t *testing.T) {
	fake := &fakeKasaClient{plugs: []kasa.Plug{{ID: "plug-1", IP: "127.0.0.1"}}}
	service := NewKasaService(fake)
	if err := service.Discover(context.Background()); err != nil {
		t.Fatalf("Discover error = %v, want nil", err)
	}

	for _, tc := range []struct {
		name string
		fn   func(context.Context, string) error
	}{
		{"SwitchOn", service.SwitchOn},
		{"SwitchOff", service.SwitchOff},
	} {
		err := tc.fn(context.Background(), "plug-999")
		if !errors.Is(err, ErrKasaPlugNotFound) {
			t.Errorf(
				"%s(unknown) error = %v, want ErrKasaPlugNotFound",
				tc.name,
				err,
			)
		}
	}
}

func TestKasaServiceSwitchKnownPlugDispatches(t *testing.T) {
	fake := &fakeKasaClient{plugs: []kasa.Plug{{ID: "plug-1", IP: "127.0.0.1"}}}
	service := NewKasaService(fake)
	if err := service.Discover(context.Background()); err != nil {
		t.Fatalf("Discover error = %v, want nil", err)
	}

	if err := service.SwitchOn(context.Background(), "plug-1"); err != nil {
		t.Fatalf("SwitchOn error = %v, want nil", err)
	}

	plugs := service.Plugs()
	if len(plugs) != 1 || !plugs[0].On {
		t.Errorf("Plugs() = %+v, want the plug's On updated to true", plugs)
	}

	if err := service.SwitchOff(context.Background(), "plug-1"); err != nil {
		t.Fatalf("SwitchOff error = %v, want nil", err)
	}

	plugs = service.Plugs()
	if len(plugs) != 1 || plugs[0].On {
		t.Errorf("Plugs() = %+v, want the plug's On updated to false", plugs)
	}

	want := []string{"plug-1:on", "plug-1:off"}
	if !slices.Equal(fake.changes(), want) {
		t.Errorf("relay changes = %v, want %v", fake.changes(), want)
	}
}

func TestValidateKasa(t *testing.T) {
	tests := []struct {
		name     string
		settings alarm.KasaSettings
		wantErr  bool
	}{
		{
			name:     "disabled and empty",
			settings: alarm.KasaSettings{},
			wantErr:  false,
		},
		{
			name:     "disabled with IDs ignores the list",
			settings: alarm.KasaSettings{Enabled: false, PlugIDs: []string{"plug-1", "plug-2"}},
			wantErr:  false,
		},
		{
			name:     "enabled without plugs",
			settings: alarm.KasaSettings{Enabled: true},
			wantErr:  true,
		},
		{
			name:     "enabled with only empty IDs",
			settings: alarm.KasaSettings{Enabled: true, PlugIDs: []string{"", "  "}},
			wantErr:  true,
		},
		{
			name:     "enabled with plugs",
			settings: alarm.KasaSettings{Enabled: true, PlugIDs: []string{"plug-1", "plug-2"}},
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		err := alarmapp.ValidateKasa(tt.settings)

		if tt.wantErr && err == nil {
			t.Errorf("alarmapp.ValidateKasa(%s) = nil, want error", tt.name)
		}

		if !tt.wantErr && err != nil {
			t.Errorf("alarmapp.ValidateKasa(%s) = %v, want nil", tt.name, err)
		}
	}
}

// discoveredKasaService returns a KasaService whose cache holds the
// given plug IDs, for executor tests that switch real plugs on.
func discoveredKasaService(t *testing.T, ids ...string) (*KasaService, *fakeKasaClient) {
	t.Helper()

	plugs := make([]kasa.Plug, 0, len(ids))
	for _, id := range ids {
		plugs = append(plugs, kasa.Plug{ID: id, IP: "127.0.0.1"})
	}

	fake := &fakeKasaClient{plugs: plugs}
	service := NewKasaService(fake)

	if err := service.Discover(context.Background()); err != nil {
		t.Fatalf("Discover error = %v, want nil", err)
	}

	return service, fake
}

func TestStartPlugControlSwitchesAllPlugsWhenEnabled(t *testing.T) {
	service, fake := discoveredKasaService(t, "plug-1", "plug-2")
	executor := alarmapp.NewExecutor(nil, nil, service, nil)

	a := alarm.Alarm{
		ID:   "alarm-1",
		Kasa: alarm.KasaSettings{Enabled: true, PlugIDs: []string{"plug-1", "plug-2"}},
	}

	if err := executor.StartPlugControl(context.Background(), a); err != nil {
		t.Fatalf("StartPlugControl error = %v, want nil", err)
	}

	waitForRelayChanges(t, fake, []string{"plug-1:on", "plug-2:on"})
}

func TestStartPlugControlDisabledDoesNothing(t *testing.T) {
	service, fake := discoveredKasaService(t, "plug-1")
	executor := alarmapp.NewExecutor(nil, nil, service, nil)

	a := alarm.Alarm{
		ID:   "alarm-1",
		Kasa: alarm.KasaSettings{Enabled: false, PlugIDs: []string{"plug-1"}},
	}

	if err := executor.StartPlugControl(context.Background(), a); err != nil {
		t.Fatalf("StartPlugControl error = %v, want nil", err)
	}

	// Give a stray background switch time to show up before declaring
	// the disabled path silent.
	time.Sleep(50 * time.Millisecond)

	if changes := fake.changes(); len(changes) != 0 {
		t.Errorf("relay changes = %v, want none when plug control is disabled", changes)
	}
}

func TestStartPlugControlOneFailingPlugDoesNotBlockOthers(t *testing.T) {
	service, fake := discoveredKasaService(t, "plug-1", "plug-2")
	fake.mu.Lock()
	fake.failPlugIDs = map[string]bool{"plug-1": true}
	fake.mu.Unlock()

	executor := alarmapp.NewExecutor(nil, nil, service, nil)

	a := alarm.Alarm{
		ID:   "alarm-1",
		Kasa: alarm.KasaSettings{Enabled: true, PlugIDs: []string{"plug-1", "plug-2"}},
	}

	if err := executor.StartPlugControl(context.Background(), a); err != nil {
		t.Fatalf("StartPlugControl error = %v, want nil even when a plug fails", err)
	}

	waitForRelayChanges(t, fake, []string{"plug-2:on"})
}

// waitForRelayChanges polls the fake's recorded changes until they
// match want, bounding the wait so a wedged background switch fails
// the test instead of hanging it.
func waitForRelayChanges(t *testing.T, fake *fakeKasaClient, want []string) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) {
		if slices.Equal(fake.changes(), want) {
			return
		}

		time.Sleep(5 * time.Millisecond)
	}

	t.Fatalf("relay changes = %v, want %v", fake.changes(), want)
}
