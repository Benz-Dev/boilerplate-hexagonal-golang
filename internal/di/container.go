package di

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/config"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/application"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/cache"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/http/handlers"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/http/middleware"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/repository/postgres"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/ports"
)

// Container contiene todas las dependencias de la aplicación
type Container struct {
	// Config
	Config *config.Config

	// Infrastructure
	DB        *gorm.DB
	RedisCache *cache.RedisCache
	Logger    *logrus.Logger
	Validator *middleware.Validator

	// Ports (interfaces)
	UserRepo     ports.UserRepository
	CacheService ports.CacheService

	// Application Services
	UserService *application.UserService

	// HTTP Handlers
	UserHandler   *handlers.UserHandler
	HealthHandler *handlers.HealthHandler
}

// NewContainer crea e inicializa todas las dependencias
func NewContainer() (*Container, error) {
	container := &Container{}

	// 1. Cargar configuración
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	container.Config = cfg

	// 2. Inicializar logger
	container.Logger = middleware.NewLogger(cfg.Log.Level, cfg.Log.Format)
	container.Logger.Info("Logger initialized")

	// 3. Conectar a la base de datos
	container.Logger.Info("Connecting to database...")
	db, err := postgres.NewDatabase(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	container.DB = db
	container.Logger.Info("Database connected successfully")

	// 4. Ejecutar migraciones automáticas
	container.Logger.Info("Running database migrations...")
	if err := postgres.AutoMigrate(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}
	container.Logger.Info("Database migrations completed")

	// 5. Conectar a Redis
	container.Logger.Info("Connecting to Redis...")
	redisCache, err := cache.NewRedisCache(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}
	container.RedisCache = redisCache
	container.CacheService = redisCache
	container.Logger.Info("Redis connected successfully")

	// 6. Inicializar validador
	container.Validator = middleware.NewValidator()
	container.Logger.Info("Validator initialized")

	// 7. Inicializar repositorios
	container.UserRepo = postgres.NewUserRepository(db)
	container.Logger.Info("Repositories initialized")

	// 8. Inicializar servicios de aplicación
	container.UserService = application.NewUserService(
		container.UserRepo,
		container.CacheService,
		container.Validator.GetValidator(),
		cfg,
	)
	container.Logger.Info("Application services initialized")

	// 9. Inicializar handlers HTTP
	container.UserHandler = handlers.NewUserHandler(container.UserService, container.Validator)
	container.HealthHandler = handlers.NewHealthHandler(db, container.CacheService)
	container.Logger.Info("HTTP handlers initialized")

	container.Logger.Info("Container initialized successfully")
	return container, nil
}

// Close cierra todas las conexiones y libera recursos
func (c *Container) Close() error {
	c.Logger.Info("Closing container resources...")

	// Cerrar Redis
	if c.RedisCache != nil {
		if err := c.RedisCache.Close(); err != nil {
			c.Logger.WithError(err).Error("Failed to close Redis connection")
		} else {
			c.Logger.Info("Redis connection closed")
		}
	}

	// Cerrar base de datos
	if c.DB != nil {
		if err := postgres.CloseDatabase(c.DB); err != nil {
			c.Logger.WithError(err).Error("Failed to close database connection")
		} else {
			c.Logger.Info("Database connection closed")
		}
	}

	c.Logger.Info("Container resources closed successfully")
	return nil
}

// GetValidator retorna el validador de Go Playground
func (c *Container) GetValidator() *validator.Validate {
	return c.Validator.GetValidator()
}
