# Update API to support querying properties by city

## Self-Documentation

### Investigation: Update API to support querying properties by city

#### Problem Analysis
The current API implementation does not support querying properties by city. To address this, we need to:
1. Add a new route in the router for handling queries by city.
2. Implement a corresponding handler function in the service layer that will filter properties based on the provided city.
3. Update the repository layer to support filtering properties by city.

#### Approach
1. **Router Update**:
   - Add a new route `/properties?city=<cityName>` to the router.
   
2. **Service Layer Implementation**:
   - Implement a `GetPropertiesByCity` method in the `PropertyService`.
   - This method will call the repository layer to fetch properties filtered by city.

3. **Repository Layer Implementation**:
   - Implement a `FilterPropertiesByCity` method in the `PropertyRepository`.
   - This method will query the database for properties matching the provided city.

4. **Database Schema**:
   - Ensure that the `properties` table has a `city` column.
   - Update the migration scripts to add this column if it doesn't exist.

#### Files Changed
- `internal/api/router.go`
- `internal/domain/property.go`
- `internal/service/property.go`
- `internal/repo/property.go`
- `internal/migrations/20230415000000_create_properties_table.up.sql`

## Code Changes

### 1. Update the Router

```go
// internal/api/router.go
package api

import (
	"example.com/app/internal/handler"
	"github.com/go-chi/chi/v5"
)

func SetupRouter(handler *handler.Handler) *chi.Mux {
	r := chi.NewRouter()

	// Existing routes...
	r.Get("/properties", handler.Property.GetProperties)
	r.Get("/properties/{id}", handler.Property.GetPropertyByID)

	// New route for querying properties by city
	r.Get("/properties?city={cityName}", handler.Property.GetPropertiesByCity)

	return r
}
```

### 2. Update the Domain Layer

```go
// internal/domain/property.go
package domain

type Property struct {
	ID    int64   `json:"id"`
	Title string  `json:"title"`
	Price float64 `json:"price"`
	City  string  `json:"city"`
}

// Add any other necessary methods or types here
```

### 3. Update the Service Layer

```go
// internal/service/property.go
package service

import (
	"context"
	"errors"

	"example.com/app/internal/domain"
	"example.com/app/internal/repo"
)

type PropertyService struct {
	repo repo.PropertyRepository
}

func NewPropertyService(repo repo.PropertyRepository) *PropertyService {
	return &PropertyService{repo: repo}
}

func (s *PropertyService) GetProperties(ctx context.Context) ([]*domain.Property, error) {
	return s.repo.GetAll(ctx)
}

func (s *PropertyService) GetPropertyByID(ctx context.Context, id int64) (*domain.Property, error) {
	return s.repo.GetByID(ctx, id)
}

// New method to get properties by city
func (s *PropertyService) GetPropertiesByCity(ctx context.Context, city string) ([]*domain.Property, error) {
	if city == "" {
		return nil, errors.New("city cannot be empty")
	}
	return s.repo.FilterPropertiesByCity(ctx, city)
}
```

### 4. Update the Repository Layer

```go
// internal/repo/property.go
package repo

import (
	"context"
	"database/sql"

	"example.com/app/internal/domain"
)

type PropertyRepository struct {
	db *sql.DB
}

func NewPropertyRepository(db *sql.DB) *PropertyRepository {
	return &PropertyRepository{db: db}
}

func (r *PropertyRepository) GetAll(ctx context.Context) ([]*domain.Property, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, title, price, city FROM properties")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var props []*domain.Property
	for rows.Next() {
		var prop domain.Property
		if err := rows.Scan(&prop.ID, &prop.Title, &prop.Price, &prop.City); err != nil {
			return nil, err
		}
		props = append(props, &prop)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return props, nil
}

func (r *PropertyRepository) GetByID(ctx context.Context, id int64) (*domain.Property, error) {
	var prop domain.Property
	err := r.db.QueryRowContext(ctx, "SELECT id, title, price, city FROM properties WHERE id=$1", id).Scan(&prop.ID, &prop.Title, &prop.Price, &prop.City)
	if err != nil {
		return nil, err
	}
	return &prop, nil
}

// New method to filter properties by city
func (r *PropertyRepository) FilterPropertiesByCity(ctx context.Context, city string) ([]*domain.Property, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, title, price, city FROM properties WHERE city=$1", city)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var props []*domain.Property
	for rows.Next() {
		var prop domain.Property
		if err := rows.Scan(&prop.ID, &prop.Title, &prop.Price, &prop.City); err != nil {
			return nil, err
		}
		props = append(props, &prop)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return props, nil
}
```

### 5. Update the Database Schema

```sql
-- internal/migrations/20230415000000_create_properties_table.up.sql
CREATE TABLE properties (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    city VARCHAR(255) NOT NULL
);
```

This completes the necessary changes to support querying properties by city.