package model

import "time"

type SystemInfo struct {
	Manufacturer  string     `json:"manufacturer"`
	ModelName    string     `json:"model_name"`
	ProductSKU   string     `json:"product_sku"`
	SerialNumber Field[string] `json:"serial_number"`
	OperatingSystem string  `json:"operating_system"`
	BIOSVendor   string     `json:"bios_vendor"`
	BIOSVersion  string     `json:"bios_version"`
	ChassisType  string     `json:"chassis_type"`
}

type SystemReport struct {
	System       SystemInfo   `json:"system"`
	CPU          CPUInfo      `json:"cpu"`
	Memory       MemoryInfo   `json:"memory"`
	Storage      StorageInfo  `json:"storage"`
	GPU          GPUInfo      `json:"gpu"`
	Battery      BatteryInfo  `json:"battery"`
	Network      NetworkInfo  `json:"network"`
	ScanTimestamp time.Time  `json:"scan_timestamp"`
	ScanErrors   []string     `json:"scan_errors,omitempty"`
}