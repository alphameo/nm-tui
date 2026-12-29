package models

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/alphameo/lazynet/internal/ui/styles"
	"github.com/alphameo/lazynet/internal/ui/tools/compositor"
	"github.com/alphameo/lazynet/internal/ui/tools/renderer"
)

type helpKeyMap struct {
	quit key.Binding
}

type helpConfig struct {
	title    string
	windowID string
}

var helpCfg = helpConfig{
	title:    "Help",
	windowID: "window",
}

type HelpModel struct {
	viewport viewport.Model
	help     help.Model
	keyMap   keyMaps

	keys helpKeyMap

	FullStyle    lipgloss.Style
	ShortStyle   lipgloss.Style
	TitleStyle   lipgloss.Style
	HeadingStyle lipgloss.Style
}

func NewHelpModel() *HelpModel {
	v := newDefaultViewport()
	v.MouseWheelEnabled = true
	h := newDefaultHelp()
	h.Ellipsis = styles.SymbolEllipsis
	h.ShortSeparator = fmt.Sprintf(" %s ", styles.SymbolSeparator)

	help := HelpModel{
		viewport: v,
		keyMap:   keyMap,
		help:     h,
		keys:     keyMap.help,

		FullStyle:    lipgloss.NewStyle(),
		ShortStyle:   lipgloss.NewStyle().MaxHeight(1),
		TitleStyle:   styles.DefaultStyle,
		HeadingStyle: styles.AccentStyle,
	}
	help.viewport.SetContent(help.fullView())
	return &help
}

func (m *HelpModel) ResizeFull(width, height int) {
	m.FullStyle = sizedStyle(m.FullStyle, width, height)
	width, height = innerSize(m.FullStyle, width, height)
	resizeViewport(&m.viewport, width, height)
}

func (m *HelpModel) ResizeShort(width int) {
	m.ShortStyle = m.ShortStyle.MaxWidth(width)
	width, _ = innerSize(m.ShortStyle, width, 0)
	m.help.SetWidth(width)
}

func (m *HelpModel) Init() tea.Cmd {
	m.viewport.GotoTop()
	return nil
}

func (m *HelpModel) Update(msg tea.Msg) (*HelpModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if key.Matches(msg, m.keys.quit) {
			return m, ClosePopupCmd()
		}
	case tea.MouseReleaseMsg:
		if !zone.Get(helpCfg.windowID).InBounds(msg) {
			return m, ClosePopupCmd()
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)

	return m, cmd
}

func (m *HelpModel) View() string {
	view := m.viewport.View()
	title := m.TitleStyle.Render(renderer.RenderTitle(helpCfg.title))
	view = m.FullStyle.Render(view)
	view = compositor.Compose(
		title,
		view,
		compositor.Center,
		compositor.Begin,
		0,
		0,
	)

	return zone.Mark(helpCfg.windowID, view)
}

func (m *HelpModel) ShortViewFor(bindings []key.Binding) string {
	return m.ShortStyle.Render(m.help.ShortHelpView(bindings))
}

func (m *HelpModel) fullView() string {
	var view string
	globalTTL := "Global"
	globalTTL = m.HeadingStyle.Render(globalTTL)
	global := m.globalFull()

	mainTTL := "Main"
	mainTTL = m.HeadingStyle.Render(mainTTL)
	main := m.mainFull()

	helpTTL := "Help Menu"
	helpTTL = m.HeadingStyle.Render(helpTTL)
	help := m.helpFull()

	systemTTL := "System"
	systemTTL = m.HeadingStyle.Render(systemTTL)
	system := m.systemFull()

	netDevicesTTL := "Network Devices"
	netDevicesTTL = m.HeadingStyle.Render(netDevicesTTL)
	netDevices := m.netDevicesFull()

	deviceInfoTTL := "Device Info"
	deviceInfoTTL = m.HeadingStyle.Render(deviceInfoTTL)
	deviceInfo := m.deviceInfoFull()

	availableNetworksTTL := "Available Networks"
	availableNetworksTTL = m.HeadingStyle.Render(availableNetworksTTL)
	availableNetworks := m.availableNetworksFull()

	connectorTTL := "Connector"
	connectorTTL = m.HeadingStyle.Render(connectorTTL)
	connector := m.connectorFull()

	hotspotCreatorTTL := "Hotspot Creator"
	hotspotCreatorTTL = m.HeadingStyle.Render(hotspotCreatorTTL)
	hotspotCreator := m.hotspotCreatorFull()

	networkProfilesTTL := "Network Profiles"
	networkProfilesTTL = m.HeadingStyle.Render(networkProfilesTTL)
	networkProfiles := m.networkProfilesFull()

	networksTTL := "Networks"
	networksTTL = m.HeadingStyle.Render(networksTTL)
	networks := m.networksFull()

	profileCreatorTTL := "Network Creator"
	profileCreatorTTL = m.HeadingStyle.Render(profileCreatorTTL)
	profileCreator := m.profileCreatorFull()

	profileEditorTTL := "Profile Editor"
	profileEditorTTL = m.HeadingStyle.Render(profileEditorTTL)
	profileEditor := m.profileEditorFull()

	confirmDialogsTTL := "Confirm Dialogs"
	confirmDialogsTTL = m.HeadingStyle.Render(confirmDialogsTTL)
	confirmDialogs := m.confirmFulll()
	view = lipgloss.JoinVertical(
		lipgloss.Left,
		view,
		globalTTL, m.help.FullHelpView(global), "",
		mainTTL, m.help.FullHelpView(main), "",
		helpTTL, m.help.FullHelpView(help), "",
		networksTTL, m.help.FullHelpView(networks), "",
		netDevicesTTL, m.help.FullHelpView(netDevices), "",
		deviceInfoTTL, m.help.FullHelpView(deviceInfo), "",
		profileCreatorTTL, m.help.FullHelpView(profileCreator), "",
		hotspotCreatorTTL, m.help.FullHelpView(hotspotCreator), "",
		availableNetworksTTL, m.help.FullHelpView(availableNetworks), "",
		connectorTTL, m.help.FullHelpView(connector), "",
		networkProfilesTTL, m.help.FullHelpView(networkProfiles), "",
		profileEditorTTL, m.help.FullHelpView(profileEditor), "",
		systemTTL, m.help.FullHelpView(system), "",
		confirmDialogsTTL, m.help.FullHelpView(confirmDialogs), "",
	)

	return view
}

func (m *HelpModel) globalFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.toggle.Toggle, "Enable/Disable toggle button"),
	}}
}

func (m *HelpModel) mainFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.main.quit, "Exit the application"),
		m.fullKB(m.keyMap.tabs.Next, "Move to next tab"),
		m.fullKB(m.keyMap.tabs.Prev, "Move to previous tab"),
		m.fullKB(m.keyMap.main.help, "Open/Close Help menu"),
	}}
}

func (m *HelpModel) mainShort() []key.Binding {
	return []key.Binding{m.keyMap.main.help}
}

func (m *HelpModel) helpFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.main.help, "Close Help menu"),
		m.fullKB(m.keyMap.main.closePopup, "Close popup with Help menu"),
	}}
}

func (m *HelpModel) helpShort() []key.Binding {
	return []key.Binding{
		m.keyMap.main.help,
		m.keyMap.main.closePopup,
	}
}

func (m *HelpModel) systemFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.system.prev, "Move to previous control"),
		m.fullKB(m.keyMap.system.next, "Move to next control"),
		m.fullKB(m.keyMap.system.rescan, "Rescan device state"),
	}}
}

func (m *HelpModel) systemShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.system.rescan,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) netDevicesFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.networkDevices.showInfo, "Show information about selected device"),
	}}
}

func (m *HelpModel) netDevicesShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.networkDevices.showInfo,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) deviceInfoFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.main.closePopup, "Close popup with information about device"),
	}}
}

func (m *HelpModel) deviceInfoShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.main.closePopup,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) availableNetworksFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.availableNetworks.connect, "Open Connector for selected network"),
		m.fullKB(
			m.keyMap.availableNetworks.activate,
			"Activate the connection to the selected network by SSID."+
				"Use profile credentials if it exists, or create new one",
		),
		m.fullKB(
			m.keyMap.availableNetworks.deactivate,
			"Deactivate connection to the selected network if SSID matches profile name",
		),
	}}
}

func (m *HelpModel) availableNetworksShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.availableNetworks.connect,
		m.keyMap.availableNetworks.activate,
		m.keyMap.availableNetworks.deactivate,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) connectorFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.connector.prev, "Move to previous field"),
		m.fullKB(m.keyMap.connector.next, "Move to next field"),
		m.fullKB(m.keyMap.password.toggleVisibility, "Toggle password visibility"),
		m.fullKB(m.keyMap.connector.connect, "Connect with entered settings"),
		m.fullKB(m.keyMap.main.closePopup, "Close Connector"),
	}}
}

func (m *HelpModel) connectorShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.password.toggleVisibility,
		m.keyMap.connector.connect,
		m.keyMap.main.closePopup,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) hotspotCreatorFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.hotspotCreator.prev, "Move to previous field"),
		m.fullKB(m.keyMap.hotspotCreator.next, "Move to next field"),
		m.fullKB(m.keyMap.password.toggleVisibility, "Toggle password visibility"),
		m.fullKB(m.keyMap.hotspotCreator.create, "Create hotspot profile with entered settings"),
		m.fullKB(m.keyMap.main.closePopup, "Close Hotspot Creator"),
	}}
}

func (m *HelpModel) hotspotCreatorShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.password.toggleVisibility,
		m.keyMap.hotspotCreator.create,
		m.keyMap.main.closePopup,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) networkProfilesFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(
			m.keyMap.networkProfiles.activate,
			"Activate connection to network associated with selected profile",
		),
		m.fullKB(
			m.keyMap.networkProfiles.deactivate,
			"Deactivate connection to network associated with selected profile",
		),
		m.fullKB(m.keyMap.networkProfiles.edit, "Open Profile Editor for selected profile"),
		m.fullKB(m.keyMap.networkProfiles.delete, "Delete network profile"),
	}}
}

func (m *HelpModel) networkProfilesShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.networkProfiles.activate,
		m.keyMap.networkProfiles.deactivate,
		m.keyMap.networkProfiles.edit,
		m.keyMap.networkProfiles.delete,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) networksFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.networks.win1, "Focus on 1st window"),
		m.fullKB(m.keyMap.networks.win2, "Focus on 2nd window"),
		m.fullKB(m.keyMap.networks.winPrev, "Focus on previous window"),
		m.fullKB(m.keyMap.networks.winNext, "Focus on next window"),
		m.fullKB(m.keyMap.networks.createProfile, "Open network Profile Creator"),
		m.fullKB(m.keyMap.networks.createHotspot, "Open Hotspot Creator"),
		m.fullKB(m.keyMap.networks.quickHotspot, "Enable hotspot, silently create its profile if not present"),
		m.fullKB(m.keyMap.networks.openCaptivePortal, "Open login (captive) portal in external browser"),
		m.fullKB(m.keyMap.networks.rescan, "Rescan networks"),
	}}
}

func (m *HelpModel) networksShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.networks.createProfile,
		m.keyMap.networks.createHotspot,
		m.keyMap.networks.quickHotspot,
		m.keyMap.networks.openCaptivePortal,
		m.keyMap.networks.rescan,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) profileCreatorFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.profileCreator.prev, "Move to previous field"),
		m.fullKB(m.keyMap.profileCreator.next, "Move to next field"),
		m.fullKB(m.keyMap.password.toggleVisibility, "Toggle password visibility"),
		m.fullKB(m.keyMap.profileCreator.create, "Create network profile with entered settings"),
		m.fullKB(m.keyMap.main.closePopup, "Close Profile Creator"),
	}}
}

func (m *HelpModel) profileCreatorShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.password.toggleVisibility,
		m.keyMap.profileCreator.create,
		m.keyMap.main.closePopup,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) profileEditorFull() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.profileEditor.prev, "Move to previous field"),
		m.fullKB(m.keyMap.profileEditor.next, "Move to next field"),
		m.fullKB(m.keyMap.password.toggleVisibility, "Toggle password visibility"),
		m.fullKB(m.keyMap.profileEditor.save, "Save network profile settings"),
		m.fullKB(m.keyMap.main.closePopup, "Close Profile Editor"),
	}}
}

func (m *HelpModel) profileEditorShort() []key.Binding {
	k := []key.Binding{
		m.keyMap.password.toggleVisibility,
		m.keyMap.profileEditor.save,
		m.keyMap.main.closePopup,
	}
	return m.shortKBs(k)
}

func (m *HelpModel) confirmFulll() [][]key.Binding {
	return [][]key.Binding{{
		m.fullKB(m.keyMap.confirm.accept, "Accept"),
		m.fullKB(m.keyMap.confirm.decline, "Decline"),
	}}
}

func (m *HelpModel) shortKB(kb key.Binding) key.Binding {
	keys := kb.Keys()
	desc := kb.Help().Desc
	helpKeys := m.compressKBKeys(keys...)
	kb.SetHelp(m.collectKeys(helpKeys...), desc)
	return kb
}

func (*HelpModel) compressKBKeys(keys ...string) []string {
	transformed := make([]string, len(keys))
	for i, key := range keys {
		transformed[i] = strings.ReplaceAll(key, "ctrl+", "^")
	}
	return transformed
}

func (*HelpModel) collectKeys(keys ...string) string {
	return strings.Join(keys, "/")
}

func (m *HelpModel) shortKBs(kbs []key.Binding) []key.Binding {
	shortKBs := make([]key.Binding, len(kbs))
	for i, v := range kbs {
		shortKBs[i] = m.shortKB(v)
	}
	return shortKBs
}

func (m *HelpModel) fullKB(kb key.Binding, desc string) key.Binding {
	helpKey := kb.Help().Key
	kb.SetHelp(helpKey, desc)
	return kb
}
