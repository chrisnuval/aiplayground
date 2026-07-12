//go:build integration

package scraper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScrapeIntegration_Success(t *testing.T) {
	t.Parallel()

	mockClient := new(MockHTTPClient)
	mockParser := new(MockParser)

	expectedData := Data{
		Title: "Test Title",
		URL:   "http://example.com",
	}

	mockClient.On("Get", "http://example.com").Return(Response{Body: []byte(`{"title": "Test Title", "url": "http://example.com"}`)}, nil)
	mockParser.On("Parse", Response{Body: []byte(`{"title": "Test Title", "url": "http://example.com"}`)}).Return(expectedData, nil)

	scraper := NewScraper(mockClient, mockParser)
	data, err := scraper.Scrape(context.Background(), "http://example.com")

	assert.NoError(t, err)
	assert.Equal(t, expectedData, data)
}
