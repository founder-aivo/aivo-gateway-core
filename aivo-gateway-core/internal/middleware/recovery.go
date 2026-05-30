package middleware

import (
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/getsentry/sentry-go"
)

// NewSentryRecovery returns a Fiber middleware that recovers panics
// and sends them to Sentry with transaction context.
func NewSentryRecovery() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				path := c.Path()
				slog.Error("panic recovered in handler",
					"path", path,
					"panic", fmt.Sprintf("%v", r),
				)

				sentry.WithScope(func(scope *sentry.Scope) {
					scope.SetLevel(sentry.LevelFatal)
					scope.SetTag("handler_path", path)
					sentry.CaptureMessage(fmt.Sprintf("panic: %v", r))
				})

				_ = c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Internal Server Error",
					"code":  "AIVO_ERR_UNHANDLED_PANIC",
				})
			}
		}()
		return c.Next()
	}
}

// NewRecoverMiddleware returns the standard Fiber recover middleware.
// Use NewSentryRecovery() if you need Sentry integration.
func NewRecoverMiddleware() fiber.Handler {
	return fiberrecover.New(fiberrecover.Config{
		EnableStackTrace: false,
	})
}
