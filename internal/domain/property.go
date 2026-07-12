package domain

import (
	"time"
)

// Property represents a property listing.
type Property struct {
	ID          uint      `gorm:"primary_key"`
	Title       string    `gorm:"not null"`
	Description string    `gorm:"not null"`
	Price       float64   `gorm:"not null"`
	Area        float64   `gorm:"not null"`
	Bedrooms    int       `gorm:"not null"`
	Bathrooms   int       `gorm:"not null"`
	Address     Address   `gorm:"embedded;embedded_prefix:address_"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
}

// Address represents the address of a property.
type Address struct {
	Street      string
	City        string
	District    string
	Province    string
	PostalCode  string
	Country     string
	Latitude    float64
	Longitude   float64
}
