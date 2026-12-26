package alarm

import "encoding/json"

type SonosSettings struct {
	// Enabled controls whether the alarm starts Sonos audio when it
	// fires. An absent enabled flag decodes as enabled so alarms from
	// clients that predate the flag keep their audio.
	Enabled bool `json:"enabled"`

	Target SonosTarget `json:"target"`
	Source AudioSource `json:"source"`
	Volume int         `json:"volume"`

	// StartVolume is the volume gradual playback begins at before ramping
	// up to Volume. Zero ramps from silence.
	StartVolume int `json:"startVolume"`

	GradualVolume  bool `json:"gradualVolume"`
	VolumeDuration int  `json:"volumeDuration"`

	// StartOffsetMinutes is how many minutes before the alarm time playback
	// (and the gradual volume ramp, if enabled) begins. Zero starts audio at
	// the alarm time.
	StartOffsetMinutes int `json:"startOffsetMinutes"`
}

// UnmarshalJSON decodes the settings, defaulting an absent enabled flag
// to true. The outer *bool shadows the embedded field so only it sees
// the "enabled" key; the embedded settings decode the remaining fields.
func (s *SonosSettings) UnmarshalJSON(data []byte) error {
	type settings SonosSettings

	aux := struct {
		*settings
		Enabled *bool `json:"enabled"`
	}{settings: (*settings)(s)}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if aux.Enabled != nil {
		s.Enabled = *aux.Enabled
	} else {
		s.Enabled = true
	}

	return nil
}
