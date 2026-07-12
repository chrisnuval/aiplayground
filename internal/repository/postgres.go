package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"example.com/app/internal/domain"
)

// PropertyRepository is the interface for property database operations.
type PropertyRepository interface {
	Create(ctx context.Context, p *domain.Property) error
	GetByID(ctx context.Context, id uint) (*domain.Property, error)
	ListByCity(ctx context.Context, city string) ([]*domain.Property, error)
}

// postgresPropertyRepository implements PropertyRepository using GORM.
type postgresPropertyRepository struct {
	db *gorm.DB
}

// NewPostgresPropertyRepository creates a new instance of postgresPropertyRepository.
func NewPostgresPropertyRepository(db *gorm.DB) PropertyRepository {
	return &postgresPropertyRepository{db: db}
}

// Create inserts a new property into the database.
func (r *postgresPropertyRepository) Create(ctx context.Context, p *domain.Property) error {
	result := r.db.WithContext(ctx).Create(p)
	if result.Error != nil {
		return fmt.Errorf("failed to create property: %w", result.Error)
	}
	return nil
}

// GetByID retrieves a property by its ID from the database.
func (r *postgresPropertyRepository) GetByID(ctx context.Context, id uint) (*domain.Property, error) {
	var p domain.Property
	result := r.db.WithContext(ctx).First(&p, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("property not found: %w", result.Error)
		}
		return nil, fmt.Errorf("failed to get property by ID: %w", result.Error)
	}
	return &p, nil
}

// ListByCity retrieves properties by city from the database.
func (r *postgresPropertyRepository) ListByCity(ctx context.Context, city string) ([]*domain.Property, error) {
	var properties []*domain.Property
	result := r.db.WithContext(ctx).Where("address_city = ?", city).Find(&properties)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to list properties by city: %w", result.Error)
	}
	return properties, nil
}
