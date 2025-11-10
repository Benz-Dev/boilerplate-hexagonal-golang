package postgres

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/domain"
	pkgErrors "github.com/Benz-Dev/boilerplate-hexagonal-golang/pkg/errors"
)

// UserRepository implementa ports.UserRepository usando PostgreSQL/MySQL
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository crea una nueva instancia de UserRepository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// Create crea un nuevo usuario
func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	model := FromDomain(user)

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || isDuplicateError(err) {
			return pkgErrors.NewUserAlreadyExistsError(user.Email)
		}
		return pkgErrors.NewDatabaseError(fmt.Errorf("failed to create user: %w", err))
	}

	return nil
}

// FindByID busca un usuario por su ID
func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	var model UserModel

	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, pkgErrors.NewUserNotFoundError(id)
		}
		return nil, pkgErrors.NewDatabaseError(fmt.Errorf("failed to find user by id: %w", err))
	}

	return model.ToDomain(), nil
}

// FindByEmail busca un usuario por su email
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var model UserModel

	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, pkgErrors.NewUserNotFoundError(email)
		}
		return nil, pkgErrors.NewDatabaseError(fmt.Errorf("failed to find user by email: %w", err))
	}

	return model.ToDomain(), nil
}

// FindAll retorna una lista paginada de usuarios
func (r *UserRepository) FindAll(ctx context.Context, page, perPage int) ([]*domain.User, int64, error) {
	var models []*UserModel
	var total int64

	// Contar total de registros
	if err := r.db.WithContext(ctx).Model(&UserModel{}).Count(&total).Error; err != nil {
		return nil, 0, pkgErrors.NewDatabaseError(fmt.Errorf("failed to count users: %w", err))
	}

	// Obtener registros paginados
	offset := (page - 1) * perPage
	if err := r.db.WithContext(ctx).
		Offset(offset).
		Limit(perPage).
		Order("created_at DESC").
		Find(&models).Error; err != nil {
		return nil, 0, pkgErrors.NewDatabaseError(fmt.Errorf("failed to find users: %w", err))
	}

	return ToDomainList(models), total, nil
}

// Update actualiza un usuario existente
func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	model := FromDomain(user)

	result := r.db.WithContext(ctx).
		Model(&UserModel{}).
		Where("id = ?", user.ID).
		Updates(model)

	if result.Error != nil {
		return pkgErrors.NewDatabaseError(fmt.Errorf("failed to update user: %w", result.Error))
	}

	if result.RowsAffected == 0 {
		return pkgErrors.NewUserNotFoundError(user.ID)
	}

	return nil
}

// Delete elimina un usuario
func (r *UserRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&UserModel{})

	if result.Error != nil {
		return pkgErrors.NewDatabaseError(fmt.Errorf("failed to delete user: %w", result.Error))
	}

	if result.RowsAffected == 0 {
		return pkgErrors.NewUserNotFoundError(id)
	}

	return nil
}

// ExistsByEmail verifica si un usuario existe por email
func (r *UserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64

	if err := r.db.WithContext(ctx).
		Model(&UserModel{}).
		Where("email = ?", email).
		Count(&count).Error; err != nil {
		return false, pkgErrors.NewDatabaseError(fmt.Errorf("failed to check user existence: %w", err))
	}

	return count > 0, nil
}

// isDuplicateError verifica si el error es de clave duplicada
func isDuplicateError(err error) bool {
	// MySQL error 1062: Duplicate entry
	// PostgreSQL error 23505: unique_violation
	return err != nil && (
		errors.Is(err, gorm.ErrDuplicatedKey) ||
		containsString(err.Error(), "duplicate", "Duplicate", "unique"))
}

func containsString(str string, substrs ...string) bool {
	for _, substr := range substrs {
		if len(str) >= len(substr) {
			for i := 0; i <= len(str)-len(substr); i++ {
				if str[i:i+len(substr)] == substr {
					return true
				}
			}
		}
	}
	return false
}
