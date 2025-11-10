package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/application"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/dto/request"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/dto/response"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/http/middleware"
	pkgErrors "github.com/Benz-Dev/boilerplate-hexagonal-golang/pkg/errors"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/pkg/utils"
)

// UserHandler maneja las requests HTTP relacionadas con usuarios
type UserHandler struct {
	service   *application.UserService
	validator *middleware.Validator
}

// NewUserHandler crea una nueva instancia de UserHandler
func NewUserHandler(service *application.UserService, validator *middleware.Validator) *UserHandler {
	return &UserHandler{
		service:   service,
		validator: validator,
	}
}

// Create maneja POST /api/v1/users
func (h *UserHandler) Create(c *fiber.Ctx) error {
	var req request.CreateUserRequest

	// Parsear body
	if err := c.BodyParser(&req); err != nil {
		return pkgErrors.NewBadRequestError("Invalid request body: " + err.Error())
	}

	// Validar request
	if err := h.validator.ValidateStruct(&req); err != nil {
		return err
	}

	// Convertir a dominio
	user, err := req.ToDomain()
	if err != nil {
		return pkgErrors.NewInvalidUserDataError(err.Error())
	}

	// Crear usuario
	createdUser, err := h.service.Create(c.Context(), user)
	if err != nil {
		return err
	}

	// Convertir a response DTO
	userResponse := response.FromDomain(createdUser)

	return c.Status(fiber.StatusCreated).JSON(
		response.NewSuccessResponse(userResponse),
	)
}

// GetByID maneja GET /api/v1/users/:id
func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return pkgErrors.NewBadRequestError("User ID is required")
	}

	// Obtener usuario (con cache)
	user, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return err
	}

	// Convertir a response DTO
	userResponse := response.FromDomain(user)

	return c.JSON(response.NewSuccessResponse(userResponse))
}

// List maneja GET /api/v1/users
func (h *UserHandler) List(c *fiber.Ctx) error {
	// Obtener parámetros de paginación
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "10"))

	// Crear parámetros de paginación
	pagination := utils.NewPaginationParams(page, perPage)

	// Obtener usuarios
	users, total, err := h.service.List(c.Context(), pagination.Page, pagination.PerPage)
	if err != nil {
		return err
	}

	// Convertir a response DTOs
	userResponses := response.FromDomainList(users)

	// Crear metadata de paginación
	meta := response.NewMeta(pagination.Page, pagination.PerPage, total)

	return c.JSON(response.NewSuccessResponseWithMeta(userResponses, meta))
}

// Update maneja PUT /api/v1/users/:id
func (h *UserHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return pkgErrors.NewBadRequestError("User ID is required")
	}

	var req request.UpdateUserRequest

	// Parsear body
	if err := c.BodyParser(&req); err != nil {
		return pkgErrors.NewBadRequestError("Invalid request body: " + err.Error())
	}

	// Validar request
	if err := h.validator.ValidateStruct(&req); err != nil {
		return err
	}

	// Verificar que hay campos para actualizar
	if !req.HasUpdates() {
		return pkgErrors.NewBadRequestError("No fields to update")
	}

	// Actualizar usuario
	updatedUser, err := h.service.Update(c.Context(), id, req.Name, req.Age)
	if err != nil {
		return err
	}

	// Convertir a response DTO
	userResponse := response.FromDomain(updatedUser)

	return c.JSON(response.NewSuccessResponse(userResponse))
}

// Delete maneja DELETE /api/v1/users/:id
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return pkgErrors.NewBadRequestError("User ID is required")
	}

	// Eliminar usuario
	if err := h.service.Delete(c.Context(), id); err != nil {
		return err
	}

	return c.JSON(response.NewSuccessResponse(fiber.Map{
		"message": "User deleted successfully",
	}))
}

// Activate maneja PATCH /api/v1/users/:id/activate
func (h *UserHandler) Activate(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return pkgErrors.NewBadRequestError("User ID is required")
	}

	user, err := h.service.Activate(c.Context(), id)
	if err != nil {
		return err
	}

	userResponse := response.FromDomain(user)

	return c.JSON(response.NewSuccessResponse(userResponse))
}

// Deactivate maneja PATCH /api/v1/users/:id/deactivate
func (h *UserHandler) Deactivate(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return pkgErrors.NewBadRequestError("User ID is required")
	}

	user, err := h.service.Deactivate(c.Context(), id)
	if err != nil {
		return err
	}

	userResponse := response.FromDomain(user)

	return c.JSON(response.NewSuccessResponse(userResponse))
}

// Block maneja PATCH /api/v1/users/:id/block
func (h *UserHandler) Block(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return pkgErrors.NewBadRequestError("User ID is required")
	}

	user, err := h.service.Block(c.Context(), id)
	if err != nil {
		return err
	}

	userResponse := response.FromDomain(user)

	return c.JSON(response.NewSuccessResponse(userResponse))
}
