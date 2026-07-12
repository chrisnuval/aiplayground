// internal/scraper/scrape.go

package scraper

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gocolly/colly/v2"
	"go.uber.org/zap"
)

var (
	ErrTooManyRetries = errors.New("too many retry attempts")
)

// Scraper is responsible for scraping property listings from websites.
type Scraper struct {
	cfg     Config
	logger  *zap.SugaredLogger
	collector *colly.Collector
}

// NewScraper creates a new Scraper instance with the given configuration and logger.
func NewScraper(cfg Config, logger *zap.SugaredLogger) (*Scraper, error) {
	c := colly.NewCollector(
		colly.MaxDepth(1),
		colly.Async(true),
	)

	return &Scraper{
		cfg:     cfg,
		logger:  logger,
		collector: c,
	}, nil
}

// Start begins the scraping process.
func (s *Scraper) Start(ctx context.Context) {
	for _, site := range s.cfg.Sites {
		s.logger.Info("Starting scrape for", "site", site)
		err := s.scrapeSite(ctx, site)
		if err != nil {
			s.logger.Errorw("Error scraping site", "site", site, "error", err)
		}
	}
}

// scrapeSite scrapes a single website.
func (s *Scraper) scrapeSite(ctx context.Context, url string) error {
	var attempts int
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		attempts++
		err := s.collector.Visit(url)
		if err == nil {
			break
		}

		s.logger.Warnw("Failed to visit site", "site", url, "error", err)

		if attempts >= s.cfg.RetryAttempts {
			return fmt.Errorf("%w: %s after %d attempts", ErrTooManyRetries, url, attempts)
		}

		time.Sleep(s.cfg.BackoffDelay)
	}

	s.collector.Wait()
	return nil
}
