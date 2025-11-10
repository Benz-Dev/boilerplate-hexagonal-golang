package request

// UpdateUserRequest representa la solicitud para actualizar un usuario
type UpdateUserRequest struct {
	Name string `json:"name" validate:"omitempty,min=3,max=100"`
	Age  int    `json:"age" validate:"omitempty,gte=18,lte=120"`
}

// Validate realiza validaciones adicionales de negocio si es necesario
func (r *UpdateUserRequest) Validate() error {
	// Validaciones adicionales si es necesario
	return nil
}

// HasUpdates verifica si hay campos para actualizar
func (r *UpdateUserRequest) HasUpdates() bool {
	return r.Name != "" || r.Age > 0
}
