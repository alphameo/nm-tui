package models

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

type passwordKeyMap struct {
	toggleVisibility key.Binding
}

type passwordConfig struct {
	visibilityID string
}

type PasswordModel struct {
	textinput.Model

	visibleSymbol   string
	invisibleSymbol string
	cfg             passwordConfig

	KeyMap passwordKeyMap
}

func NewPasswordModel(keys passwordKeyMap) *PasswordModel {
	prefix := zone.NewPrefix()
	pw := &PasswordModel{
		Model:  textinput.New(),
		KeyMap: keys,
		cfg: passwordConfig{
			visibilityID: prefix + "visibility",
		},
	}
	pw.Placeholder = "Password"
	pw.Prompt = ""
	pw.SetVisible(false)
	pw.SetWidth(20)

	return pw
}

func (m *PasswordModel) SetWidth(w int) {
	offset := max(lipgloss.Width(m.visibleSymbol), lipgloss.Width(m.invisibleSymbol))
	m.Model.SetWidth(w - offset)
}

func (m *PasswordModel) Width() int {
	offset := max(lipgloss.Width(m.visibleSymbol), lipgloss.Width(m.invisibleSymbol))
	return m.Model.Width() + offset
}

func (m *PasswordModel) SetVisibilitySymbols(visible, invisible string) {
	width := m.Width()
	m.visibleSymbol = visible
	m.invisibleSymbol = invisible
	m.SetWidth(width)
}

func (m *PasswordModel) Reset() {
	m.Model.Reset()
	m.SetVisible(false)
}

func (m *PasswordModel) SetVisible(value bool) {
	if value {
		m.EchoMode = textinput.EchoNormal
	} else {
		m.EchoMode = textinput.EchoPassword
	}
}

func (m *PasswordModel) Visible() bool {
	return m.EchoMode == textinput.EchoNormal
}

func (m *PasswordModel) ToggleVisibility() {
	m.SetVisible(!m.Visible())
}

func (m *PasswordModel) visibilitySymbol() string {
	if m.Visible() {
		return m.visibleSymbol
	}
	return m.invisibleSymbol
}

func (m PasswordModel) Update(msg tea.Msg) (PasswordModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if m.Focused() && key.Matches(msg, m.KeyMap.toggleVisibility) {
			m.ToggleVisibility()
			return m, nil
		}
	case tea.MouseReleaseMsg:
		if zone.Get(m.cfg.visibilityID).InBounds(msg) {
			m.ToggleVisibility()
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.Model, cmd = m.Model.Update(msg)
	return m, cmd
}

func (m *PasswordModel) View() string {
	view := m.Model.View()

	if m.Visible() {
		lipgloss.JoinHorizontal(lipgloss.Center, view, m.visibleSymbol)
	} else {
		lipgloss.JoinHorizontal(lipgloss.Center, view, m.invisibleSymbol)
	}

	visible := m.Styles().Focused.Text.Render(m.visibilitySymbol())

	visible = zone.Mark(m.cfg.visibilityID, visible)

	view = lipgloss.JoinHorizontal(lipgloss.Center,
		view,
		visible,
	)

	return view
}
