package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"

	deliveryhttp "bengkel-api/internal/delivery/http"
	"bengkel-api/internal/delivery/http/handler"
	"bengkel-api/internal/infrastructure/config"
	"bengkel-api/internal/infrastructure/postgres"
	"bengkel-api/internal/usecase"
	"bengkel-api/pkg/logger"
	"bengkel-api/pkg/validator"
)

// @title           Bengkel API
// @version         1.0
// @description     Production-grade REST API for Workshop Management System
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@bengkel.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ──── Configuration ────
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// ──── Logger ────
	log := logger.New(cfg.Logger.Level, cfg.Logger.Pretty)
	log.Info(ctx, "starting bengkel-api", map[string]interface{}{
		"host": cfg.Server.Host,
		"port": cfg.Server.Port,
	})

	// ──── Database ────
	db, err := postgres.NewConnection(ctx, cfg.Database)
	if err != nil {
		log.Fatal(ctx, "failed to connect to database", err)
	}
	defer db.Close()
	log.Info(ctx, "connected to PostgreSQL")

	// ──── Repositories ────
	dealerRepo := postgres.NewDealerRepo(db)
	mechanicRepo := postgres.NewMechanicRepo(db)
	vehicleRepo := postgres.NewVehicleRepo(db)
	serviceRecordRepo := postgres.NewServiceRecordRepo(db)
	dashboardRepo := postgres.NewDashboardRepo(db)

	// ──── Usecases ────
	dealerUsecase := usecase.NewDealerUsecase(dealerRepo, log)
	mechanicUsecase := usecase.NewMechanicUsecase(mechanicRepo, dealerRepo, log)
	vehicleUsecase := usecase.NewVehicleUsecase(vehicleRepo, dealerRepo, log)
	serviceRecordUsecase := usecase.NewServiceRecordUsecase(serviceRecordRepo, vehicleRepo, mechanicRepo, dealerRepo, log)
	dashboardUsecase := usecase.NewDashboardUsecase(dashboardRepo, vehicleRepo, serviceRecordRepo, log)

	// ──── Validator ────
	v := validator.New()

	// ──── Handlers ────
	dealerHandler := handler.NewDealerHandler(dealerUsecase, v)
	mechanicHandler := handler.NewMechanicHandler(mechanicUsecase, v)
	vehicleHandler := handler.NewVehicleHandler(vehicleUsecase, v)
	serviceRecordHandler := handler.NewServiceRecordHandler(serviceRecordUsecase, v)
	dashboardHandler := handler.NewDashboardHandler(dashboardUsecase)

	// ──── Fiber App ────
	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "INTERNAL_ERROR",
					"message": err.Error(),
				},
			})
		},
	})

	// ──── Setup Routes ────
	deliveryhttp.SetupRouter(app, cfg, log,
		vehicleHandler,
		serviceRecordHandler,
		dealerHandler,
		mechanicHandler,
		dashboardHandler,
	)

	// ──── Graceful Shutdown ────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		addr := cfg.Server.Address()
		log.Info(ctx, "server listening", map[string]interface{}{"address": addr})
		if err := app.Listen(addr); err != nil {
			log.Fatal(ctx, "server failed to start", err)
		}
	}()

	// Wait for shutdown signal
	sig := <-quit
	log.Info(ctx, "received shutdown signal", map[string]interface{}{"signal": sig.String()})

	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, cfg.Server.ShutdownTimeout)
	defer shutdownCancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Error(ctx, "server forced to shutdown", err)
	}

	log.Info(ctx, "server stopped gracefully")
}
