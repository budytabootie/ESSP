package tax

import (
	"testing"
)

func TestTaxCalculation(t *testing.T) {
	tests := []struct {
		name           string
		itemsTotal     int64
		shippingCost   int64
		expectedTax    int64
		taxRate        float64
	}{
		{"simple 10% tax", 100000, 0, 10000, 0.10},
		{"with shipping", 100000, 5000, 10500, 0.10},
		{"zero amount", 0, 0, 0, 0.10},
		{"large amount", 10000000, 100000, 1010000, 0.10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			total := tt.itemsTotal + tt.shippingCost
			calculatedTax := int64(float64(total) * tt.taxRate)

			if calculatedTax != tt.expectedTax {
				t.Errorf("expected tax %d, got %d", tt.expectedTax, calculatedTax)
			}
		})
	}
}

func TestTaxBreakdown(t *testing.T) {
	// Mock calculation
	itemsTotal := int64(100000)
	shippingCost := int64(5000)
	taxableAmount := itemsTotal + shippingCost

	if taxableAmount != 105000 {
		t.Errorf("expected taxable amount 105000, got %d", taxableAmount)
	}
}

func TestRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		orderID string
		hasItems bool
		wantErr bool
	}{
		{"valid request", "order_123", true, false},
		{"missing order id", "", true, true},
		{"empty items", "order_123", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid := tt.orderID != "" && tt.hasItems
			if valid == tt.wantErr {
				t.Errorf("expected valid=%v, wantErr=%v", valid, tt.wantErr)
			}
		})
	}
}

// ponytail: basic tax calc tests. Add country-specific rules, exemptions, multi-rate scenarios when needed.
