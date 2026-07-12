package scraper

import (
	"context"
	"errors"

	"github.com/stretchr/testify/mock"
)

type HTTPClient interface {
	Get(url string) (Response, error)
}

type Parser interface {
	Parse(Response) (Data, error)
}

type Scraper struct {
	client HTTPClient
	parser Parser
}

func NewScraper(client HTTPClient, parser Parser) *Scraper {
	return &Scraper{
		client: client,
		parser: parser,
	}
}

func (s *Scraper) Scrape(ctx context.Context, url string) (Data, error) {
	resp, err := s.client.Get(url)
	if err != nil {
		return Data{}, err
	}
	data, err := s.parser.Parse(resp)
	if err != nil {
		return Data{}, err
	}
	return data, nil
}

type Response struct {
	Body []byte
}

type Data struct {
	Title string
	URL   string
}
