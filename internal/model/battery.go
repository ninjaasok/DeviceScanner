package model

type BatteryInfo struct {
	Batteries []BatteryDevice `json:"batteries"`
}

type BatteryDevice struct {
	Name              string          `json:"name"`
	Model             string          `json:"model"`
	Manufacturer      string          `json:"manufacturer"`
	SerialNumber      Field[string]   `json:"serial_number"`
	Technology        string          `json:"technology"`
	DesignCapacity    Field[uint64]   `json:"design_capacity_uwh"`
	FullChargeCapacity Field[uint64]  `json:"full_charge_capacity_uwh"`
	CycleCount        Field[uint32]   `json:"cycle_count"`
	HealthScore       Field[uint8]    `json:"health_score"`
}
