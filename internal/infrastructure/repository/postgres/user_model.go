package postgres

import (
	"time"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/domain"
)

// UserModel representa el modelo de base de datos para User
// Esta es la capa de adaptación entre la base de datos y el dominio
type UserModel struct {
	ID        string    `gorm:"type:varchar(36);primaryKey"`
	Email     string    `gorm:"type:varchar(255);uniqueIndex;not null"`
	Name      string    `gorm:"type:varchar(100);not null"`
	Age       int       `gorm:"type:int;not null"`
	Status    string    `gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// TableName especifica el nombre de la tabla
func (UserModel) TableName() string {
	return "users"
}

// ToDomain convierte el modelo de base de datos a entidad de dominio
func (m *UserModel) ToDomain() *domain.User {
	return &domain.User{
		ID:        m.ID,
		Email:     m.Email,
		Name:      m.Name,
		Age:       m.Age,
		Status:    domain.UserStatus(m.Status),
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

// FromDomain convierte una entidad de dominio a modelo de base de datos
func FromDomain(user *domain.User) *UserModel {
	return &UserModel{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Age:       user.Age,
		Status:    string(user.Status),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

// ToDomainList convierte una lista de modelos a lista de entidades de dominio
func ToDomainList(models []*UserModel) []*domain.User {
	users := make([]*domain.User, 0, len(models))
	for _, model := range models {
		users = append(users, model.ToDomain())
	}
	return users
}
