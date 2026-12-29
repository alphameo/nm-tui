package logging

import (
	"context"
	"log/slog"

	"github.com/alphameo/lazynet/internal/ui/models"
)

// PortalMiddleware implements [models.CaptivePortalOpener] by delegating to the
// wrapped implementation. Successes are logged at [slog.LevelDebug] level, failures at
// [slog.LevelError] level along with the exit code of the failed command when the error
// is an [*exec.ExitError].
type PortalMiddleware struct {
	middleware

	portal models.CaptivePortalOpener
}

// NewPortal returns a [*PortalMiddleware] wrapping the given opener.
func NewPortal(logger *slog.Logger, portal models.CaptivePortalOpener) *PortalMiddleware {
	return &PortalMiddleware{
		logger: logger, prefix: "portal",
		portal: portal,
	}
}

func (m *PortalMiddleware) OpenCaptivePortal(ctx context.Context) error {
	return m.call("open_captive_portal", func() error {
		return m.portal.OpenCaptivePortal(ctx)
	})
}
