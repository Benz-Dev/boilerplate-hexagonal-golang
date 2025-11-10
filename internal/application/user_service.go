package application

import (
	"context"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/config"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/domain"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/ports"
	pkgErrors "github.com/Benz-Dev/boilerplate-hexagonal-golang/pkg/errors"
)

// UserService contiene la lógica de aplicación para usuarios
type UserService struct {
	repo      ports.UserRepository
	cache     ports.CacheService
	validator *validator.Validate
	config    *config.Config
}

// NewUserService crea una nueva instancia de UserService
func NewUserService(
	repo ports.UserRepository,
	cache ports.CacheService,
	validator *validator.Validate,
	config *config.Config,
) *UserService {
	return &UserService{
		repo:      repo,
		cache:     cache,
		validator: validator,
		config:    config,
	}
}

// Create crea un nuevo usuario
func (s *UserService) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	// Validar dominio
	if err := user.Validate(); err != nil {
		return nil, pkgErrors.NewInvalidUserDataError(err.Error())
	}

	// Verificar si el email ya existe
	exists, err := s.repo.ExistsByEmail(ctx, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email existence: %w", err)
	}
	if exists {
		return nil, pkgErrors.NewUserAlreadyExistsError(user.Email)
	}

	// Crear usuario
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Cachear el usuario creado
	cacheKey := s.getUserCacheKey(user.ID)
	_ = s.cache.Set(ctx, cacheKey, user, s.config.Cache.UserTTL)

	return user, nil
}

// GetByID obtiene un usuario por ID (con cache)
func (s *UserService) GetByID(ctx context.Context, id string) (*domain.User, error) {
	// Intentar obtener del cache primero
	cacheKey := s.getUserCacheKey(id)
	var cachedUser domain.User

	err := s.cache.Get(ctx, cacheKey, &cachedUser)
	if err == nil {
		// Cache hit
		return &cachedUser, nil
	}

	// Cache miss - obtener de la base de datos
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Cachear el resultado
	_ = s.cache.Set(ctx, cacheKey, user, s.config.Cache.UserTTL)

	return user, nil
}

// GetByEmail obtiene un usuario por email
func (s *UserService) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return s.repo.FindByEmail(ctx, email)
}

// List obtiene una lista paginada de usuarios
func (s *UserService) List(ctx context.Context, page, perPage int) ([]*domain.User, int64, error) {
	// Validar parámetros de paginación
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	// Intentar obtener del cache
	cacheKey := s.getListCacheKey(page, perPage)
	var cachedResult struct {
		Users []*domain.User
		Total int64
	}

	err := s.cache.Get(ctx, cacheKey, &cachedResult)
	if err == nil {
		// Cache hit
		return cachedResult.Users, cachedResult.Total, nil
	}

	// Cache miss - obtener de la base de datos
	users, total, err := s.repo.FindAll(ctx, page, perPage)
	if err != nil {
		return nil, 0, err
	}

	// Cachear el resultado
	cachedResult.Users = users
	cachedResult.Total = total
	_ = s.cache.Set(ctx, cacheKey, cachedResult, s.config.Cache.DefaultTTL)

	return users, total, nil
}

// Update actualiza un usuario existente
func (s *UserService) Update(ctx context.Context, id string, name string, age int) (*domain.User, error) {
	// Obtener usuario actual
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Verificar si el usuario puede ser modificado
	if !user.CanBeModified() {
		return nil, pkgErrors.NewBadRequestError("User is blocked and cannot be modified")
	}

	// Actualizar campos
	if err := user.Update(name, age); err != nil {
		return nil, pkgErrors.NewInvalidUserDataError(err.Error())
	}

	// Guardar cambios
	if err := s.repo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Invalidar cache
	s.invalidateUserCache(ctx, id)

	return user, nil
}

// Delete elimina un usuario
func (s *UserService) Delete(ctx context.Context, id string) error {
	// Verificar que el usuario existe
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Eliminar usuario
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	// Invalidar cache
	s.invalidateUserCache(ctx, id)

	return nil
}

// Activate activa un usuario
func (s *UserService) Activate(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.Activate()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to activate user: %w", err)
	}

	s.invalidateUserCache(ctx, id)

	return user, nil
}

// Deactivate desactiva un usuario
func (s *UserService) Deactivate(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.Deactivate()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to deactivate user: %w", err)
	}

	s.invalidateUserCache(ctx, id)

	return user, nil
}

// Block bloquea un usuario
func (s *UserService) Block(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.Block()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to block user: %w", err)
	}

	s.invalidateUserCache(ctx, id)

	return user, nil
}

// Helper methods

func (s *UserService) getUserCacheKey(id string) string {
	return fmt.Sprintf("user:%s", id)
}

func (s *UserService) getListCacheKey(page, perPage int) string {
	return fmt.Sprintf("users:list:%d:%d", page, perPage)
}

func (s *UserService) invalidateUserCache(ctx context.Context, id string) {
	// Eliminar cache del usuario específico
	cacheKey := s.getUserCacheKey(id)
	_ = s.cache.Delete(ctx, cacheKey)

	// Invalidar todas las listas en cache (usando patrón)
	_ = s.cache.Invalidate(ctx, "users:list:*")
}

// GetUserCacheTTL retorna el TTL del cache de usuarios
func (s *UserService) GetUserCacheTTL() time.Duration {
	return s.config.Cache.UserTTL
}
