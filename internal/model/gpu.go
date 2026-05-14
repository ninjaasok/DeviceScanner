package model

type GPUInfo struct {
	Cards   []GraphicsCard `json:"cards"`
	Display DisplayInfo   `json:"display"`
}

type GraphicsCard struct {
	Vendor   string      `json:"vendor"`
	Model    string      `json:"model"`
	Type     GPUType     `json:"type"`
	VRAM     Field[uint64] `json:"vram_bytes"`
	VRAMHuman string     `json:"vram_human"`
}

type DisplayInfo struct {
	Resolution  Field[string]  `json:"resolution"`
	RefreshRate Field[uint32]  `json:"refresh_rate_hz"`
	PanelType   Field[string]  `json:"panel_type"`
}