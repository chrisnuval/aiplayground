package service

import (
	"context"
	"errors"

	"example.com/app/internal/domain"
	"example.com/app/internal/repository"
)

// ScraperService is the interface for scraping and storing property listings.
type ScraperService interface {
	ScrapeAndStore(ctx context.Context) error
}

// scraperService implements ScraperService.
type scraperService struct {
	repo repository.PropertyRepository
}

// NewScraperService creates a new instance of scraperService.
func NewScraperService(repo repository.PropertyRepository) ScraperService {
	return &scraperService{repo: repo}
}

// ScrapeAndStore scrapes property listings and stores them in the database.
func (s *scraperService) ScrapeAndStore(ctx context.Context) error {
	// Simulate scraping logic
	properties, err := scrapeProperties()
	if err != nil {
		return fmt.Errorf("failed to scrape properties: %w", err)
	}

	// Store each property in the database
	for _, p := range properties {
		err := s.repo.Create(ctx, p)
		if err != nil {
			return fmt.Errorf("failed to store property: %w", err)
		}
	}

	return nil
}

// scrapeProperties simulates the scraping process.
func scrapeProperties() ([]*domain.Property, error) {
	// Placeholder for actual scraping logic
	return []*domain.Property{
		{Title: "Sample Property 1", Price: 500000, Area: 80, Bedrooms: 3, Bathrooms: 2, Address: domain.Address{City: "Bulacan"}},
		{Title: "Sample Property 2", Price: 600000, Area: 100, Bedrooms: 4, Bathrooms: 3, Address: domain.Address{City: "Bulacan"}},
	}, nil
}
