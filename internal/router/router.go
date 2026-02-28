package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/lab-api/lab-api/internal/config"
	"github.com/lab-api/lab-api/internal/handlers"
	"github.com/lab-api/lab-api/internal/middleware"
)

func Setup(app *fiber.App, cfg *config.Config, healthHandler *handlers.HealthHandler) {
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger())
	app.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	api := app.Group("/api/v1")

	api.Get("/health", healthHandler.Check)
}
