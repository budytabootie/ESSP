package customs

import (
	"testing"
)

func TestDutyCalculation(t *testing.T) {
	tests := []struct {
		name         string
		itemValue    int64
		expectedDuty int64
		dutyRate     float64
	}{
		{"5% duty on 100k", 100000, 5000, 0.05},
		{"5% duty on 1M", 1000000, 50000, 0.05},
		{"zero value", 0, 0, 0.05},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			duty := int64(float64(tt.itemValue) * tt.dutyRate)
			if duty != tt.expectedDuty {
				t.Errorf("expected duty %d, got %d", tt.expectedDuty, duty)
			}
		})
	}
}

func TestTotalFeesCalculation(t *testing.T) {
	itemValue := int64(100000)
	dutyRate := 0.05
	taxRate := 0.10
	handlingFee := int64(5000)

	duty := int64(float64(itemValue) * dutyRate)        // 5000
	tax := int64(float64(itemValue) * taxRate)          // 10000
	total := duty + tax + handlingFee                   // 20000

	if total != 20000 {
		t.Errorf("expected total 20000, got %d", total)
	}
}

func TestHSCodeValidation(t *testing.T) {
	tests := []struct {
		name    string
		hsCode  string
		wantErr bool
	}{
		{"valid 6-digit", "190230", false},
		{"valid 8-digit", "19023010", false},
		{"valid 10-digit", "1902301000", false},
		{"too short", "1902", true},
		{"invalid chars", "1902.30", true},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateHSCode(tt.hsCode)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateHSCode() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func validateHSCode(code string) error {
	if len(code) < 6 || len(code) > 10 {
		return ErrInvalidHSCode
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			return ErrInvalidHSCode
		}
	}
	return nil
}

var ErrInvalidHSCode = &ValidationError{Field: "hs_code", Message: "must be 6-10 digits"}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// ponytail: basic customs tests. Add country-specific rules, HS code lookup, FTA checks when needed.
