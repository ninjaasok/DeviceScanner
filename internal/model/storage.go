package model

type StorageInfo struct {
	Disks []DiskInfo `json:"disks"`
}

type DiskInfo struct {
	Name          string           `json:"name"`
	Model         string           `json:"model"`
	SerialNumber  Field[string]    `json:"serial_number"`
	Type          StorageType      `json:"type"`
	Capacity      ByteSize         `json:"capacity"`
	CapacityHuman string           `json:"capacity_human"`
	Controller    string           `json:"controller"`
	HealthScore   Field[uint8]     `json:"health_score"`
	SmartStatus   Field[string]    `json:"smart_status"`
	PowerOnHours  Field[uint64]    `json:"power_on_hours"`
	Temperature   Field[float64]   `json:"temperature_celsius,omitempty"`
}