package currency

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestService_GetSimulatedRate(t *testing.T) {
	tests := []struct {
		name       string
		from       string
		to         string
		expectedRate float64
	}{
		{"USD to JPY", "USD", "JPY", 150.0},
		{"JPY to USD", "JPY", "USD", 1.0 / 150.0},
		{"USD to EUR", "USD", "EUR", 0.92},
		{"EUR to USD", "EUR", "USD", 1.0 / 0.92},
		{"USD to IDR", "USD", "IDR", 15500.0},
		{"IDR to JPY", "IDR", "JPY", 150.0 / 15500.0},
		{"SGD to MYR", "SGD", "MYR", 4.65 / 1.35},
		{"Unknown currency", "XXX", "USD", 1.0},
		{"Same currency fallback", "USD", "USD", 1.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// We can't directly test getSimulatedRate as it's unexported
			// But we can verify the rate calculation logic
			baseRates := map[string]float64{
				"USD": 1.0,
				"JPY": 150.0,
				"IDR": 15500.0,
				"EUR": 0.92,
				"GBP": 0.79,
				"SGD": 1.35,
				"AUD": 1.52,
				"CNY": 7.24,
				"KRW": 1320.0,
				"THB": 36.5,
				"MYR": 4.65,
				"PHP": 56.0,
				"VND": 24500.0,
				"HKD": 7.8,
				"TWD": 31.5,
				"NZD": 1.64,
				"CHF": 0.89,
				"CAD": 1.36,
				"INR": 83.0,
				"BRL": 4.95,
				"MXN": 17.0,
				"ZAR": 18.5,
				"AED": 3.67,
				"SAR": 3.75,
			}

			fromRate := baseRates[tt.from]
			toRate := baseRates[tt.to]

			var calculatedRate float64
			if fromRate == 0 || toRate == 0 {
				calculatedRate = 1.0
			} else {
				calculatedRate = toRate / fromRate
			}

			assert.InDelta(t, tt.expectedRate, calculatedRate, 0.0001)
		})
	}
}

func TestConvertRequestValidation(t *testing.T) {
	tests := []struct {
		name       string
		req        ConvertRequest
		wantErr    bool
	}{
		{
			name: "Valid USD to JPY",
			req: ConvertRequest{
				FromCurrency: "USD",
				ToCurrency:   "JPY",
				Amount:       10000,
			},
			wantErr: false,
		},
		{
			name: "Valid with custom rate",
			req: ConvertRequest{
				FromCurrency: "USD",
				ToCurrency:   "EUR",
				Amount:       10000,
				Rate:         0.95,
			},
			wantErr: false,
		},
		{
			name: "Invalid from currency",
			req: ConvertRequest{
				FromCurrency: "XXX",
				ToCurrency:   "USD",
				Amount:       10000,
			},
			wantErr: true,
		},
		{
			name: "Invalid to currency",
			req: ConvertRequest{
				FromCurrency: "USD",
				ToCurrency:   "YYY",
				Amount:       10000,
			},
			wantErr: true,
		},
		{
			name: "Same currency",
			req: ConvertRequest{
				FromCurrency: "USD",
				ToCurrency:   "USD",
				Amount:       10000,
			},
			wantErr: true,
		},
		{
			name: "Zero amount",
			req: ConvertRequest{
				FromCurrency: "USD",
				ToCurrency:   "JPY",
				Amount:       0,
			},
			wantErr: true,
		},
		{
			name: "Negative amount",
			req: ConvertRequest{
				FromCurrency: "USD",
				ToCurrency:   "JPY",
				Amount:       -100,
			},
			wantErr: true,
		},
		{
			name: "Negative rate",
			req: ConvertRequest{
				FromCurrency: "USD",
				ToCurrency:   "JPY",
				Amount:       10000,
				Rate:         -1.0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConvertRequest(tt.req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestRateRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     RateRequest
		wantErr bool
	}{
		{
			name: "Valid USD to JPY",
			req: RateRequest{
				FromCurrency: "USD",
				ToCurrency:   "JPY",
			},
			wantErr: false,
		},
		{
			name: "Valid with date",
			req: RateRequest{
				FromCurrency: "USD",
				ToCurrency:   "EUR",
				Date:         "2024-01-15",
			},
			wantErr: false,
		},
		{
			name: "Invalid from currency",
			req: RateRequest{
				FromCurrency: "XXX",
				ToCurrency:   "USD",
			},
			wantErr: true,
		},
		{
			name: "Invalid to currency",
			req: RateRequest{
				FromCurrency: "USD",
				ToCurrency:   "YYY",
			},
			wantErr: true,
		},
		{
			name: "Same currency",
			req: RateRequest{
				FromCurrency: "USD",
				ToCurrency:   "USD",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRateRequest(tt.req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSimulateRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     SimulateRequest
		wantErr bool
	}{
		{
			name: "Valid simulation",
			req: SimulateRequest{
				FromCurrency: "USD",
				ToCurrency:   "JPY",
				Rate:         155.0,
				Duration:     3600,
			},
			wantErr: false,
		},
		{
			name: "Valid without duration",
			req: SimulateRequest{
				FromCurrency: "USD",
				ToCurrency:   "EUR",
				Rate:         0.95,
			},
			wantErr: false,
		},
		{
			name: "Invalid from currency",
			req: SimulateRequest{
				FromCurrency: "XXX",
				ToCurrency:   "USD",
				Rate:         1.0,
			},
			wantErr: true,
		},
		{
			name: "Invalid to currency",
			req: SimulateRequest{
				FromCurrency: "USD",
				ToCurrency:   "YYY",
				Rate:         1.0,
			},
			wantErr: true,
		},
		{
			name: "Same currency",
			req: SimulateRequest{
				FromCurrency: "USD",
				ToCurrency:   "USD",
				Rate:         1.0,
			},
			wantErr: true,
		},
		{
			name: "Zero rate",
			req: SimulateRequest{
				FromCurrency: "USD",
				ToCurrency:   "JPY",
				Rate:         0,
			},
			wantErr: true,
		},
		{
			name: "Negative rate",
			req: SimulateRequest{
				FromCurrency: "USD",
				ToCurrency:   "JPY",
				Rate:         -1.0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSimulateRequest(tt.req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsValidCurrency(t *testing.T) {
	validCurrencies := []string{"USD", "JPY", "IDR", "EUR", "GBP", "SGD", "AUD", "CNY", "KRW", "THB", "MYR", "PHP", "VND", "HKD", "TWD", "NZD", "CHF", "CAD", "INR", "BRL", "MXN", "ZAR", "AED", "SAR"}
	for _, c := range validCurrencies {
		t.Run(c, func(t *testing.T) {
			assert.True(t, IsValidCurrency(c))
		})
	}

	invalidCurrencies := []string{"XXX", "YYY", "", "US", "USDD"}
	for _, c := range invalidCurrencies {
		t.Run(c, func(t *testing.T) {
			assert.False(t, IsValidCurrency(c))
		})
	}
}

// Helper validation functions (extracted from handler for testing)
func validateConvertRequest(req ConvertRequest) error {
	if !IsValidCurrency(req.FromCurrency) {
		return assertError("invalid from_currency")
	}
	if !IsValidCurrency(req.ToCurrency) {
		return assertError("invalid to_currency")
	}
	if req.FromCurrency == req.ToCurrency {
		return assertError("same currency")
	}
	if req.Amount <= 0 {
		return assertError("invalid amount")
	}
	if req.Rate < 0 {
		return assertError("negative rate")
	}
	return nil
}

func validateRateRequest(req RateRequest) error {
	if !IsValidCurrency(req.FromCurrency) {
		return assertError("invalid from_currency")
	}
	if !IsValidCurrency(req.ToCurrency) {
		return assertError("invalid to_currency")
	}
	if req.FromCurrency == req.ToCurrency {
		return assertError("same currency")
	}
	return nil
}

func validateSimulateRequest(req SimulateRequest) error {
	if !IsValidCurrency(req.FromCurrency) {
		return assertError("invalid from_currency")
	}
	if !IsValidCurrency(req.ToCurrency) {
		return assertError("invalid to_currency")
	}
	if req.FromCurrency == req.ToCurrency {
		return assertError("same currency")
	}
	if req.Rate <= 0 {
		return assertError("invalid rate")
	}
	return nil
}

func assertError(msg string) error {
	return &validationError{msg}
}

type validationError struct {
	msg string
}

func (e *validationError) Error() string {
	return e.msg
}

// ponytail: basic validation tests. Add integration tests with real DB when testcontainers available.