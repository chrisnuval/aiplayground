# Add 'region' column to database schema

# Investigation: Add 'region' column to database schema

## Problem Analysis
The requirement is to add a new column named `region` to the existing `users` table in our database. This column will store string values representing the geographical region of each user. The change is necessary to support regional-specific features and analytics.

## Approach
1. **Database Migration**: Create a new migration file to alter the `users` table and add the `region` column.
2. **Backend Changes**:
   - Update the database schema model to include the new `region` field.
   - Modify data handling logic (e.g., creation, update) to accommodate the new field.
3. **Frontend Changes** (if applicable):
   - Update user input forms to include a region selection or input field.
   - Ensure frontend validation and error handling for the new field.

### Alternatives Considered
- **No Migration**: Not feasible as it would break data integrity and consistency.
- **Partial Implementation**: Only updating the backend without migrating the database could lead to runtime errors when trying to access the `region` column.
- **Manual Database Changes**: Risky as it bypasses version control and can lead to inconsistencies between development, staging, and production environments.

## Files Changed
1. `migrations/0004_add_region_column.sql`
2. `internal/domain/user.go`
3. `internal/repo/user_repo.go`
4. `internal/service/user_service.go`

---

## Migration File

```sql
// migrations/0004_add_region_column.sql
ALTER TABLE users ADD COLUMN region VARCHAR(50) NOT NULL DEFAULT '';
```

---

## Database Schema Model

```go
// internal/domain/user.go
package domain

type User struct {
	ID        string `db:"id"`
	Name      string `db:"name"`
	Email     string `db:"email"`
	Region    string `db:"region"` // New field for region
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// Additional utility functions or methods can be added here if needed.
```

---

## Repository Layer

```go
// internal/repo/user_repo.go
package repo

import (
	"context"
	"database/sql"

	"example.com/app/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser inserts a new user into the database.
func (r *UserRepository) CreateUser(ctx context.Context, user domain.User) (*domain.User, error) {
	const query = `
		INSERT INTO users (name, email, region)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	var newUser domain.User
	err := r.db.QueryRowContext(ctx, query, user.Name, user.Email, user.Region).
		Scan(&newUser.ID, &newUser.CreatedAt, &newUser.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	newUser.Name = user.Name
	newUser.Email = user.Email
	newUser.Region = user.Region

	return &newUser, nil
}

// UpdateUser updates an existing user's details in the database.
func (r *UserRepository) UpdateUser(ctx context.Context, user domain.User) (*domain.User, error) {
	const query = `
		UPDATE users
		SET name = $1, email = $2, region = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING created_at, updated_at
	`

	var updatedUser domain.User
	err := r.db.QueryRowContext(ctx, query, user.Name, user.Email, user.Region, user.ID).
		Scan(&updatedUser.CreatedAt, &updatedUser.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("updating user: %w", err)
	}

	updatedUser.ID = user.ID
	updatedUser.Name = user.Name
	updatedUser.Email = user.Email
	updatedUser.Region = user.Region

	return &updatedUser, nil
}

// Other repository methods (e.g., GetUser, DeleteUser) remain unchanged.
```

---

## Service Layer

```go
// internal/service/user_service.go
package service

import (
	"context"
	"fmt"

	"example.com/app/internal/domain"
	"example.com/app/internal/repo"
)

type UserService struct {
	repo *repo.UserRepository
}

func NewUserService(repo *repo.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CreateUser creates a new user with the provided input.
func (s *UserService) CreateUser(ctx context.Context, input domain.UserInput) (*domain.User, error) {
	if err := s.validate(input); err != nil {
		return nil, fmt.Errorf("validating user input: %w", err)
	}

	user := &domain.User{
		Name:   input.Name,
		Email:  input.Email,
		Region: input.Region, // Assign the new field
	}

	newUser, err := s.repo.CreateUser(ctx, *user)
	if err != nil {
		return nil, fmt.Errorf("creating user in repository: %w", err)
	}

	return newUser, nil
}

// UpdateUser updates an existing user with the provided input.
func (s *UserService) UpdateUser(ctx context.Context, id string, input domain.UserInput) (*domain.User, error) {
	if err := s.validate(input); err != nil {
		return nil, fmt.Errorf("validating user input: %w", err)
	}

	user := &domain.User{
		ID:     id,
		Name:   input.Name,
		Email:  input.Email,
		Region: input.Region, // Assign the new field
	}

	updatedUser, err := s.repo.UpdateUser(ctx, *user)
	if err != nil {
		return nil, fmt.Errorf("updating user in repository: %w", err)
	}

	return updatedUser, nil
}

// validate checks if the provided UserInput is valid.
func (s *UserService) validate(input domain.UserInput) error {
	// Example validation logic
	if input.Name == "" {
		return domain.ErrValidation{Field: "name", Message: "cannot be empty"}
	}
	if input.Email == "" || !isValidEmail(input.Email) {
		return domain.ErrValidation{Field: "email", Message: "must be a valid email address"}
	}
	if input.Region == "" {
		return domain.ErrValidation{Field: "region", Message: "cannot be empty"}
	}

	return nil
}

// isValidEmail is a simple utility function to validate email addresses.
func isValidEmail(email string) bool {
	// Implement your email validation logic here
	// For example, using a regex or an external library
	return true // Placeholder
}
```

---

## Additional Considerations

1. **Database Indexing**: Depending on the expected usage and query patterns, consider adding an index on the `region` column to improve query performance.
2. **Data Migration**: If there is existing data in the database that needs to be migrated (e.g., assigning a default region), ensure this is done as part of the migration script or separately before applying the schema changes.
3. **Testing**: Write unit and integration tests for the new `region` field, ensuring it behaves correctly across different scenarios (e.g., valid/invalid input, database constraints).

By following this approach, we can confidently add the `region` column to our database schema while maintaining data integrity and application consistency.