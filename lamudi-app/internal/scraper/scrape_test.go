package scraper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Export the scraping function for testing purposes
func TestScrape(t *testing.T) {
	ctx := context.Background()
	cityScraper := NewCityScraper()

	data, err := cityScraper.Scrape(ctx, "Manila")
	if err != nil {
		t.Fatalf("failed to scrape data: %v", err)
	}

	assert.NotEmpty(t, data.Properties)
	assert.Equal(t, "Manila", data.City)
}
