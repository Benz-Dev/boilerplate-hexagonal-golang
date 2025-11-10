package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrorCode representa códigos de error personalizados
type ErrorCode string

const (
	// Códigos de error generales
	CodeInternal          ErrorCode = "INTERNAL_ERROR"
	CodeBadRequest        ErrorCode = "BAD_REQUEST"
	CodeUnauthorized      ErrorCode = "UNAUTHORIZED"
	CodeForbidden         ErrorCode = "FORBIDDEN"
	CodeNotFound          ErrorCode = "NOT_FOUND"
	CodeConflict          ErrorCode = "CONFLICT"
	CodeValidation        ErrorCode = "VALIDATION_ERROR"
	CodeUnprocessable     ErrorCode = "UNPROCESSABLE_ENTITY"

	// Códigos de error de dominio
	CodeUserNotFound      ErrorCode = "USER_NOT_FOUND"
	CodeUserAlreadyExists ErrorCode = "USER_ALREADY_EXISTS"
	CodeInvalidUserData   ErrorCode = "INVALID_USER_DATA"

	// Códigos de error de infraestructura
	CodeDatabaseError     ErrorCode = "DATABASE_ERROR"
	CodeCacheError        ErrorCode = "CACHE_ERROR"
	CodeExternalService   ErrorCode = "EXTERNAL_SERVICE_ERROR"
)

// AppError es el error personalizado de la aplicación
type AppError struct {
	Code       ErrorCode
	Message    string
	Details    []string
	StatusCode int
	Err        error
}

// Error implementa la interfaz error
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap permite usar errors.Is y errors.As
func (e *AppError) Unwrap() error {
	return e.Err
}

// New crea un nuevo AppError
func New(code ErrorCode, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Details:    []string{},
	}
}

// Wrap envuelve un error existente
func Wrap(err error, code ErrorCode, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Err:        err,
		Details:    []string{},
	}
}

// WithDetails agrega detalles al error
func (e *AppError) WithDetails(details ...string) *AppError {
	e.Details = append(e.Details, details...)
	return e
}

// Is permite comparar errores
func (e *AppError) Is(target error) bool {
	t, ok := target.(*AppError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// Errores predefinidos comunes

// NewNotFoundError crea un error de recurso no encontrado
func NewNotFoundError(resource string) *AppError {
	return New(
		CodeNotFound,
		fmt.Sprintf("%s not found", resource),
		http.StatusNotFound,
	)
}

// NewValidationError crea un error de validación
func NewValidationError(message string, details ...string) *AppError {
	err := New(
		CodeValidation,
		message,
		http.StatusBadRequest,
	)
	if len(details) > 0 {
		err.Details = details
	}
	return err
}

// NewConflictError crea un error de conflicto
func NewConflictError(message string) *AppError {
	return New(
		CodeConflict,
		message,
		http.StatusConflict,
	)
}

// NewInternalError crea un error interno
func NewInternalError(err error) *AppError {
	return Wrap(
		err,
		CodeInternal,
		"An internal error occurred",
		http.StatusInternalServerError,
	)
}

// NewBadRequestError crea un error de solicitud incorrecta
func NewBadRequestError(message string) *AppError {
	return New(
		CodeBadRequest,
		message,
		http.StatusBadRequest,
	)
}

// NewUnauthorizedError crea un error de no autorizado
func NewUnauthorizedError(message string) *AppError {
	return New(
		CodeUnauthorized,
		message,
		http.StatusUnauthorized,
	)
}

// NewForbiddenError crea un error de prohibido
func NewForbiddenError(message string) *AppError {
	return New(
		CodeForbidden,
		message,
		http.StatusForbidden,
	)
}

// Errores de dominio específicos para User

// NewUserNotFoundError crea un error de usuario no encontrado
func NewUserNotFoundError(identifier string) *AppError {
	return New(
		CodeUserNotFound,
		fmt.Sprintf("User not found: %s", identifier),
		http.StatusNotFound,
	)
}

// NewUserAlreadyExistsError crea un error de usuario ya existente
func NewUserAlreadyExistsError(email string) *AppError {
	return New(
		CodeUserAlreadyExists,
		fmt.Sprintf("User with email %s already exists", email),
		http.StatusConflict,
	)
}

// NewInvalidUserDataError crea un error de datos de usuario inválidos
func NewInvalidUserDataError(message string) *AppError {
	return New(
		CodeInvalidUserData,
		message,
		http.StatusBadRequest,
	)
}

// Errores de infraestructura

// NewDatabaseError crea un error de base de datos
func NewDatabaseError(err error) *AppError {
	return Wrap(
		err,
		CodeDatabaseError,
		"Database operation failed",
		http.StatusInternalServerError,
	)
}

// NewCacheError crea un error de cache
func NewCacheError(err error) *AppError {
	return Wrap(
		err,
		CodeCacheError,
		"Cache operation failed",
		http.StatusInternalServerError,
	)
}

// AsAppError convierte un error en AppError
func AsAppError(err error) *AppError {
	if err == nil {
		return nil
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	// Error no es un AppError, crear uno genérico
	return NewInternalError(err)
}
