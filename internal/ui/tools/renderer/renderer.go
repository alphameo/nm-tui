// Package renderer provides methods for help to rendering app components
package renderer

import (
	"fmt"
	"image/color"

	"charm.land/lipgloss/v2"

	"github.com/alphameo/lazynet/internal/ui/tools/compositor"
)

func RenderWithTitleAndKeybind(view, title, keybind string, style lipgloss.Style, titleColor color.Color) string {
	view = style.Render(view)
	keybind = fmt.Sprintf("[%s]", keybind)
	keybindStyle := lipgloss.NewStyle().
		Foreground(style.GetBorderTopForeground()).
		Background(style.GetBorderBottomBackground()).
		Bold(true)
	titleStyle := lipgloss.NewStyle().
		Foreground(titleColor).
		Background(style.GetBorderTopBackground()).
		Bold(true)

	title = titleStyle.Render(title)
	divider := keybindStyle.Render(style.GetBorderStyle().Top)
	keybind = keybindStyle.Render(keybind)
	extendedTitle := fmt.Sprintf("%s%s%s", keybind, divider, title)
	return compositor.Compose(
		extendedTitle,
		view,
		compositor.Begin,
		compositor.Begin,
		2,
		0,
	)
}

func RenderEnabledStatus(value bool) string {
	if value {
		return "Enabled"
	}
	return "Disabled"
}

func RenderTitle(title string) string {
	return fmt.Sprintf("[ %s ]", title)
}
