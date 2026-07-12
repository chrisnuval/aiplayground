package scraper

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestScrape_Success(t *testing.T) {
	t.Parallel()

	expectedData := Data{
		Title: "Test Title",
		URL:   "http://example.com",
	}

	mockClient := new(MockHTTPClient)
	mockParser := new(MockParser)

	mockClient.On("Get", "http://example.com").Return(Response{Body: []byte(`{"title": "Test Title", "url": "http://example.com"}`)}, nil)
	mockParser.On("Parse", Response{Body: []byte(`{"title": "Test Title", "url": "http://example.com"}`)}).Return(expectedData, nil)

	scraper := NewScraper(mockClient, mockParser)
	data, err := scraper.Scrape(context.Background(), "http://example.com")

	assert.NoError(t, err)
	assert.Equal(t, expectedData, data)
}

func TestScrape_ClientError(t *testing.T) {
	t.Parallel()

	mockClient := new(MockHTTPClient)
	mockParser := new(MockParser)

	expectedErr := errors.New("client error")
	mockClient.On("Get", "http://example.com").Return(Response{}, expectedErr)

	scraper := NewScraper(mockClient, mockParser)
	data, err := scraper.Scrape(context.Background(), "http://example.com")

	assert.EqualError(t, err, "client error")
	assert.Equal(t, Data{}, data)
}

func TestScrape_ParseError(t *testing.T) {
	t.Parallel()

	expectedData := Data{}

	mockClient := new(MockHTTPClient)
	mockParser := new(MockParser)

	expectedErr := errors.New("parse error")
	mockClient.On("Get", "http://example.com").Return(Response{Body: []byte(`{"title": "Test Title", "url": "http://example.com"}`)}, nil)
	mockParser.On("Parse", Response{Body: []byte(`{"title": "Test Title", "url": "http://example.com"}`)}).Return(expectedData, expectedErr)

	scraper := NewScraper(mockClient, mockParser)
	data, err := scraper.Scrape(context.Background(), "http://example.com")

	assert.EqualError(t, err, "parse error")
	assert.Equal(t, expectedData, data)
}

type MockHTTPClient struct {
	mock.Mock
}

func (m *MockHTTPClient) Get(url string) (Response, error) {
	args := m.Called(url)
	return args.Get(0).(Response), args.Error(1)
}

type MockParser struct {
	mock.Mock
}

func (m *MockParser) Parse(resp Response) (Data, error) {
	args := m.Called(resp)
	return args.Get(0).(Data), args.Error(1)
}
