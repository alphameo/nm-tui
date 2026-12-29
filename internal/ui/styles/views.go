package styles

import (
	"charm.land/lipgloss/v2"
)

type focusable interface {
	View() string
	Focused() bool
}

func ViewBorderedFocusable(component focusable) string {
	view := component.View()
	var style lipgloss.Style
	if component.Focused() {
		style = BorderedFocusedStyle
	} else {
		style = BorderedStyle
	}
	view = style.Render(view)

	return view
}

func ViewInputWithValidation(view string, focused bool, err error) string {
	var style lipgloss.Style
	if focused {
		style = BorderedFocusedStyle
	} else {
		style = BorderedStyle
	}
	view = style.Render(view)
	if err != nil {
		view = lipgloss.JoinHorizontal(
			lipgloss.Center,
			view,
			" ",
			SymbolColoredError,
		)
	} else {
		view = DefaultStyle.PaddingRight(2).Render(view)
	}

	return view
}
