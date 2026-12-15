package alarm

import (
	"encoding/json"
	"testing"
)

func TestSonosSettingsUnmarshalEnabledDefaultsToEnabled(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantOn  bool
	}{
		{
			name:    "absent enabled means enabled",
			payload: `{"target":{"type":"speaker","id":"spk"},"volume":40}`,
			wantOn:  true,
		},
		{
			name:    "explicit enabled true is kept",
			payload: `{"enabled":true,"volume":40}`,
			wantOn:  true,
		},
		{
			name:    "explicit enabled false is kept",
			payload: `{"enabled":false,"volume":40}`,
			wantOn:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s SonosSettings

			if err := json.Unmarshal([]byte(tt.payload), &s); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			if s.Enabled != tt.wantOn {
				t.Errorf("Enabled = %v, want %v", s.Enabled, tt.wantOn)
			}

			if s.Volume != 40 {
				t.Errorf("Volume = %d, want 40: other fields must still decode", s.Volume)
			}
		})
	}
}
