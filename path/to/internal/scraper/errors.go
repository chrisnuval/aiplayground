// internal/scraper/errors.go

package scraper

import (
	"errors"
)

var (
	ErrTooManyRetries = errors.New("too many retry attempts")
)
