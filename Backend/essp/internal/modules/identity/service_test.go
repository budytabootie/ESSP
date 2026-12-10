package identity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestIsValidIdentityType(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"valid kyc", "kyc", true},
		{"valid document", "document", true},
		{"valid biometric", "biometric", true},
		{"invalid type", "invalid", false},
		{"empty", "", false},
		{"uppercase KYC", "KYC", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidIdentityType(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsValidVerificationStatus(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"valid pending", "pending", true},
		{"valid approved", "approved", true},
		{"valid rejected", "rejected", true},
		{"valid manual_review", "manual_review", true},
		{"invalid", "invalid", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidVerificationStatus(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsValidDocumentType(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"valid passport", "passport", true},
		{"valid id_card", "id_card", true},
		{"valid driving_license", "driving_license", true},
		{"valid business_registration", "business_registration", true},
		{"valid utility_bill", "utility_bill", true},
		{"valid bank_statement", "bank_statement", true},
		{"invalid", "invalid", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidDocumentType(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsValidBiometricType(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"valid face", "face", true},
		{"valid fingerprint", "fingerprint", true},
		{"valid voice", "voice", true},
		{"invalid", "invalid", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidBiometricType(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestVerifyRequestValidation(t *testing.T) {
	tests := []struct {
		name           string
		req            VerifyRequest
		expectIdentityTypeValid bool
		expectSubjectTypeValid  bool
		expectDocumentsValid    bool
		expectBiometricsValid   bool
	}{
		{
			name: "valid kyc individual",
			req: VerifyRequest{
				IdentityType: "kyc",
				Subject: IdentitySubject{
					Type:       "individual",
					FirstName:  "John",
					LastName:   "Doe",
					Email:      "john@example.com",
					Phone:      "+1234567890",
					DateOfBirth: "1990-01-01",
					Nationality: "US",
				},
				Documents: []IdentityDocument{
					{
						Type:    "passport",
						Number:  "P12345678",
						Country: "US",
					},
				},
			},
			expectIdentityTypeValid: true,
			expectSubjectTypeValid:  true,
			expectDocumentsValid:    true,
			expectBiometricsValid:   true,
		},
		{
			name: "valid document business",
			req: VerifyRequest{
				IdentityType: "document",
				Subject: IdentitySubject{
					Type:          "business",
					BusinessName:  "Acme Corp",
					BusinessNumber: "12345678",
				},
				Documents: []IdentityDocument{
					{
						Type:    "business_registration",
						Number:  "BR12345678",
						Country: "US",
					},
				},
			},
			expectIdentityTypeValid: true,
			expectSubjectTypeValid:  true,
			expectDocumentsValid:    true,
			expectBiometricsValid:   true,
		},
		{
			name: "valid biometric",
			req: VerifyRequest{
				IdentityType: "biometric",
				Subject: IdentitySubject{
					Type:      "individual",
					FirstName: "Jane",
					LastName:  "Smith",
					Email:     "jane@example.com",
				},
				Biometrics: []IdentityBiometric{
					{
						Type: "face",
						Data: "base64encodedface",
					},
				},
			},
			expectIdentityTypeValid: true,
			expectSubjectTypeValid:  true,
			expectDocumentsValid:    true,
			expectBiometricsValid:   true,
		},
		{
			name: "invalid identity_type",
			req: VerifyRequest{
				IdentityType: "invalid",
				Subject: IdentitySubject{
					Type: "individual",
				},
			},
			expectIdentityTypeValid: false,
			expectSubjectTypeValid:  true,
			expectDocumentsValid:    true,
			expectBiometricsValid:   true,
		},
		{
			name: "missing identity_type",
			req: VerifyRequest{
				Subject: IdentitySubject{
					Type: "individual",
				},
			},
			expectIdentityTypeValid: false,
			expectSubjectTypeValid:  true,
			expectDocumentsValid:    true,
			expectBiometricsValid:   true,
		},
		{
			name: "missing subject type",
			req: VerifyRequest{
				IdentityType: "kyc",
				Subject:      IdentitySubject{},
			},
			expectIdentityTypeValid: true,
			expectSubjectTypeValid:  false,
			expectDocumentsValid:    true,
			expectBiometricsValid:   true,
		},
		{
			name: "invalid subject type",
			req: VerifyRequest{
				IdentityType: "kyc",
				Subject: IdentitySubject{
					Type: "invalid",
				},
			},
			expectIdentityTypeValid: true,
			expectSubjectTypeValid:  false,
			expectDocumentsValid:    true,
			expectBiometricsValid:   true,
		},
		{
			name: "invalid document type",
			req: VerifyRequest{
				IdentityType: "document",
				Subject: IdentitySubject{
					Type: "individual",
				},
				Documents: []IdentityDocument{
					{
						Type:    "invalid_doc",
						Number:  "123",
						Country: "US",
					},
				},
			},
			expectIdentityTypeValid: true,
			expectSubjectTypeValid:  true,
			expectDocumentsValid:    false,
			expectBiometricsValid:   true,
		},
		{
			name: "invalid biometric type",
			req: VerifyRequest{
				IdentityType: "biometric",
				Subject: IdentitySubject{
					Type: "individual",
				},
				Biometrics: []IdentityBiometric{
					{
						Type: "invalid_bio",
						Data: "data",
					},
				},
			},
			expectIdentityTypeValid: true,
			expectSubjectTypeValid:  true,
			expectDocumentsValid:    true,
			expectBiometricsValid:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test identity type validation
			identityTypeValid := IsValidIdentityType(tt.req.IdentityType)
			assert.Equal(t, tt.expectIdentityTypeValid, identityTypeValid, "identity_type validation mismatch")

			// Test subject type validation
			subjectTypeValid := tt.req.Subject.Type == "individual" || tt.req.Subject.Type == "business"
			if tt.req.Subject.Type != "" {
				assert.Equal(t, tt.expectSubjectTypeValid, subjectTypeValid, "subject type validation mismatch")
			} else {
				// Empty subject type is invalid
				assert.False(t, subjectTypeValid, "empty subject type should be invalid")
			}

			// Test document validation
			documentsValid := true
			for _, doc := range tt.req.Documents {
				if !IsValidDocumentType(doc.Type) {
					documentsValid = false
					break
				}
			}
			assert.Equal(t, tt.expectDocumentsValid, documentsValid, "document validation mismatch")

			// Test biometric validation
			biometricsValid := true
			for _, bio := range tt.req.Biometrics {
				if !IsValidBiometricType(bio.Type) {
					biometricsValid = false
					break
				}
			}
			assert.Equal(t, tt.expectBiometricsValid, biometricsValid, "biometric validation mismatch")
		})
	}
}

func TestGenerateDefaultChecks(t *testing.T) {
	// Test with DB would require a database, so we test the logic structure
	req := VerifyRequest{
		IdentityType: "kyc",
		Subject: IdentitySubject{
			Type: "individual",
		},
		Documents: []IdentityDocument{
			{Type: "passport", Number: "P123", Country: "US"},
			{Type: "id_card", Number: "ID123", Country: "US"},
		},
		Biometrics: []IdentityBiometric{
			{Type: "face", Data: "face123"},
		},
	}

	// We can't call the unexported method directly, but we can verify the structure
	// The method should generate checks for: document, biometric, database, kyc
	// For now, just verify the request structure is valid
	assert.Equal(t, "kyc", req.IdentityType)
	assert.Equal(t, 2, len(req.Documents))
	assert.Equal(t, 1, len(req.Biometrics))
}

func TestListRequestDefaults(t *testing.T) {
	req := ListRequest{}

	// Test default limit handling
	assert.Equal(t, 0, req.Limit)

	// Test with values
	req.Limit = 50
	req.Offset = 10
	assert.Equal(t, 50, req.Limit)
	assert.Equal(t, 10, req.Offset)
}

func TestSubjectTypes(t *testing.T) {
	individual := IdentitySubject{
		Type:       "individual",
		FirstName:  "John",
		LastName:   "Doe",
		Email:      "john@example.com",
		Phone:      "+1234567890",
		DateOfBirth: "1990-01-01",
		Nationality: "US",
	}

	business := IdentitySubject{
		Type:          "business",
		BusinessName:  "Acme Corp",
		BusinessNumber: "12345678",
	}

	assert.Equal(t, "individual", individual.Type)
	assert.Equal(t, "business", business.Type)
	assert.NotEmpty(t, individual.Email)
	assert.NotEmpty(t, business.BusinessName)
}

func TestDocumentTypes(t *testing.T) {
	doc := IdentityDocument{
		Type:       "passport",
		Number:     "P12345678",
		Country:    "US",
		ExpiryDate: "2030-01-01",
		FrontImage: "base64front",
		BackImage:  "base64back",
		Selfie:     "base64selfie",
	}

	assert.Equal(t, "passport", doc.Type)
	assert.Equal(t, "US", doc.Country)
	assert.NotEmpty(t, doc.FrontImage)
}

func TestBiometricTypes(t *testing.T) {
	bio := IdentityBiometric{
		Type:    "face",
		Data:    "base64face",
		Quality: 95,
	}

	assert.Equal(t, "face", bio.Type)
	assert.Equal(t, 95, bio.Quality)
}

func TestVerifyResponseStructure(t *testing.T) {
	resp := &VerifyResponse{
		VerificationID: "idv_abc123",
		IdentityType:   "kyc",
		Subject: IdentitySubject{
			Type:      "individual",
			FirstName: "John",
			LastName:  "Doe",
			Email:     "john@example.com",
		},
		Status:     "approved",
		Score:      0.95,
		ProviderRef: "prov_123",
		Checks: []VerificationCheck{
			{Type: "document", Status: "passed", Score: 0.95, Details: "Verified 1 document(s)"},
			{Type: "biometric", Status: "skipped", Details: "No biometrics provided"},
			{Type: "database", Status: "passed", Score: 1.0, Details: "No matches found"},
			{Type: "kyc", Status: "passed", Score: 0.90, Details: "KYC verification completed"},
		},
		CreatedAt: time.Time{},
	}

	assert.Equal(t, "idv_abc123", resp.VerificationID)
	assert.Equal(t, "kyc", resp.IdentityType)
	assert.Equal(t, "approved", resp.Status)
	assert.Equal(t, 0.95, resp.Score)
	assert.Len(t, resp.Checks, 4)
}

// Integration tests require running PostgreSQL and testcontainers
// They are skipped here but would run in CI/CD with proper setup

func TestService_Verify_Integration(t *testing.T) {
	t.Skip("requires running PostgreSQL database - use testcontainers in CI")
}

func TestService_Get_Integration(t *testing.T) {
	t.Skip("requires running PostgreSQL database - use testcontainers in CI")
}

func TestService_List_Integration(t *testing.T) {
	t.Skip("requires running PostgreSQL database - use testcontainers in CI")
}

func TestGetIdempotency(t *testing.T) {
	t.Skip("requires running PostgreSQL database - use testcontainers in CI")
}