package models

import (
	"context"
	"fmt"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/alphameo/lazynet/internal/ui/models/focus"
	"github.com/alphameo/lazynet/internal/ui/styles"
	"github.com/alphameo/lazynet/internal/ui/tools/compositor"
	"github.com/alphameo/lazynet/internal/ui/tools/renderer"
)

type hotspotCreatorConfig struct {
	title    string
	ssidIdx  int
	nameIdx  int
	pwIdx    int
	windowID string
	ssidID   string
	nameID   string
	pwID     string
}

var hotspotCreatorCfg = hotspotCreatorConfig{
	title:    "Create Hotspot Profile",
	ssidIdx:  0,
	nameIdx:  1,
	pwIdx:    2,
	windowID: "window",
	ssidID:   "ssid",
	nameID:   "name",
	pwID:     "password",
}

type hotspotCreatorKeyMap struct {
	togglePWVisibility key.Binding
	prev               key.Binding
	next               key.Binding
	create             key.Binding
}

type HotspotCreatorModel struct {
	ssid     textinput.Model
	name     textinput.Model
	password textinput.Model

	focuses focus.Group

	keys hotspotCreatorKeyMap

	netMngr NetworksManager
	Style   lipgloss.Style
}

func NewHotspotCreatorModel(keys hotspotCreatorKeyMap, networksManager NetworksManager) *HotspotCreatorModel {
	model := &HotspotCreatorModel{
		ssid:     newDefaultSSIDInput(),
		name:     newDefaultNameInput(),
		password: newDefaultPasswordInput(),
		keys:     keys,
		netMngr:  networksManager,
		Style:    lipgloss.NewStyle(),
	}

	inp := make([]focus.Focusable, 3)
	inp[hotspotCreatorCfg.ssidIdx] = &model.ssid
	inp[hotspotCreatorCfg.nameIdx] = &model.name
	inp[hotspotCreatorCfg.pwIdx] = &model.password
	model.focuses = *focus.NewGroup(inp)

	return model
}

func (m *HotspotCreatorModel) Reset() tea.Cmd {
	m.ssid.Reset()
	m.ssid.SetValue("")

	m.name.Reset()
	m.name.Blur()

	m.password.Reset()
	m.password.SetValue("")
	m.password.Blur()

	return m.focuses.SetFocusIdx(0)
}

func (m *HotspotCreatorModel) Init() tea.Cmd {
	return m.focuses.SetFocusIdx(0)
}

func (m *HotspotCreatorModel) Update(msg tea.Msg) (*HotspotCreatorModel, tea.Cmd) {
	switch msg := msg.(type) {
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

	m.ssid, cmd = m.ssid.Update(msg)
	cmds = append(cmds, cmd)

	m.name, cmd = m.name.Update(msg)
	cmds = append(cmds, cmd)

	m.password, cmd = m.password.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

//nolint:dupl // Separate models: low coupling
func (m *HotspotCreatorModel) tryHandleKeyPress(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	switch {
	case key.Matches(msg, m.keys.next):
		return m.focuses.FocusCycleNextCmd(), true
	case key.Matches(msg, m.keys.prev):
		return m.focuses.FocusCyclePrevCmd(), true
	case key.Matches(msg, m.keys.togglePWVisibility):
		if m.password.EchoMode == textinput.EchoPassword {
			m.password.EchoMode = textinput.EchoNormal
		} else {
			m.password.EchoMode = textinput.EchoPassword
		}
		return nil, true
	case key.Matches(msg, m.keys.create):
		if m.password.Err != nil || m.ssid.Err != nil {
			return nil, true
		}
		return tea.Sequence(
				ClosePopupCmd(),
				m.createHotspotProfileCmd(),
			),
			true
	}

	return nil, false
}

func (m *HotspotCreatorModel) tryHandleMouseRelease(msg tea.MouseReleaseMsg) (tea.Cmd, bool) {
	if !zone.Get(hotspotCreatorCfg.windowID).InBounds(msg) {
		return ClosePopupCmd(), true
	}
	if msg.Button != tea.MouseLeft {
		return nil, true
	}
	if zone.Get(hotspotCreatorCfg.ssidID).InBounds(msg) {
		return m.focuses.SetFocusIdx(hotspotCreatorCfg.ssidIdx), true
	}
	if zone.Get(hotspotCreatorCfg.nameID).InBounds(msg) {
		return m.focuses.SetFocusIdx(hotspotCreatorCfg.nameIdx), true
	}
	if zone.Get(hotspotCreatorCfg.pwID).InBounds(msg) {
		return m.focuses.SetFocusIdx(hotspotCreatorCfg.pwIdx), true
	}

	return nil, false
}

func (m *HotspotCreatorModel) View() string {
	ssid := m.ssid.View()
	ssid = styles.ViewInputWithValidation(
		ssid,
		m.ssid.Focused(),
		m.ssid.Err,
	)
	ssid = lipgloss.JoinHorizontal(lipgloss.Center, "SSID     ", ssid)
	ssid = zone.Mark(hotspotCreatorCfg.ssidID, ssid)

	name := styles.ViewBorderedFocusable(&m.name)
	name = lipgloss.JoinHorizontal(lipgloss.Center, "Name     ", name)
	name = zone.Mark(hotspotCreatorCfg.nameID, name)

	password := m.password.View()
	password = styles.ViewInputWithValidation(password, m.password.Focused(), m.password.Err)
	password = lipgloss.JoinHorizontal(lipgloss.Center, "Password ", password)
	password = zone.Mark(hotspotCreatorCfg.pwID, password)

	fields := make([]string, 4)
	fields[hotspotCreatorCfg.ssidIdx] = ssid
	fields[hotspotCreatorCfg.nameIdx] = name
	fields[hotspotCreatorCfg.pwIdx] = password

	view := lipgloss.JoinVertical(
		lipgloss.Left,
		fields...,
	)

	view = m.Style.Render(view)
	title := styles.DefaultStyle.Render(renderer.RenderTitle(hotspotCreatorCfg.title))
	view = compositor.Compose(
		title,
		view,
		compositor.Center,
		compositor.Begin,
		0,
		0,
	)
	view = zone.Mark(hotspotCreatorCfg.windowID, view)

	return view
}

func (m *HotspotCreatorModel) createHotspotProfileCmd() tea.Cmd {
	return tea.Sequence(
		SetAvailableNetworksStateCmd(NetsCreating),
		func() tea.Msg {
			err := m.netMngr.CreateHotspotProfile(
				context.Background(),
				m.name.Value(),
				m.ssid.Value(),
				m.password.Value(),
			)
			if err != nil {
				return tea.Batch(
					SetAvailableNetworksStateCmd(NetsDone),
					NotifyCmd(fmt.Sprintf(
						"Cannot create hotspot %s:\n%v",
						m.ssid.Value(), err,
					)),
					QuickRescanNetworksCmd(),
				)
			}
			return tea.Batch(
				SetAvailableNetworksStateCmd(NetsDone),
				QuickRescanNetworksCmd(),
			)
		},
	)
}
