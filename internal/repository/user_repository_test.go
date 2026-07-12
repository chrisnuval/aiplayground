package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockDB struct {
	mock.Mock
}

func (m *MockDB) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	args = append([]interface{}{ctx, query}, args...)
	return m.Called(args...).Get(0).(*sql.Row)
}

func (m *MockDB) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	args = append([]interface{}{ctx, query}, args...)
	return m.Called(args...).Get(0).(sql.Result), m.Called(args...).Error(1)
}

func TestUserRepository_GetUserByID(t *testing.T) {
	db := new(MockDB)
	repo := NewUserRepository(db.(*sql.DB))

	ctx := context.Background()
	userID := "user_123"

	tests := []struct {
		name          string
		query         string
		args          []interface{}
		rows          *sql.Row
		expectedError error
	}{
		{
			name:  "User Found",
			query: "SELECT id, name, email FROM users WHERE id = $1",
			args:  []interface{}{userID},
			rows: sqlmock.NewRows([]string{"id", "name", "email"}).AddRow("user_123", "Alice", "alice@example.com"),
		},
		{
			name:          "User Not Found",
			query:         "SELECT id, name, email FROM users WHERE id = $1",
			args:          []interface{}{userID},
			rows:          sqlmock.NewRow(),
			expectedError: sql.ErrNoRows,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.On("QueryRowContext", ctx, tt.query, tt.args...).Return(tt.rows)
			user, err := repo.GetUserByID(ctx, userID)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "user_123", user.ID)
				assert.Equal(t, "Alice", user.Name)
				assert.Equal(t, "alice@example.com", user.Email)
			}
			db.AssertExpectations(t)
		})
	}
}

func TestUserRepository_CreateUser(t *testing.T) {
	db := new(MockDB)
	repo := NewUserRepository(db.(*sql.DB))

	ctx := context.Background()
	user := &models.User{
		ID:    "user_123",
		Name:  "Alice",
		Email: "alice@example.com",
	}

	tests := []struct {
		name          string
		query         string
		args          []interface{}
		expectedError error
	}{
		{
			name:  "User Created Successfully",
			query: "INSERT INTO users (id, name, email) VALUES ($1, $2, $3)",
			args:  []interface{}{user.ID, user.Name, user.Email},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.On("ExecContext", ctx, tt.query, tt.args...).Return(sqlmock.NewResult(1, 1), nil)
			err := repo.CreateUser(ctx, user)

			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
			}
			db.AssertExpectations(t)
		})
	}
}
