//go:build integration

package integration_test

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourusername/app/internal/models"
	"github.com/yourusername/app/internal/repository"
)

func TestUserRepository_GetUserByID(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("postgres", "user=postgres dbname=testdb sslmode=disable")
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewUserRepository(db)

	ctx := context.Background()
	userID := "user_123"

	// Insert a test user
	_, err = db.ExecContext(ctx, "INSERT INTO users (id, name, email) VALUES ($1, $2, $3)", userID, "Alice", "alice@example.com")
	require.NoError(t, err)

	// Test getting the user
	user, err := repo.GetUserByID(ctx, userID)
	assert.NoError(t, err)
	assert.Equal(t, userID, user.ID)
	assert.Equal(t, "Alice", user.Name)
	assert.Equal(t, "alice@example.com", user.Email)
}

func TestUserRepository_CreateUser(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("postgres", "user=postgres dbname=testdb sslmode=disable")
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewUserRepository(db)

	ctx := context.Background()
	user := &models.User{
		ID:    "user_456",
		Name:  "Bob",
		Email: "bob@example.com",
	}

	// Test creating the user
	err = repo.CreateUser(ctx, user)
	assert.NoError(t, err)

	// Verify the user was created
	var count int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE id = $1", user.ID).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}
