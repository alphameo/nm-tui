package styles

import (
	"charm.land/lipgloss/v2"
)

type focusable interface {
	View() string
	Focused() bool
}

func (s Styles) ViewBorderedFocusable(component focusable) string {
	view := component.View()
	var style lipgloss.Style
	if component.Focused() {
		style = s.BorderedFocusedStyle
	} else {
		style = s.BorderedStyle
	}
	view = style.Render(view)

	return view
}

func (s Styles) ViewInputWithValidation(view string, focused bool, err error) string {
	var style lipgloss.Style
	if focused {
		style = s.BorderedFocusedStyle
	} else {
		style = s.BorderedStyle
	}
	view = style.Render(view)
	if err != nil {
		view = lipgloss.JoinHorizontal(
			lipgloss.Center,
			view,
			" ",
			s.Icons.ColoredError,
		)
	} else {
		view = s.DefaultStyle.PaddingRight(2).Render(view)
	}

	return view
}
