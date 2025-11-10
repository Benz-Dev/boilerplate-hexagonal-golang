package integration

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/config"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/application"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/dto/request"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/dto/response"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/http/handlers"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/http/middleware"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/repository/postgres"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/tests/mocks"
)

func setupTestApp(t *testing.T) (*fiber.App, *handlers.UserHandler) {
	// Setup database
	db := setupTestDB(t)

	// Setup dependencies
	repo := postgres.NewUserRepository(db)
	cache := new(mocks.MockCacheService) // Mock cache for tests
	validator := middleware.NewValidator()
	cfg := &config.Config{
		Cache: config.CacheConfig{
			DefaultTTL: 300,
			UserTTL:    600,
		},
	}

	// Create service and handler
	service := application.NewUserService(repo, cache, validator.GetValidator(), cfg)
	handler := handlers.NewUserHandler(service, validator)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(500).JSON(response.NewErrorResponse("ERROR", err.Error()))
		},
	})

	return app, handler
}

func TestUserHandler_Create(t *testing.T) {
	app, handler := setupTestApp(t)

	app.Post("/users", handler.Create)

	t.Run("successful creation", func(t *testing.T) {
		reqBody := request.CreateUserRequest{
			Email: "test@example.com",
			Name:  "John Doe",
			Age:   25,
		}

		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		req := httptest.NewRequest("POST", "/users", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)

		assert.Equal(t, fiber.StatusCreated, resp.StatusCode)

		var apiResp response.ApiResponse
		err = json.NewDecoder(resp.Body).Decode(&apiResp)
		require.NoError(t, err)

		assert.True(t, apiResp.Success)
		assert.NotNil(t, apiResp.Data)
	})

	t.Run("invalid request - missing email", func(t *testing.T) {
		reqBody := request.CreateUserRequest{
			Name: "John Doe",
			Age:  25,
		}

		body, err := json.Marshal(reqBody)
		require.NoError(t, err)

		req := httptest.NewRequest("POST", "/users", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)

		assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

		var apiResp response.ApiResponse
		err = json.NewDecoder(resp.Body).Decode(&apiResp)
		require.NoError(t, err)

		assert.False(t, apiResp.Success)
		assert.NotNil(t, apiResp.Error)
	})
}

func TestUserHandler_GetByID(t *testing.T) {
	app, handler := setupTestApp(t)

	app.Post("/users", handler.Create)
	app.Get("/users/:id", handler.GetByID)

	// Create a user first
	reqBody := request.CreateUserRequest{
		Email: "test@example.com",
		Name:  "John Doe",
		Age:   25,
	}

	body, _ := json.Marshal(reqBody)
	createReq := httptest.NewRequest("POST", "/users", bytes.NewReader(body))
	createReq.Header.Set("Content-Type", "application/json")

	createResp, _ := app.Test(createReq)
	var createApiResp response.ApiResponse
	json.NewDecoder(createResp.Body).Decode(&createApiResp)

	userData := createApiResp.Data.(map[string]interface{})
	userID := userData["id"].(string)

	t.Run("get existing user", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/users/"+userID, nil)

		resp, err := app.Test(req)
		require.NoError(t, err)

		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		var apiResp response.ApiResponse
		err = json.NewDecoder(resp.Body).Decode(&apiResp)
		require.NoError(t, err)

		assert.True(t, apiResp.Success)
		assert.NotNil(t, apiResp.Data)
	})

	t.Run("get non-existent user", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/users/nonexistent-id", nil)

		resp, err := app.Test(req)
		require.NoError(t, err)

		assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
	})
}
