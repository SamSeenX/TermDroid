package ui

import (
	"fmt"
	"strings"
	"termdroid/internal/bridge"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case StatusMsg:
		m.Status = string(msg)
		m.IsLoading = false
		m.Wizard.IsPairing = false
		return m, nil

	case PairingSuccessMsg:
		m.Status = string(msg)
		m.Wizard.IsPairing = false
		return m, LoadDevicesCmd(m.Executor)

	case AutoReconnectMsg:
		if msg.Err == nil {
			m.Status = msg.Msg
			return m, LoadDevicesCmd(m.Executor)
		}
		if m.Wizard.Mode == WizardUSB {
			m.Status = "Monitoring for USB cable connection..."
		}
		return m, nil

	case TickMsg:
		m.Wizard.TickCount++
		if len(m.Devices) == 0 {
			return m, tea.Batch(LoadDevicesCmd(m.Executor), TickCmd())
		}
		return m, TickCmd()

	case DevicesLoadedMsg:
		return m.handleDevicesLoaded(msg)

	case VitalsLoadedMsg:
		m.Vitals = msg
		return m, nil

	case DiagLoadedMsg:
		m.DiagInfo = msg
		m.Status = "Loaded full device diagnostics"
		return m, nil

	case StorageLoadedMsg:
		m.Storage = msg
		m.IsScanningStorage = false
		if m.ActiveTab == TabStorage {
			m.IsLoading = false
		}
		if m.Storage != nil && !isActionStatus(m.Status) {
			m.Status = fmt.Sprintf("Storage: %s used of %s", m.Storage.UsedSpace, m.Storage.TotalSpace)
		}
		return m, nil

	case ProcessesLoadedMsg:
		m.Processes = msg
		m.IsLoading = false
		m.Status = fmt.Sprintf("Loaded %d active processes", len(m.Processes))
		return m, nil

	case LogcatLoadedMsg:
		m.LogLines = msg
		m.IsLoading = false
		m.Status = fmt.Sprintf("Retrieved %d recent log lines", len(m.LogLines))
		return m, nil

	case NotificationsLoadedMsg:
		m.Notifications = msg
		m.IsLoading = false
		m.Status = fmt.Sprintf("Retrieved %d active notifications", len(m.Notifications))
		return m, nil

	case tea.KeyMsg:
		return m.handleKeyPress(msg)
	}

	return m, nil
}

func (m Model) handleDevicesLoaded(msg DevicesLoadedMsg) (tea.Model, tea.Cmd) {
	m.IsLoading = false
	var authorized []bridge.DeviceInfo
	var unauthorized []bridge.DeviceInfo

	for _, d := range msg {
		if d.State == "device" {
			authorized = append(authorized, d)
		} else if d.State == "unauthorized" {
			unauthorized = append(unauthorized, d)
		}
	}

	if len(authorized) > 0 {
		prevID := m.Executor.DeviceID
		m.Devices = authorized
		m.ActiveDevice = 0
		for i, d := range authorized {
			if d.ID == prevID {
				m.ActiveDevice = i
				break
			}
		}
		if m.DeviceCursor >= len(authorized) {
			m.DeviceCursor = len(authorized) - 1
		}
		active := authorized[m.ActiveDevice]
		m.Executor.DeviceID = active.ID
		mode := "USB"
		if active.IsWireless {
			mode = "Wi-Fi"
			if strings.Contains(active.ID, ":") {
				_ = bridge.SaveLastWirelessTarget(active.ID)
			}
		}
		if prevID == active.ID && m.Vitals != nil {
			m.Status = fmt.Sprintf("Rescanned: %d device(s) connected (active: %s)", len(authorized), active.DisplayModel())
			return m, nil
		}
		m.Status = fmt.Sprintf("Connected to %s via %s", active.DisplayModel(), mode)
		return m, LoadVitalsCmd(m.Executor)
	}

	m.Devices = nil
	if len(unauthorized) > 0 {
		dev := unauthorized[0]
		m.Status = fmt.Sprintf("Found %s: UNAUTHORIZED. Tap 'Allow' on phone screen.", dev.Model)
		m.Wizard.ErrorMsg = "Device unauthorized. Check phone and tap 'Allow USB debugging'."
		return m, nil
	}

	if !m.AutoReconnectTried {
		m.AutoReconnectTried = true
		m.Status = "Searching for paired wireless devices via mDNS..."
		return m, AutoReconnectCmd(m.Executor)
	}

	if m.Wizard.Mode == WizardUSB {
		m.Status = "Monitoring for USB cable connection..."
	}
	return m, nil
}

func isActionStatus(s string) bool {
	prefixes := []string{
		"Uploaded", "Pulled", "Deleted", "Renamed", "Created", "Moved", "Copied",
		"Push", "Pull", "Delete", "Failed", "Error",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
