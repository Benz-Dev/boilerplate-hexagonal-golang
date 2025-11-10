package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/config"
	pkgErrors "github.com/Benz-Dev/boilerplate-hexagonal-golang/pkg/errors"
)

// RedisCache implementa la interfaz CacheService usando Redis
type RedisCache struct {
	client *redis.Client
	config *config.Config
}

// NewRedisCache crea una nueva instancia de RedisCache
func NewRedisCache(cfg *config.Config) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.GetRedisAddr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		PoolSize: cfg.Redis.PoolSize,
	})

	// Verificar conexión
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisCache{
		client: client,
		config: cfg,
	}, nil
}

// Set almacena un valor en cache con un TTL
func (r *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return pkgErrors.NewCacheError(fmt.Errorf("failed to marshal value: %w", err))
	}

	if err := r.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return pkgErrors.NewCacheError(fmt.Errorf("failed to set cache: %w", err))
	}

	return nil
}

// Get obtiene un valor del cache
func (r *RedisCache) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return pkgErrors.NewNotFoundError("cache key")
		}
		return pkgErrors.NewCacheError(fmt.Errorf("failed to get cache: %w", err))
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return pkgErrors.NewCacheError(fmt.Errorf("failed to unmarshal value: %w", err))
	}

	return nil
}

// Delete elimina una o más claves del cache
func (r *RedisCache) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}

	if err := r.client.Del(ctx, keys...).Err(); err != nil {
		return pkgErrors.NewCacheError(fmt.Errorf("failed to delete cache: %w", err))
	}

	return nil
}

// Exists verifica si una clave existe en el cache
func (r *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	result, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, pkgErrors.NewCacheError(fmt.Errorf("failed to check cache existence: %w", err))
	}

	return result > 0, nil
}

// Invalidate invalida un patrón de claves (ej: "user:*")
func (r *RedisCache) Invalidate(ctx context.Context, pattern string) error {
	var cursor uint64
	var keys []string

	// Escanear todas las claves que coincidan con el patrón
	for {
		var scanKeys []string
		var err error

		scanKeys, cursor, err = r.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return pkgErrors.NewCacheError(fmt.Errorf("failed to scan keys: %w", err))
		}

		keys = append(keys, scanKeys...)

		if cursor == 0 {
			break
		}
	}

	// Eliminar las claves encontradas
	if len(keys) > 0 {
		if err := r.client.Del(ctx, keys...).Err(); err != nil {
			return pkgErrors.NewCacheError(fmt.Errorf("failed to delete keys: %w", err))
		}
	}

	return nil
}

// Ping verifica la conexión con Redis
func (r *RedisCache) Ping(ctx context.Context) error {
	if err := r.client.Ping(ctx).Err(); err != nil {
		return pkgErrors.NewCacheError(fmt.Errorf("redis ping failed: %w", err))
	}
	return nil
}

// Close cierra la conexión con Redis
func (r *RedisCache) Close() error {
	return r.client.Close()
}

// GetClient retorna el cliente de Redis (útil para operaciones avanzadas)
func (r *RedisCache) GetClient() *redis.Client {
	return r.client
}
