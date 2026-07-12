CREATE TABLE properties (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    price NUMERIC(15, 2) NOT NULL,
    area NUMERIC(7, 2) NOT NULL,
    bedrooms INTEGER NOT NULL,
    bathrooms INTEGER NOT NULL,
    address_street TEXT,
    address_city TEXT,
    address_district TEXT,
    address_province TEXT,
    address_postal_code TEXT,
    address_country TEXT,
    address_latitude NUMERIC(9, 6),
    address_longitude NUMERIC(9, 6),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Add an index on the city for faster listing queries
CREATE INDEX idx_properties_city ON properties (address_city);
