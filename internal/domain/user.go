package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// User representa la entidad de usuario en el dominio
// Esta entidad es completamente independiente de cualquier framework o infraestructura
type User struct {
	ID        string
	Email     string
	Name      string
	Age       int
	Status    UserStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// UserStatus representa el estado de un usuario
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusBlocked  UserStatus = "blocked"
)

// NewUser crea una nueva instancia de User con valores por defecto
func NewUser(email, name string, age int) (*User, error) {
	user := &User{
		ID:        uuid.New().String(),
		Email:     strings.ToLower(strings.TrimSpace(email)),
		Name:      strings.TrimSpace(name),
		Age:       age,
		Status:    UserStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := user.Validate(); err != nil {
		return nil, err
	}

	return user, nil
}

// Validate valida las reglas de negocio de la entidad User
func (u *User) Validate() error {
	if u.Email == "" {
		return fmt.Errorf("email is required")
	}
	if !isValidEmail(u.Email) {
		return fmt.Errorf("invalid email format")
	}
	if u.Name == "" {
		return fmt.Errorf("name is required")
	}
	if len(u.Name) < 3 {
		return fmt.Errorf("name must be at least 3 characters long")
	}
	if len(u.Name) > 100 {
		return fmt.Errorf("name must not exceed 100 characters")
	}
	if u.Age < 18 {
		return fmt.Errorf("user must be at least 18 years old")
	}
	if u.Age > 120 {
		return fmt.Errorf("invalid age")
	}
	if !u.Status.IsValid() {
		return fmt.Errorf("invalid user status")
	}

	return nil
}

// Update actualiza los campos modificables del usuario
func (u *User) Update(name string, age int) error {
	if name != "" {
		u.Name = strings.TrimSpace(name)
	}
	if age > 0 {
		u.Age = age
	}
	u.UpdatedAt = time.Now()

	return u.Validate()
}

// Activate activa el usuario
func (u *User) Activate() {
	u.Status = UserStatusActive
	u.UpdatedAt = time.Now()
}

// Deactivate desactiva el usuario
func (u *User) Deactivate() {
	u.Status = UserStatusInactive
	u.UpdatedAt = time.Now()
}

// Block bloquea el usuario
func (u *User) Block() {
	u.Status = UserStatusBlocked
	u.UpdatedAt = time.Now()
}

// IsActive retorna true si el usuario está activo
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsBlocked retorna true si el usuario está bloqueado
func (u *User) IsBlocked() bool {
	return u.Status == UserStatusBlocked
}

// CanBeModified retorna true si el usuario puede ser modificado
func (u *User) CanBeModified() bool {
	return !u.IsBlocked()
}

// IsValid valida si el estado es válido
func (s UserStatus) IsValid() bool {
	switch s {
	case UserStatusActive, UserStatusInactive, UserStatusBlocked:
		return true
	default:
		return false
	}
}

// isValidEmail es una validación básica de email (la validación completa se hace con validator)
func isValidEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}
