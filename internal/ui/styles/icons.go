package styles

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/alphameo/lazynet/internal/config"
	"github.com/alphameo/lazynet/internal/ui/models/toggle"
)

type Icons struct {
	PwHiddenChar      rune
	Error             string
	Check             string
	Connection        string
	Signal            string
	Saved             string
	Available         string
	AccessPoint       string
	Infra             string
	Mesh              string
	AdHoc             string
	ColoredError      string
	Toggle            toggle.Symbols
	PasswordVisible   string
	PasswordInvisible string
	Ellipsis          string
	Separator         string
	Spinner           spinner.Spinner
	inputCursor       tea.CursorShape
}

func newIcons(icons config.IconConfig) (Icons, error) {
	spinner, err := resolveSpinner(*icons.SpinnerStyle)
	if err != nil {
		return Icons{}, err
	}

	cursor, err := resolveCursorShape(*icons.InputCursorShape)
	if err != nil {
		return Icons{}, err
	}

	return Icons{
		Toggle:            toggle.Symbols{Activated: *icons.ToggleOn, Deactivated: *icons.ToggleOff},
		PasswordVisible:   *icons.PasswordVisible,
		PasswordInvisible: *icons.PasswordInvisible,
		PwHiddenChar:      []rune(*icons.PwHiddenChar)[0],
		Error:             *icons.Error,
		Check:             *icons.Check,
		Connection:        *icons.Connection,
		Signal:            *icons.Signal,
		Saved:             *icons.Saved,
		Available:         *icons.Available,
		AccessPoint:       *icons.AccessPoint,
		Infra:             *icons.Infra,
		Mesh:              *icons.Mesh,
		AdHoc:             *icons.AdHoc,
		Ellipsis:          *icons.Ellipsis,
		Separator:         *icons.Separator,
		Spinner:           spinner,
		inputCursor:       cursor,
	}, nil
}

func resolveSpinner(spinnerStyle string) (spinner.Spinner, error) {
	switch spinnerStyle {
	case config.SpinnerLine:
		return spinner.Line, nil
	case config.SpinnerEllipsis:
		return spinner.Ellipsis, nil

	case config.SpinnerDot:
		return spinner.Dot, nil
	case config.SpinnerMiniDot:
		return spinner.MiniDot, nil
	case config.SpinnerJump:
		return spinner.Jump, nil
	case config.SpinnerPulse:
		return spinner.Pulse, nil
	case config.SpinnerPoints:
		return spinner.Points, nil
	case config.SpinnerMeter:
		return SpinnerMeter, nil
	case config.SpinnerHamburger:
		return spinner.Hamburger, nil
	default:
		return spinner.Spinner{}, fmt.Errorf("spinner style not resolved: %q", spinnerStyle)
	}
}

var SpinnerMeter = spinner.Spinner{
	Frames: []string{
		"▱ ▱ ▱ ",
		"▰ ▱ ▱ ",
		"▰ ▰ ▱ ",
		"▰ ▰ ▰ ",
		"▰ ▰ ▱ ",
		"▰ ▱ ▱ ",
		"▱ ▱ ▱ ",
	},
	FPS: time.Second / 7,
}

func resolveCursorShape(cursor string) (tea.CursorShape, error) {
	switch cursor {
	case config.CursorBar:
		return tea.CursorBar, nil
	case config.CursorUnderline:
		return tea.CursorUnderline, nil
	case config.CursorBlock:
		return tea.CursorBlock, nil
	default:
		return 0, fmt.Errorf("input cursor shape not resolved: %q", cursor)
	}
}
