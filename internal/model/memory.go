package model

type MemoryInfo struct {
	TotalBytes  ByteSize     `json:"total_bytes"`
	TotalHuman  string       `json:"total_human"`
	Type        MemoryType   `json:"type"`
	Speed       Field[uint32] `json:"speed_mt_s"`
	TotalSlots  int          `json:"total_slots"`
	UsedSlots   int          `json:"used_slots"`
	Modules     []MemoryModule `json:"modules,omitempty"`
}

type MemoryModule struct {
	Index      int          `json:"index"`
	Capacity   ByteSize     `json:"capacity"`
	Type       MemoryType   `json:"type"`
	Speed      Field[uint32] `json:"speed_mt_s"`
	FormFactor FormFactor   `json:"form_factor"`
}