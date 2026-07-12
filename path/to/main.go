// main.go

package main

import (
	"context"
	"log"
	"os"

	"go.uber.org/zap"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"example.com/app/internal/scraper"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	db, err := sqlx.Connect("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		logger.Fatalw("failed to connect to database", "error", err)
	}

	cfg := scraper.Config{
		Sites:          []string{"https://example.com/bulacan-properties"},
		FetchTimeout:   10 * time.Second,
		RetryAttempts:  3,
		BackoffDelay:   2 * time.Second,
		ConcurrentJobs: 5,
	}

	sc, err := scraper.NewScraper(cfg, logger.Sugar())
	if err != nil {
		logger.Fatalw("failed to create scraper", "error", err)
	}

	st := scraper.NewStorage(db)

	sc.collector.OnHTML(".property-listing", func(e *colly.HTMLElement) {
		parser := scraper.NewParser(logger.Sugar())
		err := parser.Parse(e)
		if err != nil {
			logger.Errorw("failed to parse property", "error", err)
		}
	})

	sc.Start(context.Background())

	select {}
}
