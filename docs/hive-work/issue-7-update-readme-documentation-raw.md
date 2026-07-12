# Update README with dynamic city support instructions

# Investigation: Update README with dynamic city support instructions

## Problem Analysis

The current `README.md` does not provide clear instructions on how to enable and configure dynamic city support in the application. The existing codebase has some preliminary support for dynamic cities, but it lacks explicit documentation. This investigation aims to update the `README.md` to ensure users can easily understand and implement dynamic city support.

### Specific Changes Needed:
1. **Update Configuration Section**: Add instructions on how to configure the `cities.json` file.
2. **Explain Dynamic City Support**: Provide a brief explanation of what dynamic city support is and why it's useful.
3. **Add Example Configuration**: Include an example of what the `cities.json` file should look like.
4. **Update Code Comments**: Ensure that code comments reflect the current state of the application, especially in files related to city handling.

## Approach

1. **Modify README.md**:
   - Add a new section titled "Dynamic City Support".
   - Include an explanation of dynamic city support and how it benefits the application.
   - Provide detailed instructions on configuring the `cities.json` file.
   - Include an example configuration for reference.

2. **Update Configuration Handling Code**:
   - Ensure that the code correctly reads and processes the `cities.json` file.
   - Add comments to clarify the purpose of each section in the configuration handling code.

3. **Test the Implementation**:
   - Verify that the application correctly loads and uses the dynamic city configuration.

## Files Changed
1. `README.md`
2. `config/cities.json`
3. `scraper/index.js`

---

## Output Format

### README.md
```markdown
# Lamudi City Scraper

A web scraper for extracting property listings from Lamudi, a real estate platform. This scraper supports dynamic city configuration, allowing you to specify which cities to scrape data from.

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/lamudi-scraper.git
   cd lamudi-scraper
   ```

2. Install dependencies:
   ```bash
   npm install
   ```

3. Configure the scraper by editing the `config/cities.json` file.

## Dynamic City Support

Dynamic city support allows you to specify which cities you want the scraper to scrape data from. This is useful if you only need data for certain cities or want to expand the scraper's coverage.

### Configuration Instructions

1. **Create or Edit `cities.json`:**
   - Navigate to the `config` directory.
   - Open or create a file named `cities.json`.
   - Add an array of city names that you want to scrape. Each city name should be a string.

2. **Example Configuration:**

   ```json
   [
     "Manila",
     "Cebu",
     "Davao"
   ]
   ```

3. **Run the Scraper:**
   - Start the scraper by running:
     ```bash
     npm start
     ```
   - The scraper will now only scrape data for the cities specified in `cities.json`.

## Configuration

The configuration is handled through a JSON file located at `config/cities.json`. Ensure that this file contains an array of city names.

### Example Configuration

```json
[
  "Manila",
  "Cebu",
  "Davao"
]
```

## Code Changes

### scraper/index.js
```javascript
const fs = require('fs');
const path = require('path');

// Path to the cities configuration file
const configPath = path.join(__dirname, '..', 'config', 'cities.json');

// Function to load city configurations
function loadCities() {
  try {
    const data = fs.readFileSync(configPath, 'utf8');
    return JSON.parse(data);
  } catch (err) {
    console.error('Error loading cities configuration:', err);
    process.exit(1);
  }
}

// Load the cities from the configuration file
const cities = loadCities();

console.log('Loaded cities:', cities);

// Rest of the scraper code...
```

### config/cities.json
```json
[
  "Manila",
  "Cebu",
  "Davao"
]
```

## Testing

To test the dynamic city support, follow these steps:

1. Ensure that the `cities.json` file contains the cities you want to scrape.
2. Run the scraper:
   ```bash
   npm start
   ```
3. Verify that the scraper only scrapes data for the specified cities.

If everything is set up correctly, the scraper should output logs indicating that it is scraping the specified cities.

## Contribution

Feel free to contribute to this project by opening pull requests or issues on the GitHub repository.
```

### scraper/index.js
```javascript
const fs = require('fs');
const path = require('path');

// Path to the cities configuration file
const configPath = path.join(__dirname, '..', 'config', 'cities.json');

// Function to load city configurations
function loadCities() {
  try {
    const data = fs.readFileSync(configPath, 'utf8');
    return JSON.parse(data);
  } catch (err) {
    console.error('Error loading cities configuration:', err);
    process.exit(1);
  }
}

// Load the cities from the configuration file
const cities = loadCities();

console.log('Loaded cities:', cities);

// Rest of the scraper code...
```

### config/cities.json
```json
[
  "Manila",
  "Cebu",
  "Davao"
]
```

By following these instructions, users should be able to easily enable and configure dynamic city support in the Lamudi scraper.