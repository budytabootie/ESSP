package payment

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/essp/essp/internal/core/scenario"
	"github.com/google/uuid"
)

// Provider interface for payment providers
type Provider interface {
	Authorize(ctx context.Context, tx *Transaction, sc *scenario.ExecutionContext) (*ProviderResponse, error)
	Capture(ctx context.Context, tx *Transaction, amountMinor int64, sc *scenario.ExecutionContext) (*ProviderResponse, error)
	Void(ctx context.Context, tx *Transaction, sc *scenario.ExecutionContext) (*ProviderResponse, error)
	Refund(ctx context.Context, tx *Transaction, amountMinor int64, reason string, sc *scenario.ExecutionContext) (*ProviderResponse, error)
	GetTransaction(ctx context.Context, tx *Transaction, sc *scenario.ExecutionContext) (*ProviderResponse, error)
}

// ProviderResponse represents provider response
type ProviderResponse struct {
	Success           bool
	Status            TransactionStatus
	AuthorizationRef  string
	ProviderRef       string
	ErrorCode         string
	ErrorMessage      string
	RawResponse       map[string]interface{}
}

// MockProvider simulates a payment provider for testing
type MockProvider struct {
	name string
}

// NewMockProvider creates a new mock payment provider
func NewMockProvider() *MockProvider {
	return &MockProvider{name: "mock_payment"}
}

// Name returns provider name
func (p *MockProvider) Name() string {
	return p.name
}

// Authorize simulates payment authorization
func (p *MockProvider) Authorize(ctx context.Context, tx *Transaction, sc *scenario.ExecutionContext) (*ProviderResponse, error) {
	// Apply scenario if provided
	if sc != nil && sc.ResolvedConfig != nil {
		return p.applyScenario(ctx, tx, sc, "authorize")
	}

	// Default behavior: authorize success
	authRef := fmt.Sprintf("auth_mock_%s", uuid.New().String()[:8])
	return &ProviderResponse{
		Success:          true,
		Status:           StatusAuthorized,
		AuthorizationRef: authRef,
		ProviderRef:      authRef,
		RawResponse: map[string]interface{}{
			"provider":     "mock",
			"authorized_at": time.Now().UTC().Format(time.RFC3339),
		},
	}, nil
}

// Capture simulates payment capture
func (p *MockProvider) Capture(ctx context.Context, tx *Transaction, amountMinor int64, sc *scenario.ExecutionContext) (*ProviderResponse, error) {
	if sc != nil && sc.ResolvedConfig != nil {
		return p.applyScenario(ctx, tx, sc, "capture")
	}

	captureRef := fmt.Sprintf("cap_mock_%s", uuid.New().String()[:8])
	return &ProviderResponse{
		Success:          true,
		Status:           StatusCaptured,
		AuthorizationRef: tx.AuthorizationRef,
		ProviderRef:      captureRef,
		RawResponse: map[string]interface{}{
			"provider":       "mock",
			"captured_at":    time.Now().UTC().Format(time.RFC3339),
			"captured_amount": amountMinor,
		},
	}, nil
}

// Void simulates payment void
func (p *MockProvider) Void(ctx context.Context, tx *Transaction, sc *scenario.ExecutionContext) (*ProviderResponse, error) {
	if sc != nil && sc.ResolvedConfig != nil {
		return p.applyScenario(ctx, tx, sc, "void")
	}

	voidRef := fmt.Sprintf("void_mock_%s", uuid.New().String()[:8])
	return &ProviderResponse{
		Success:          true,
		Status:           StatusVoided,
		AuthorizationRef: tx.AuthorizationRef,
		ProviderRef:      voidRef,
		RawResponse: map[string]interface{}{
			"provider":  "mock",
			"voided_at": time.Now().UTC().Format(time.RFC3339),
		},
	}, nil
}

// Refund simulates payment refund
func (p *MockProvider) Refund(ctx context.Context, tx *Transaction, amountMinor int64, reason string, sc *scenario.ExecutionContext) (*ProviderResponse, error) {
	if sc != nil && sc.ResolvedConfig != nil {
		return p.applyScenario(ctx, tx, sc, "refund")
	}

	refundRef := fmt.Sprintf("ref_mock_%s", uuid.New().String()[:8])
	return &ProviderResponse{
		Success:          true,
		Status:           StatusRefunded,
		AuthorizationRef: tx.AuthorizationRef,
		ProviderRef:      refundRef,
		RawResponse: map[string]interface{}{
			"provider":        "mock",
			"refunded_at":     time.Now().UTC().Format(time.RFC3339),
			"refunded_amount": amountMinor,
			"reason":          reason,
		},
	}, nil
}

// GetTransaction retrieves transaction status from provider
func (p *MockProvider) GetTransaction(ctx context.Context, tx *Transaction, sc *scenario.ExecutionContext) (*ProviderResponse, error) {
	return &ProviderResponse{
		Success:          true,
		Status:           tx.Status,
		AuthorizationRef: tx.AuthorizationRef,
		ProviderRef:      tx.AuthorizationRef,
		RawResponse: map[string]interface{}{
			"provider":  "mock",
			"status":    tx.Status,
			"retrieved_at": time.Now().UTC().Format(time.RFC3339),
		},
	}, nil
}

// applyScenario applies scenario configuration to response
func (p *MockProvider) applyScenario(ctx context.Context, tx *Transaction, sc *scenario.ExecutionContext, action string) (*ProviderResponse, error) {
	config := sc.ResolvedConfig

	// Check for forced failure
	if failRate, ok := config["failure_rate"].(float64); ok && failRate > 0 {
		if rand.Float64() < failRate {
			return &ProviderResponse{
				Success:      false,
				Status:       StatusFailed,
				ErrorCode:    "PROVIDER_ERROR",
				ErrorMessage: "Simulated provider failure",
			}, nil
		}
	}

	// Check for forced status
	if forcedStatus, ok := config["force_status"].(string); ok {
		return &ProviderResponse{
			Success:      forcedStatus != "failed",
			Status:       TransactionStatus(forcedStatus),
			ErrorCode:    config["error_code"].(string),
			ErrorMessage: config["error_message"].(string),
		}, nil
	}

	// Check for delay
	if delayMs, ok := config["delay_ms"].(float64); ok && delayMs > 0 {
		select {
		case <-time.After(time.Duration(delayMs) * time.Millisecond):
		case <-ctx.Done():
			return &ProviderResponse{
				Success:      false,
				Status:       StatusFailed,
				ErrorCode:    "TIMEOUT",
				ErrorMessage: "Request timeout",
			}, ctx.Err()
		}
	}

	// Default to action-specific success
	switch action {
	case "authorize":
		return p.Authorize(ctx, tx, nil)
	case "capture":
		return p.Capture(ctx, tx, tx.AmountMinor, nil)
	case "void":
		return p.Void(ctx, tx, nil)
	case "refund":
		return p.Refund(ctx, tx, tx.AmountMinor, "", nil)
	default:
		return p.Authorize(ctx, tx, nil)
	}
}