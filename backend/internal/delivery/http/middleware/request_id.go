package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"bengkel-api/pkg/logger"
)

// RequestID adds a unique correlation ID to each request.
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		c.Set("X-Request-ID", requestID)

		// Store correlation ID in context for logging
		ctx := logger.WithCorrelationID(c.UserContext(), requestID)
		c.SetUserContext(ctx)

		return c.Next()
	}
}
