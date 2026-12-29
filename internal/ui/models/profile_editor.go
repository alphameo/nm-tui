package models

import (
	"context"
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/alphameo/lazynet/internal/domain"
	"github.com/alphameo/lazynet/internal/ui/models/focus"
	"github.com/alphameo/lazynet/internal/ui/models/toggle"
	"github.com/alphameo/lazynet/internal/ui/styles"
	"github.com/alphameo/lazynet/internal/ui/tools/compositor"
	"github.com/alphameo/lazynet/internal/ui/tools/renderer"
)

type profileEditorConfig struct {
	title               string
	nameIdx             int
	pwIdx               int
	autoconnIdx         int
	autoconnPriorityIdx int
	windowID            string
	nameID              string
	pwID                string
	autoconnBtnID       string
	autoconnLblID       string
	autoconnPriorityID  string
}

var profileEditorCfg = profileEditorConfig{
	title:               "Saved Network Profile",
	nameIdx:             0,
	pwIdx:               1,
	autoconnIdx:         2,
	autoconnPriorityIdx: 3,
	windowID:            "window",
	nameID:              "name",
	pwID:                "password",
	autoconnBtnID:       "autoconnect-button",
	autoconnLblID:       "autoconnect-label",
	autoconnPriorityID:  "autoconnect-priority",
}

type profileEditorKeyMap struct {
	togglePWVisibility key.Binding
	prev               key.Binding
	next               key.Binding
	save               key.Binding
}

type ProfileEditorModel struct {
	ssid   string
	uuid   string
	active bool
	hidden bool
	mode   string

	name    textinput.Model
	nameBak string

	password         textinput.Model
	autoconnect      toggle.Model
	autoconnPriority textinput.Model

	focuses focus.Group

	keys profileEditorKeyMap

	netMngr NetworksManager
	Style   lipgloss.Style
}

func NewProfileEditorModel(keys profileEditorKeyMap, networksManager NetworksManager) *ProfileEditorModel {
	autoconnPrior := newDefaultInput()
	autoconnPrior.SetWidth(4)
	autoconnPrior.Validate = autoconnectPriorityValidator

	model := &ProfileEditorModel{
		ssid:             "",
		uuid:             "",
		active:           false,
		hidden:           false,
		mode:             "",
		name:             newDefaultNameInput(),
		password:         newDefaultPasswordInput(),
		autoconnect:      newDefaultToggle(),
		autoconnPriority: autoconnPrior,

		keys:    keys,
		netMngr: networksManager,
		Style:   lipgloss.NewStyle(),
	}

	inp := make([]focus.Focusable, 4)
	inp[profileEditorCfg.nameIdx] = &model.name
	inp[profileEditorCfg.pwIdx] = &model.password
	inp[profileEditorCfg.autoconnIdx] = &model.autoconnect
	inp[profileEditorCfg.autoconnPriorityIdx] = &model.autoconnPriority
	model.focuses = *focus.NewGroup(inp)

	return model
}

func (m *ProfileEditorModel) setNewProfile(name string) tea.Cmd {
	info, err := m.netMngr.GetProfile(context.Background(), name)
	if err != nil {
		return NotifyCmd(
			fmt.Sprintf("Cannot get information about %s", name),
		)
	}

	m.ssid = info.SSID

	m.uuid = info.UUID

	m.active = info.Active

	m.hidden = info.Hidden

	m.mode = info.Mode.String()

	m.name.Reset()
	m.name.SetValue(info.Name)
	m.name.Blur()
	m.nameBak = info.Name

	m.password.Reset()
	m.password.EchoMode = textinput.EchoPassword
	m.password.SetValue(info.Password)
	m.password.Blur()

	m.autoconnect.SetValue(info.Autoconnect)
	m.autoconnect.Blur()

	m.autoconnPriority.Reset()
	m.autoconnPriority.SetValue(strconv.Itoa(info.AutoconnectPriority))
	m.autoconnPriority.Blur()

	return m.focuses.SetFocusIdx(0)
}

func (m *ProfileEditorModel) Init() tea.Cmd {
	return m.focuses.SetFocusIdx(0)
}

//nolint:dupl // Separate models: low coupling
func (m *ProfileEditorModel) Update(msg tea.Msg) (*ProfileEditorModel, tea.Cmd) {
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

	m.name, cmd = m.name.Update(msg)
	cmds = append(cmds, cmd)

	m.password, cmd = m.password.Update(msg)
	cmds = append(cmds, cmd)

	m.autoconnect, cmd = m.autoconnect.Update(msg)
	cmds = append(cmds, cmd)

	m.autoconnPriority, cmd = m.autoconnPriority.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *ProfileEditorModel) tryHandleKeyPress(msg tea.KeyPressMsg) (tea.Cmd, bool) {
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
	case key.Matches(msg, m.keys.save):
		if m.password.Err != nil {
			return nil, true
		}
		return tea.Sequence(
				ClosePopupCmd(),
				m.saveProfileInfoCmd(),
			),
			true
	}

	return nil, false
}

func (m *ProfileEditorModel) tryHandleMouseRelease(msg tea.MouseReleaseMsg) (tea.Cmd, bool) {
	if !zone.Get(profileEditorCfg.windowID).InBounds(msg) {
		return ClosePopupCmd(), true
	}
	if msg.Button != tea.MouseLeft {
		return nil, true
	}
	if zone.Get(profileEditorCfg.nameID).InBounds(msg) {
		return m.focuses.SetFocusIdx(profileEditorCfg.nameIdx), true
	}
	if zone.Get(profileEditorCfg.pwID).InBounds(msg) {
		return m.focuses.SetFocusIdx(profileEditorCfg.pwIdx), true
	}

	if zone.Get(profileEditorCfg.autoconnLblID).InBounds(msg) {
		if zone.Get(profileEditorCfg.autoconnBtnID).InBounds(msg) {
			m.autoconnect.SetValue(!m.autoconnect.Value())
		}
		return m.focuses.SetFocusIdx(profileEditorCfg.autoconnIdx), true
	}
	if zone.Get(profileEditorCfg.autoconnPriorityID).InBounds(msg) {
		return m.focuses.SetFocusIdx(profileEditorCfg.autoconnPriorityIdx), true
	}

	return nil, false
}

func (m *ProfileEditorModel) View() string {
	ssid := m.ssid
	ssid = lipgloss.JoinHorizontal(
		lipgloss.Center,
		"SSID     ", ssid,
		m.connectionView(),
	)

	uuid := m.uuid
	uuid = lipgloss.JoinHorizontal(lipgloss.Center, "UUID     ", uuid)

	name := styles.ViewBorderedFocusable(&m.name)
	name = lipgloss.JoinHorizontal(lipgloss.Center, "Name     ", name)
	name = zone.Mark(profileEditorCfg.nameID, name)

	password := m.password.View()
	password = styles.ViewInputWithValidation(
		password,
		m.password.Focused(),
		m.password.Err,
	)
	password = lipgloss.JoinHorizontal(lipgloss.Center, "Password ", password)
	password = zone.Mark(profileEditorCfg.pwID, password)

	mode := styles.BoldStyle.Render(m.mode)
	mode = lipgloss.JoinHorizontal(lipgloss.Center, "Mode     ", mode)

	autoconn := m.autoconnect.View()
	autoconn = zone.Mark(profileEditorCfg.autoconnBtnID, autoconn)
	autoconn = lipgloss.JoinHorizontal(lipgloss.Center, "Autoconnect  ", autoconn)
	autoconn = zone.Mark(profileEditorCfg.autoconnLblID, autoconn)

	autoconnPrior := m.autoconnPriority.View()
	autoconnPrior = styles.ViewInputWithValidation(
		autoconnPrior,
		m.autoconnPriority.Focused(),
		m.autoconnPriority.Err,
	)
	autoconnPrior = lipgloss.JoinHorizontal(lipgloss.Center, "  - priority ", autoconnPrior)
	autoconnPrior = zone.Mark(profileEditorCfg.autoconnPriorityID, autoconnPrior)

	hidden := m.hiddenView()
	hidden = lipgloss.JoinHorizontal(lipgloss.Center, "Hidden   ", hidden)

	view := lipgloss.JoinVertical(
		lipgloss.Left,
		ssid,
		uuid,
		hidden,
		mode,
		"",
		name,
		password,
		autoconn,
		autoconnPrior,
	)

	view = m.Style.Render(view)
	title := styles.DefaultStyle.Render(renderer.RenderTitle(profileEditorCfg.title))
	view = compositor.Compose(
		title,
		view,
		compositor.Center,
		compositor.Begin,
		0,
		0,
	)
	view = zone.Mark(profileEditorCfg.windowID, view)

	return view
}

func (m *ProfileEditorModel) connectionView() string {
	if m.active {
		return styles.AccentStyle.Render(" (connected)")
	}
	return ""
}

func (m *ProfileEditorModel) hiddenView() string {
	if m.hidden {
		return styles.BoldStyle.Render("yes")
	}
	return styles.BoldStyle.Render("no")
}

func (m *ProfileEditorModel) saveProfileInfoCmd() tea.Cmd {
	return func() tea.Msg {
		ap, err := strconv.Atoi(m.autoconnPriority.Value())
		if err != nil {
			return NotifyCmd(
				fmt.Sprintf(
					"Error while updating info about %s: %s",
					m.nameBak,
					err.Error(),
				),
			)
		}
		info := domain.UpdateNetworkProfile{
			Name:                m.name.Value(),
			Password:            m.password.Value(),
			Autoconnect:         m.autoconnect.Value(),
			AutoconnectPriority: ap,
		}
		err = m.netMngr.UpdateProfile(context.Background(), m.uuid, info)
		if err != nil {
			return NotifyCmd(fmt.Sprintf(
				"Cannot update information about %s",
				m.nameBak,
			))
		}
		return QuickRescanNetworksCmd()
	}
}

func autoconnectPriorityValidator(input string) error {
	_, err := strconv.Atoi(input)
	if err != nil {
		return fmt.Errorf("priority parsing error: %w", err)
	}
	return nil
}
