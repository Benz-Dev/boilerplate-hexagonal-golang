package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"time"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/config"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/http/handlers"
)

// SetupRoutes configura todas las rutas de la aplicación
func SetupRoutes(
	app *fiber.App,
	cfg *config.Config,
	userHandler *handlers.UserHandler,
	healthHandler *handlers.HealthHandler,
) {
	// Health check endpoints (sin rate limiting)
	app.Get("/health", healthHandler.Health)
	app.Get("/health/ready", healthHandler.Ready)

	// API v1 routes
	api := app.Group("/api/v1")

	// Aplicar rate limiting solo a las rutas de API
	if cfg.Server.RateLimitMax > 0 {
		api.Use(limiter.New(limiter.Config{
			Max:        cfg.Server.RateLimitMax,
			Expiration: 1 * time.Minute,
			KeyGenerator: func(c *fiber.Ctx) string {
				return c.IP()
			},
			LimitReached: func(c *fiber.Ctx) error {
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "RATE_LIMIT_EXCEEDED",
						"message": "Too many requests, please try again later",
					},
				})
			},
		}))
	}

	// User routes
	users := api.Group("/users")
	{
		users.Post("/", userHandler.Create)
		users.Get("/", userHandler.List)
		users.Get("/:id", userHandler.GetByID)
		users.Put("/:id", userHandler.Update)
		users.Delete("/:id", userHandler.Delete)

		// Status management routes
		users.Patch("/:id/activate", userHandler.Activate)
		users.Patch("/:id/deactivate", userHandler.Deactivate)
		users.Patch("/:id/block", userHandler.Block)
	}

	// 404 handler
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "NOT_FOUND",
				"message": "Route not found",
			},
		})
	})
}
