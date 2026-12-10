package currency

import (
	"time"

	"github.com/google/uuid"
)

// ConvertRequest represents currency conversion request
type ConvertRequest struct {
	FromCurrency string  `json:"from_currency" validate:"required,len=3"`
	ToCurrency   string  `json:"to_currency" validate:"required,len=3"`
	Amount       int64   `json:"amount" validate:"required,min=1"`
	Rate         float64 `json:"rate,omitempty"` // Optional: custom rate, otherwise use simulated rate
	OrderID      string  `json:"order_id,omitempty"`
}

// ConvertResponse represents currency conversion response
type ConvertResponse struct {
	ConversionID   string    `json:"conversion_id"`
	FromCurrency   string    `json:"from_currency"`
	ToCurrency     string    `json:"to_currency"`
	OriginalAmount int64     `json:"original_amount"`
	ConvertedAmount int64    `json:"converted_amount"`
	Rate           float64   `json:"rate"`
	Fee            int64     `json:"fee,omitempty"`
	Total          int64     `json:"total"` // converted_amount + fee
	ConvertedAt    time.Time `json:"converted_at"`
}

// RateRequest represents exchange rate lookup request
type RateRequest struct {
	FromCurrency string `json:"from_currency" validate:"required,len=3"`
	ToCurrency   string `json:"to_currency" validate:"required,len=3"`
	Date         string `json:"date,omitempty"` // YYYY-MM-DD, optional for historical rates
}

// RateResponse represents exchange rate lookup response
type RateResponse struct {
	FromCurrency string  `json:"from_currency"`
	ToCurrency   string  `json:"to_currency"`
	Rate         float64 `json:"rate"`
	Source       string  `json:"source"` // "simulated", "fixed", "external"
	AsOf         string  `json:"as_of"`  // YYYY-MM-DD
}

// SimulateRequest represents exchange rate simulation request
type SimulateRequest struct {
	FromCurrency string  `json:"from_currency" validate:"required,len=3"`
	ToCurrency   string  `json:"to_currency" validate:"required,len=3"`
	Rate         float64 `json:"rate" validate:"required,gt=0"`
	Duration     int     `json:"duration_seconds,omitempty"` // How long to keep this rate
}

// SimulateResponse represents exchange rate simulation response
type SimulateResponse struct {
	SimulationID string  `json:"simulation_id"`
	FromCurrency string  `json:"from_currency"`
	ToCurrency   string  `json:"to_currency"`
	Rate         float64 `json:"rate"`
	ExpiresAt    string  `json:"expires_at,omitempty"`
}

// Transaction represents a currency conversion record
type Transaction struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	EnvironmentID   uuid.UUID
	ModuleID        uuid.UUID
	ProviderID      uuid.UUID
	TransactionRef  string
	ProviderRef     string
	Status          string
	Request         map[string]interface{}
	Response        map[string]interface{}
	ErrorDetails    map[string]interface{}
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Supported currencies for validation
var SupportedCurrencies = map[string]bool{
	"USD": true, "JPY": true, "IDR": true, "EUR": true,
	"GBP": true, "SGD": true, "AUD": true, "CNY": true,
	"KRW": true, "THB": true, "MYR": true, "PHP": true,
	"VND": true, "HKD": true, "TWD": true, "NZD": true,
	"CHF": true, "CAD": true, "INR": true, "BRL": true,
	"MXN": true, "ZAR": true, "AED": true, "SAR": true,
}

func IsValidCurrency(code string) bool {
	return SupportedCurrencies[code]
}