# Project Instructions: DeviceScanner Development

## 1. Project Goal
Develop "DeviceScanner," a native Linux application with a GUI and CLI mode, designed to collect and display detailed hardware specifications. The tool must be easily portable and cross-compilable for Windows.

## 2. Core Data Requirements
The application must extract the following data points based on the "Hardware Specification List":

* **System Info:** Manufacturer, Model Name, SKU, Serial Number, and OS.
* **Processor (CPU):** Full Name, Architecture, Core/Thread counts, and Clock Speeds.
* **Memory (RAM):** Capacity, Type (DDR4/5), Speed, Slot usage, and Form Factor.
* **Storage:** Drive Type (NVMe/SATA), Capacity, Health Status (S.M.A.R.T), and Expansion Slots.
* **Graphics & Display:** GPU models (Dedicated/Integrated), VRAM, Resolution, Refresh Rate, and Panel Type.
* **Battery (Laptops):** Health percentage, Cycle Count, and Charger wattage.
* **Connectivity:** Wi-Fi/Bluetooth versions, Ethernet availability, and I/O Port inventory.
* **Features:** Keyboard layout and Security features like TPM 2.0 or Fingerprint readers.

## 3. Recommended Stack for Portability
* **Language:** Go (Golang) or Rust (highly recommended for native performance and easy cross-compilation).
* **GUI Framework:** Fyne (Go) or Slint (Rust/C++) to ensure the UI runs natively on both X11/Wayland (Linux) and Win32 (Windows).

## 4. Implementation Instructions

### Phase 1: Hardware Abstraction Layer (HAL)
* Create an interface for "HardwareProvider".
* **Linux Implementation:** Use Go's `ghw` library or parse `/proc`, `/sys`, and `dmidecode`.
* **Windows Implementation:** Use WMI (Windows Management Instrumentation) queries.

### Phase 2: Dual-Mode Interface
* **CLI Mode:** If the `--cli` flag is passed, output the hardware list to the terminal in a formatted table or JSON.
* **GUI Mode:** Default mode. Use a tabbed layout (e.g., General, Storage, Display) to display the specs clearly.

### Phase 3: Build & Cross-Compilation
* Use a build script to handle dependencies like `gcc-multilib` or `mingw-w64` for Windows targeting.
* Ensure the binary is statically linked so it can run without installing external libraries.

## 5. Output Format
The final program should present information in a "User Readable Format" as defined in the provided hardware specification template.