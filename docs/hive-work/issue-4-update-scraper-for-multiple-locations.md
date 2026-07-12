# Investigation: Update scraper to support multiple locations

## Problem Analysis
The current scraper is designed to scrape data from a single location. However, the requirement has changed to support scraping data from multiple locations simultaneously. This will require modifying the existing codebase to handle multiple location inputs and execute scraping processes in parallel for efficiency.

## Approach
To update the scraper to support multiple locations, we need to:
1. Modify the configuration file to accept a list of locations.
2. Update the main scraper function to iterate over the list of locations and execute the scraping process for each location in parallel.
3. Ensure that the scraper handles errors gracefully and logs appropriate information.

Alternatives considered include:
- Sequentially scraping data from each location: This would be less efficient, especially if the number of locations is large.
- Using a job queue to manage scraping tasks: While this could improve scalability, it adds complexity to the system.

## Files Changed
1. `config/config.yaml`
2. `scraper/scraper.go`

---

### config/config.yaml

