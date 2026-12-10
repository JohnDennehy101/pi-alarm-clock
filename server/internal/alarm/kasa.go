package alarm

// KasaSettings holds the per-alarm Kasa smart plug controls: whether
// plug control is enabled and which discovered plugs to switch on when
// the alarm fires. Plug IDs are the stable deviceIds from discovery.
type KasaSettings struct {
	Enabled bool `json:"enabled"`

	PlugIDs []string `json:"plugIds,omitempty"`
}
