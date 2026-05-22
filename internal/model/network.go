package model

type NetworkType string

const (
	NetEthernet  NetworkType = "Ethernet"
	NetWiFi      NetworkType = "WiFi"
	NetBluetooth NetworkType = "Bluetooth"
	NetWWAN      NetworkType = "WWAN"
	NetUnknown   NetworkType = "Unknown"
)

func (n NetworkType) String() string {
	return string(n)
}

type NetworkInfo struct {
	Devices []NetworkDevice `json:"devices"`
}

type NetworkDevice struct {
	Name      string        `json:"name"`
	Type      NetworkType   `json:"type"`
	Vendor    string        `json:"vendor"`
	Model     string        `json:"model"`
	Standard  Field[string] `json:"standard"`
	Driver    string        `json:"driver"`
	MACAddress Field[string] `json:"mac_address"`
}
