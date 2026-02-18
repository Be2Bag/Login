// Package main คือ Composition Root ของ Auth API server
//
//	@title			Auth API
//	@version		1.0
//	@description	Backend service for user registration and login.
//	@host			localhost:3000
//	@BasePath		/
package main

import (
	"context"
	"log"

	"github.com/gofiber/fiber/v2"

	_ "github/be2bag/leave-management-system/docs" // blank-import เพื่อโหลด Swagger docs ที่สร้างโดย swag

	"github/be2bag/leave-management-system/internal/adapters/handlers"
	httpAdapter "github/be2bag/leave-management-system/internal/adapters/http"
	"github/be2bag/leave-management-system/internal/adapters/repositories"
	"github/be2bag/leave-management-system/internal/config"
	"github/be2bag/leave-management-system/internal/core/services"
	"github/be2bag/leave-management-system/internal/infrastructure/database"
	"github/be2bag/leave-management-system/pkg/validator"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.NewMongoDB(cfg)
	if err != nil {
		log.Fatalf("failed to connect to MongoDB: %v", err)
	}

	defer func() {
		if err := db.Disconnect(context.Background()); err != nil {
			log.Printf("error disconnecting from MongoDB: %v", err)
		}
	}()

	userRepo := repositories.NewUserRepository(db)

	authSvc := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry)

	val := validator.New()

	authHandler := handlers.NewAuthHandler(authSvc, val)

	app := fiber.New(fiber.Config{
		AppName: "Auth API v1.0",
	})

	httpAdapter.SetupRoutes(app, authHandler, cfg)

	log.Printf("server listening on :%s", cfg.AppPort)

	if err := app.Listen(":" + cfg.AppPort); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
