package ports

import (
	"context"
	"time"
)

// CacheService define el contrato para operaciones de cache
type CacheService interface {
	// Set almacena un valor en cache con un TTL
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// Get obtiene un valor del cache
	Get(ctx context.Context, key string, dest interface{}) error

	// Delete elimina una clave del cache
	Delete(ctx context.Context, keys ...string) error

	// Exists verifica si una clave existe en el cache
	Exists(ctx context.Context, key string) (bool, error)

	// Invalidate invalida un patrón de claves (ej: "user:*")
	Invalidate(ctx context.Context, pattern string) error

	// Ping verifica la conexión con el servicio de cache
	Ping(ctx context.Context) error
}
