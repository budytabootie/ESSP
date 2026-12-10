package identity

import (
	"time"

	"github.com/google/uuid"
)

// VerifyRequest represents an identity verification request
type VerifyRequest struct {
	IdentityType string                 `json:"identity_type" validate:"required,oneof=kyc document biometric"` // kyc, document, biometric
	Subject      IdentitySubject        `json:"subject" validate:"required"`
	Documents    []IdentityDocument     `json:"documents,omitempty"`
	Biometrics   []IdentityBiometric    `json:"biometrics,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// IdentitySubject represents the subject being verified
type IdentitySubject struct {
	Type       string `json:"type" validate:"required,oneof=individual business"` // individual, business
	FirstName  string `json:"first_name,omitempty"`
	LastName   string `json:"last_name,omitempty"`
	Email      string `json:"email,omitempty"`
	Phone      string `json:"phone,omitempty"`
	DateOfBirth string `json:"date_of_birth,omitempty"` // YYYY-MM-DD
	Nationality string `json:"nationality,omitempty"`
	DocumentNumber string `json:"document_number,omitempty"`
	BusinessName   string `json:"business_name,omitempty"`
	BusinessNumber string `json:"business_number,omitempty"`
}

// IdentityDocument represents an identity document
type IdentityDocument struct {
	Type       string `json:"type" validate:"required"` // passport, id_card, driving_license, business_registration
	Number     string `json:"number" validate:"required"`
	Country    string `json:"country" validate:"required,len=2"`
	ExpiryDate string `json:"expiry_date,omitempty"` // YYYY-MM-DD
	FrontImage string `json:"front_image,omitempty"` // base64 or URL
	BackImage  string `json:"back_image,omitempty"`  // base64 or URL
	Selfie     string `json:"selfie,omitempty"`      // base64 or URL for face match
}

// IdentityBiometric represents biometric data
type IdentityBiometric struct {
	Type     string `json:"type" validate:"required,oneof=face fingerprint voice"` // face, fingerprint, voice
	Data     string `json:"data" validate:"required"` // base64 encoded biometric template
	Quality  int    `json:"quality,omitempty"` // 0-100 quality score
}

// VerifyResponse represents an identity verification response
type VerifyResponse struct {
	VerificationID string            `json:"verification_id"`
	IdentityType   string            `json:"identity_type"`
	Subject        IdentitySubject   `json:"subject"`
	Status         string            `json:"status"` // pending, approved, rejected, manual_review
	Score          float64           `json:"score,omitempty"` // 0.0-1.0 confidence score
	ProviderRef    string            `json:"provider_ref,omitempty"`
	Checks         []VerificationCheck `json:"checks,omitempty"`
	Error          string            `json:"error,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	CompletedAt    *time.Time        `json:"completed_at,omitempty"`
}

// VerificationCheck represents a single verification check result
type VerificationCheck struct {
	Type     string  `json:"type"`     // document, biometric, database, watchlist
	Status   string  `json:"status"`   // passed, failed, skipped
	Score    float64 `json:"score,omitempty"`
	Details  string  `json:"details,omitempty"`
}

// GetRequest represents a verification status request
type GetRequest struct {
	VerificationID string `json:"verification_id" validate:"required"`
}

// GetResponse represents a verification status response
type GetResponse struct {
	VerificationID string            `json:"verification_id"`
	IdentityType   string            `json:"identity_type"`
	Subject        IdentitySubject   `json:"subject"`
	Status         string            `json:"status"` // pending, approved, rejected, manual_review
	Score          float64           `json:"score,omitempty"`
	ProviderRef    string            `json:"provider_ref,omitempty"`
	Checks         []VerificationCheck `json:"checks,omitempty"`
	Error          string            `json:"error,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	CompletedAt    *time.Time        `json:"completed_at,omitempty"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// ListRequest represents a verification list request
type ListRequest struct {
	IdentityType string     `json:"identity_type,omitempty"`
	Status       string     `json:"status,omitempty"`
	SubjectType  string     `json:"subject_type,omitempty"` // individual, business
	Email        string     `json:"email,omitempty"`
	Limit        int        `json:"limit,omitempty"`
	Offset       int        `json:"offset,omitempty"`
	StartDate    *time.Time `json:"start_date,omitempty"`
	EndDate      *time.Time `json:"end_date,omitempty"`
}

// ListResponse represents a verification list response
type ListResponse struct {
	Verifications []GetResponse `json:"verifications"`
	Total         int           `json:"total"`
	Limit         int           `json:"limit"`
	Offset        int           `json:"offset"`
}

// Transaction represents an identity verification record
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

// Supported identity types
var SupportedIdentityTypes = map[string]bool{
	"kyc":        true,
	"document":   true,
	"biometric":  true,
}

func IsValidIdentityType(identityType string) bool {
	return SupportedIdentityTypes[identityType]
}

// Supported verification statuses
var SupportedVerificationStatuses = map[string]bool{
	"pending":        true,
	"approved":       true,
	"rejected":       true,
	"manual_review":  true,
}

func IsValidVerificationStatus(status string) bool {
	return SupportedVerificationStatuses[status]
}

// Supported document types
var SupportedDocumentTypes = map[string]bool{
	"passport":               true,
	"id_card":                true,
	"driving_license":        true,
	"business_registration":  true,
	"utility_bill":           true,
	"bank_statement":         true,
}

func IsValidDocumentType(docType string) bool {
	return SupportedDocumentTypes[docType]
}

// Supported biometric types
var SupportedBiometricTypes = map[string]bool{
	"face":       true,
	"fingerprint": true,
	"voice":      true,
}

func IsValidBiometricType(bioType string) bool {
	return SupportedBiometricTypes[bioType]
}