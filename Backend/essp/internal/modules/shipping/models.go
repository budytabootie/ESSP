package shipping

import (
	"time"
)

// QuoteRequest represents shipping quote request
type QuoteRequest struct {
	OrderID     string    `json:"order_id"`
	Origin      Address   `json:"origin"`
	Destination Address   `json:"destination"`
	Packages    []Package `json:"packages"`
	ServiceType string    `json:"service_type,omitempty"` // standard, express, overnight
}

// Address represents an address
type Address struct {
	Name       string `json:"name,omitempty"`
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state,omitempty"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	Phone      string `json:"phone,omitempty"`
}

// Package represents a package
type Package struct {
	Weight      float64            `json:"weight"` // in kg
	Length      float64            `json:"length"` // in cm
	Width       float64            `json:"width"`
	Height      float64            `json:"height"`
	Value       int64              `json:"value,omitempty"`
	Description string             `json:"description,omitempty"`
}

// QuoteResponse represents shipping quote response
type QuoteResponse struct {
	QuoteID      string         `json:"quote_id"`
	OrderID      string         `json:"order_id"`
	Rates        []ShippingRate `json:"rates"`
	Currency     string         `json:"currency"`
	ExpiresAt    time.Time      `json:"expires_at"`
	CalculatedAt time.Time      `json:"calculated_at"`
}

// ShippingRate represents a shipping rate option
type ShippingRate struct {
	ServiceCode string `json:"service_code"`
	ServiceName string `json:"service_name"`
	Cost        int64  `json:"cost"`
	Currency    string `json:"currency"`
	DeliveryDays int   `json:"delivery_days"`
	Carrier     string `json:"carrier,omitempty"`
}

// CreateShipmentRequest represents create shipment request
type CreateShipmentRequest struct {
	QuoteID     string  `json:"quote_id,omitempty"`
	OrderID     string  `json:"order_id"`
	ServiceCode string  `json:"service_code"`
	Origin      Address `json:"origin"`
	Destination Address `json:"destination"`
	Packages    []Package `json:"packages"`
	Insurance   bool    `json:"insurance,omitempty"`
}

// ShipmentResponse represents shipment response
type ShipmentResponse struct {
	ShipmentID      string    `json:"shipment_id"`
	OrderID         string    `json:"order_id"`
	TrackingNumber  string    `json:"tracking_number"`
	LabelURL        string    `json:"label_url,omitempty"`
	Status          string    `json:"status"`
	ServiceCode     string    `json:"service_code"`
	Carrier         string    `json:"carrier"`
	Cost            int64     `json:"cost"`
	Currency        string    `json:"currency"`
	EstimatedDelivery time.Time `json:"estimated_delivery"`
	CreatedAt       time.Time `json:"created_at"`
}

// GetShipmentResponse represents get shipment response
type GetShipmentResponse struct {
	ShipmentID      string           `json:"shipment_id"`
	OrderID         string           `json:"order_id"`
	TrackingNumber  string           `json:"tracking_number"`
	Status          string           `json:"status"`
	Carrier         string           `json:"carrier"`
	Origin          Address          `json:"origin"`
	Destination     Address          `json:"destination"`
	TrackingEvents  []TrackingEvent  `json:"tracking_events,omitempty"`
	EstimatedDelivery time.Time      `json:"estimated_delivery"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

// TrackingEvent represents a tracking event
type TrackingEvent struct {
	Timestamp   time.Time `json:"timestamp"`
	Status      string    `json:"status"`
	Location    string    `json:"location,omitempty"`
	Description string    `json:"description"`
}
