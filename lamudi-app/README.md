# Lamudi Pampanga Property Scraper

Scrapes house & lot listings from [Lamudi.com.ph](https://www.lamudi.com.ph/pampanga/house/) for Pampanga, stores them in PostgreSQL, and exposes a REST API with a filterable frontend.

## Stack

| Layer     | Tech                            |
|-----------|---------------------------------|
| Scraper   | Node.js + Puppeteer (stealth)   |
| Database  | PostgreSQL 16                   |
| API       | Go 1.21 + chi v5 + pgx/v5      |
| Frontend  | Vanilla JS + Tailwind CSS CDN   |
| Dev tools | Docker Compose + Adminer        |

## Quick Start

### 1. Start the database

```bash
docker-compose up -d
```

PostgreSQL will be available at `localhost:5432`.  
Adminer (DB UI) at <http://localhost:8090> (server: `postgres`, user: `lamudi_user`, password: `lamudi_password`, db: `lamudi_db`).

### 2. Run the scraper

```bash
cd scraper
npm install
node index.js
```

Add `--debug` to save a screenshot and HTML snapshot:

```bash
node index.js --debug
```

### 3. Start the API server

From the project root:

```bash
go mod tidy
go run ./cmd/api
```

### 4. Open the frontend

<http://localhost:8080>

## API Endpoints

| Method | Path                  | Description                          |
|--------|-----------------------|--------------------------------------|
| GET    | `/api/listings`       | List listings with filters           |
| GET    | `/api/listings/{id}`  | Single listing by ID                 |
| GET    | `/api/stats`          | Aggregate stats (avg/min/max price)  |
| GET    | `/`                   | Serves `frontend/index.html`         |

### `/api/listings` query params

| Param       | Type    | Description                                  |
|-------------|---------|----------------------------------------------|
| min_price   | float   | Minimum price filter                         |
| max_price   | float   | Maximum price filter                         |
| min_lot     | float   | Minimum lot area (sqm)                       |
| bedrooms    | int     | Exact bedroom count                          |
| bathrooms   | int     | Exact bathroom count                         |
| has_garage  | bool    | `true` to show only listings with garage     |
| sort        | string  | `price` \| `lot_area_sqm` \| `price_per_sqm` \| `bedrooms` |
| order       | string  | `asc` \| `desc`                              |
| page        | int     | Page number (default 1)                      |
| limit       | int     | Results per page (default 20, max 100)       |

## Project Structure

```
lamudi-app/
├── .env                  # DB and API config
├── docker-compose.yml    # Postgres + Adminer
├── go.mod
├── cmd/api/main.go       # Go REST API
├── db/schema.sql         # PostgreSQL schema
├── frontend/index.html   # Filterable property browser
└── scraper/
    ├── package.json
    └── index.js          # Puppeteer scraper
```

## Environment Variables (`.env`)

```
DB_URL=postgres://lamudi_user:lamudi_password@localhost:5432/lamudi_db
PORT=8080
```
