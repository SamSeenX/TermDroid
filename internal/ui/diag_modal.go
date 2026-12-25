package ui

import (
	"fmt"
	"strings"
	"termdroid/internal/bridge"
	"termdroid/internal/diagnostics"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type DiagLoadedMsg *diagnostics.DeviceDiagnostics

func LoadDiagnosticsCmd(exec *bridge.Executor, dev bridge.DeviceInfo) tea.Cmd {
	return func() tea.Msg {
		info, err := diagnostics.FetchFullDiagnostics(exec, dev)
		if err != nil {
			return StatusMsg(fmt.Sprintf("Diagnostics error: %v", err))
		}
		return DiagLoadedMsg(info)
	}
}

func SaveDiagnosticsCmd(info *diagnostics.DeviceDiagnostics) tea.Cmd {
	return func() tea.Msg {
		if info == nil {
			return StatusMsg("No diagnostics loaded yet")
		}
		path, err := diagnostics.SaveDiagnosticsReport(info)
		if err != nil {
			return StatusMsg(fmt.Sprintf("Save report failed: %v", err))
		}
		return StatusMsg(fmt.Sprintf("Diagnostics saved: %s", path))
	}
}

func (m Model) handleDiagModalKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "i":
		m.DiagModalOpen = false
		return m, nil
	case "r":
		if len(m.Devices) > 0 {
			m.Status = "Refreshing device diagnostics..."
			return m, LoadDiagnosticsCmd(m.Executor, m.Devices[m.ActiveDevice])
		}
		return m, nil
	case "s":
		return m, SaveDiagnosticsCmd(m.DiagInfo)
	}
	return m, nil
}

func (m Model) renderDiagModal() string {
	var b strings.Builder
	b.WriteString(StyleHeader.Render("Device Diagnostics & Hardware Health"))
	b.WriteString("\n\n")

	if m.DiagInfo == nil {
		b.WriteString(StyleNormalRow.Render("  Querying device hardware, battery, and display state..."))
		b.WriteString("\n\n")
		b.WriteString(StyleHelp.Render("  [Esc / i] Close"))
		return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorPrimary).Padding(1, 2).Render(b.String())
	}

	d := m.DiagInfo
	row := func(label, val string) {
		b.WriteString(fmt.Sprintf("  %-16s %s\n", StyleHelp.Render(label+":"), StyleNormalRow.Render(val)))
	}

	row("Model", fmt.Sprintf("%s (%s)", d.Model, d.Codename))
	row("Serial", d.Serial)
	row("Transport ID", d.TransportID)
	row("Connection", fmt.Sprintf("%s  %s", d.ConnectionType, d.IPAddress))
	b.WriteString("\n")
	row("OS / Patch", fmt.Sprintf("%s (%s) | Patch %s", d.AndroidVersion, d.SDKLevel, d.SecurityPatch))
	row("Hardware / ABI", d.HardwareABI)
	row("Memory (RAM)", d.RAMSummary)
	row("Uptime", d.Uptime)
	b.WriteString("\n")
	row("Battery", fmt.Sprintf("%s | Health: %s | %s", d.BatteryLevel, d.BatteryHealth, d.BatterySource))
	row("Thermal / Volt", fmt.Sprintf("%s | %s", d.BatteryTemp, d.BatteryVoltage))
	row("Display / Power", fmt.Sprintf("%s @ %s | State: %s", d.DisplaySize, d.DisplayDensity, d.ScreenState))
	b.WriteString("\n")
	b.WriteString(StyleHelp.Render("  [r] Refresh   [s] Save Report   [Esc / i] Close"))

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(1, 2).
		Render(b.String())
}
