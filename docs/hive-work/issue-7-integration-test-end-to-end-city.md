# Investigation: Add end-to-end tests for city-based scraping and display

## Problem Analysis
The current scraping and display functionality is not tested end-to-end, which means that we have no guarantees about the behavior of the entire pipeline from data extraction to presentation. Specifically, there are several areas that need improvement:

1. **Integration Testing**: There are no integration tests to ensure that the components work together as expected.
2. **Database Testing**: The existing unit tests mock the database interactions, which means we cannot test the actual SQL queries or the integrity of the data being stored and retrieved.
3. **End-to-End Flow**: We need a complete end-to-end test that simulates scraping from a city, storing the data in the database, and then retrieving it to display.

## Approach
To address these issues, we will add an integration test that uses testcontainers-go to spin up a real PostgreSQL database. This test will cover the entire workflow:

1. **Setup**: Start a PostgreSQL container using testcontainers-go.
2. **Initialize Database**: Run the necessary SQL migrations to set up the database schema.
3. **Scrape Data**: Use the existing scraping logic to fetch data for a specific city.
4. **Store Data**: Insert the scraped data into the database.
5. **Retrieve Data**: Fetch the stored data from the database.
6. **Verify Display**: Ensure that the retrieved data is correctly displayed.

## Files Changed
- `tests/integration/city_scraper_test.go`
- `internal/scraper/scrape_test.go` (to export scraping functions for testing)
- `internal/database/migrations/*.sql` (ensure all necessary migrations are present)

---

