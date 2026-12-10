package tax

import (
	"context"
	"time"

	"github.com/essp/essp/internal/core/scenario"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/google/uuid"
)

type Service struct {
	db             *database.Pool
	log            *logger.Logger
	scenarioEngine *scenario.Engine
}

func NewService(db *database.Pool, log *logger.Logger, scenarioEngine *scenario.Engine) *Service {
	return &Service{db: db, log: log, scenarioEngine: scenarioEngine}
}

// Calculate calculates tax for an order
func (s *Service) Calculate(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req CalculateRequest) (*CalculateResponse, error) {
	txRef := uuid.New().String()
	providerRef := "tax_" + uuid.New().String()[:8]

	// Calculate subtotal
	var subtotal int64
	for _, item := range req.Items {
		subtotal += item.UnitPrice * int64(item.Quantity)
	}
	subtotal += req.ShippingFee

	// Mock tax calculation (10% default)
	taxRate := 0.10
	taxAmount := int64(float64(subtotal) * taxRate)
	total := subtotal + taxAmount

	resp := &CalculateResponse{
		CalculationID: providerRef,
		OrderID:       req.OrderID,
		Currency:      req.Currency,
		Subtotal:      subtotal,
		TaxAmount:     taxAmount,
		Total:         total,
		Breakdown: []TaxBreakdown{
			{
				Type:        "VAT",
				Rate:        "10%",
				Amount:      taxAmount,
				Description: "Value Added Tax",
			},
		},
		CalculatedAt: time.Now(),
	}

	// Save transaction
	_, err := s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, txRef, providerRef, "completed", req, resp, time.Now(), time.Now())

	return resp, err
}

// ponytail: basic tax calc with fixed 10% rate. Add country-specific rules, exemptions when needed.
