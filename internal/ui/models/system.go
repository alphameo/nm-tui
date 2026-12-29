package models

import (
	"context"
	"fmt"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/alphameo/lazynet/internal/ui/models/focus"
	"github.com/alphameo/lazynet/internal/ui/models/toggle"
	"github.com/alphameo/lazynet/internal/ui/styles"
)

type systemConfig struct {
	netDevicesIdx   int
	wwanIdx         int
	wifiIdx         int
	networkingIdx   int
	netDevicesBtnID string
	wwanBtnID       string
	wifiBtnID       string
	networkingBtnID string
	netDevicesLblID string
	wwanLblID       string
	wifiLblID       string
	networkingLblID string
}

var systemCfg = systemConfig{
	netDevicesIdx:   0,
	wwanIdx:         1,
	wifiIdx:         2,
	networkingIdx:   3,
	netDevicesBtnID: "net-devices-button",
	wwanBtnID:       "wwan-button",
	wifiBtnID:       "wifi-button",
	networkingBtnID: "networking-button",
	netDevicesLblID: "net-devices-label",
	wwanLblID:       "wwan-label",
	wifiLblID:       "wifi-label",
	networkingLblID: "networking-label",
}

type systemState int

const (
	SystemNil systemState = iota
	SystemScanning
	SystemTogglingWifi
	SystemTogglingWWAN
	SystemTogglingNetworking
	SystemDone
)

func (s *systemState) String() string {
	switch *s {
	case SystemScanning:
		return "Scanning"
	case SystemTogglingWWAN:
		return "Toggling WWAN"
	case SystemTogglingWifi:
		return "Toggling Wi-Fi"
	case SystemTogglingNetworking:
		return "Toggling Networking"
	case SystemDone:
		return styles.SymbolCheck
	default:
		return "Undefined"
	}
}

type systemKeyMap struct {
	prev   key.Binding
	next   key.Binding
	rescan key.Binding
}

type SystemModel struct {
	netDevices *NetworkDevicesModel

	wwan       toggle.Model
	wifi       toggle.Model
	networking toggle.Model

	connectivity string

	indicatorSpinner spinner.Model
	indicatorState   systemState
	IndicatorStyle   lipgloss.Style

	ControlsStyle lipgloss.Style

	focus bool

	focuses focus.Group

	keys systemKeyMap

	sysMngr SystemManager

	Style lipgloss.Style

	ConnectivityStyle lipgloss.Style
}

func NewSystemModel(
	networkDevices *NetworkDevicesModel,
	sysManager SystemManager,
) *SystemModel {
	wwan := newDefaultToggle()

	wifi := newDefaultToggle()

	networking := newDefaultToggle()

	s := newDefaultSpinner()

	model := &SystemModel{
		netDevices:       networkDevices,
		indicatorSpinner: s,
		indicatorState:   SystemDone,
		IndicatorStyle:   styles.DefaultStyle,

		wwan:       wwan,
		wifi:       wifi,
		networking: networking,

		connectivity: "",

		ControlsStyle: styles.DefaultStyle.Margin(1, 0),
		sysMngr:       sysManager,
		keys:          keyMap.system,

		Style:             lipgloss.NewStyle(),
		ConnectivityStyle: styles.BoldStyle,
	}

	focuses := make([]focus.Focusable, 4)
	focuses[systemCfg.netDevicesIdx] = networkDevices
	focuses[systemCfg.wwanIdx] = &model.wwan
	focuses[systemCfg.wifiIdx] = &model.wifi
	focuses[systemCfg.networkingIdx] = &model.networking
	model.focuses = *focus.NewGroup(focuses)

	return model
}

func (m *SystemModel) Resize(width, height int) {
	m.Style = sizedStyle(m.Style, width, height)

	width, height = innerSize(m.Style, width, height)

	controlsHeight := lipgloss.Height(m.controlsView())
	statuslineHeight := lipgloss.Height(m.indicatorView())
	netDevicesHeight := height - controlsHeight - statuslineHeight

	m.netDevices.Resize(width, netDevicesHeight)
}

func (m *SystemModel) Width() int { return m.Style.GetWidth() }

func (m *SystemModel) Height() int { return m.Style.GetHeight() }

func (m *SystemModel) Title() string { return "System" }

func (m *SystemModel) Focus() { m.focus = true }

func (m *SystemModel) Blur() { m.focus = false }

func (m *SystemModel) Focused() bool { return m.focus }

func (m *SystemModel) Init() tea.Cmd {
	return tea.Batch(
		m.netDevices.Init(),
		m.RescanCmd(),
		m.focuses.FocusCurrent(),
	)
}

func (m *SystemModel) Update(msg tea.Msg) (*SystemModel, tea.Cmd) {
	if !m.focus {
		return m, nil
	}

	switch msg := msg.(type) {
	case RescanSystemMsg:
		return m, m.RescanCmd()
	case tea.KeyPressMsg:
		if cmd, handled := m.tryHandleKeyPress(msg); handled {
			return m, cmd
		}
	case tea.MouseReleaseMsg:
		if cmd, handled := m.tryHandleMouseRelease(msg); handled {
			return m, cmd
		}
	}

	var cmd tea.Cmd
	var cmds []tea.Cmd

	if m.indicatorState != SystemDone {
		m.indicatorSpinner, cmd = m.indicatorSpinner.Update(msg)
		cmds = append(cmds, cmd)
	}

	m.wwan, cmd = m.wwan.Update(msg)
	cmds = append(cmds, cmd)

	m.wifi, cmd = m.wifi.Update(msg)
	cmds = append(cmds, cmd)

	m.networking, cmd = m.networking.Update(msg)
	cmds = append(cmds, cmd)

	m.netDevices, cmd = m.netDevices.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *SystemModel) tryHandleKeyPress(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	switch {
	case key.Matches(msg, m.keys.next):
		return m.focuses.FocusCycleNextCmd(), true
	case key.Matches(msg, m.keys.prev):
		return m.focuses.FocusCyclePrevCmd(), true
	case key.Matches(msg, m.keys.rescan):
		return m.RescanCmd(), true
	}
	if key.Matches(msg, m.wwan.Keys.Toggle) && m.wwan.Focused() {
		return m.toggleWWAN(), true
	}
	if key.Matches(msg, m.wifi.Keys.Toggle) && m.wifi.Focused() {
		return m.toggleWIFI(), true
	}
	if key.Matches(msg, m.networking.Keys.Toggle) && m.networking.Focused() {
		return m.toggleNetworking(), true
	}

	return nil, false
}

func (m *SystemModel) tryHandleMouseRelease(msg tea.MouseReleaseMsg) (tea.Cmd, bool) {
	if msg.Button != tea.MouseLeft {
		return nil, true
	}
	if zone.Get(systemCfg.netDevicesBtnID).InBounds(msg) {
		var cmd tea.Cmd
		m.netDevices, cmd = m.netDevices.Update(msg)
		focusCmd := m.focuses.SetFocusIdx(systemCfg.netDevicesIdx)
		return tea.Batch(cmd, focusCmd), true
	}
	var cmds []tea.Cmd
	if zone.Get(systemCfg.wwanLblID).InBounds(msg) {
		cmds = append(cmds, m.focuses.SetFocusIdx(systemCfg.wwanIdx))
		if zone.Get(systemCfg.wwanBtnID).InBounds(msg) {
			cmds = append(cmds, m.toggleWWAN())
		}
		return tea.Batch(cmds...), true
	}
	if zone.Get(systemCfg.wifiLblID).InBounds(msg) {
		cmds = append(cmds, m.focuses.SetFocusIdx(systemCfg.wifiIdx))
		if zone.Get(systemCfg.wifiBtnID).InBounds(msg) {
			cmds = append(cmds, m.toggleWIFI())
		}
		return tea.Batch(cmds...), true
	}

	if zone.Get(systemCfg.networkingLblID).InBounds(msg) {
		cmds = append(cmds, m.focuses.SetFocusIdx(systemCfg.networkingIdx))
		if zone.Get(systemCfg.networkingBtnID).InBounds(msg) {
			cmds = append(cmds, m.toggleNetworking())
		}
		return tea.Batch(cmds...), true
	}

	return nil, false
}

func (m *SystemModel) View() string {
	netDevices := m.netDevices.View()
	netDevices = zone.Mark(systemCfg.netDevicesBtnID, netDevices)

	controls := m.controlsView()
	statusline := m.indicatorView()

	view := lipgloss.JoinVertical(
		lipgloss.Center,
		netDevices,
		controls,
		statusline,
	)
	return m.Style.Render(view)
}

func (m *SystemModel) indicatorView() string {
	var view string
	if m.indicatorState != SystemDone {
		view = fmt.Sprintf(
			"%s %s",
			m.indicatorState.String(),
			m.indicatorSpinner.View(),
		)
	} else {
		view = m.indicatorState.String()
	}
	return m.IndicatorStyle.Render(view)
}

func (m *SystemModel) controlsView() string {
	wwan := m.wwan.View()
	wwan = zone.Mark(systemCfg.wwanBtnID, wwan)
	wwan = lipgloss.JoinHorizontal(lipgloss.Center, "WWAN       ", wwan)
	wwan = zone.Mark(systemCfg.wwanLblID, wwan)

	wifi := m.wifi.View()
	wifi = zone.Mark(systemCfg.wifiBtnID, wifi)
	wifi = lipgloss.JoinHorizontal(lipgloss.Center, "Wi-Fi      ", wifi)
	wifi = zone.Mark(systemCfg.wifiLblID, wifi)

	networking := m.networking.View()
	networking = zone.Mark(systemCfg.networkingBtnID, networking)
	networking = lipgloss.JoinHorizontal(lipgloss.Center, "Networking ", networking)
	networking = zone.Mark(systemCfg.networkingLblID, networking)

	connectivity := m.ConnectivityStyle.Render(m.connectivity)
	connectivity = fmt.Sprintf("Connectivity %s", connectivity)

	togglers := lipgloss.JoinVertical(
		lipgloss.Left,
		wwan,
		wifi,
		networking,
		"",
		connectivity,
	)

	return m.ControlsStyle.Render(togglers)
}

func (m *SystemModel) RescanCmd() tea.Cmd {
	return tea.Sequence(
		m.setStateCmd(SystemScanning),
		func() tea.Msg {
			list, err := m.sysMngr.ListNetworkDevices(context.Background())
			if err != nil {
				return NotifyCmd("Cannot get network devices")
			}

			m.netDevices.setProfiles(list)

			radioStatus, err := m.sysMngr.GetRadioStatus(context.Background())
			if err != nil {
				return NotifyCmd("Cannot get radio status")
			}
			m.wwan.SetValue(radioStatus.EnabledWWAN)
			m.wifi.SetValue(radioStatus.EnabledWifi)

			networkingStatus, err := m.sysMngr.IsNetworkingEnabled(context.Background())
			if err != nil {
				return NotifyCmd("Cannot get networking status")
			}
			m.networking.SetValue(networkingStatus)

			conStatus, err := m.sysMngr.GetConnectivityStatus(context.Background())
			if err != nil {
				return NotifyCmd("Cannot get connection status")
			}
			m.connectivity = conStatus.String()

			return m.setStateCmd(SystemDone)
		},
	)
}

func (m *SystemModel) setStateCmd(state systemState) tea.Cmd {
	updCmd := func() tea.Msg {
		m.indicatorState = state
		return NilMsg{}
	}

	if state == SystemDone {
		return updCmd
	}
	return tea.Sequence(updCmd, m.indicatorSpinner.Tick)
}

func (m *SystemModel) toggleWWAN() tea.Cmd {
	if m.indicatorState != SystemDone {
		return nil
	}
	return tea.Sequence(
		m.setStateCmd(SystemTogglingWWAN),
		func() tea.Msg {
			var err error
			if m.wwan.Value() {
				err = m.sysMngr.DisableWWAN(context.Background())
			} else {
				err = m.sysMngr.EnableWWAN(context.Background())
			}
			if err != nil {
				return NotifyCmd("Failed toggling WWAN")
			}

			return m.RescanCmd()
		},
	)
}

func (m *SystemModel) toggleWIFI() tea.Cmd {
	if m.indicatorState != SystemDone {
		return nil
	}
	return tea.Sequence(
		m.setStateCmd(SystemTogglingWifi),
		func() tea.Msg {
			var err error
			if m.wifi.Value() {
				err = m.sysMngr.DisableWifi(context.Background())
			} else {
				err = m.sysMngr.EnableWifi(context.Background())
			}
			if err != nil {
				return NotifyCmd("Failed toggling Wi-Fi")
			}

			return m.RescanCmd()
		},
	)
}

func (m *SystemModel) toggleNetworking() tea.Cmd {
	if m.indicatorState != SystemDone {
		return nil
	}
	return tea.Sequence(
		m.setStateCmd(SystemTogglingNetworking),
		func() tea.Msg {
			var err error
			if m.networking.Value() {
				err = m.sysMngr.DisableNetworking(context.Background())
			} else {
				err = m.sysMngr.EnableNetworking(context.Background())
			}
			if err != nil {
				return NotifyCmd("Failed toggling networking")
			}

			return m.RescanCmd()
		},
	)
}

type RescanSystemMsg struct{}

func RescanSystemCmd() tea.Cmd {
	return func() tea.Msg {
		return RescanSystemMsg{}
	}
}
