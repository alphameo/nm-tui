// Package styles provides styling for ui
package styles

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"

	"github.com/alphameo/lazynet/internal/config"
	"github.com/alphameo/lazynet/internal/ui/models/tabview"
	"github.com/alphameo/lazynet/internal/ui/models/toggle"
)

type Styles struct {
	TextColor   color.Color
	BgColor     color.Color
	AccentColor color.Color
	MutedColor  color.Color
	ErrorColor  color.Color
	NotifColor  color.Color

	DefaultStyle lipgloss.Style
	AccentStyle  lipgloss.Style
	MutedStyle   lipgloss.Style
	BoldStyle    lipgloss.Style

	Border               lipgloss.Border
	BorderedStyle        lipgloss.Style
	BorderedFocusedStyle lipgloss.Style

	OverlayStyle lipgloss.Style

	NotifBorderedStyle lipgloss.Style

	TableStyles     table.Styles
	DataTableStyles table.Styles

	InputStyles textinput.Styles

	ToggleStyles toggle.Styles

	HelpStyles help.Styles

	TabViewStyles   tabview.Styles
	TabContentStyle lipgloss.Style

	Icons Icons
}

func Init(cfg config.Config) (Styles, error) {
	t := Styles{}
	if err := t.initIcons(*cfg.Icons); err != nil {
		return Styles{}, err
	}
	if err := t.initColors(*cfg.Colors); err != nil {
		return Styles{}, err
	}

	t.updateColorscheme()

	return t, nil
}

func (s *Styles) SetTextColor(color color.Color) {
	s.TextColor = color
}

func (s *Styles) updateColorscheme() {
	s.DefaultStyle = lipgloss.NewStyle().Foreground(s.TextColor).Background(s.BgColor)
	s.AccentStyle = s.DefaultStyle.Foreground(s.AccentColor).Bold(true)
	s.MutedStyle = s.DefaultStyle.Foreground(s.MutedColor)
	s.BoldStyle = s.DefaultStyle.Bold(true)

	s.BorderedStyle = s.DefaultStyle.Border(s.Border).
		BorderForeground(s.TextColor).BorderBackground(s.BgColor)
	s.BorderedFocusedStyle = s.BorderedStyle.BorderForeground(s.AccentColor)

	s.TableStyles = s.tableStyles()
	s.DataTableStyles = s.dataTableStyles()

	s.InputStyles = s.inputStyles()

	s.ToggleStyles = s.toggleStyles()

	s.HelpStyles = s.helpStyles()

	s.TabViewStyles = tabview.GenerateStyles(s.BorderedStyle)
	s.TabContentStyle = s.DefaultStyle.Border(tabview.DefaultContentBorder(s.Border))

	s.OverlayStyle = s.DefaultStyle.
		Border(s.Border).
		Align(lipgloss.Center, lipgloss.Center).
		Padding(2, 4).
		BorderForeground(s.AccentColor).
		BorderBackground(s.BgColor).
		AlignHorizontal(lipgloss.Left)

	s.NotifBorderedStyle = s.OverlayStyle.BorderForeground(s.NotifColor)

	s.Icons.ColoredError = s.DefaultStyle.Foreground(s.ErrorColor).Render(s.Icons.Error)
}

func (s *Styles) tableStyles() table.Styles {
	return table.Styles{
		Selected: lipgloss.NewStyle().
			Foreground(s.TextColor).
			Background(s.AccentColor),
		Header: lipgloss.NewStyle().
			BorderStyle(s.Border).
			BorderForeground(s.MutedColor).
			BorderBackground(s.BgColor).
			BorderBottom(true).
			Padding(0, 1),
		Cell: lipgloss.NewStyle().Padding(0, 1),
	}
}

func (s *Styles) dataTableStyles() table.Styles {
	style := s.tableStyles()
	style.Selected = style.Selected.Background(s.BgColor)
	return style
}

func (s *Styles) inputStyles() textinput.Styles {
	return textinput.Styles{
		Focused: textinput.StyleState{
			Placeholder: s.MutedStyle,
			Suggestion:  s.DefaultStyle,
			Prompt:      s.DefaultStyle,
			Text:        s.DefaultStyle,
		},
		Blurred: textinput.StyleState{
			Placeholder: s.MutedStyle,
			Suggestion:  s.DefaultStyle,
			Prompt:      s.DefaultStyle,
			Text:        s.DefaultStyle,
		},
		Cursor: textinput.CursorStyle{
			Color: s.TextColor,
			Shape: s.Icons.inputCursor,
			Blink: true,
		},
	}
}

func (s *Styles) toggleStyles() toggle.Styles {
	return toggle.Styles{
		Focused: s.AccentStyle,
		Blured:  s.DefaultStyle,
	}
}

func (s *Styles) helpStyles() help.Styles {
	style := help.DefaultDarkStyles()
	style.ShortKey = s.DefaultStyle
	style.ShortDesc = s.MutedStyle
	style.ShortSeparator = s.MutedStyle
	style.Ellipsis = s.MutedStyle
	style.FullKey = s.DefaultStyle
	style.FullDesc = s.MutedStyle
	style.FullSeparator = s.MutedStyle
	return style
}

func (s *Styles) initIcons(icons config.IconConfig) error {
	border, err := resolveBorder(*icons.BorderStyle)
	if err != nil {
		return err
	}
	s.Border = border

	iconsSet, err := newIcons(icons)
	if err != nil {
		return err
	}
	s.Icons = iconsSet

	return nil
}

func (s *Styles) initColors(colors config.ColorConfig) error {
	termFG, err := queryTerminalForegroundColor()
	if err != nil {
		return err
	}

	color, err := resolveCfgColor(*colors.Text, termFG)
	if err != nil {
		return err
	}
	s.TextColor = lipgloss.Color(color)

	color, err = resolveCfgColor(*colors.Accent, termFG)
	if err != nil {
		return err
	}
	s.AccentColor = lipgloss.Color(color)

	color, err = resolveCfgColor(*colors.Muted, termFG)
	if err != nil {
		return err
	}
	s.MutedColor = lipgloss.Color(color)

	color, err = resolveCfgColor(*colors.Error, termFG)
	if err != nil {
		return err
	}
	s.ErrorColor = lipgloss.Color(color)

	color, err = resolveCfgColor(*colors.Notif, termFG)
	if err != nil {
		return err
	}
	s.NotifColor = lipgloss.Color(color)

	s.BgColor = lipgloss.Color("")

	return nil
}

func resolveCfgColor(cfgColor, termFG string) (string, error) {
	c := strings.ToLower(cfgColor)
	switch c {
	case config.ColorBlack:
		return "0", nil
	case config.ColorRed:
		return "1", nil
	case config.ColorGreen:
		return "2", nil
	case config.ColorYellow:
		return "3", nil
	case config.ColorBlue:
		return "4", nil
	case config.ColorMagenta:
		return "5", nil
	case config.ColorCyan:
		return "6", nil
	case config.ColorWhite:
		return "7", nil
	case config.ColorBrightBlack:
		return "8", nil
	case config.ColorBrightRed:
		return "9", nil
	case config.ColorBrightGreen:
		return "10", nil
	case config.ColorBrightYellow:
		return "11", nil
	case config.ColorBrightBlue:
		return "12", nil
	case config.ColorBrightMagenta:
		return "13", nil
	case config.ColorBrightCyan:
		return "14", nil
	case config.ColorBrightWhite:
		return "15", nil
	case config.ColorNone:
		return termFG, nil
	}

	if config.ValidHex(c) {
		return c, nil
	}

	return "", fmt.Errorf("color not resolved: %q", cfgColor)
}

func resolveBorder(borderStyle string) (lipgloss.Border, error) {
	switch borderStyle {
	case config.BorderASCII:
		return lipgloss.ASCIIBorder(), nil
	case config.BorderMarkdown:
		return lipgloss.MarkdownBorder(), nil

	case config.BorderRounded:
		return lipgloss.RoundedBorder(), nil
	case config.BorderSquare:
		return lipgloss.NormalBorder(), nil
	case config.BorderThickSquare:
		return lipgloss.ThickBorder(), nil
	case config.BorderDoubleSquare:
		return lipgloss.DoubleBorder(), nil
	case config.BorderBlock:
		return lipgloss.BlockBorder(), nil
	case config.BorderOuterHalfBlock:
		return lipgloss.OuterHalfBlockBorder(), nil
	case config.BorderInnerHalfBlock:
		return lipgloss.InnerHalfBlockBorder(), nil
	default:
		return lipgloss.Border{}, fmt.Errorf("border style not resolved: %q", borderStyle)
	}
}
