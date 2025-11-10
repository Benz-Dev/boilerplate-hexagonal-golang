package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Benz-Dev/boilerplate-hexagonal-golang/internal/domain"
)

func TestNewUser(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		userName  string
		age       int
		wantError bool
		errorMsg  string
	}{
		{
			name:      "valid user",
			email:     "test@example.com",
			userName:  "John Doe",
			age:       25,
			wantError: false,
		},
		{
			name:      "empty email",
			email:     "",
			userName:  "John Doe",
			age:       25,
			wantError: true,
			errorMsg:  "email is required",
		},
		{
			name:      "invalid email format",
			email:     "invalid-email",
			userName:  "John Doe",
			age:       25,
			wantError: true,
			errorMsg:  "invalid email format",
		},
		{
			name:      "empty name",
			email:     "test@example.com",
			userName:  "",
			age:       25,
			wantError: true,
			errorMsg:  "name is required",
		},
		{
			name:      "name too short",
			email:     "test@example.com",
			userName:  "Jo",
			age:       25,
			wantError: true,
			errorMsg:  "name must be at least 3 characters long",
		},
		{
			name:      "age under 18",
			email:     "test@example.com",
			userName:  "John Doe",
			age:       17,
			wantError: true,
			errorMsg:  "user must be at least 18 years old",
		},
		{
			name:      "age over 120",
			email:     "test@example.com",
			userName:  "John Doe",
			age:       121,
			wantError: true,
			errorMsg:  "invalid age",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := domain.NewUser(tt.email, tt.userName, tt.age)

			if tt.wantError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, user)
			} else {
				require.NoError(t, err)
				require.NotNil(t, user)
				assert.NotEmpty(t, user.ID)
				assert.Equal(t, tt.email, user.Email)
				assert.Equal(t, tt.userName, user.Name)
				assert.Equal(t, tt.age, user.Age)
				assert.Equal(t, domain.UserStatusActive, user.Status)
				assert.False(t, user.CreatedAt.IsZero())
				assert.False(t, user.UpdatedAt.IsZero())
			}
		})
	}
}

func TestUser_Update(t *testing.T) {
	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	tests := []struct {
		name      string
		newName   string
		newAge    int
		wantError bool
	}{
		{
			name:      "valid update",
			newName:   "Jane Doe",
			newAge:    30,
			wantError: false,
		},
		{
			name:      "update only name",
			newName:   "Jane Smith",
			newAge:    0,
			wantError: false,
		},
		{
			name:      "invalid age",
			newName:   "John Doe",
			newAge:    17,
			wantError: true,
		},
		{
			name:      "name too short",
			newName:   "Jo",
			newAge:    25,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clonar el usuario para cada test
			testUser := *user

			err := testUser.Update(tt.newName, tt.newAge)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.newName != "" {
					assert.Equal(t, tt.newName, testUser.Name)
				}
				if tt.newAge > 0 {
					assert.Equal(t, tt.newAge, testUser.Age)
				}
			}
		})
	}
}

func TestUser_StatusMethods(t *testing.T) {
	user, err := domain.NewUser("test@example.com", "John Doe", 25)
	require.NoError(t, err)

	// Test initial status
	assert.True(t, user.IsActive())
	assert.False(t, user.IsBlocked())
	assert.True(t, user.CanBeModified())

	// Test deactivate
	user.Deactivate()
	assert.Equal(t, domain.UserStatusInactive, user.Status)
	assert.False(t, user.IsActive())
	assert.True(t, user.CanBeModified())

	// Test activate
	user.Activate()
	assert.Equal(t, domain.UserStatusActive, user.Status)
	assert.True(t, user.IsActive())

	// Test block
	user.Block()
	assert.Equal(t, domain.UserStatusBlocked, user.Status)
	assert.True(t, user.IsBlocked())
	assert.False(t, user.CanBeModified())
}

func TestUserStatus_IsValid(t *testing.T) {
	tests := []struct {
		status domain.UserStatus
		valid  bool
	}{
		{domain.UserStatusActive, true},
		{domain.UserStatusInactive, true},
		{domain.UserStatusBlocked, true},
		{domain.UserStatus("invalid"), false},
		{domain.UserStatus(""), false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.status.IsValid())
		})
	}
}
