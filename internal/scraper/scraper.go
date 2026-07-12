package scraper

import (
	"context"
	"fmt"
	"time"

	"github.com/example/app/internal/config"
	"github.com/example/app/internal/domain"
	"go.uber.org/zap"
)

// Scraper is responsible for scraping locations.
type Scraper struct {
	cfg *config.Config
	repo domain.LocationRepository
	logger *zap.Logger
}

// NewScraper creates a new instance of Scraper.
func NewScraper(cfg *config.Config, repo domain.LocationRepository, logger *zap.Logger) *Scraper {
	return &Scraper{
		cfg: cfg,
		repo: repo,
		logger: logger,
	}
}

// Run starts the scraping process for configured locations.
func (s *Scraper) Run(ctx context.Context) error {
	for _, locationID := range s.cfg.ScraperLocations {
		if err := s.scrapeLocation(ctx, locationID); err != nil {
			s.logger.Error("failed to scrape location", zap.String("location_id", locationID), zap.Error(err))
			continue
		}
	}
	return nil
}

// scrapeLocation scrapes a single location.
func (s *Scraper) scrapeLocation(ctx context.Context, locationID string) error {
	location, err := s.repo.GetByID(ctx, locationID)
	if err != nil {
		return errors.Wrapf(err, "getting location by ID: %s", locationID)
	}

	// Simulate scraping process
	s.logger.Info("scraping location", zap.String("location_id", location.ID), zap.String("name", location.Name))

	time.Sleep(2 * time.Second) // simulate some work

	s.logger.Info("finished scraping location", zap.String("location_id", location.ID))
	return nil
}
