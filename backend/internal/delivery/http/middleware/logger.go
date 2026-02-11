package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"bengkel-api/pkg/logger"
)

// Logger returns a Fiber middleware that logs each request with zerolog.
func Logger(log *logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		log.Info(c.UserContext(), "http request", map[string]interface{}{
			"method":  c.Method(),
			"path":    c.Path(),
			"status":  c.Response().StatusCode(),
			"latency": time.Since(start).String(),
			"ip":      c.IP(),
			"ua":      c.Get("User-Agent"),
		})

		return err
	}
}
