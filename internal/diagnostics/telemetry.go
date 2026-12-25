package diagnostics

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"termdroid/internal/bridge"
	"time"
)

type DeviceVitals struct {
	BatteryLevel       string
	BatteryTemperature string
	BatteryHealth      string
	BatteryCharging    bool
	ChargingSource     string
	WifiSSID           string
	CPULoad            string
	RAMSummary         string
}

func FetchVitals(exec *bridge.Executor) (*DeviceVitals, error) {
	vitals := &DeviceVitals{
		BatteryLevel:       "N/A",
		BatteryTemperature: "N/A",
		BatteryHealth:      "Good",
		BatteryCharging:    false,
		ChargingSource:     "Discharging",
		WifiSSID:           "Disconnected",
		CPULoad:            "Normal",
		RAMSummary:         "N/A",
	}

	batOut, err := exec.RunADBWithTimeout(3*time.Second, "shell", "dumpsys", "battery")
	if err == nil {
		for _, line := range strings.Split(batOut, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "level:") {
				vitals.BatteryLevel = strings.TrimSpace(strings.TrimPrefix(line, "level:")) + "%"
			} else if strings.HasPrefix(line, "temperature:") {
				tempStr := strings.TrimSpace(strings.TrimPrefix(line, "temperature:"))
				if t, parseErr := strconv.Atoi(tempStr); parseErr == nil {
					vitals.BatteryTemperature = fmt.Sprintf("%.1f C", float64(t)/10.0)
				}
			} else if strings.HasPrefix(line, "AC powered: true") {
				vitals.BatteryCharging = true
				vitals.ChargingSource = "AC Fast"
			} else if strings.HasPrefix(line, "USB powered: true") {
				vitals.BatteryCharging = true
				vitals.ChargingSource = "USB"
			} else if strings.HasPrefix(line, "Wireless powered: true") {
				vitals.BatteryCharging = true
				vitals.ChargingSource = "Wireless"
			}
		}
	}

	netOut, err := exec.RunADBWithTimeout(2*time.Second, "shell", "cmd", "wifi", "status")
	if err == nil {
		for _, line := range strings.Split(netOut, "\n") {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "SSID:") {
				parts := strings.Split(line, "SSID:")
				if len(parts) > 1 {
					ssid := strings.TrimSpace(parts[1])
					ssid = strings.Trim(ssid, "\"")
					fields := strings.Fields(ssid)
					if len(fields) > 0 && fields[0] != "" {
						vitals.WifiSSID = fields[0]
					}
					break
				}
			}
		}
	}

	cpuOut, err := exec.RunADBWithTimeout(3*time.Second, "shell", "dumpsys", "cpuinfo")
	if err == nil {
		lines := strings.Split(cpuOut, "\n")
		for _, line := range lines {
			if strings.Contains(line, "TOTAL:") {
				vitals.CPULoad = strings.TrimSpace(line)
				break
			}
		}
	}

	return vitals, nil
}

func SaveDiagnosticsReport(d *DeviceDiagnostics) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "Downloads", "TermDroid")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("diagnostics_%s.txt", time.Now().Format("20060102_150405")))
	report := fmt.Sprintf(
		"TermDroid Device Diagnostics (%s)\n"+
			"Model: %s (%s)\nSerial: %s\nTransport ID: %s\nConnection: %s (%s)\n"+
			"OS: %s (%s) | Patch: %s\nHardware: %s\nRAM: %s\nUptime: %s\n"+
			"Battery: %s | Health: %s | Temp: %s | Voltage: %s | Source: %s\n"+
			"Display: %s @ %s | Power State: %s\n",
		time.Now().Format(time.RFC3339),
		d.Model, d.Codename, d.Serial, d.TransportID, d.ConnectionType, d.IPAddress,
		d.AndroidVersion, d.SDKLevel, d.SecurityPatch, d.HardwareABI, d.RAMSummary, d.Uptime,
		d.BatteryLevel, d.BatteryHealth, d.BatteryTemp, d.BatteryVoltage, d.BatterySource,
		d.DisplaySize, d.DisplayDensity, d.ScreenState,
	)
	if err := os.WriteFile(path, []byte(report), 0644); err != nil {
		return "", err
	}
	return path, nil
}
