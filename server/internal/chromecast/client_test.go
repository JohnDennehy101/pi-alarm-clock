package chromecast

import (
	"context"
	"testing"

	pb "github.com/vishen/go-chromecast/cast/proto"
)

func TestFindDeviceFound(t *testing.T) {
	devices := []Device{
		{ID: "uuid-1", Name: "Living Room", IP: "192.168.1.10", Port: 8009},
		{ID: "uuid-2", Name: "Bedroom", IP: "192.168.1.11", Port: 8009},
	}

	device, err := FindDevice(devices, "uuid-2")
	if err != nil {
		t.Fatalf("FindDevice: %v", err)
	}

	if device.Name != "Bedroom" {
		t.Errorf("name = %q, want Bedroom", device.Name)
	}
}

func TestFindDeviceNotFound(t *testing.T) {
	devices := []Device{
		{ID: "uuid-1", Name: "Living Room", IP: "192.168.1.10", Port: 8009},
	}

	_, err := FindDevice(devices, "uuid-99")
	if err == nil {
		t.Fatal("expected an error for an unknown device")
	}
}

func TestFindDeviceEmptyList(t *testing.T) {
	_, err := FindDevice(nil, "uuid-1")
	if err == nil {
		t.Fatal("expected an error for an empty list")
	}
}

func TestConnectRejectsInvalidIP(t *testing.T) {
	_, err := Connect(context.Background(), Device{
		ID:   "uuid-1",
		Name: "Test",
		IP:   "not-an-ip",
		Port: 8009,
	})
	if err == nil {
		t.Fatal("expected an error for an invalid IP")
	}
}

func TestConnectRejectsInvalidPort(t *testing.T) {
	_, err := Connect(context.Background(), Device{
		ID:   "uuid-1",
		Name: "Test",
		IP:   "192.168.1.10",
		Port: 0,
	})
	if err == nil {
		t.Fatal("expected an error for port 0")
	}

	_, err = Connect(context.Background(), Device{
		ID:   "uuid-1",
		Name: "Test",
		IP:   "192.168.1.10",
		Port: -1,
	})
	if err == nil {
		t.Fatal("expected an error for a negative port")
	}
}

func stringPtr(s string) *string {
	return &s
}

func TestParseCastMessageTypeValid(t *testing.T) {
	msg := &pb.CastMessage{
		PayloadUtf8: stringPtr(`{"type":"RECEIVER_STATUS","status":{}}`),
	}

	payload, msgType, ok := parseCastMessageType(msg)
	if !ok {
		t.Fatal("expected ok for a valid message")
	}

	if msgType != "RECEIVER_STATUS" {
		t.Errorf("msgType = %q, want RECEIVER_STATUS", msgType)
	}

	if len(payload) == 0 {
		t.Error("payload is empty")
	}
}

func TestParseCastMessageTypeNilMessage(t *testing.T) {
	_, _, ok := parseCastMessageType(nil)
	if ok {
		t.Error("expected !ok for a nil message")
	}
}

func TestParseCastMessageTypeNilPayload(t *testing.T) {
	msg := &pb.CastMessage{}

	_, _, ok := parseCastMessageType(msg)
	if ok {
		t.Error("expected !ok for a nil payload")
	}
}

func TestParseCastMessageTypeInvalidJSON(t *testing.T) {
	msg := &pb.CastMessage{
		PayloadUtf8: stringPtr(`not json`),
	}

	_, _, ok := parseCastMessageType(msg)
	if ok {
		t.Error("expected !ok for invalid JSON")
	}
}

func TestParseCastMessageTypeMissingType(t *testing.T) {
	msg := &pb.CastMessage{
		PayloadUtf8: stringPtr(`{"status":{}}`),
	}

	_, _, ok := parseCastMessageType(msg)
	if ok {
		t.Error("expected !ok for a missing type field")
	}
}

func TestParseCastMessageTypeEmptyType(t *testing.T) {
	msg := &pb.CastMessage{
		PayloadUtf8: stringPtr(`{"type":""}`),
	}

	_, _, ok := parseCastMessageType(msg)
	if ok {
		t.Error("expected !ok for an empty type field")
	}
}

func TestReceiverAppStateHandlesStatusWithApp(t *testing.T) {
	state := &receiverAppState{}

	payload := []byte(`{
		"status": {
			"applications": [
				{"appId": "app-1", "displayName": "Backdrop"},
				{"appId": "app-2", "displayName": "Default Media Receiver"}
			]
		}
	}`)

	state.handleStatus(payload)

	if state.lastApp != "app-2" {
		t.Errorf("lastApp = %q, want app-2 (last in list)", state.lastApp)
	}
}

func TestReceiverAppStateHandlesEmptyApplications(t *testing.T) {
	state := &receiverAppState{lastApp: "app-1"}

	payload := []byte(`{"status": {"applications": []}}`)

	state.handleStatus(payload)

	if state.lastApp != "" {
		t.Errorf("lastApp = %q, want empty (backdrop)", state.lastApp)
	}
}

func TestReceiverAppStateHandlesMalformedJSON(t *testing.T) {
	state := &receiverAppState{lastApp: "app-1"}

	// Malformed JSON is silently ignored.
	state.handleStatus([]byte(`not json`))

	if state.lastApp != "app-1" {
		t.Errorf("lastApp = %q, want app-1 (unchanged on malformed JSON)", state.lastApp)
	}
}

func TestReceiverAppStateIgnoresSameApp(t *testing.T) {
	state := &receiverAppState{lastApp: "app-1"}

	payload := []byte(`{
		"status": {
			"applications": [
				{"appId": "app-1", "displayName": "Default Media Receiver"}
			]
		}
	}`)

	state.handleStatus(payload)

	if state.lastApp != "app-1" {
		t.Errorf("lastApp = %q, want app-1 (unchanged)", state.lastApp)
	}
}

func TestNewReceiverEventWatcherReturnsFunc(t *testing.T) {
	watcher := newReceiverEventWatcher()
	if watcher == nil {
		t.Fatal("expected a non-nil watcher function")
	}
}
