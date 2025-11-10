package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// RequestIDMiddleware agrega un ID único a cada request
func RequestIDMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Intentar obtener el request ID del header X-Request-ID
		requestID := c.Get("X-Request-ID")

		// Si no existe, generar uno nuevo
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// Guardar en locals para acceso posterior
		c.Locals("requestId", requestID)

		// Agregar a los headers de respuesta
		c.Set("X-Request-ID", requestID)

		return c.Next()
	}
}
