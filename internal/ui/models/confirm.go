package models

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/alphameo/lazynet/internal/ui/styles"
)

type confirmConfig struct {
	windowID string
}

var confirmCfg = confirmConfig{
	windowID: "window",
}

type confirmKeyMap struct {
	accept  key.Binding
	decline key.Binding
}

type ConfirmModel struct {
	Question string
	Action   tea.Cmd

	help   help.Model
	styles lipgloss.Style
	keys   confirmKeyMap
}

func NewConfirmModel(style lipgloss.Style, keys confirmKeyMap) *ConfirmModel {
	help := help.New()
	help.Styles = styles.HelpStyles
	return &ConfirmModel{styles: style, keys: keys, help: help}
}

func (m *ConfirmModel) Init() tea.Cmd {
	return nil
}

func (m *ConfirmModel) Update(msg tea.Msg) (*ConfirmModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.accept):
			return m, tea.Batch(m.Action, ClosePopupCmd())
		case key.Matches(msg, m.keys.decline):
			return m, ClosePopupCmd()
		}
	case tea.MouseReleaseMsg:
		if !zone.Get(confirmCfg.windowID).InBounds(msg) {
			return m, ClosePopupCmd()
		}
	}

	return m, nil
}

func (m *ConfirmModel) View() string {
	view := m.Question
	view = lipgloss.JoinVertical(
		lipgloss.Center,
		view,
		"",
		m.help.ShortHelpView([]key.Binding{m.keys.accept, m.keys.decline}),
	)

	view = zone.Mark(confirmCfg.windowID, view)
	return m.styles.Render(view)
}

type ConfirmMsg struct {
	question string
	cmd      tea.Cmd
}

func ConfirmCmd(question string, cmd tea.Cmd) tea.Cmd {
	return func() tea.Msg {
		return ConfirmMsg{
			question: question,
			cmd:      cmd,
		}
	}
}
