package unit

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/config"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/application"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/domain"
	pkgErrors "github.com/Benz-Dev/boilerplate-hexagonal-golang/pkg/errors"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/tests/mocks"
)

func setupUserService() (*application.UserService, *mocks.MockUserRepository, *mocks.MockCacheService) {
	mockRepo := new(mocks.MockUserRepository)
	mockCache := new(mocks.MockCacheService)
	validate := validator.New()
	cfg := &config.Config{
		Cache: config.CacheConfig{
			DefaultTTL: 5 * time.Minute,
			UserTTL:    10 * time.Minute,
		},
	}

	service := application.NewUserService(mockRepo, mockCache, validate, cfg)
	return service, mockRepo, mockCache
}

func TestUserService_Create(t *testing.T) {
	service, mockRepo, mockCache := setupUserService()
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	t.Run("successful creation", func(t *testing.T) {
		mockRepo.On("ExistsByEmail", ctx, user.Email).Return(false, nil).Once()
		mockRepo.On("Create", ctx, user).Return(nil).Once()
		mockCache.On("Set", ctx, mock.Anything, user, mock.Anything).Return(nil).Once()

		result, err := service.Create(ctx, user)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, user.Email, result.Email)
		mockRepo.AssertExpectations(t)
		mockCache.AssertExpectations(t)
	})

	t.Run("user already exists", func(t *testing.T) {
		mockRepo.On("ExistsByEmail", ctx, user.Email).Return(true, nil).Once()

		result, err := service.Create(ctx, user)

		assert.Error(t, err)
		assert.Nil(t, result)
		var appErr *pkgErrors.AppError
		assert.True(t, errors.As(err, &appErr))
		assert.Equal(t, pkgErrors.CodeUserAlreadyExists, appErr.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		mockRepo.On("ExistsByEmail", ctx, user.Email).Return(false, nil).Once()
		mockRepo.On("Create", ctx, user).Return(errors.New("db error")).Once()

		result, err := service.Create(ctx, user)

		assert.Error(t, err)
		assert.Nil(t, result)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_GetByID(t *testing.T) {
	service, mockRepo, mockCache := setupUserService()
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	t.Run("cache hit", func(t *testing.T) {
		mockCache.On("Get", ctx, mock.Anything, mock.Anything).Return(nil).Once()

		result, err := service.GetByID(ctx, user.ID)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		mockCache.AssertExpectations(t)
		mockRepo.AssertNotCalled(t, "FindByID")
	})

	t.Run("cache miss, database hit", func(t *testing.T) {
		mockCache.On("Get", ctx, mock.Anything, mock.Anything).Return(errors.New("cache miss")).Once()
		mockRepo.On("FindByID", ctx, user.ID).Return(user, nil).Once()
		mockCache.On("Set", ctx, mock.Anything, user, mock.Anything).Return(nil).Once()

		result, err := service.GetByID(ctx, user.ID)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, user.ID, result.ID)
		mockCache.AssertExpectations(t)
		mockRepo.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		mockCache.On("Get", ctx, mock.Anything, mock.Anything).Return(errors.New("cache miss")).Once()
		mockRepo.On("FindByID", ctx, "nonexistent").Return(nil, pkgErrors.NewUserNotFoundError("nonexistent")).Once()

		result, err := service.GetByID(ctx, "nonexistent")

		assert.Error(t, err)
		assert.Nil(t, result)
		var appErr *pkgErrors.AppError
		assert.True(t, errors.As(err, &appErr))
		assert.Equal(t, pkgErrors.CodeUserNotFound, appErr.Code)
		mockCache.AssertExpectations(t)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_Update(t *testing.T) {
	service, mockRepo, mockCache := setupUserService()
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	t.Run("successful update", func(t *testing.T) {
		mockRepo.On("FindByID", ctx, user.ID).Return(user, nil).Once()
		mockRepo.On("Update", ctx, mock.Anything).Return(nil).Once()
		mockCache.On("Delete", ctx, mock.Anything).Return(nil).Once()
		mockCache.On("Invalidate", ctx, "users:list:*").Return(nil).Once()

		result, err := service.Update(ctx, user.ID, "Jane Doe", 30)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "Jane Doe", result.Name)
		assert.Equal(t, 30, result.Age)
		mockRepo.AssertExpectations(t)
		mockCache.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		mockRepo.On("FindByID", ctx, "nonexistent").Return(nil, pkgErrors.NewUserNotFoundError("nonexistent")).Once()

		result, err := service.Update(ctx, "nonexistent", "Jane Doe", 30)

		assert.Error(t, err)
		assert.Nil(t, result)
		mockRepo.AssertExpectations(t)
	})

	t.Run("cannot update blocked user", func(t *testing.T) {
		blockedUser, _ := domain.NewUser("blocked@example.com", "Blocked User", 25)
		blockedUser.Block()

		mockRepo.On("FindByID", ctx, blockedUser.ID).Return(blockedUser, nil).Once()

		result, err := service.Update(ctx, blockedUser.ID, "New Name", 30)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "blocked")
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_Delete(t *testing.T) {
	service, mockRepo, mockCache := setupUserService()
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	t.Run("successful deletion", func(t *testing.T) {
		mockRepo.On("FindByID", ctx, user.ID).Return(user, nil).Once()
		mockRepo.On("Delete", ctx, user.ID).Return(nil).Once()
		mockCache.On("Delete", ctx, mock.Anything).Return(nil).Once()
		mockCache.On("Invalidate", ctx, "users:list:*").Return(nil).Once()

		err := service.Delete(ctx, user.ID)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
		mockCache.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		mockRepo.On("FindByID", ctx, "nonexistent").Return(nil, pkgErrors.NewUserNotFoundError("nonexistent")).Once()

		err := service.Delete(ctx, "nonexistent")

		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestUserService_List(t *testing.T) {
	service, mockRepo, mockCache := setupUserService()
	ctx := context.Background()

	users := []*domain.User{
		{ID: "1", Email: "user1@example.com", Name: "User 1", Age: 25},
		{ID: "2", Email: "user2@example.com", Name: "User 2", Age: 30},
	}

	t.Run("cache miss, database hit", func(t *testing.T) {
		mockCache.On("Get", ctx, mock.Anything, mock.Anything).Return(errors.New("cache miss")).Once()
		mockRepo.On("FindAll", ctx, 1, 10).Return(users, int64(2), nil).Once()
		mockCache.On("Set", ctx, mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()

		result, total, err := service.List(ctx, 1, 10)

		assert.NoError(t, err)
		assert.Len(t, result, 2)
		assert.Equal(t, int64(2), total)
		mockCache.AssertExpectations(t)
		mockRepo.AssertExpectations(t)
	})
}
