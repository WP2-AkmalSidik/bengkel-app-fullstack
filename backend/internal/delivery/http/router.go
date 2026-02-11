package http

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/swagger"

	"bengkel-api/internal/delivery/http/handler"
	"bengkel-api/internal/delivery/http/middleware"
	"bengkel-api/internal/infrastructure/config"
	"bengkel-api/pkg/logger"
)

// SetupRouter configures all routes and middleware.
func SetupRouter(
	app *fiber.App,
	cfg *config.Config,
	log *logger.Logger,
	vehicleHandler *handler.VehicleHandler,
	serviceRecordHandler *handler.ServiceRecordHandler,
	dealerHandler *handler.DealerHandler,
	mechanicHandler *handler.MechanicHandler,
	dashboardHandler *handler.DashboardHandler,
) {
	// Global middleware
	app.Use(middleware.Recover(log))
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(log))
	app.Use(middleware.SecureHeaders())

	// CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins:     stringSliceToString(cfg.Server.CORSOrigins),
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID",
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Rate limiter
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.Server.RateLimit,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "too many requests, please try again later",
				},
			})
		},
	}))

	// Swagger docs
	app.Get("/swagger/*", swagger.HandlerDefault)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "bengkel-api",
		})
	})

	// API v1 routes
	v1 := app.Group("/api/v1")

	// Dealers
	dealers := v1.Group("/dealers")
	dealers.Post("/", dealerHandler.Create)
	dealers.Get("/", dealerHandler.List)
	dealers.Get("/:id", dealerHandler.GetByID)
	dealers.Put("/:id", dealerHandler.Update)
	dealers.Delete("/:id", dealerHandler.Delete)

	// Mechanics
	mechanics := v1.Group("/mechanics")
	mechanics.Post("/", mechanicHandler.Create)
	mechanics.Get("/", mechanicHandler.List)
	mechanics.Get("/:id", mechanicHandler.GetByID)
	mechanics.Put("/:id", mechanicHandler.Update)
	mechanics.Delete("/:id", mechanicHandler.Delete)

	// Vehicles
	vehicles := v1.Group("/vehicles")
	vehicles.Post("/", vehicleHandler.Create)
	vehicles.Get("/", vehicleHandler.List)
	vehicles.Get("/:id", vehicleHandler.GetByID)
	vehicles.Put("/:id", vehicleHandler.Update)
	vehicles.Delete("/:id", vehicleHandler.Delete)
	vehicles.Get("/:vehicleId/service-records", serviceRecordHandler.ListByVehicle)

	// Service Records
	serviceRecords := v1.Group("/service-records")
	serviceRecords.Post("/", serviceRecordHandler.Create)
	serviceRecords.Get("/", serviceRecordHandler.List)
	serviceRecords.Get("/:id", serviceRecordHandler.GetByID)
	serviceRecords.Put("/:id", serviceRecordHandler.Update)
	serviceRecords.Delete("/:id", serviceRecordHandler.Delete)

	// Dashboard
	dashboard := v1.Group("/dashboard")
	dashboard.Get("/stats", dashboardHandler.GetStats)
}

func stringSliceToString(s []string) string {
	if len(s) == 0 {
		return "*"
	}
	result := ""
	for i, v := range s {
		if i > 0 {
			result += ","
		}
		result += v
	}
	return result
}
