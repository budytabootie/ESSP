package tax

import (
	"time"

	"github.com/google/uuid"
)

// CalculateRequest represents tax calculation request
type CalculateRequest struct {
	OrderID     string      `json:"order_id"`
	Currency    string      `json:"currency"`
	Items       []TaxItem   `json:"items"`
	Origin      Address     `json:"origin"`
	Destination Address     `json:"destination"`
	ShippingFee int64       `json:"shipping_fee,omitempty"`
}

// TaxItem represents an item for tax calculation
type TaxItem struct {
	ProductID   string `json:"product_id"`
	Name        string `json:"name"`
	Quantity    int    `json:"quantity"`
	UnitPrice   int64  `json:"unit_price"`
	Category    string `json:"category,omitempty"`
	HSCode      string `json:"hs_code,omitempty"`
}

// Address represents an address
type Address struct {
	Country    string `json:"country"`
	State      string `json:"state,omitempty"`
	City       string `json:"city,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`
}

// CalculateResponse represents tax calculation response
type CalculateResponse struct {
	CalculationID   string        `json:"calculation_id"`
	OrderID         string        `json:"order_id"`
	Currency        string        `json:"currency"`
	Subtotal        int64         `json:"subtotal"`
	TaxAmount       int64         `json:"tax_amount"`
	Total           int64         `json:"total"`
	Breakdown       []TaxBreakdown `json:"breakdown"`
	CalculatedAt    time.Time     `json:"calculated_at"`
}

// TaxBreakdown represents tax breakdown by type
type TaxBreakdown struct {
	Type        string `json:"type"` // VAT, GST, Sales Tax, etc
	Rate        string `json:"rate"`
	Amount      int64  `json:"amount"`
	Description string `json:"description,omitempty"`
}

// Transaction represents a tax calculation record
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
