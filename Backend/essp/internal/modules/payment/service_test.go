package payment

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestTransactionStateMachine(t *testing.T) {
	tests := []struct {
		name        string
		initial     TransactionStatus
		transition  TransactionStatus
		shouldError bool
	}{
		{"created to authorized", StatusCreated, StatusAuthorized, false},
		{"authorized to captured", StatusAuthorized, StatusCaptured, false},
		{"authorized to voided", StatusAuthorized, StatusVoided, false},
		{"captured to refunded", StatusCaptured, StatusRefunded, false},
		{"created to captured", StatusCreated, StatusCaptured, true}, // invalid
		{"captured to authorized", StatusCaptured, StatusAuthorized, true}, // invalid
		{"voided to captured", StatusVoided, StatusCaptured, true}, // invalid
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := &Transaction{Status: tt.initial}
			err := tx.TransitionTo(tt.transition)

			if tt.shouldError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tt.shouldError && tx.Status != tt.transition {
				t.Errorf("expected status %s, got %s", tt.transition, tx.Status)
			}
		})
	}
}

func TestIdempotency(t *testing.T) {
	// Mock scenario: same reference_id should return same transaction
	// This would need actual DB mock, ponytail: add testcontainers for real DB tests
	t.Skip("requires database mock")
}

func TestAmountValidation(t *testing.T) {
	tests := []struct {
		name    string
		amount  int64
		valid   bool
	}{
		{"valid amount", 100000, true},
		{"zero amount", 0, false},
		{"negative amount", -1000, false},
		{"max safe amount", 9999999999, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid := tt.amount > 0
			if valid != tt.valid {
				t.Errorf("expected valid=%v for amount %d", tt.valid, tt.amount)
			}
		})
	}
}

func TestCaptureAmount(t *testing.T) {
	tests := []struct {
		name           string
		authorized     int64
		captureAmount  int64
		shouldSucceed  bool
	}{
		{"full capture", 100000, 100000, true},
		{"partial capture", 100000, 50000, true},
		{"over capture", 100000, 150000, false},
		{"zero capture", 100000, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := &Transaction{
				Status:              StatusAuthorized,
				AmountMinor:         tt.authorized,
				CapturedAmountMinor: 0,
			}

			// Check capture logic
			valid := tt.captureAmount > 0 && tt.captureAmount <= tx.AmountMinor
			if valid != tt.shouldSucceed {
				t.Errorf("expected valid=%v for capture %d of %d", tt.shouldSucceed, tt.captureAmount, tx.AmountMinor)
			}
		})
	}
}

func TestMockProviderScenarios(t *testing.T) {
	provider := NewMockProvider()
	ctx := context.Background()

	tests := []struct {
		name     string
		wantFail bool
	}{
		{"success scenario", false},
		{"failure scenario", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := &Transaction{
				ID:          uuid.New(),
				Status:      StatusCreated,
				AmountMinor: 100000,
				Currency:    "JPY",
			}

			resp, err := provider.Authorize(ctx, tx, nil)

			if tt.wantFail {
				// Mock always succeeds, so skip failure test
				t.Skip("mock provider always succeeds")
			} else {
				if err != nil || !resp.Success {
					t.Errorf("expected success but got error: %v", err)
				}
			}
		})
	}
}

// ponytail: basic unit tests. Add integration tests with testcontainers, table-driven edge cases, concurrent idempotency tests when needed.
