package integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/domain"
	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/infrastructure/repository/postgres"
)

// setupTestDB crea una base de datos SQLite en memoria para testing
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	// Ejecutar migraciones
	err = db.AutoMigrate(&postgres.UserModel{})
	require.NoError(t, err)

	return db
}

func TestUserRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	err = repo.Create(ctx, user)
	assert.NoError(t, err)

	// Verificar que el usuario fue creado
	found, err := repo.FindByID(ctx, user.ID)
	assert.NoError(t, err)
	assert.Equal(t, user.Email, found.Email)
	assert.Equal(t, user.Name, found.Name)
	assert.Equal(t, user.Age, found.Age)
}

func TestUserRepository_FindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	err = repo.Create(ctx, user)
	require.NoError(t, err)

	// Test: encontrar usuario existente
	found, err := repo.FindByID(ctx, user.ID)
	assert.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, user.ID, found.ID)

	// Test: usuario no existente
	notFound, err := repo.FindByID(ctx, "nonexistent-id")
	assert.Error(t, err)
	assert.Nil(t, notFound)
}

func TestUserRepository_FindByEmail(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	err = repo.Create(ctx, user)
	require.NoError(t, err)

	// Test: encontrar usuario por email
	found, err := repo.FindByEmail(ctx, user.Email)
	assert.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, user.Email, found.Email)
}

func TestUserRepository_FindAll(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	// Crear múltiples usuarios
	users := []*domain.User{}
	for i := 0; i < 5; i++ {
		user, err := domain.NewUser("user"+string(rune(i))+"@example.com", "User "+string(rune(i)), 20+i)
		require.NoError(t, err)
		err = repo.Create(ctx, user)
		require.NoError(t, err)
		users = append(users, user)
	}

	// Test: paginación
	found, total, err := repo.FindAll(ctx, 1, 3)
	assert.NoError(t, err)
	assert.Len(t, found, 3)
	assert.Equal(t, int64(5), total)

	// Test: segunda página
	found, total, err = repo.FindAll(ctx, 2, 3)
	assert.NoError(t, err)
	assert.Len(t, found, 2)
	assert.Equal(t, int64(5), total)
}

func TestUserRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	err = repo.Create(ctx, user)
	require.NoError(t, err)

	// Actualizar usuario
	user.Name = "Jane Doe"
	user.Age = 30

	err = repo.Update(ctx, user)
	assert.NoError(t, err)

	// Verificar actualización
	updated, err := repo.FindByID(ctx, user.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Jane Doe", updated.Name)
	assert.Equal(t, 30, updated.Age)
}

func TestUserRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	err = repo.Create(ctx, user)
	require.NoError(t, err)

	// Eliminar usuario
	err = repo.Delete(ctx, user.ID)
	assert.NoError(t, err)

	// Verificar eliminación
	found, err := repo.FindByID(ctx, user.ID)
	assert.Error(t, err)
	assert.Nil(t, found)
}

func TestUserRepository_ExistsByEmail(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	// No existe antes de crear
	exists, err := repo.ExistsByEmail(ctx, user.Email)
	assert.NoError(t, err)
	assert.False(t, exists)

	// Crear usuario
	err = repo.Create(ctx, user)
	require.NoError(t, err)

	// Ahora existe
	exists, err = repo.ExistsByEmail(ctx, user.Email)
	assert.NoError(t, err)
	assert.True(t, exists)
}
