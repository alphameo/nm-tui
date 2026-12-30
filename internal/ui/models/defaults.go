package models

import (
	"errors"
	"fmt"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"

	"github.com/alphameo/lazynet/internal/ui/models/toggle"
)

func newDefaultInput() textinput.Model {
	input := textinput.New()
	input.SetStyles(theme.InputStyles)
	input.SetWidth(20)
	input.Prompt = ""
	return input
}

func newDefaultSSIDInput() textinput.Model {
	ssid := newDefaultInput()
	ssid.Placeholder = "SSID"
	ssid.Validate = ssidValidator
	ssid.Err = passwordValidator(ssid.Value())
	return ssid
}

func newDefaultNameInput() textinput.Model {
	ssid := newDefaultInput()
	ssid.Placeholder = "Name"
	return ssid
}

func newDefaultPassword() PasswordModel {
	pw := NewPasswordModel(keyMap.password)
	pw.EchoCharacter = theme.Icons.PwHiddenChar
	pw.Validate = passwordValidator
	pw.Err = passwordValidator(pw.Value())
	pw.SetVisibilitySymbols(
		theme.Icons.PasswordVisible,
		theme.Icons.PasswordInvisible,
	)
	return *pw
}

func newDefaultToggle() toggle.Model {
	t := toggle.New()
	t.Keys = keyMap.toggle
	t.Styles = theme.ToggleStyles
	t.Styles.Focused = t.Styles.Focused.Margin(0, 1)
	t.Styles.Blured = t.Styles.Blured.Margin(0, 1)
	t.Symbols = theme.Icons.Toggle
	return t
}

func newDefaultSpinner() spinner.Model {
	s := spinner.New()
	s.Style = theme.DefaultStyle
	s.Spinner = theme.Icons.Spinner
	return s
}

func newDefaultHelp() help.Model {
	h := help.New()
	h.Styles = theme.HelpStyles
	return h
}

var ErrPasswordFmt = errors.New("wrong password format")

func passwordValidator(input string) error {
	l := len(input)
	if l > 0 && l < 8 {
		return fmt.Errorf("%w: length < 8", ErrPasswordFmt)
	}
	return nil
}

var ErrSSIDFmt = errors.New("wrong ssid format")

func ssidValidator(input string) error {
	l := len(input)
	if l == 0 {
		return fmt.Errorf("%w: empty value", ErrSSIDFmt)
	}
	return nil
}

func newDefaultViewport() viewport.Model {
	viewport := viewport.New()
	viewport.Style = theme.DefaultStyle
	viewport.MouseWheelDelta = 1
	viewport.FillHeight = true
	return viewport
}

// sizedStyle sets the expected size and a hard upper bound on a style.
func sizedStyle(style lipgloss.Style, width, height int) lipgloss.Style {
	return style.Width(width).Height(height).MaxWidth(width).MaxHeight(height)
}

// innerSize subtracts a style's border and padding from the given dimensions.
func innerSize(style lipgloss.Style, width, height int) (int, int) {
	b := style.GetBorderStyle()
	width -= b.GetLeftSize() + b.GetRightSize() + style.GetPaddingLeft() + style.GetPaddingRight()
	height -= b.GetBottomSize() + b.GetTopSize() + style.GetPaddingBottom() + style.GetPaddingTop()
	return width, height
}

// resizeViewport sets a viewport's outer style and inner content dimensions.
func resizeViewport(v *viewport.Model, width, height int) {
	v.Style = sizedStyle(v.Style, width, height)
	w, h := innerSize(v.Style, width, height)
	v.SetWidth(w)
	v.SetHeight(h)
}

type focusable interface {
	View() string
	Focused() bool
}

func viewBorderedFocusable(component focusable) string {
	view := component.View()
	var style lipgloss.Style
	if component.Focused() {
		style = theme.BorderedAccentStyle
	} else {
		style = theme.BorderedStyle
	}
	view = style.Render(view)

	return view
}

func viewInputWithValidation(view string, focused bool, err error) string {
	var style lipgloss.Style
	if focused {
		style = theme.BorderedAccentStyle
	} else {
		style = theme.BorderedStyle
	}
	view = style.Render(view)
	if err != nil {
		view = lipgloss.JoinHorizontal(
			lipgloss.Center,
			view,
			" ",
			theme.Icons.ColoredError,
		)
	} else {
		view = theme.DefaultStyle.PaddingRight(2).Render(view)
	}

	return view
}
