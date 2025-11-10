package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

// LoggerMiddleware registra información sobre cada request
func LoggerMiddleware(logger *logrus.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Procesar request
		err := c.Next()

		// Calcular duración
		duration := time.Since(start)

		// Obtener información de la request
		status := c.Response().StatusCode()
		method := c.Method()
		path := c.Path()
		ip := c.IP()
		requestID := c.Locals("requestId")

		// Log level basado en el status code
		logLevel := logrus.InfoLevel
		if status >= 500 {
			logLevel = logrus.ErrorLevel
		} else if status >= 400 {
			logLevel = logrus.WarnLevel
		}

		// Crear log entry
		entry := logger.WithFields(logrus.Fields{
			"request_id": requestID,
			"method":     method,
			"path":       path,
			"status":     status,
			"duration":   duration.Milliseconds(),
			"ip":         ip,
			"user_agent": c.Get("User-Agent"),
		})

		// Log según nivel
		switch logLevel {
		case logrus.ErrorLevel:
			entry.Error("Request completed with error")
		case logrus.WarnLevel:
			entry.Warn("Request completed with warning")
		default:
			entry.Info("Request completed")
		}

		return err
	}
}

// NewLogger crea una nueva instancia de logger configurada
func NewLogger(level string, format string) *logrus.Logger {
	logger := logrus.New()

	// Configurar nivel de log
	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	logger.SetLevel(logLevel)

	// Configurar formato
	if format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	}

	return logger
}
