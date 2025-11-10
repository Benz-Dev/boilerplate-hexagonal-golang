package middleware

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/dto/response"
	pkgErrors "github.com/Benz-Dev/boilerplate-hexagonal-golang/pkg/errors"
)

// Validator contiene el validador global
type Validator struct {
	validator *validator.Validate
}

// NewValidator crea una nueva instancia de Validator
func NewValidator() *Validator {
	v := validator.New()

	// Registrar validadores personalizados aquí
	// v.RegisterValidation("customTag", customValidatorFunc)

	return &Validator{
		validator: v,
	}
}

// GetValidator retorna la instancia del validador
func (v *Validator) GetValidator() *validator.Validate {
	return v.validator
}

// ValidateStruct valida una estructura
func (v *Validator) ValidateStruct(data interface{}) error {
	if err := v.validator.Struct(data); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			details := make([]string, 0, len(validationErrors))
			for _, fieldError := range validationErrors {
				details = append(details, formatValidationError(fieldError))
			}
			return pkgErrors.NewValidationError("Validation failed", details...)
		}
		return pkgErrors.NewValidationError(err.Error())
	}
	return nil
}

// formatValidationError formatea un error de validación a un mensaje legible
func formatValidationError(fieldError validator.FieldError) string {
	field := fieldError.Field()
	tag := fieldError.Tag()

	switch tag {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email address"
	case "min":
		return field + " must be at least " + fieldError.Param() + " characters long"
	case "max":
		return field + " must not exceed " + fieldError.Param() + " characters"
	case "gte":
		return field + " must be greater than or equal to " + fieldError.Param()
	case "lte":
		return field + " must be less than or equal to " + fieldError.Param()
	case "len":
		return field + " must be exactly " + fieldError.Param() + " characters long"
	case "alpha":
		return field + " must contain only alphabetic characters"
	case "alphanum":
		return field + " must contain only alphanumeric characters"
	case "numeric":
		return field + " must be a valid numeric value"
	case "url":
		return field + " must be a valid URL"
	case "uuid":
		return field + " must be a valid UUID"
	default:
		return field + " failed validation on tag: " + tag
	}
}

// ValidateRequest es un middleware que valida el body de la request
func ValidateRequest(validator *Validator, target interface{}) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Parsear el body
		if err := c.BodyParser(target); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(
				response.NewErrorResponse(
					string(pkgErrors.CodeBadRequest),
					"Invalid request body: "+err.Error(),
				),
			)
		}

		// Validar
		if err := validator.ValidateStruct(target); err != nil {
			appErr := pkgErrors.AsAppError(err)
			return c.Status(appErr.StatusCode).JSON(
				response.NewErrorResponse(
					string(appErr.Code),
					appErr.Message,
					appErr.Details...,
				),
			)
		}

		return c.Next()
	}
}
