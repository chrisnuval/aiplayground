# Investigation: Add SCRAPER_LOCATIONS environment variable

## Problem Analysis
The current scraper application does not support dynamic configuration of locations to scrape. This is a limitation as we need the ability to easily change which locations are being scraped without modifying the codebase. Introducing an environment variable `SCRAPER_LOCATIONS` will allow us to specify a comma-separated list of locations that the scraper should target.

## Approach
1. **Environment Variable Configuration**: Add support for reading the `SCRAPER_LOCATIONS` environment variable.
2. **Parsing and Validation**: Parse the environment variable value into a list of location identifiers and validate them.
3. **Integration with Scraper Logic**: Use the parsed list of locations in the scraper's logic to determine which locations to scrape.

## Files Changed
- `internal/config/config.go`
- `internal/scraper/scraper.go`

---

