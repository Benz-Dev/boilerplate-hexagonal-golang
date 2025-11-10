package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/dto/response"
	pkgErrors "github.com/Benz-Dev/boilerplate-hexagonal-golang/pkg/errors"
)

// ErrorHandler es el manejador global de errores para Fiber
func ErrorHandler(logger *logrus.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		// Obtener el request ID del contexto
		requestID := c.Locals("requestId")

		// Log del error
		logger.WithFields(logrus.Fields{
			"request_id": requestID,
			"path":       c.Path(),
			"method":     c.Method(),
			"error":      err.Error(),
		}).Error("Request error occurred")

		// Convertir a AppError
		var appErr *pkgErrors.AppError
		if errors.As(err, &appErr) {
			// Es un AppError, usar su información
			return c.Status(appErr.StatusCode).JSON(
				response.NewErrorResponse(
					string(appErr.Code),
					appErr.Message,
					appErr.Details...,
				),
			)
		}

		// Manejar errores específicos de Fiber
		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			return c.Status(fiberErr.Code).JSON(
				response.NewErrorResponse(
					"FIBER_ERROR",
					fiberErr.Message,
				),
			)
		}

		// Error genérico no manejado
		logger.WithFields(logrus.Fields{
			"request_id": requestID,
			"error":      err.Error(),
		}).Error("Unhandled error")

		return c.Status(fiber.StatusInternalServerError).JSON(
			response.NewErrorResponse(
				string(pkgErrors.CodeInternal),
				"An internal error occurred",
			),
		)
	}
}

// RecoverMiddleware captura panics y los convierte en errores
func RecoverMiddleware(logger *logrus.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				requestID := c.Locals("requestId")

				logger.WithFields(logrus.Fields{
					"request_id": requestID,
					"panic":      r,
					"path":       c.Path(),
					"method":     c.Method(),
				}).Error("Panic recovered")

				err := pkgErrors.NewInternalError(errors.New("panic recovered"))
				_ = c.Status(err.StatusCode).JSON(
					response.NewErrorResponse(
						string(err.Code),
						err.Message,
					),
				)
			}
		}()

		return c.Next()
	}
}
