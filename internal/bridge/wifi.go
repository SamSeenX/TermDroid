package bridge

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

func (e *Executor) GetDeviceIP() (string, error) {
	out, err := e.RunADBWithTimeout(3*time.Second, "shell", "ip", "route")
	if err == nil && out != "" {
		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			for i, f := range fields {
				if f == "src" && i+1 < len(fields) {
					return fields[i+1], nil
				}
			}
		}
	}

	outWlan, errWlan := e.RunADBWithTimeout(3*time.Second, "shell", "ip", "-f", "inet", "addr", "show", "wlan0")
	if errWlan == nil && outWlan != "" {
		for _, line := range strings.Split(outWlan, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "inet ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					cidr := parts[1]
					ip := strings.Split(cidr, "/")[0]
					return ip, nil
				}
			}
		}
	}

	return "", errors.New("unable to resolve device local wifi ip")
}

func (e *Executor) SwitchToWireless(port string) (string, error) {
	if port == "" {
		port = "5555"
	}

	ip, err := e.GetDeviceIP()
	if err != nil {
		return "", err
	}

	_, err = e.RunADBWithTimeout(5*time.Second, "tcpip", port)
	if err != nil {
		return "", fmt.Errorf("failed to enable tcpip mode: %w", err)
	}

	time.Sleep(1500 * time.Millisecond)

	target := fmt.Sprintf("%s:%s", ip, port)
	out, err := e.RunADBWithTimeout(6*time.Second, "connect", target)
	if err != nil {
		return "", fmt.Errorf("failed to connect to %s: %w", target, err)
	}

	if strings.Contains(out, "connected") {
		_ = SaveLastWirelessTarget(target)
		return target, nil
	}

	return target, fmt.Errorf("connection response unexpected: %s", out)
}

func (e *Executor) ConnectWireless(target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", errors.New("ip:port is required")
	}

	out, err := e.RunADBWithTimeout(6*time.Second, "connect", target)
	if err != nil {
		return "", fmt.Errorf("failed to connect to %s: %w", target, err)
	}
	if !strings.Contains(out, "connected") {
		return "", fmt.Errorf("unexpected connection result: %s", strings.TrimSpace(out))
	}

	_ = SaveLastWirelessTarget(target)
	return fmt.Sprintf("Connected to %s", target), nil
}

// ParseMDNSServices extracts ip:port targets for _adb-tls-connect._tcp services.
func ParseMDNSServices(out string) []string {
	var targets []string
	seen := make(map[string]bool)
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "_adb-tls-connect._tcp") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		addr := fields[len(fields)-1]
		if strings.Contains(addr, ":") && !seen[addr] {
			seen[addr] = true
			targets = append(targets, addr)
		}
	}
	return targets
}

func (e *Executor) AutoReconnectWireless() (string, error) {
	if mdnsOut, err := e.RunADBWithTimeout(3*time.Second, "mdns", "services"); err == nil {
		for _, target := range ParseMDNSServices(mdnsOut) {
			if msg, err := e.ConnectWireless(target); err == nil {
				return msg, nil
			}
		}
	}

	cfg := LoadConfig()
	for _, target := range cfg.CachedWirelessTargets() {
		if msg, err := e.ConnectWireless(target); err == nil {
			return msg, nil
		}
	}

	return "", errors.New("no reachable wireless devices found")
}

func (e *Executor) PairDevice(ipPort, code string) (string, error) {
	ipPort = strings.TrimSpace(ipPort)
	code = strings.TrimSpace(code)

	if ipPort == "" || code == "" {
		return "", errors.New("ip:port and pairing code are both required")
	}

	pairOut, err := e.RunADBWithTimeout(8*time.Second, "pair", ipPort, code)
	if err != nil {
		return "", fmt.Errorf("pairing failed: %w", err)
	}

	if !strings.Contains(pairOut, "Successfully paired") && !strings.Contains(pairOut, "paired to") {
		return "", fmt.Errorf("unexpected pairing result: %s", pairOut)
	}

	connectTarget := ipPort
	parts := strings.Split(ipPort, ":")
	if len(parts) == 2 {
		connectTarget = fmt.Sprintf("%s:5555", parts[0])
	}

	connectOut, err := e.RunADBWithTimeout(8*time.Second, "connect", connectTarget)
	if err != nil {
		connectOut, err = e.RunADBWithTimeout(6*time.Second, "connect", ipPort)
		if err == nil && strings.Contains(connectOut, "connected") {
			_ = SaveLastWirelessTarget(ipPort)
		}
	} else if strings.Contains(connectOut, "connected") {
		_ = SaveLastWirelessTarget(connectTarget)
	}

	return fmt.Sprintf("Paired with %s (%s)", ipPort, strings.TrimSpace(connectOut)), nil
}

func (e *Executor) DisconnectDevice(target string) error {
	if target == "" {
		target = e.DeviceID
	}
	args := []string{"disconnect"}
	if target != "" {
		args = append(args, target)
	}
	_, err := e.RunADBWithTimeout(5*time.Second, args...)
	return err
}
