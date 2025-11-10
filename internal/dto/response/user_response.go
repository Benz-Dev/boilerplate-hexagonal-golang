package response

import (
	"time"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/domain"
)

// UserResponse representa la respuesta de un usuario
type UserResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Age       int       `json:"age"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FromDomain convierte una entidad de dominio en un DTO de respuesta
func FromDomain(user *domain.User) *UserResponse {
	if user == nil {
		return nil
	}

	return &UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Age:       user.Age,
		Status:    string(user.Status),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

// FromDomainList convierte una lista de entidades de dominio en DTOs de respuesta
func FromDomainList(users []*domain.User) []*UserResponse {
	if users == nil {
		return []*UserResponse{}
	}

	responses := make([]*UserResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, FromDomain(user))
	}

	return responses
}
