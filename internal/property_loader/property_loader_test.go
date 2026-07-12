package property_loader_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"example.com/app/internal/property_loader"
)

// MockDB is a mock implementation of the DB interface.
type MockDB struct {
	mock.Mock
}

func (m *MockDB) InsertProperty(ctx context.Context, key, value string) error {
	args := m.Called(ctx, key, value)
	return args.Error(0)
}

func (m *MockDB) GetProperty(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func TestLoadProperties(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		configContent  string
		mockDB         func(mock.Mock)
		expectedKey    string
		expectedValue  string
		expectedError  error
	}{
		{
			name: "Valid config with integer value",
			configContent: `
				key1 = 42
			`,
			mockDB: func(m mock.Mock) {
				m.On("InsertProperty", context.Background(), "key1", "42").Return(nil)
			},
			expectedKey:   "key1",
			expectedValue: "42",
		},
		{
			name: "Valid config with string value",
			configContent: `
				key2 = "hello"
			`,
			mockDB: func(m mock.Mock) {
				m.On("InsertProperty", context.Background(), "key2", "hello").Return(nil)
			},
			expectedKey:   "key2",
			expectedValue: "hello",
		},
		{
			name: "Invalid config with missing value",
			configContent: `
				key3 =
			`,
			mockDB: func(m mock.Mock) {
				m.On("InsertProperty", context.Background(), "key3", "").Return(nil)
			},
			expectedKey:   "key3",
			expectedValue: "",
		},
		{
			name: "DB insert error",
			configContent: `
				key4 = 100
			`,
			mockDB: func(m mock.Mock) {
				m.On("InsertProperty", context.Background(), "key4", "100").Return(fmt.Errorf("db error"))
			},
			expectedKey:   "key4",
			expectedValue: "100",
			expectedError: fmt.Errorf("db error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := new(MockDB)
			tt.mockDB(mockDB)

			db := property_loader.NewDB(mockDB)
			loader := property_loader.New(db)

			err := loader.LoadProperties(context.Background(), []byte(tt.configContent))
			if tt.expectedError != nil {
				assert.Equal(t, tt.expectedError, err)
			} else {
				require.NoError(t, err)
			}

			mockDB.AssertExpectations(t)
		})
	}
}
