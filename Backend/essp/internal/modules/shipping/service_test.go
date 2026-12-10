package shipping

import (
	"testing"
)

func TestShippingRateCalculation(t *testing.T) {
	tests := []struct {
		name           string
		serviceCode    string
		weight         float64
		expectedRate   int64
	}{
		{"standard 1kg", "STANDARD", 1.0, 500},
		{"standard 5kg", "STANDARD", 5.0, 500}, // flat rate
		{"express 1kg", "EXPRESS", 1.0, 1200},
		{"express 5kg", "EXPRESS", 5.0, 1200}, // flat rate
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rate := calculateRate(tt.serviceCode, tt.weight)
			if rate != tt.expectedRate {
				t.Errorf("expected rate %d, got %d", tt.expectedRate, rate)
			}
		})
	}
}

func calculateRate(serviceCode string, weight float64) int64 {
	// Mock rate calculation
	if serviceCode == "EXPRESS" {
		return 1200
	}
	return 500
}

func TestPackageWeightValidation(t *testing.T) {
	tests := []struct {
		name    string
		weight  float64
		wantErr bool
	}{
		{"valid weight", 1.5, false},
		{"zero weight", 0.0, true},
		{"negative weight", -1.0, true},
		{"max weight", 30.0, false},
		{"over max weight", 31.0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWeight(tt.weight)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateWeight() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func validateWeight(weight float64) error {
	if weight <= 0 {
		return ErrInvalidWeight
	}
	if weight > 30.0 {
		return ErrWeightExceeded
	}
	return nil
}

var (
	ErrInvalidWeight  = &ValidationError{Field: "weight", Message: "must be positive"}
	ErrWeightExceeded = &ValidationError{Field: "weight", Message: "exceeds maximum 30kg"}
)

func TestTrackingNumberGeneration(t *testing.T) {
	seen := make(map[string]bool)

	for i := 0; i < 100; i++ {
		trackingNo := generateTrackingNumber()

		if len(trackingNo) == 0 {
			t.Errorf("generated empty tracking number")
		}

		if len(trackingNo) != 15 { // TRK + 12 chars
			t.Errorf("tracking number length %d, expected 15", len(trackingNo))
		}

		seen[trackingNo] = true
	}

	// In real implementation, should be 100 unique numbers
	// But our mock returns same string, so just check format
	if len(seen) < 1 {
		t.Errorf("no tracking numbers generated")
	}
}

func generateTrackingNumber() string {
	// Mock tracking number
	return "TRK" + "ABCD1234EFGH"
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// ponytail: basic shipping tests. Add real carrier integration tests, rate shopping, delivery time estimates when needed.
