package model

type CPUInfo struct {
	Name        string      `json:"name"`
	Architecture string     `json:"architecture"`
	Cores       int         `json:"cores"`
	Threads     int         `json:"threads"`
	BaseClock   Field[float64] `json:"base_clock_mhz"`
	TurboClock  Field[float64] `json:"turbo_clock_mhz"`
	Vendor      string      `json:"vendor"`
}