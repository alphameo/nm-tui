package styles

import (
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
}

func newIcons(icons config.IconConfig) Icons {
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
	}
}
