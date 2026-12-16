package alarm

type ChromecastSettings struct {
	Enabled bool `json:"enabled"`

	DeviceID string `json:"deviceId,omitempty"`

	DisplayOffsetMinutes int `json:"displayOffsetMinutes"`

	DisplayDurationMinutes int `json:"displayDurationMinutes"`

	BoardTimeline string `json:"boardTimeline,omitempty"`

	// BoardTimelinePreset references a stored board preset by name.
	// It is mutually exclusive with BoardTimeline (a custom-order
	// expression): exactly one carries a configured alarm's board.
	BoardTimelinePreset string `json:"boardTimelinePreset,omitempty"`

	BoardIntro string `json:"boardIntro,omitempty"`

	// BoardIntroDuration overrides how long the board intro plays,
	// in whole seconds. When nil, the resolved intro views' default
	// durations apply.
	BoardIntroDuration *int `json:"boardIntroDuration,omitempty"`
}
