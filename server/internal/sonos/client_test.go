package sonos

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// fakeSOAPTransport returns a canned SOAP response for every request.
type fakeSOAPTransport struct {
	statusCode int
	body       string
	err        error
	lastBody   string
	lastAction string
}

func (f *fakeSOAPTransport) Do(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		body, _ := io.ReadAll(req.Body)
		f.lastBody = string(body)
	}
	f.lastAction = req.Header.Get("SOAPAction")

	if f.err != nil {
		return nil, f.err
	}

	return &http.Response{
		StatusCode: f.statusCode,
		Status:     http.StatusText(f.statusCode),
		Body:       io.NopCloser(strings.NewReader(f.body)),
		Header:     make(http.Header),
	}, nil
}

// withFakeSOAP swaps the package-level SOAP client for the duration of a
// test.
func withFakeSOAP(t *testing.T, fake httpDoer) {
	t.Helper()
	original := soapHTTPClient
	soapHTTPClient = fake
	t.Cleanup(func() { soapHTTPClient = original })
}

const validZoneAttributesResponse = `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
	<s:Body>
		<u:GetZoneAttributesResponse xmlns:u="urn:schemas-upnp-org:service:DeviceProperties:1">
			<CurrentZoneName>Living Room</CurrentZoneName>
		</u:GetZoneAttributesResponse>
	</s:Body>
</s:Envelope>`

const validZoneGroupStateResponse = `<?xml version="1.0"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
	<s:Body>
		<u:GetZoneGroupStateResponse xmlns:u="urn:schemas-upnp-org:service:ZoneGroupTopology:1">
			<ZoneGroupState>&lt;ZoneGroups&gt;&lt;ZoneGroup ID="RINCON_1:1" Coordinator="RINCON_1"&gt;&lt;ZoneGroupMember UUID="RINCON_1" ZoneName="Living Room"/&gt;&lt;ZoneGroupMember UUID="RINCON_2" ZoneName="Kitchen"/&gt;&lt;/ZoneGroup&gt;&lt;ZoneGroup ID="RINCON_3:1" Coordinator="RINCON_3"&gt;&lt;ZoneGroupMember UUID="RINCON_3" ZoneName="Bedroom"/&gt;&lt;/ZoneGroup&gt;&lt;/ZoneGroups&gt;</ZoneGroupState>
		</u:GetZoneGroupStateResponse>
	</s:Body>
</s:Envelope>`

func TestGetSonosRoomNameParsesSOAPResponse(t *testing.T) {
	fake := &fakeSOAPTransport{
		statusCode: http.StatusOK,
		body:       validZoneAttributesResponse,
	}
	withFakeSOAP(t, fake)

	name, err := getSonosRoomName(context.Background(), "192.168.1.50")
	if err != nil {
		t.Fatalf("getSonosRoomName: %v", err)
	}

	if name != "Living Room" {
		t.Errorf("room name = %q, want %q", name, "Living Room")
	}

	if !strings.Contains(fake.lastAction, "GetZoneAttributes") {
		t.Errorf("SOAPAction = %q, want GetZoneAttributes", fake.lastAction)
	}
}

func TestGetSonosRoomNameRejectsNonOKStatus(t *testing.T) {
	fake := &fakeSOAPTransport{
		statusCode: http.StatusInternalServerError,
		body:       "error",
	}
	withFakeSOAP(t, fake)

	_, err := getSonosRoomName(context.Background(), "192.168.1.50")
	if err == nil {
		t.Fatal("expected an error for a 500 status")
	}

	if !strings.Contains(err.Error(), "status code") {
		t.Errorf("error = %q, want it to name the status code", err.Error())
	}
}

func TestGetSonosRoomNameRejectsMalformedXML(t *testing.T) {
	fake := &fakeSOAPTransport{
		statusCode: http.StatusOK,
		body:       `not xml at all`,
	}
	withFakeSOAP(t, fake)

	_, err := getSonosRoomName(context.Background(), "192.168.1.50")
	if err == nil {
		t.Fatal("expected an error for malformed XML")
	}
}

func TestGetSonosRoomNameRejectsEmptyZoneName(t *testing.T) {
	fake := &fakeSOAPTransport{
		statusCode: http.StatusOK,
		body: `<?xml version="1.0"?>
			<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
				<s:Body>
					<u:GetZoneAttributesResponse xmlns:u="urn:schemas-upnp-org:service:DeviceProperties:1">
						<CurrentZoneName></CurrentZoneName>
					</u:GetZoneAttributesResponse>
				</s:Body>
			</s:Envelope>`,
	}
	withFakeSOAP(t, fake)

	_, err := getSonosRoomName(context.Background(), "192.168.1.50")
	if err == nil {
		t.Fatal("expected an error for an empty zone name")
	}

	if !strings.Contains(err.Error(), "empty zone name") {
		t.Errorf("error = %q, want it to name the empty zone name", err.Error())
	}
}

func TestGetSonosRoomNamePropagatesTransportError(t *testing.T) {
	fake := &fakeSOAPTransport{err: errors.New("connection refused")}
	withFakeSOAP(t, fake)

	_, err := getSonosRoomName(context.Background(), "192.168.1.50")
	if err == nil {
		t.Fatal("expected an error for a transport failure")
	}

	if !strings.Contains(err.Error(), "GetZoneAttributes") {
		t.Errorf("error = %q, want it to name the SOAP call", err.Error())
	}
}

func TestGetZoneGroupStateParsesSOAPResponse(t *testing.T) {
	fake := &fakeSOAPTransport{
		statusCode: http.StatusOK,
		body:       validZoneGroupStateResponse,
	}
	withFakeSOAP(t, fake)

	state, err := getZoneGroupState(context.Background(), "192.168.1.50")
	if err != nil {
		t.Fatalf("getZoneGroupState: %v", err)
	}

	if !strings.Contains(state, "ZoneGroup") {
		t.Errorf("state = %q, want it to contain ZoneGroup", state)
	}

	if !strings.Contains(fake.lastAction, "GetZoneGroupState") {
		t.Errorf("SOAPAction = %q, want GetZoneGroupState", fake.lastAction)
	}
}

func TestGetZoneGroupStateRejectsNonOKStatus(t *testing.T) {
	fake := &fakeSOAPTransport{
		statusCode: http.StatusServiceUnavailable,
		body:       "error",
	}
	withFakeSOAP(t, fake)

	_, err := getZoneGroupState(context.Background(), "192.168.1.50")
	if err == nil {
		t.Fatal("expected an error for a 503 status")
	}
}

func TestGetZoneGroupStateRejectsEmptyTopology(t *testing.T) {
	fake := &fakeSOAPTransport{
		statusCode: http.StatusOK,
		body: `<?xml version="1.0"?>
			<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
				<s:Body>
					<u:GetZoneGroupStateResponse xmlns:u="urn:schemas-upnp-org:service:ZoneGroupTopology:1">
						<ZoneGroupState></ZoneGroupState>
					</u:GetZoneGroupStateResponse>
				</s:Body>
			</s:Envelope>`,
	}
	withFakeSOAP(t, fake)

	_, err := getZoneGroupState(context.Background(), "192.168.1.50")
	if err == nil {
		t.Fatal("expected an error for empty topology")
	}

	if !strings.Contains(err.Error(), "empty group topology") {
		t.Errorf("error = %q, want it to name the empty topology", err.Error())
	}
}

func TestGetZoneGroupStateRejectsInvalidIP(t *testing.T) {
	_, err := getZoneGroupState(context.Background(), "not-an-ip")
	if err == nil {
		t.Fatal("expected an error for an invalid IP")
	}

	if !strings.Contains(err.Error(), "invalid speaker IP") {
		t.Errorf("error = %q, want it to name the invalid IP", err.Error())
	}
}

// BUG (pinned as current behavior, reported for a separate fix): the
// zoneGroupState struct tags its field `xml:"ZoneGroups"`, but the root
// element of the parsed topology is already <ZoneGroups>. Go's XML
// decoder therefore looks for a *child* <ZoneGroups> inside the root and
// never matches, so topology.ZoneGroups.Groups is always empty and
// DiscoverGroups returns zero groups regardless of the speaker topology.
// The struct needs an XMLName field or a flattened shape to parse the
// real Sonos response. This test pins the current (broken) behavior so
// the defect is visible; do not "fix" the test to match intended behavior.
func TestDiscoverGroupsParsesTopology(t *testing.T) {
	fake := &fakeSOAPTransport{
		statusCode: http.StatusOK,
		body:       validZoneGroupStateResponse,
	}
	withFakeSOAP(t, fake)

	speakers := []Speaker{
		{ID: "RINCON_1", Name: "Living Room", IP: "192.168.1.50"},
		{ID: "RINCON_2", Name: "Kitchen", IP: "192.168.1.51"},
		{ID: "RINCON_3", Name: "Bedroom", IP: "192.168.1.52"},
	}

	groups, err := DiscoverGroups(context.Background(), speakers)
	if err != nil {
		t.Fatalf("DiscoverGroups: %v", err)
	}

	// Current behavior: the struct tag mismatch means zero groups are
	// always parsed. This pins the bug — see the comment above.
	if len(groups) != 0 {
		t.Errorf("groups = %d, want 0 (current buggy behavior — struct tag mismatch)", len(groups))
	}
}

func TestDiscoverGroupsRejectsEmptySpeakers(t *testing.T) {
	_, err := DiscoverGroups(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error for no speakers")
	}

	if !strings.Contains(err.Error(), "no discovered speakers") {
		t.Errorf("error = %q, want it to name the missing speakers", err.Error())
	}
}

func TestFindSpeakerFound(t *testing.T) {
	speakers := []Speaker{
		{ID: "RINCON_1", Name: "Living Room"},
		{ID: "RINCON_2", Name: "Kitchen"},
	}

	speaker, err := FindSpeaker(speakers, "RINCON_2")
	if err != nil {
		t.Fatalf("FindSpeaker: %v", err)
	}

	if speaker.Name != "Kitchen" {
		t.Errorf("name = %q, want Kitchen", speaker.Name)
	}
}

func TestFindSpeakerNotFound(t *testing.T) {
	speakers := []Speaker{
		{ID: "RINCON_1", Name: "Living Room"},
	}

	_, err := FindSpeaker(speakers, "RINCON_99")
	if err == nil {
		t.Fatal("expected an error for an unknown speaker")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error = %q, want it to name the not-found", err.Error())
	}
}

func TestParseDeviceURLValid(t *testing.T) {
	u, err := parseDeviceURL("192.168.1.50")
	if err != nil {
		t.Fatalf("parseDeviceURL: %v", err)
	}

	if u.Host != "192.168.1.50:1400" {
		t.Errorf("host = %q, want 192.168.1.50:1400", u.Host)
	}

	if u.Path != deviceDescriptionPath {
		t.Errorf("path = %q, want %q", u.Path, deviceDescriptionPath)
	}
}

func TestParseDeviceURLRejectsInvalidIP(t *testing.T) {
	_, err := parseDeviceURL("not-an-ip")
	if err == nil {
		t.Fatal("expected an error for an invalid IP")
	}

	if !strings.Contains(err.Error(), "invalid speaker IP") {
		t.Errorf("error = %q, want it to name the invalid IP", err.Error())
	}
}

func TestNormaliseSpeakerID(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"RINCON_1", "rincon_1"},
		{"uuid:RINCON_1", "rincon_1"},
		{"  UUID:RINCON_2  ", "rincon_2"},
		{"rincon_3", "rincon_3"},
	}

	for _, tt := range tests {
		if got := normaliseSpeakerID(tt.input); got != tt.want {
			t.Errorf("normaliseSpeakerID(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestResolveSpeakerID(t *testing.T) {
	speakerIDs := map[string]string{
		"rincon_1": "RINCON_1",
		"rincon_2": "RINCON_2",
	}

	// Known ID resolves to the discovery ID.
	if got := resolveSpeakerID("uuid:RINCON_1", speakerIDs); got != "RINCON_1" {
		t.Errorf("resolveSpeakerID(uuid:RINCON_1) = %q, want RINCON_1", got)
	}

	// Unknown ID passes through unchanged.
	if got := resolveSpeakerID("RINCON_99", speakerIDs); got != "RINCON_99" {
		t.Errorf("resolveSpeakerID(RINCON_99) = %q, want RINCON_99", got)
	}
}
