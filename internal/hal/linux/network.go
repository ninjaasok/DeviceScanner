//go:build linux

package linux

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/user/devicescanner/internal/model"
)

func (l *LinuxCollector) CollectNetwork() (model.NetworkInfo, error) {
	info := model.NetworkInfo{
		Devices: []model.NetworkDevice{},
	}

	err := l.collectWithTimeout(func(ctx context.Context) error {
		netDevices := l.collectNetInterfaces()
		btDevices := l.collectBluetoothDevices()
		info.Devices = append(info.Devices, netDevices...)
		info.Devices = append(info.Devices, btDevices...)

		return nil
	})

	if err != nil {
		return info, err
	}

	return info, nil
}

func (l *LinuxCollector) collectNetInterfaces() []model.NetworkDevice {
	var devices []model.NetworkDevice

	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return devices
	}

	for _, entry := range entries {
		name := entry.Name()

		if name == "lo" {
			continue
		}

		basePath := filepath.Join("/sys/class/net", name)

		if isVirtualNetInterface(basePath) {
			continue
		}

		netType := classifyNetInterface(name, basePath)

		dev := model.NetworkDevice{
			Name:   name,
			Type:   netType,
			Driver: l.readNetDriver(basePath),
		}

		vendor, product := l.readPCIInfo(basePath)
		dev.Vendor = vendor
		dev.Model = product

		switch netType {
		case model.NetEthernet:
			dev.Standard = l.detectEthernetStandard(name, basePath)
		case model.NetWiFi:
			dev.Standard = l.detectWiFiStandard(name)
		case model.NetWWAN:
			dev.Standard = l.detectWWANStandard(product)
		}

		if dev.Standard.Status == "" {
			dev.Standard = model.Field[string]{Value: "", Status: model.Unavailable}
		}

		devices = append(devices, dev)
	}

	return devices
}

func (l *LinuxCollector) collectBluetoothDevices() []model.NetworkDevice {
	var devices []model.NetworkDevice

	entries, err := os.ReadDir("/sys/class/bluetooth")
	if err != nil {
		return devices
	}

	for _, entry := range entries {
		name := entry.Name()

		if !strings.HasPrefix(name, "hci") || strings.Contains(name, ":") {
			continue
		}

		basePath := filepath.Join("/sys/class/bluetooth", name)

		dev := model.NetworkDevice{
			Name:   name,
			Type:   model.NetBluetooth,
			Driver: l.readBluetoothDriver(basePath),
		}

		devicePath := filepath.Join(basePath, "device")

		vendor, product := l.readPCIInfoFromDevice(devicePath)
		if vendor == "" || product == "" {
			vendor, product = l.readUSBDeviceInfo(devicePath)
		}
		dev.Vendor = vendor
		dev.Model = product

		dev.Standard = l.detectBluetoothVersion(name)

		if dev.Standard.Status == "" {
			dev.Standard = model.Field[string]{Value: "", Status: model.Unavailable}
		}

		devices = append(devices, dev)
	}

	return devices
}

func (l *LinuxCollector) readUSBDeviceInfo(devicePath string) (vendor, product string) {
	vendorID := readSysFileTrimmed(filepath.Join(devicePath, "idVendor"))
	productID := readSysFileTrimmed(filepath.Join(devicePath, "idProduct"))

	if vendorID == "" || productID == "" {
		vendorID, productID = l.parseUSBFromUevent(devicePath)
	}

	if vendorID == "" || productID == "" {
		parentVendor := readSysFileTrimmed(filepath.Join(devicePath, "..", "idVendor"))
		parentProduct := readSysFileTrimmed(filepath.Join(devicePath, "..", "idProduct"))
		if parentVendor != "" && parentProduct != "" {
			vendorID = parentVendor
			productID = parentProduct
		}
	}

	if vendorID != "" {
		vendor = lookupVendorName(vendorID)
	}

	if vendorID != "" && productID != "" {
		usbID := normalizeUSBID(vendorID, productID)
		known := map[string]string{
			"8087:0a2b": "Bluetooth Device",
			"8087:0025": "Bluetooth Device",
			"8087:07da": "Bluetooth Device",
			"0cf3:e300": "Qualcomm Atheros Bluetooth",
			"0489:e0a2": "Foxconn Bluetooth",
			"04ca:3015": "Lite-On Bluetooth",
			"0b05:17cb": "ASUS Bluetooth",
			"0bda:b009": "Realtek Bluetooth",
		}
		if name, ok := known[usbID]; ok {
			product = name
		} else {
			product = "USB Bluetooth"
		}
	}

	return vendor, product
}

func (l *LinuxCollector) parseUSBFromUevent(devicePath string) (vendorID, productID string) {
	ueventPath := filepath.Join(devicePath, "uevent")
	data, err := os.ReadFile(ueventPath)
	if err != nil {
		return "", ""
	}

	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "PRODUCT=") {
			parts := strings.SplitN(strings.TrimPrefix(line, "PRODUCT="), "/", 3)
			if len(parts) >= 2 {
				vendorID = parts[0]
				productID = parts[1]
			}
			break
		}
	}

	return vendorID, productID
}

func isVirtualNetInterface(basePath string) bool {
	devicePath := filepath.Join(basePath, "device")
	if _, err := os.Stat(devicePath); err != nil {
		return true
	}

	bridgePath := filepath.Join(basePath, "bridge")
	if _, err := os.Stat(bridgePath); err == nil {
		return true
	}

	name := filepath.Base(basePath)
	virtualPrefixes := []string{"br-", "docker", "veth", "virbr", "vnet", "lxcbr", "flannel", "cni", "cali", "kube", "nodelocaldns"}
	for _, prefix := range virtualPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return false
}

func classifyNetInterface(name, basePath string) model.NetworkType {
	if strings.HasPrefix(name, "wl") || strings.HasPrefix(name, "wlan") {
		return model.NetWiFi
	}

	if strings.HasPrefix(name, "wwan") || strings.HasPrefix(name, "wwp") || strings.HasPrefix(name, "cdc_") {
		return model.NetWWAN
	}

	if strings.HasPrefix(name, "en") || strings.HasPrefix(name, "eth") {
		if _, err := os.Stat(filepath.Join(basePath, "wireless")); err == nil {
			return model.NetWiFi
		}
		return model.NetEthernet
	}

	if _, err := os.Stat(filepath.Join(basePath, "wireless")); err == nil {
		return model.NetWiFi
	}

	return model.NetUnknown
}

func (l *LinuxCollector) readNetDriver(basePath string) string {
	driverPath := filepath.Join(basePath, "device", "driver")
	return l.readSysLinkBase(driverPath)
}

func (l *LinuxCollector) readSysLinkBase(linkPath string) string {
	target, err := os.Readlink(linkPath)
	if err != nil {
		return ""
	}
	return filepath.Base(target)
}

func (l *LinuxCollector) readBluetoothDriver(basePath string) string {
	driver := l.readSysLinkBase(filepath.Join(basePath, "device", "driver"))
	if driver == "" {
		driver = l.readSysLinkBase(filepath.Join(basePath, "driver"))
	}
	return driver
}

func (l *LinuxCollector) detectEthernetStandard(name, basePath string) model.Field[string] {
	speedPath := filepath.Join(basePath, "speed")
	speed := readSysFileTrimmed(speedPath)
	if speed != "" && speed != "-1" && speed != "4294967295" {
		return model.Field[string]{Value: formatEthernetSpeed(speed), Status: model.Available}
	}

	standard := l.inferEthernetStandardFromPCI(basePath)
	if standard != "" {
		return model.Field[string]{Value: standard, Status: model.Available}
	}

	return model.Field[string]{Value: "", Status: model.Unavailable}
}

func formatEthernetSpeed(speedStr string) string {
	switch speedStr {
	case "10":
		return "10 Mbps"
	case "100":
		return "100 Mbps"
	case "1000":
		return "1 Gbps"
	case "2500":
		return "2.5 Gbps"
	case "5000":
		return "5 Gbps"
	case "10000":
		return "10 Gbps"
	default:
		return speedStr + " Mbps"
	}
}

func (l *LinuxCollector) inferEthernetStandardFromPCI(basePath string) string {
	ueventPath := filepath.Join(basePath, "device", "uevent")
	data, err := os.ReadFile(ueventPath)
	if err != nil {
		return ""
	}

	pciID := ""
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "PCI_ID=") {
			pciID = strings.ToLower(strings.TrimPrefix(line, "PCI_ID="))
			break
		}
	}

	standards := map[string]string{
		"8086:15d8": "1 Gbps",
		"8086:15b7": "1 Gbps",
		"8086:15b8": "1 Gbps",
		"8086:15d6": "1 Gbps",
		"8086:15bb": "1 Gbps",
		"8086:15bc": "1 Gbps",
		"8086:156f": "1 Gbps",
		"8086:1570": "1 Gbps",
		"8086:1a1e": "1 Gbps",
		"8086:1a1f": "1 Gbps",
		"8086:0d4c": "2.5 Gbps",
		"8086:125b": "2.5 Gbps",
		"8086:125c": "2.5 Gbps",
		"10ec:8168": "1 Gbps",
		"10ec:8125": "2.5 Gbps",
	}

	if std, ok := standards[pciID]; ok {
		return std
	}

	return ""
}

func (l *LinuxCollector) detectWiFiStandard(ifaceName string) model.Field[string] {
	phyName := l.findWiFiPhy(ifaceName)
	if phyName == "" {
		return model.Field[string]{Value: "", Status: model.Unavailable}
	}

	bands := l.countWiFiBands(phyName)
	hasVHT := l.wifiSupportsVHT(phyName)
	hasHE := l.wifiSupportsHE(phyName)

	bandStr := "2.4/5 GHz"
	if bands >= 3 {
		bandStr = "2.4/5/6 GHz"
	} else if bands == 1 {
		bandStr = "2.4 GHz"
	}

	var standard string
	if hasHE {
		if bands >= 3 {
			standard = "Wi-Fi 6E (" + bandStr + ")"
		} else {
			standard = "Wi-Fi 6 (" + bandStr + ")"
		}
	} else if hasVHT {
		standard = "Wi-Fi 5 (" + bandStr + ")"
	} else {
		standard = "Wi-Fi 4 (" + bandStr + ")"
	}

	return model.Field[string]{Value: standard, Status: model.Available}
}

func (l *LinuxCollector) findWiFiPhy(ifaceName string) string {
	phyPath := filepath.Join("/sys/class/net", ifaceName, "phy80211/name")
	data, err := os.ReadFile(phyPath)
	if err != nil {
		return l.findWiFiPhyFromIw(ifaceName)
	}
	return strings.TrimSpace(string(data))
}

func (l *LinuxCollector) findWiFiPhyFromIw(ifaceName string) string {
	out, err := l.runIWDev()
	if err != nil {
		return ""
	}

	lines := strings.Split(out, "\n")
	for i, line := range lines {
		if strings.Contains(line, ifaceName) && i > 0 {
			for j := i - 1; j >= 0; j-- {
				if strings.HasPrefix(strings.TrimSpace(lines[j]), "phy#") {
					parts := strings.SplitN(strings.TrimSpace(lines[j]), "#", 2)
					if len(parts) >= 2 {
						return "phy" + strings.TrimSpace(parts[1])
					}
				}
			}
		}
	}
	return ""
}

func (l *LinuxCollector) runIWDev() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "iw", "dev")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (l *LinuxCollector) countWiFiBands(phyName string) int {
	infoPath := filepath.Join("/sys/class/ieee80211", phyName)

	entries, err := os.ReadDir(infoPath)
	if err != nil {
		return l.countBandsFromIW(phyName)
	}

	bandCount := 0
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "band") {
			bandCount++
		}
	}

	if bandCount > 0 {
		return bandCount
	}

	return l.countBandsFromIW(phyName)
}

func (l *LinuxCollector) countBandsFromIW(phyName string) int {
	phyIndex := strings.TrimPrefix(phyName, "phy")
	out, err := l.runIWPhyInfo(phyIndex)
	if err != nil {
		return 0
	}

	count := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "Band ") {
			count++
		}
	}
	return count
}

func (l *LinuxCollector) runIWPhyInfo(phyIndex string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "iw", "phy"+phyIndex, "info")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (l *LinuxCollector) wifiSupportsVHT(phyName string) bool {
	phyIndex := strings.TrimPrefix(phyName, "phy")
	out, err := l.runIWPhyInfo(phyIndex)
	if err != nil {
		return false
	}
	return strings.Contains(out, "VHT Cap")
}

func (l *LinuxCollector) wifiSupportsHE(phyName string) bool {
	phyIndex := strings.TrimPrefix(phyName, "phy")
	out, err := l.runIWPhyInfo(phyIndex)
	if err != nil {
		return false
	}
	return strings.Contains(out, "HE Cap")
}

func (l *LinuxCollector) detectBluetoothVersion(name string) model.Field[string] {
	version := l.readBTVersionFromHciconfig(name)
	if version != "" {
		return model.Field[string]{Value: version, Status: model.Available}
	}

	return model.Field[string]{Value: "", Status: model.Unavailable}
}

func (l *LinuxCollector) readBTVersionFromHciconfig(name string) string {
	if out := l.runHCIconfig(name, "version"); out != "" {
		if v := parseHCIVersion(out); v != "" {
			return v
		}
	}

	if out := l.runHCIconfig(name, "-a"); out != "" {
		if v := parseHCIVersion(out); v != "" {
			return v
		}
	}

	return ""
}

func (l *LinuxCollector) runHCIconfig(name, arg string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "hciconfig", name, arg)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func parseHCIVersion(line string) string {
	hciVersions := map[string]string{
		"1.0b": "1.0",
		"1.1":  "1.1",
		"1.2":  "1.2",
		"2.0":  "2.0",
		"2.1":  "2.1",
		"3.0":  "3.0",
		"4.0":  "4.0",
		"4.1":  "4.1",
		"4.2":  "4.2",
		"5.0":  "5.0",
		"5.1":  "5.1",
		"5.2":  "5.2",
		"5.3":  "5.3",
		"5.4":  "5.4",
	}

	for ver, label := range hciVersions {
		if strings.Contains(line, ver) {
			return "Bluetooth " + label
		}
	}

	return ""
}

func (l *LinuxCollector) detectWWANStandard(product string) model.Field[string] {
	productLower := strings.ToLower(product)
	switch {
	case strings.Contains(productLower, "5g"):
		return model.Field[string]{Value: "5G", Status: model.Available}
	case strings.Contains(productLower, "4g") || strings.Contains(productLower, "lte"):
		return model.Field[string]{Value: "4G LTE", Status: model.Available}
	case strings.Contains(productLower, "3g"):
		return model.Field[string]{Value: "3G", Status: model.Available}
	default:
		return model.Field[string]{Value: "", Status: model.Unavailable}
	}
}

func (l *LinuxCollector) readPCIInfo(basePath string) (vendor, product string) {
	return l.readPCIInfoFromDevice(filepath.Join(basePath, "device"))
}

func (l *LinuxCollector) readPCIInfoFromDevice(devicePath string) (vendor, product string) {
	ueventPath := filepath.Join(devicePath, "uevent")
	data, err := os.ReadFile(ueventPath)
	if err != nil {
		return "", ""
	}

	var pciID, pciSubsysID string
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		switch parts[0] {
		case "PCI_ID":
			pciID = parts[1]
		case "PCI_SUBSYS_ID":
			pciSubsysID = parts[1]
		}
	}

	vendorID := ""
	if pciID != "" {
		vp := strings.Split(pciID, ":")
		if len(vp) >= 1 {
			vendorID = vp[0]
		}
	}

	if vendorID != "" {
		vendor = lookupVendorName(vendorID)
	}

	product = l.lookupPCIProduct(pciID, pciSubsysID)

	return vendor, product
}

func lookupVendorName(vendorID string) string {
	vendors := map[string]string{
		"8086": "Intel Corporation",
		"8087": "Intel Corporation",
		"10ec": "Realtek Semiconductor",
		"14e4": "Broadcom Inc.",
		"168c": "Qualcomm Atheros",
		"1969": "Qualcomm Atheros",
		"1814": "Ralink Technology",
		"148c": "Ralink Technology",
		"11ab": "Marvell Technology",
		"8088": "Intel Corporation",
		"1d6a": "Marvell Semiconductor",
		"19a2": "ServerEngines",
		"10df": "Emulex Corporation",
		"1077": "QLogic Corp.",
	}
	if name, ok := vendors[vendorID]; ok {
		return name
	}
	return "PCI " + vendorID
}

func (l *LinuxCollector) lookupPCIProduct(pciID, pciSubsysID string) string {
	if pciID == "" {
		return ""
	}

	pciIDLower := strings.ToLower(pciID)

	known := map[string]string{
		"8086:24fd": "Wireless 8265/8275",
		"8086:24fb": "Wireless 8260",
		"8086:2526": "Wireless-AC 9260",
		"8086:2723": "Wireless-AC 9560",
		"8086:2725": "Wi-Fi 6 AX201",
		"8086:43f0": "Wi-Fi 6 AX201",
		"8086:a0f0": "Wi-Fi 6 AX201",
		"8086:34f0": "Wi-Fi 6 AX210",
		"8086:51f0": "Wi-Fi 6E AX211",
		"8086:7af0": "Wi-Fi 6E AX211",
		"8086:15d8": "Ethernet Connection I219-V",
		"8086:15b7": "Ethernet Connection I219-V",
		"8086:15b8": "Ethernet Connection I219-LM",
		"8086:15d6": "Ethernet Connection I219-LM",
		"8086:15bb": "Ethernet Connection I219-V",
		"8086:15bc": "Ethernet Connection I219-LM",
		"8086:156f": "Ethernet Connection I219-LM",
		"8086:1570": "Ethernet Connection I219-V",
		"8086:1a1e": "Ethernet Connection I219-LM",
		"8086:1a1f": "Ethernet Connection I219-V",
		"8086:0d4c": "Ethernet Connection I226-V",
		"8086:125b": "Ethernet Connection I225-V",
		"8086:125c": "Ethernet Connection I225-LM",
		"10ec:8168": "RTL8111/8168/8411 PCI Express Gigabit Ethernet",
		"10ec:8125": "RTL8125 2.5GbE Controller",
		"14e4:43a0": "BCM4360 802.11ac Wireless",
		"14e4:43b1": "BCM4350 802.11ac Wireless",
		"14e4:4364": "BCM4356 802.11ac Wireless",
	}

	if name, ok := known[pciIDLower]; ok {
		return name
	}

	return "PCI " + pciID
}

func normalizeUSBID(vendorID, productID string) string {
	v := strings.ToLower(vendorID)
	p := strings.ToLower(productID)
	if len(v) < 4 {
		v = strings.Repeat("0", 4-len(v)) + v
	}
	if len(p) < 4 {
		p = strings.Repeat("0", 4-len(p)) + p
	}
	return v + ":" + p
}
