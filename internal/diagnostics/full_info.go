package diagnostics

import (
	"fmt"
	"strconv"
	"strings"
	"termdroid/internal/bridge"
	"time"
)

type DeviceDiagnostics struct {
	Model          string
	Codename       string
	Serial         string
	TransportID    string
	ConnectionType string
	IPAddress      string
	AndroidVersion string
	SDKLevel       string
	SecurityPatch  string
	HardwareABI    string
	Uptime         string
	RAMSummary     string
	BatteryLevel   string
	BatteryHealth  string
	BatteryTemp    string
	BatteryVoltage string
	BatterySource  string
	DisplaySize    string
	DisplayDensity string
	ScreenState    string
}

func FetchFullDiagnostics(exec *bridge.Executor, dev bridge.DeviceInfo) (*DeviceDiagnostics, error) {
	connType := "USB Bridge"
	if dev.IsWireless {
		connType = "Wireless Wi-Fi"
		if strings.Contains(dev.ID, "_adb-tls-connect") {
			connType = "Wireless mDNS"
		}
	}

	d := &DeviceDiagnostics{
		Model: strings.ReplaceAll(dev.Model, "_", " "), Serial: dev.ID, TransportID: dev.ID,
		ConnectionType: connType, IPAddress: dev.IPAddress, AndroidVersion: "N/A",
		SDKLevel: "N/A", SecurityPatch: "N/A", HardwareABI: "N/A", Uptime: "N/A",
		RAMSummary: "N/A", BatteryLevel: "N/A", BatteryHealth: "N/A", BatteryTemp: "N/A",
		BatteryVoltage: "N/A", BatterySource: "Discharging", DisplaySize: "N/A",
		DisplayDensity: "N/A", ScreenState: "Unknown",
	}

	parseProps(exec, d)
	parseMemInfo(exec, d)
	parseBatteryDetails(exec, d)
	parseDisplayAndPower(exec, d)

	if upOut, err := exec.RunADBWithTimeout(2*time.Second, "shell", "uptime", "-p"); err == nil {
		if trimmed := strings.TrimSpace(upOut); trimmed != "" {
			d.Uptime = strings.TrimPrefix(trimmed, "up ")
		}
	}
	if d.IPAddress == "" {
		if ip, err := exec.GetDeviceIP(); err == nil {
			d.IPAddress = ip
		}
	}
	return d, nil
}

func parseProps(exec *bridge.Executor, d *DeviceDiagnostics) {
	out, err := exec.RunADBWithTimeout(3*time.Second, "shell", "getprop")
	if err != nil {
		return
	}
	props := make(map[string]string)
	for _, line := range strings.Split(out, "\n") {
		if idx := strings.Index(line, "]: ["); idx > 0 && strings.HasPrefix(line, "[") {
			k := line[1:idx]
			v := strings.TrimSuffix(strings.TrimSpace(line[idx+4:]), "]")
			props[k] = v
		}
	}
	if v := props["ro.product.model"]; v != "" {
		d.Model = v
	}
	if v := props["ro.product.device"]; v != "" {
		d.Codename = v
	}
	if v := props["ro.serialno"]; v != "" {
		d.Serial = v
	}
	if v := props["ro.build.version.release"]; v != "" {
		d.AndroidVersion = "Android " + v
	}
	if v := props["ro.build.version.sdk"]; v != "" {
		d.SDKLevel = "API " + v
	}
	if v := props["ro.build.version.security_patch"]; v != "" {
		d.SecurityPatch = v
	}
	if plat, abi := props["ro.board.platform"], props["ro.product.cpu.abi"]; plat != "" || abi != "" {
		d.HardwareABI = strings.TrimSpace(plat + " (" + abi + ")")
	}
}

func parseMemInfo(exec *bridge.Executor, d *DeviceDiagnostics) {
	out, err := exec.RunADBWithTimeout(2*time.Second, "shell", "cat", "/proc/meminfo")
	if err != nil {
		return
	}
	var totalKB, availKB float64
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		val, _ := strconv.ParseFloat(fields[1], 64)
		if strings.HasPrefix(line, "MemTotal:") {
			totalKB = val
		} else if strings.HasPrefix(line, "MemAvailable:") {
			availKB = val
		}
	}
	if totalKB > 0 {
		d.RAMSummary = fmt.Sprintf("%.1f GB free / %.1f GB total", availKB/1048576.0, totalKB/1048576.0)
	}
}

func parseBatteryDetails(exec *bridge.Executor, d *DeviceDiagnostics) {
	out, err := exec.RunADBWithTimeout(3*time.Second, "shell", "dumpsys", "battery")
	if err != nil {
		return
	}
	healthMap := map[string]string{
		"1": "Unknown", "2": "Good", "3": "Overheat", "4": "Dead",
		"5": "Over Voltage", "6": "Unspecified Failure", "7": "Cold",
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "level:"):
			d.BatteryLevel = strings.TrimSpace(strings.TrimPrefix(line, "level:")) + "%"
		case strings.HasPrefix(line, "health:"):
			code := strings.TrimSpace(strings.TrimPrefix(line, "health:"))
			if name, ok := healthMap[code]; ok {
				d.BatteryHealth = name
			} else {
				d.BatteryHealth = "Code " + code
			}
		case strings.HasPrefix(line, "temperature:"):
			if t, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "temperature:"))); err == nil {
				d.BatteryTemp = fmt.Sprintf("%.1f C", float64(t)/10.0)
			}
		case strings.HasPrefix(line, "voltage:"):
			if mv, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "voltage:"))); err == nil {
				d.BatteryVoltage = fmt.Sprintf("%.2f V", float64(mv)/1000.0)
			}
		case line == "AC powered: true":
			d.BatterySource = "AC Fast"
		case line == "USB powered: true":
			d.BatterySource = "USB"
		case line == "Wireless powered: true":
			d.BatterySource = "Wireless"
		}
	}
}

func parseDisplayAndPower(exec *bridge.Executor, d *DeviceDiagnostics) {
	if out, err := exec.RunADBWithTimeout(2*time.Second, "shell", "wm", "size"); err == nil {
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, ":") {
				d.DisplaySize = strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
			}
		}
	}
	if out, err := exec.RunADBWithTimeout(2*time.Second, "shell", "wm", "density"); err == nil {
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, ":") {
				d.DisplayDensity = strings.TrimSpace(strings.SplitN(line, ":", 2)[1]) + " dpi"
			}
		}
	}
	if out, err := exec.RunADBWithTimeout(2*time.Second, "shell", "dumpsys", "power"); err == nil {
		for _, line := range strings.Split(out, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "mWakefulness=") {
				d.ScreenState = strings.TrimPrefix(trimmed, "mWakefulness=")
				break
			}
		}
	}
}
