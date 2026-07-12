package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type UserService struct {
	mock.Mock
}

func (m *UserService) GetUsersByRegion(region string) ([]User, error) {
	args := m.Called(region)
	return args.Get(0).([]User), args.Error(1)
}

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Region string `json:"region"`
}

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.GET("/api/v1/users", func(c *gin.Context) {
		region := c.Query("region")
		userService := &UserService{}
		users, err := userService.GetUsersByRegion(region)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
			return
		}
		c.JSON(http.StatusOK, users)
	})
	return r
}

func TestGetUsersByRegion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		queryParam string
		mockResult []User
		expected   int
	}{
		{
			name:       "Valid region returns users",
			queryParam: "US",
			mockResult: []User{{ID: 1, Name: "Alice", Email: "alice@example.com", Region: "US"}},
			expected:   http.StatusOK,
		},
		{
			name:       "No matching region returns empty list",
			queryParam: "CA",
			mockResult: []User{},
			expected:   http.StatusOK,
		},
		{
			name:       "Invalid region format",
			queryParam: "123", // assuming regions are not numeric
			mockResult: []User{{ID: 1, Name: "Alice", Email: "alice@example.com", Region: "US"}},
			expected:   http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userService := new(UserService)
			userService.On("GetUsersByRegion", tt.queryParam).Return(tt.mockResult, nil)

			r := SetupRouter()
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/api/v1/users?region="+tt.queryParam, nil)
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expected, w.Code)
			if w.Code == http.StatusOK {
				var users []User
				err := json.Unmarshal(w.Body.Bytes(), &users)
				assert.NoError(t, err)
				assert.Equal(t, len(tt.mockResult), len(users))
			}
		})
	}
}
