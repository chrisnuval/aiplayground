# Add integration tests for database city column

## Investigation: Add integration tests for database city column

### Problem Analysis
The existing code does not have any integration tests specifically targeting the `city` column in the database. To ensure that the `city` column behaves as expected during data insertion, retrieval, and update operations, we need to add comprehensive integration tests.

### Approach
1. **Setup Testcontainers for PostgreSQL**: Use `testcontainers-go` to spin up a real PostgreSQL container.
2. **Create Integration Test File**: Place the integration test in the `tests/integration/` directory with the build tag `//go:build integration`.
3. **Define Helper Functions**: Create helper functions to setup the database schema and insert test data.
4. **Write Test Cases**:
   - Insert a new user with a city column value.
   - Retrieve the inserted user to verify the city column value.
   - Update the user's city column value and retrieve again to confirm the update.

### Files Changed
- `tests/integration/user_test.go`
- `internal/repo/postgres/migrations/0002_add_city_column.sql`

## Output Format

```go
// tests/integration/user_test.go
package integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"example.com/app/internal/domain"
	"example.com/app/internal/repo/postgres"
)

//go:build integration

func TestUserRepository(t *testing.T) {
	ctx := context.Background()

	// Start a PostgreSQL container
	req := testcontainers.ContainerRequest{
		Image:        "postgres:13",
		Env:          []string{"POSTGRES_USER=postgres", "POSTGRES_PASSWORD=password", "POSTGRES_DB=testdb"},
		ExposedPorts: []string{"5432/tcp"},
		WaitingFor:   wait.ForLog("database system is ready to accept connections"),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer container.Terminate(ctx)

	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}

	dsn := fmt.Sprintf("postgres://postgres:password@localhost:%s/testdb?sslmode=disable", port.Port())

	// Initialize the PostgreSQL repository
	repo := postgres.NewRepository(dsn)

	// Apply migrations
	if err := repo.Migrate(); err != nil {
		t.Fatal(err)
	}

	// Insert a user with city column value
	user := &domain.User{
		Name: "John Doe",
		Email: "john.doe@example.com",
		City:  "New York",
	}
	err = repo.Insert(ctx, user)
	if err != nil {
		t.Fatal(err)
	}

	// Retrieve the inserted user to verify city column value
	retrievedUser, err := repo.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "New York", retrievedUser.City)

	// Update the user's city column value and retrieve again to confirm update
	retrievedUser.City = "Los Angeles"
	err = repo.Update(ctx, retrievedUser)
	if err != nil {
		t.Fatal(err)
	}

	updatedUser, err := repo.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "Los Angeles", updatedUser.City)
}
```

```sql
-- internal/repo/postgres/migrations/0002_add_city_column.sql
ALTER TABLE users ADD COLUMN city VARCHAR(255);
```