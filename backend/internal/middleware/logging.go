package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
)

// RequestLogger logs method/path/status/latency for every request as
// structured JSON via slog, the stdlib logger.
func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latency := time.Since(start)

		status := c.Response().StatusCode()
		if err != nil {
			// ErrorHandler hasn't run yet at this point in the stack (it
			// only runs once the whole chain has unwound), so the real
			// status has to be derived from the error itself.
			status = StatusForError(err)
		}
		slog.Info("request",
			"request_id", c.Locals("requestid"),
			"method", c.Method(),
			"path", c.Path(),
			"status", status,
			"latency_ms", latency.Milliseconds(),
		)
		return err
	}
}
