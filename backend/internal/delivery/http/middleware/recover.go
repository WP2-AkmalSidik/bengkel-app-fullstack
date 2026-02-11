package middleware

import (
	"github.com/gofiber/fiber/v2"

	"bengkel-api/pkg/apperror"
	"bengkel-api/pkg/logger"
	"bengkel-api/pkg/response"
)

// Recover returns a middleware that recovers from panics.
func Recover(log *logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				log.Error(c.UserContext(), "panic recovered", nil, map[string]interface{}{
					"panic": r,
					"path":  c.Path(),
				})
				_ = response.JSONError(c, apperror.NewInternal(nil))
			}
		}()
		return c.Next()
	}
}
