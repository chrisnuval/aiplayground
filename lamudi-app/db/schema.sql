CREATE TABLE IF NOT EXISTS listings (
    id              SERIAL PRIMARY KEY,
    title           TEXT NOT NULL,
    price           NUMERIC,
    lot_area_sqm    NUMERIC,
    floor_area_sqm  NUMERIC,
    price_per_sqm   NUMERIC,
    bedrooms        INT,
    bathrooms       INT,
    garage          INT DEFAULT 0,
    url             TEXT UNIQUE NOT NULL,
    location        TEXT,
    property_type   TEXT,
    scraped_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_listings_price ON listings(price);
CREATE INDEX IF NOT EXISTS idx_listings_lot_area ON listings(lot_area_sqm);
CREATE INDEX IF NOT EXISTS idx_listings_bedrooms ON listings(bedrooms);