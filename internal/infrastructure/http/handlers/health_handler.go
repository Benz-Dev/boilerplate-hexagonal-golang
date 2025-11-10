package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/dto/response"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/ports"
)

// HealthHandler maneja los endpoints de health check
type HealthHandler struct {
	db    *gorm.DB
	cache ports.CacheService
}

// NewHealthHandler crea una nueva instancia de HealthHandler
func NewHealthHandler(db *gorm.DB, cache ports.CacheService) *HealthHandler {
	return &HealthHandler{
		db:    db,
		cache: cache,
	}
}

// HealthResponse representa la respuesta del health check
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Services  map[string]string `json:"services,omitempty"`
}

// Health maneja GET /health
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	return c.JSON(response.NewSuccessResponse(&HealthResponse{
		Status:    "ok",
		Timestamp: time.Now(),
	}))
}

// Ready maneja GET /health/ready
func (h *HealthHandler) Ready(c *fiber.Ctx) error {
	services := make(map[string]string)

	// Verificar base de datos
	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.Ping() != nil {
		services["database"] = "unhealthy"
	} else {
		services["database"] = "healthy"
	}

	// Verificar Redis
	if err := h.cache.Ping(c.Context()); err != nil {
		services["cache"] = "unhealthy"
	} else {
		services["cache"] = "healthy"
	}

	// Determinar status general
	status := "ok"
	for _, serviceStatus := range services {
		if serviceStatus == "unhealthy" {
			status = "degraded"
			break
		}
	}

	statusCode := fiber.StatusOK
	if status == "degraded" {
		statusCode = fiber.StatusServiceUnavailable
	}

	return c.Status(statusCode).JSON(response.NewSuccessResponse(&HealthResponse{
		Status:    status,
		Timestamp: time.Now(),
		Services:  services,
	}))
}
