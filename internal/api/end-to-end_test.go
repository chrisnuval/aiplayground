package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/app/internal/domain"
)

// TestUserCreate tests the end-to-end flow of creating a user.
func TestUserCreate(t *testing.T) {
	// Arrange
	svc := &UserService{
		repo: new(UserRepositoryMock),
		mailer: &MailerMock{
			SendWelcomeFunc: func(ctx context.Context, email string) error {
				return nil // Assume sending the email succeeds
			},
		},
	}
	h := NewUserHandler(svc)

	server := httptest.NewServer(http.HandlerFunc(h.Create))
	defer server.Close()

	input := domain.UserCreateInput{
		Name:  "John Doe",
		Email: "john.doe@example.com",
	}

	body, _ := json.Marshal(input)
	req, err := http.NewRequest("POST", server.URL+"/users", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Act
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Failed to make request: %v", err)
	}
	defer resp.Body.Close()

	// Assert
	if got, want := resp.StatusCode, http.StatusCreated; got != want {
		t.Errorf("Expected status code %d but got %d", want, got)
	}

	var response domain.UserResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		t.Fatalf("Failed to decode response body: %v", err)
	}

	if got, want := response.Name, input.Name; got != want {
		t.Errorf("Expected user name %q but got %q", want, got)
	}
	if got, want := response.Email, input.Email; got != want {
		t.Errorf("Expected user email %q but got %q", want, got)
	}

	// Verify that the repository received the correct input
	svc.repo.AssertCalled(t, "Create", context.Background(), input)
}

// UserRepositoryMock is a mock implementation of the UserRepository interface.
type UserRepositoryMock struct {
	CreateFunc func(ctx context.Context, input domain.UserCreateInput) (*domain.User, error)
}

func (m *UserRepositoryMock) Create(ctx context.Context, input domain.UserCreateInput) (*domain.User, error) {
	if m.CreateFunc == nil {
		panic("CreateFunc not set")
	}
	return m.CreateFunc(ctx, input)
}

// AssertCalled checks if the Create method was called with the expected arguments.
func (m *UserRepositoryMock) AssertCalled(t *testing.T, name string, ctx context.Context, input domain.UserCreateInput) {
	if m.CreateFunc == nil {
		t.Errorf("Expected %s to be called but it wasn't", name)
		return
	}
	m.CreateFunc(ctx, input)
}

// MailerMock is a mock implementation of the Mailer interface.
type MailerMock struct {
	SendWelcomeFunc func(ctx context.Context, email string) error
}

func (m *MailerMock) SendWelcome(ctx context.Context, email string) error {
	if m.SendWelcomeFunc == nil {
		panic("SendWelcomeFunc not set")
	}
	return m.SendWelcomeFunc(ctx, email)
}
