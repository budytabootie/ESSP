package customs

import (
	"time"
)

// AssessmentRequest represents customs assessment request
type AssessmentRequest struct {
	OrderID     string        `json:"order_id"`
	Origin      string        `json:"origin"`       // country code
	Destination string        `json:"destination"`  // country code
	Items       []CustomsItem `json:"items"`
	ShippingCost int64        `json:"shipping_cost,omitempty"`
}

// CustomsItem represents an item for customs
type CustomsItem struct {
	Description string `json:"description"`
	HSCode      string `json:"hs_code"`
	Quantity    int    `json:"quantity"`
	UnitValue   int64  `json:"unit_value"`
	Weight      float64 `json:"weight"` // in kg
	Origin      string `json:"origin"`  // country code
}

// AssessmentResponse represents customs assessment response
type AssessmentResponse struct {
	AssessmentID    string            `json:"assessment_id"`
	OrderID         string            `json:"order_id"`
	DutyAmount      int64             `json:"duty_amount"`
	TaxAmount       int64             `json:"tax_amount"`
	TotalFees       int64             `json:"total_fees"`
	Currency        string            `json:"currency"`
	Breakdown       []FeeBreakdown    `json:"breakdown"`
	RequiredDocs    []string          `json:"required_documents,omitempty"`
	Restrictions    []string          `json:"restrictions,omitempty"`
	EstimatedClearance string         `json:"estimated_clearance"` // e.g. "2-5 business days"
	CalculatedAt    time.Time         `json:"calculated_at"`
}

// FeeBreakdown represents customs fee breakdown
type FeeBreakdown struct {
	Type        string `json:"type"` // duty, tax, handling, etc
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
	Rate        string `json:"rate,omitempty"`
}

// CreateDeclarationRequest represents create customs declaration request
type CreateDeclarationRequest struct {
	AssessmentID string        `json:"assessment_id,omitempty"`
	OrderID      string        `json:"order_id"`
	Origin       string        `json:"origin"`
	Destination  string        `json:"destination"`
	Shipper      Party         `json:"shipper"`
	Consignee    Party         `json:"consignee"`
	Items        []CustomsItem `json:"items"`
	TotalValue   int64         `json:"total_value"`
	Currency     string        `json:"currency"`
	IncoTerms    string        `json:"inco_terms,omitempty"` // e.g. DDP, DDU
}

// Party represents shipper or consignee
type Party struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	City    string `json:"city"`
	Country string `json:"country"`
	TaxID   string `json:"tax_id,omitempty"`
	Phone   string `json:"phone,omitempty"`
}

// DeclarationResponse represents customs declaration response
type DeclarationResponse struct {
	DeclarationID   string    `json:"declaration_id"`
	OrderID         string    `json:"order_id"`
	DeclarationNumber string  `json:"declaration_number"`
	Status          string    `json:"status"` // draft, submitted, cleared, held
	SubmittedAt     *time.Time `json:"submitted_at,omitempty"`
	ClearedAt       *time.Time `json:"cleared_at,omitempty"`
	DocumentURL     string    `json:"document_url,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// GetDeclarationResponse represents get customs declaration response
type GetDeclarationResponse struct {
	DeclarationID     string        `json:"declaration_id"`
	OrderID           string        `json:"order_id"`
	DeclarationNumber string        `json:"declaration_number"`
	Status            string        `json:"status"`
	Origin            string        `json:"origin"`
	Destination       string        `json:"destination"`
	Items             []CustomsItem `json:"items"`
	TotalValue        int64         `json:"total_value"`
	Currency          string        `json:"currency"`
	DutyPaid          int64         `json:"duty_paid,omitempty"`
	StatusHistory     []StatusUpdate `json:"status_history,omitempty"`
	DocumentURL       string        `json:"document_url,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

// StatusUpdate represents a status update
type StatusUpdate struct {
	Timestamp   time.Time `json:"timestamp"`
	Status      string    `json:"status"`
	Description string    `json:"description,omitempty"`
	UpdatedBy   string    `json:"updated_by,omitempty"`
}
