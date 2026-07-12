package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Listing struct {
	ID           int      `json:"id"`
	Title        string   `json:"title"`
	Price        *float64 `json:"price"`
	LotAreaSqM   *float64 `json:"lot_area_sqm"`
	FloorAreaSqM *float64 `json:"floor_area_sqm"`
	PricePerSqM  *float64 `json:"price_per_sqm"`
	Bedrooms     *int     `json:"bedrooms"`
	Bathrooms    *int     `json:"bathrooms"`
	Garage       int      `json:"garage"`
	URL          string   `json:"url"`
	Location     *string  `json:"location"`
	PropertyType *string  `json:"property_type"`
	ScrapedAt    string   `json:"scraped_at"`
}

type Stats struct {
	TotalListings  int      `json:"total_listings"`
	AvgPrice       *float64 `json:"avg_price"`
	AvgLotSqM      *float64 `json:"avg_lot_sqm"`
	AvgPricePerSqM *float64 `json:"avg_price_per_sqm"`
	MinPrice       *float64 `json:"min_price"`
	MaxPrice       *float64 `json:"max_price"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

func queryParamInt(r *http.Request, key string) *int {
	s := r.URL.Query().Get(key)
	if s == "" {
		return nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &v
}

func queryParamFloat(r *http.Request, key string) *float64 {
	s := r.URL.Query().Get(key)
	if s == "" {
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func main() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://lamudi_user:lamudi_password@localhost:5432/lamudi_db"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		slog.Error("unable to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		slog.Error("database ping failed", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to database")

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Content-Type"},
		MaxAge:         300,
	}))

	// Serve frontend
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "frontend/index.html")
	})
	r.Handle("/frontend/*", http.StripPrefix("/frontend/", http.FileServer(http.Dir("frontend"))))

	r.Route("/api", func(r chi.Router) {
		// GET /api/listings
		r.Get("/listings", func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()

			var (
				args      []any
				where     []string
				argIdx    = 1
			)

			addFilter := func(clause string, val any) {
				where = append(where, fmt.Sprintf(clause, argIdx))
				args = append(args, val)
				argIdx++
			}

			if v := queryParamFloat(r, "min_price"); v != nil {
				addFilter("price >= $%d", *v)
			}
			if v := queryParamFloat(r, "max_price"); v != nil {
				addFilter("price <= $%d", *v)
			}
			if v := queryParamFloat(r, "min_lot"); v != nil {
				addFilter("lot_area_sqm >= $%d", *v)
			}
			if v := queryParamFloat(r, "max_lot"); v != nil {
				addFilter("lot_area_sqm <= $%d", *v)
			}
			if v := queryParamInt(r, "bedrooms"); v != nil {
				addFilter("bedrooms = $%d", *v)
			}
			if v := queryParamInt(r, "bathrooms"); v != nil {
				addFilter("bathrooms = $%d", *v)
			}
			if q.Get("has_garage") == "true" {
				where = append(where, "garage > 0")
			}

			whereClause := ""
			if len(where) > 0 {
				whereClause = "WHERE " + strings.Join(where, " AND ")
			}

			// Sort
			sortCol := "price"
			switch q.Get("sort") {
			case "lot_area_sqm", "price_per_sqm", "bedrooms":
				sortCol = q.Get("sort")
			}
			sortDir := "ASC"
			if strings.ToLower(q.Get("order")) == "desc" {
				sortDir = "DESC"
			}

			// Pagination
			page := 1
			if v := queryParamInt(r, "page"); v != nil && *v > 0 {
				page = *v
			}
			limit := 20
			if v := queryParamInt(r, "limit"); v != nil && *v > 0 && *v <= 100 {
				limit = *v
			}
			offset := (page - 1) * limit

			query := fmt.Sprintf(`
				SELECT id, title, price, lot_area_sqm, floor_area_sqm, price_per_sqm,
				       bedrooms, bathrooms, garage, url, location, property_type,
				       scraped_at::text
				FROM listings
				%s
				ORDER BY %s %s NULLS LAST
				LIMIT %d OFFSET %d
			`, whereClause, sortCol, sortDir, limit, offset)

			rows, err := pool.Query(ctx, query, args...)
			if err != nil {
				slog.Error("query failed", "error", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			listings, err := scanListings(rows)
			if err != nil {
				slog.Error("scan failed", "error", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}

			writeJSON(w, http.StatusOK, listings)
		})

		// GET /api/listings/{id}
		r.Get("/listings/{id}", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "id")
			rows, err := pool.Query(ctx, `
				SELECT id, title, price, lot_area_sqm, floor_area_sqm, price_per_sqm,
				       bedrooms, bathrooms, garage, url, location, property_type,
				       scraped_at::text
				FROM listings WHERE id = $1
			`, id)
			if err != nil {
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			listings, err := scanListings(rows)
			if err != nil || len(listings) == 0 {
				http.Error(w, "listing not found", http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, listings[0])
		})

		// GET /api/stats
		r.Get("/stats", func(w http.ResponseWriter, r *http.Request) {
			var stats Stats
			err := pool.QueryRow(ctx, `
				SELECT
					COUNT(*)::int,
					AVG(price),
					AVG(lot_area_sqm),
					AVG(price_per_sqm),
					MIN(price),
					MAX(price)
				FROM listings
			`).Scan(
				&stats.TotalListings,
				&stats.AvgPrice,
				&stats.AvgLotSqM,
				&stats.AvgPricePerSqM,
				&stats.MinPrice,
				&stats.MaxPrice,
			)
			if err != nil {
				slog.Error("stats query failed", "error", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, stats)
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	addr := ":" + port
	slog.Info("starting server", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}

func scanListings(rows pgx.Rows) ([]Listing, error) {
	var listings []Listing
	for rows.Next() {
		var l Listing
		err := rows.Scan(
			&l.ID, &l.Title, &l.Price, &l.LotAreaSqM, &l.FloorAreaSqM,
			&l.PricePerSqM, &l.Bedrooms, &l.Bathrooms, &l.Garage,
			&l.URL, &l.Location, &l.PropertyType, &l.ScrapedAt,
		)
		if err != nil {
			return nil, err
		}
		listings = append(listings, l)
	}
	return listings, rows.Err()
}