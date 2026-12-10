package notification

import (
	"time"

	"github.com/google/uuid"
)

// SendRequest represents a notification send request
type SendRequest struct {
	Channel     string                 `json:"channel" validate:"required,oneof=email sms push webhook"` // email, sms, push, webhook
	Recipient   string                 `json:"recipient" validate:"required"`
	Subject     string                 `json:"subject,omitempty"`
	Body        string                 `json:"body" validate:"required"`
	TemplateID  string                 `json:"template_id,omitempty"`
	TemplateData map[string]interface{} `json:"template_data,omitempty"`
	Priority    string                 `json:"priority,omitempty"` // low, normal, high
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// SendResponse represents a notification send response
type SendResponse struct {
	NotificationID string    `json:"notification_id"`
	Channel        string    `json:"channel"`
	Recipient      string    `json:"recipient"`
	Status         string    `json:"status"` // queued, sent, failed
	ProviderRef    string    `json:"provider_ref,omitempty"`
	SentAt         *time.Time `json:"sent_at,omitempty"`
	Error          string    `json:"error,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// GetRequest represents a notification status request
type GetRequest struct {
	NotificationID string `json:"notification_id" validate:"required"`
}

// GetResponse represents a notification status response
type GetResponse struct {
	NotificationID string                 `json:"notification_id"`
	Channel        string                 `json:"channel"`
	Recipient      string                 `json:"recipient"`
	Subject        string                 `json:"subject,omitempty"`
	Body           string                 `json:"body,omitempty"`
	Status         string                 `json:"status"` // queued, sent, delivered, failed, bounced
	ProviderRef    string                 `json:"provider_ref,omitempty"`
	ProviderStatus string                 `json:"provider_status,omitempty"`
	SentAt         *time.Time             `json:"sent_at,omitempty"`
	DeliveredAt    *time.Time             `json:"delivered_at,omitempty"`
	FailedAt       *time.Time             `json:"failed_at,omitempty"`
	Error          string                 `json:"error,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// ListRequest represents a notification list request
type ListRequest struct {
	Channel    string     `json:"channel,omitempty"`
	Status     string     `json:"status,omitempty"`
	Recipient  string     `json:"recipient,omitempty"`
	Limit      int        `json:"limit,omitempty"`
	Offset     int        `json:"offset,omitempty"`
	StartDate  *time.Time `json:"start_date,omitempty"`
	EndDate    *time.Time `json:"end_date,omitempty"`
}

// ListResponse represents a notification list response
type ListResponse struct {
	Notifications []GetResponse `json:"notifications"`
	Total         int           `json:"total"`
	Limit         int           `json:"limit"`
	Offset        int           `json:"offset"`
}

// TemplateRequest represents a template management request
type TemplateRequest struct {
	TemplateID   string                 `json:"template_id" validate:"required"`
	Name         string                 `json:"name" validate:"required"`
	Channel      string                 `json:"channel" validate:"required,oneof=email sms push webhook"`
	Subject      string                 `json:"subject,omitempty"`
	Body         string                 `json:"body" validate:"required"`
	Variables    []string               `json:"variables,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// TemplateResponse represents a template response
type TemplateResponse struct {
	TemplateID string                 `json:"template_id"`
	Name       string                 `json:"name"`
	Channel    string                 `json:"channel"`
	Subject    string                 `json:"subject,omitempty"`
	Body       string                 `json:"body"`
	Variables  []string               `json:"variables,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

// Transaction represents a notification record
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

// Supported channels
var SupportedChannels = map[string]bool{
	"email":   true,
	"sms":     true,
	"push":    true,
	"webhook": true,
}

func IsValidChannel(channel string) bool {
	return SupportedChannels[channel]
}

// Supported priorities
var SupportedPriorities = map[string]bool{
	"low":    true,
	"normal": true,
	"high":   true,
}

func IsValidPriority(priority string) bool {
	if priority == "" {
		return true // default is normal
	}
	return SupportedPriorities[priority]
}