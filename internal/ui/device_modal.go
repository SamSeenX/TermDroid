package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) handleDeviceModalKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "d", "q":
		m.DeviceModalOpen = false
		return m, nil

	case "up", "k":
		if m.DeviceCursor > 0 {
			m.DeviceCursor--
		}
		return m, nil

	case "down", "j":
		if m.DeviceCursor < len(m.Devices)-1 {
			m.DeviceCursor++
		}
		return m, nil

	case "r", "R":
		m.Status = "Rescanning connected ADB devices..."
		return m, LoadDevicesCmd(m.Executor)

	case "x":
		if m.DeviceCursor >= 0 && m.DeviceCursor < len(m.Devices) {
			dev := m.Devices[m.DeviceCursor]
			if dev.IsWireless {
				m.Status = fmt.Sprintf("Disconnecting %s...", dev.ID)
				return m, DisconnectDeviceCmd(m.Executor, dev.ID)
			}
			m.Status = "USB devices cannot be disconnected via software. Unplug cable."
		}
		return m, nil

	case "enter":
		if m.DeviceCursor >= 0 && m.DeviceCursor < len(m.Devices) {
			m.ActiveDevice = m.DeviceCursor
			dev := m.Devices[m.ActiveDevice]
			m.Executor.DeviceID = dev.ID
			m.DeviceModalOpen = false
			m.Vitals = nil
			m.Status = fmt.Sprintf("Switched focus to %s (%s)", dev.DisplayModel(), dev.DisplayID())
			return m, tea.Batch(LoadVitalsCmd(m.Executor), m.onTabChanged())
		}
		return m, nil
	}

	return m, nil
}

func (m Model) renderDeviceModal() string {
	var b strings.Builder

	title := lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render("📱 CONNECTED ADB DEVICES")
	b.WriteString(title + "\n\n")

	if len(m.Devices) == 0 {
		b.WriteString(StyleHelp.Render("No authorized devices found.\n"))
	} else {
		for i, dev := range m.Devices {
			mode := "USB"
			if dev.IsWireless {
				mode = "Wi-Fi"
			}
			activeTag := ""
			if i == m.ActiveDevice {
				activeTag = " [ACTIVE]"
			}
			line := fmt.Sprintf("%s (%s)  [%s]%s", dev.DisplayModel(), dev.DisplayID(), mode, activeTag)
			if i == m.DeviceCursor {
				b.WriteString(StyleSelectedRow.Render("> "+line) + "\n")
			} else {
				b.WriteString(StyleNormalRow.Render("  "+line) + "\n")
			}
		}
	}

	b.WriteString("\n" + StyleHelp.Render("↑/↓: Select | Enter: Switch | r: Rescan | x: Disconnect Wi-Fi | Esc/d: Close"))

	box := StyleCard.Width(76).Render(b.String())
	if m.Width > 0 && m.Height > 0 {
		return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, box)
	}
	return "\n\n" + box
}
