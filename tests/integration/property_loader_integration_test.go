//go:build integration

package property_loader_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"example.com/app/internal/db"
	"example.com/app/internal/property_loader"
)

func TestPropertyLoaderIntegration(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	pgContainer, err := startPostgresContainer(ctx)
	require.NoError(t, err)
	defer pgContainer.Terminate(ctx)

	connStr, err := pgContainer.ConnectionString(context.Background(), "sslmode=disable")
	require.NoError(t, err)

	dbConn, err := db.New(connStr)
	require.NoError(t, err)
	defer dbConn.Close()

	loader := property_loader.New(dbConn)

	// Test storing a property
	err = loader.LoadProperties(ctx, []byte(`key1 = 42`))
	require.NoError(t, err)

	// Test retrieving the property
	value, err := dbConn.GetProperty(ctx, "key1")
	require.NoError(t, err)
	assert.Equal(t, "42", value)

	// Test storing a duplicate key (should overwrite)
	err = loader.LoadProperties(ctx, []byte(`key1 = 50`))
	require.NoError(t, err)

	// Test retrieving the updated property
	value, err = dbConn.GetProperty(ctx, "key1")
	require.NoError(t, err)
	assert.Equal(t, "50", value)

	// Test retrieving a non-existent key
	_, err = dbConn.GetProperty(ctx, "non_existent_key")
	assert.Error(t, err)
}

func startPostgresContainer(ctx context.Context) (testcontainers.Container, error) {
	req := testcontainers.ContainerRequest{
		Image:        "postgres:latest",
		Env:          []string{"POSTGRES_USER=test", "POSTGRES_PASSWORD=test", "POSTGRES_DB=test"},
		ExposedPorts: []string{"5432/tcp"},
		WaitingFor:   wait.ForLog("database system is ready to accept connections"),
	}

	return testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
}
