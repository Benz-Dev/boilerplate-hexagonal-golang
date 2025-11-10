package request

import (
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/domain"
)

// CreateUserRequest representa la solicitud para crear un usuario
type CreateUserRequest struct {
	Email string `json:"email" validate:"required,email,max=255"`
	Name  string `json:"name" validate:"required,min=3,max=100"`
	Age   int    `json:"age" validate:"required,gte=18,lte=120"`
}

// ToDomain convierte el DTO en una entidad de dominio
func (r *CreateUserRequest) ToDomain() (*domain.User, error) {
	return domain.NewUser(r.Email, r.Name, r.Age)
}

// Validate realiza validaciones adicionales de negocio si es necesario
func (r *CreateUserRequest) Validate() error {
	// Aquí se pueden agregar validaciones adicionales más allá de los tags
	// Por ejemplo, validaciones que requieran lógica compleja
	return nil
}
