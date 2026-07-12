// internal/scraper/storage.go

package scraper

import (
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
)

// Storage is responsible for storing scraped property data.
type Storage struct {
	db *sqlx.DB
}

// NewStorage creates a new Storage instance with the given database connection.
func NewStorage(db *sqlx.DB) *Storage {
	return &Storage{
		db: db,
	}
}

// Store saves the parsed property data to the database.
func (s *Storage) Store(ctx context.Context, title, price, location string) error {
	query := `
		INSERT INTO properties (title, price, location)
		VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING
	`
	_, err := s.db.ExecContext(ctx, query, title, price, location)
	if err != nil {
		return fmt.Errorf("storing property: %w", err)
	}

	s.logger.Infow("Stored property", "title", title, "price", price, "location", location)
	return nil
}
