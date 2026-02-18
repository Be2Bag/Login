package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"

	"github/be2bag/leave-management-system/internal/adapters/handlers"
	"github/be2bag/leave-management-system/internal/adapters/middleware"
	"github/be2bag/leave-management-system/internal/config"
)

func SetupRoutes(app *fiber.App, authHandler *handlers.AuthHandler, cfg *config.Config) {

	// Global middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:5173",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	app.Get("/swagger/*", swagger.HandlerDefault)

	v1 := app.Group("/api/v1")

	// Public routes (ไม่ต้อง token)
	auth := v1.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)

	// Protected routes (ต้องมี JWT token)
	protected := v1.Group("/auth", middleware.JWTProtected(cfg.JWTSecret))
	protected.Get("/me", authHandler.Me)

}
