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
	"github.com/alphameo/lazynet/internal/ui/models/toggle"
	"github.com/alphameo/lazynet/internal/ui/styles"
	"github.com/alphameo/lazynet/internal/ui/tools/compositor"
	"github.com/alphameo/lazynet/internal/ui/tools/renderer"
)

type profileCreatorConfig struct {
	title       string
	ssidIdx     int
	nameIdx     int
	pwIdx       int
	hiddenIdx   int
	windowID    string
	ssidID      string
	nameID      string
	pwID        string
	hiddenBtnID string
	hiddenLblID string
}

var profileCreatorCfg = profileCreatorConfig{
	title:       "Create Network Profile",
	ssidIdx:     0,
	nameIdx:     1,
	pwIdx:       2,
	hiddenIdx:   3,
	windowID:    "window",
	ssidID:      "ssid",
	nameID:      "name",
	pwID:        "password",
	hiddenBtnID: "hidden-button",
	hiddenLblID: "hidden-label",
}

type profileCreatorKeyMap struct {
	togglePWVisibility key.Binding
	prev               key.Binding
	next               key.Binding
	create             key.Binding
}

type ProfileCreatorModel struct {
	ssid     textinput.Model
	name     textinput.Model
	password textinput.Model
	hidden   toggle.Model

	focuses focus.Group

	keys profileCreatorKeyMap

	netMngr NetworksManager
	Style   lipgloss.Style
}

func NewProfileCreatorModel(keys profileCreatorKeyMap, networksManager NetworksManager) *ProfileCreatorModel {
	model := &ProfileCreatorModel{
		ssid:     newDefaultSSIDInput(),
		name:     newDefaultNameInput(),
		password: newDefaultPasswordInput(),
		hidden:   newDefaultToggle(),

		keys: keys,

		netMngr: networksManager,
		Style:   lipgloss.NewStyle(),
	}

	inp := make([]focus.Focusable, 4)
	inp[profileCreatorCfg.ssidIdx] = &model.ssid
	inp[profileCreatorCfg.nameIdx] = &model.name
	inp[profileCreatorCfg.pwIdx] = &model.password
	inp[profileCreatorCfg.hiddenIdx] = &model.hidden
	model.focuses = *focus.NewGroup(inp)

	return model
}

func (m *ProfileCreatorModel) Reset() tea.Cmd {
	m.ssid.Reset()
	m.ssid.SetValue("")

	m.name.Reset()
	m.name.Blur()

	m.password.Reset()
	m.password.SetValue("")
	m.password.Blur()

	m.hidden.SetValue(false)
	m.hidden.Blur()

	return m.focuses.SetFocusIdx(0)
}

func (m *ProfileCreatorModel) Init() tea.Cmd {
	return m.focuses.SetFocusIdx(0)
}

//nolint:dupl // Separate models: low coupling
func (m *ProfileCreatorModel) Update(msg tea.Msg) (*ProfileCreatorModel, tea.Cmd) {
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

	m.hidden, cmd = m.hidden.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

//nolint:dupl // Separate models: low coupling
func (m *ProfileCreatorModel) tryHandleKeyPress(msg tea.KeyPressMsg) (tea.Cmd, bool) {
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
				m.createProfileCmd(),
			),
			true
	}

	return nil, false
}

func (m *ProfileCreatorModel) tryHandleMouseRelease(msg tea.MouseReleaseMsg) (tea.Cmd, bool) {
	if !zone.Get(profileCreatorCfg.windowID).InBounds(msg) {
		return ClosePopupCmd(), true
	}
	if msg.Button != tea.MouseLeft {
		return nil, true
	}
	if zone.Get(profileCreatorCfg.ssidID).InBounds(msg) {
		return m.focuses.SetFocusIdx(profileCreatorCfg.ssidIdx), true
	}
	if zone.Get(profileCreatorCfg.nameID).InBounds(msg) {
		return m.focuses.SetFocusIdx(profileCreatorCfg.nameIdx), true
	}
	if zone.Get(profileCreatorCfg.pwID).InBounds(msg) {
		return m.focuses.SetFocusIdx(profileCreatorCfg.pwIdx), true
	}

	if zone.Get(profileCreatorCfg.hiddenLblID).InBounds(msg) {
		if zone.Get(profileCreatorCfg.hiddenBtnID).InBounds(msg) {
			m.hidden.SetValue(!m.hidden.Value())
		}
		return m.focuses.SetFocusIdx(profileCreatorCfg.hiddenIdx), true
	}

	return nil, false
}

func (m *ProfileCreatorModel) View() string {
	ssid := styles.ViewInputWithValidation(&m.ssid)
	ssid = lipgloss.JoinHorizontal(lipgloss.Center, "SSID     ", ssid)
	ssid = zone.Mark(profileCreatorCfg.ssidID, ssid)

	name := styles.ViewBorderedFocusable(&m.name)
	name = lipgloss.JoinHorizontal(lipgloss.Center, "Name     ", name)
	name = zone.Mark(profileCreatorCfg.nameID, name)

	password := styles.ViewInputWithValidation(&m.password)
	password = lipgloss.JoinHorizontal(lipgloss.Center, "Password ", password)
	password = zone.Mark(profileCreatorCfg.pwID, password)

	hidden := m.hidden.View()
	hidden = zone.Mark(profileCreatorCfg.hiddenBtnID, hidden)
	hidden = lipgloss.JoinHorizontal(lipgloss.Center, "Hidden   ", hidden)
	hidden = zone.Mark(profileCreatorCfg.hiddenLblID, hidden)

	fields := make([]string, 4)
	fields[profileCreatorCfg.ssidIdx] = ssid
	fields[profileCreatorCfg.nameIdx] = name
	fields[profileCreatorCfg.pwIdx] = password
	fields[profileCreatorCfg.hiddenIdx] = hidden

	view := lipgloss.JoinVertical(
		lipgloss.Left,
		fields...,
	)

	view = m.Style.Render(view)
	title := styles.DefaultStyle.Render(renderer.RenderTitle(profileCreatorCfg.title))
	view = compositor.Compose(
		title,
		view,
		compositor.Center,
		compositor.Begin,
		0,
		0,
	)
	view = zone.Mark(profileCreatorCfg.windowID, view)

	return view
}

func (m *ProfileCreatorModel) createProfileCmd() tea.Cmd {
	return tea.Sequence(
		SetAvailableNetworksStateCmd(NetsCreating),
		func() tea.Msg {
			err := m.netMngr.CreateConnectionProfile(
				context.Background(),
				m.name.Value(),
				m.ssid.Value(),
				m.password.Value(),
				m.hidden.Value(),
			)
			if err != nil {
				var hidden string
				if m.hidden.Value() {
					hidden = "hidden "
				}
				return tea.Batch(
					SetAvailableNetworksStateCmd(NetsDone),
					NotifyCmd(fmt.Sprintf(
						"Cannot create connection to %s%s:\n%v",
						hidden, m.ssid.Value(), err,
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
