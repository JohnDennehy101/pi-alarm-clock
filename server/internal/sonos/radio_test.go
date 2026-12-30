package sonos

import (
	"encoding/xml"
	"strings"
	"testing"
)

const validDIDLLite = `<DIDL-Lite xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/">
	<item id="FV:2/1" parentID="FV:2" restricted="true">
		<dc:title>RTE Radio 1</dc:title>
		<upnp:class>object.item.audioItem.audioBroadcast</upnp:class>
		<res protocolInfo="http-get:*:audio/mpeg:*">https://example.com/rte-radio-1</res>
		<resMD>&lt;DIDL-Lite&gt;metadata&lt;/DIDL-Lite&gt;</resMD>
	</item>
	<item id="FV:2/2" parentID="FV:2" restricted="true">
		<dc:title>Classic FM</dc:title>
		<res protocolInfo="http-get:*:audio/aac:*">https://example.com/classic-fm</res>
	</item>
	<item id="FV:2/3" parentID="FV:2" restricted="true">
		<dc:title>No Resource Station</dc:title>
	</item>
</DIDL-Lite>`

func TestDIDLLiteParsesStations(t *testing.T) {
	var didl didlLite

	if err := xml.Unmarshal([]byte(validDIDLLite), &didl); err != nil {
		t.Fatalf("xml.Unmarshal: %v", err)
	}

	if len(didl.Items) != 3 {
		t.Fatalf("items = %d, want 3", len(didl.Items))
	}

	// First item has title, resource URI, and metadata.
	first := didl.Items[0]
	if first.Title != "RTE Radio 1" {
		t.Errorf("title = %q, want RTE Radio 1", first.Title)
	}

	if len(first.Resources) != 1 {
		t.Fatalf("resources = %d, want 1", len(first.Resources))
	}

	if first.Resources[0].URI != "https://example.com/rte-radio-1" {
		t.Errorf("URI = %q, want the stream URL", first.Resources[0].URI)
	}

	if first.Resources[0].ProtocolInfo != "http-get:*:audio/mpeg:*" {
		t.Errorf("protocolInfo = %q", first.Resources[0].ProtocolInfo)
	}

	if !strings.Contains(first.ResMD, "DIDL-Lite") {
		t.Errorf("resMD = %q, want it to contain the metadata", first.ResMD)
	}

	// Second item has no resMD.
	second := didl.Items[1]
	if second.Title != "Classic FM" {
		t.Errorf("title = %q, want Classic FM", second.Title)
	}

	if second.ResMD != "" {
		t.Errorf("resMD = %q, want empty", second.ResMD)
	}

	// Third item has no resources — GetRadioStations skips these.
	third := didl.Items[2]
	if len(third.Resources) != 0 {
		t.Errorf("resources = %d, want 0", len(third.Resources))
	}
}

func TestDIDLLiteRejectsMalformedXML(t *testing.T) {
	var didl didlLite

	if err := xml.Unmarshal([]byte(`not xml`), &didl); err == nil {
		t.Fatal("expected an error for malformed XML")
	}
}

func TestDIDLLiteEmptyDocument(t *testing.T) {
	var didl didlLite

	if err := xml.Unmarshal([]byte(`<DIDL-Lite></DIDL-Lite>`), &didl); err != nil {
		t.Fatalf("xml.Unmarshal: %v", err)
	}

	if len(didl.Items) != 0 {
		t.Errorf("items = %d, want 0", len(didl.Items))
	}
}

func TestXMLEscape(t *testing.T) {
	escaped := xmlEscape(`a<b>&"c"`)
	if escaped != `a&lt;b&gt;&amp;&#34;c&#34;` {
		t.Errorf("xmlEscape = %q", escaped)
	}
}
