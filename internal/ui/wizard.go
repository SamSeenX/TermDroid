package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type WizardMode int

const (
	WizardUSB WizardMode = iota
	WizardWireless
)

type TickMsg time.Time

func TickCmd() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

type WizardState struct {
	Mode        WizardMode
	TickCount   int
	PairIPPort  string
	PairCode    string
	ActiveField int
	ErrorMsg    string
	SuccessMsg  string
	IsPairing   bool
}

func InitialWizardState() WizardState {
	return WizardState{
		Mode:        WizardUSB,
		TickCount:   0,
		PairIPPort:  "",
		PairCode:    "",
		ActiveField: 0,
	}
}

func (m Model) handleWizardKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.Wizard.Mode == WizardWireless {
		return m.handleWirelessInputKeys(msg)
	}
	return m.handleUSBWatcherKeys(msg)
}

func (m Model) handleUSBWatcherKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "1", "u":
		m.Wizard.Mode = WizardUSB
		m.Wizard.ErrorMsg = ""
		return m, tea.Batch(LoadDevicesCmd(m.Executor), TickCmd())

	case "2", "w", "tab":
		m.Wizard.Mode = WizardWireless
		m.Wizard.ErrorMsg = ""
		return m, nil

	case "r", "enter":
		m.Status = "Checking for connected devices..."
		return m, LoadDevicesCmd(m.Executor)
	}

	return m, nil
}

func (m Model) handleWirelessInputKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "esc":
		m.Wizard.Mode = WizardUSB
		m.Wizard.ErrorMsg = ""
		m.Status = "Monitoring for USB cable connection..."
		return m, tea.Batch(LoadDevicesCmd(m.Executor), TickCmd())

	case "tab", "down", "shift+tab", "up":
		m.Wizard.ActiveField = (m.Wizard.ActiveField + 1) % 2
		return m, nil

	case "backspace":
		if m.Wizard.ActiveField == 0 && len(m.Wizard.PairIPPort) > 0 {
			m.Wizard.PairIPPort = m.Wizard.PairIPPort[:len(m.Wizard.PairIPPort)-1]
		} else if m.Wizard.ActiveField == 1 && len(m.Wizard.PairCode) > 0 {
			m.Wizard.PairCode = m.Wizard.PairCode[:len(m.Wizard.PairCode)-1]
		}
		return m, nil

	case "enter":
		if m.Wizard.PairIPPort == "" {
			m.Wizard.ErrorMsg = "IP:Port is required (Pairing Code optional if already paired)"
			return m, nil
		}
		m.Wizard.IsPairing = true
		m.Wizard.ErrorMsg = ""
		if m.Wizard.PairCode == "" {
			m.Status = "Connecting to wireless device..."
		} else {
			m.Status = "Initiating wireless pairing handshake..."
		}
		return m, PairDeviceCmd(m.Executor, m.Wizard.PairIPPort, m.Wizard.PairCode)

	default:
		if len(msg.Runes) > 0 {
			char := string(msg.Runes)
			if m.Wizard.ActiveField == 0 {
				if len(m.Wizard.PairIPPort) < 26 {
					m.Wizard.PairIPPort += char
				}
			} else {
				if len(m.Wizard.PairCode) < 6 {
					m.Wizard.PairCode += char
				}
			}
		}
		return m, nil
	}
}
