package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/di"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/http/middleware"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/http/routes"
)

func main() {
	// Inicializar container de dependencias
	container, err := di.NewContainer()
	if err != nil {
		fmt.Printf("Failed to initialize container: %v\n", err)
		os.Exit(1)
	}
	defer container.Close()

	logger := container.Logger
	cfg := container.Config

	logger.Info("Starting API server...")

	// Crear aplicación Fiber
	app := fiber.New(fiber.Config{
		AppName:               "Hexagonal API",
		DisableStartupMessage: true,
		ErrorHandler:          middleware.ErrorHandler(logger),
		ReadTimeout:           cfg.Server.ReadTimeout,
		WriteTimeout:          cfg.Server.WriteTimeout,
		ServerHeader:          "Hexagonal-API",
		BodyLimit:             10 * 1024 * 1024, // 10 MB
	})

	// Middleware globales
	app.Use(middleware.RequestIDMiddleware())
	app.Use(middleware.RecoverMiddleware(logger))
	app.Use(middleware.LoggerMiddleware(logger))
	app.Use(middleware.CORSMiddleware())
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	// Configurar rutas
	routes.SetupRoutes(
		app,
		cfg,
		container.UserHandler,
		container.HealthHandler,
	)

	// Canal para escuchar señales del sistema
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Iniciar servidor en una goroutine
	go func() {
		addr := cfg.GetServerAddr()
		logger.WithField("address", addr).Info("Server is starting...")
		logger.WithField("environment", cfg.Server.Environment).Info("Running in environment")

		if err := app.Listen(addr); err != nil {
			logger.WithError(err).Fatal("Server failed to start")
		}
	}()

	logger.Info("Server started successfully. Press Ctrl+C to shutdown")

	// Esperar señal de terminación
	<-quit
	logger.Info("Shutdown signal received, gracefully shutting down...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		logger.WithError(err).Error("Server forced to shutdown")
	}

	// Dar tiempo para que las conexiones se cierren
	time.Sleep(2 * time.Second)

	logger.Info("Server shutdown completed")
}
