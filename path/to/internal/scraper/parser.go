// internal/scraper/parser.go

package scraper

import (
	"fmt"
	"regexp"

	"github.com/gocolly/colly/v2"
)

// Parser is responsible for parsing HTML and extracting property details.
type Parser struct {
	logger  *zap.SugaredLogger
}

// NewParser creates a new Parser instance with the given logger.
func NewParser(logger *zap.SugaredLogger) *Parser {
	return &Parser{
		logger: logger,
	}
}

// Parse extracts property details from HTML.
func (p *Parser) Parse(e *colly.HTMLElement) error {
	// Example parsing logic
	title := e.ChildText(".property-title")
	price := e.ChildAttr(".property-price", "data-price")
	location := e.ChildText(".property-location")

	if title == "" || price == "" || location == "" {
		return fmt.Errorf("missing required fields in property listing")
	}

	p.logger.Infow("Parsed property", "title", title, "price", price, "location", location)

	// Store the parsed data to a database or other storage
	return nil
}
