package compliance

import (
	"time"
)

// ValidationRequest represents food compliance validation request
type ValidationRequest struct {
	OrderID     string        `json:"order_id"`
	Origin      string        `json:"origin"`       // country code
	Destination string        `json:"destination"`  // country code
	Products    []FoodProduct `json:"products"`
}

// FoodProduct represents a food product for compliance check
type FoodProduct struct {
	ProductID   string   `json:"product_id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"` // dairy, meat, seafood, produce, etc
	Ingredients []string `json:"ingredients,omitempty"`
	Allergens   []string `json:"allergens,omitempty"`
	Origin      string   `json:"origin"`
	Certifications []string `json:"certifications,omitempty"` // halal, organic, etc
}

// ValidationResponse represents compliance validation response
type ValidationResponse struct {
	ValidationID string               `json:"validation_id"`
	OrderID      string               `json:"order_id"`
	Status       string               `json:"status"` // approved, rejected, pending
	Results      []ProductValidation  `json:"results"`
	OverallRisk  string               `json:"overall_risk"` // low, medium, high
	ValidatedAt  time.Time            `json:"validated_at"`
}

// ProductValidation represents validation result for one product
type ProductValidation struct {
	ProductID   string   `json:"product_id"`
	ProductName string   `json:"product_name"`
	Status      string   `json:"status"` // approved, rejected, requires_docs
	Issues      []Issue  `json:"issues,omitempty"`
	RequiredDocs []string `json:"required_documents,omitempty"`
	Restrictions []string `json:"restrictions,omitempty"`
}

// Issue represents a compliance issue
type Issue struct {
	Severity    string `json:"severity"` // critical, warning, info
	Code        string `json:"code"`
	Description string `json:"description"`
	Regulation  string `json:"regulation,omitempty"`
}

// CreateNotificationRequest represents create notification request
type CreateNotificationRequest struct {
	ValidationID string   `json:"validation_id,omitempty"`
	OrderID      string   `json:"order_id"`
	Type         string   `json:"type"` // alert, recall, warning
	Severity     string   `json:"severity"` // critical, high, medium, low
	Subject      string   `json:"subject"`
	Message      string   `json:"message"`
	Recipients   []string `json:"recipients"` // email addresses
	Products     []string `json:"products,omitempty"` // affected product IDs
}

// NotificationResponse represents notification response
type NotificationResponse struct {
	NotificationID string    `json:"notification_id"`
	OrderID        string    `json:"order_id"`
	Type           string    `json:"type"`
	Severity       string    `json:"severity"`
	Status         string    `json:"status"` // sent, pending, failed
	SentTo         int       `json:"sent_to"` // number of recipients
	CreatedAt      time.Time `json:"created_at"`
}

// GetNotificationResponse represents get notification response
type GetNotificationResponse struct {
	NotificationID string            `json:"notification_id"`
	OrderID        string            `json:"order_id"`
	Type           string            `json:"type"`
	Severity       string            `json:"severity"`
	Subject        string            `json:"subject"`
	Message        string            `json:"message"`
	Status         string            `json:"status"`
	Recipients     []RecipientStatus `json:"recipients,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	SentAt         *time.Time        `json:"sent_at,omitempty"`
}

// RecipientStatus represents delivery status per recipient
type RecipientStatus struct {
	Email      string     `json:"email"`
	Status     string     `json:"status"` // delivered, bounced, opened
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	OpenedAt    *time.Time `json:"opened_at,omitempty"`
}
