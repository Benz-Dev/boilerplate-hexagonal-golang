package ports

import (
	"context"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/domain"
)

// UserRepository define el contrato para operaciones de persistencia de usuarios
type UserRepository interface {
	// Create crea un nuevo usuario
	Create(ctx context.Context, user *domain.User) error

	// FindByID busca un usuario por su ID
	FindByID(ctx context.Context, id string) (*domain.User, error)

	// FindByEmail busca un usuario por su email
	FindByEmail(ctx context.Context, email string) (*domain.User, error)

	// FindAll retorna una lista paginada de usuarios
	FindAll(ctx context.Context, page, perPage int) ([]*domain.User, int64, error)

	// Update actualiza un usuario existente
	Update(ctx context.Context, user *domain.User) error

	// Delete elimina un usuario
	Delete(ctx context.Context, id string) error

	// Exists verifica si un usuario existe por email
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}
