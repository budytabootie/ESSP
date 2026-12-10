package customs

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

// Assess calculates customs duties and taxes
func (s *Service) Assess(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req AssessmentRequest) (*AssessmentResponse, error) {
	assessmentID := "assess_" + uuid.New().String()[:12]

	// Mock customs calculation (5% duty + 10% tax)
	var totalValue int64
	for _, item := range req.Items {
		totalValue += item.UnitValue * int64(item.Quantity)
	}

	dutyAmount := int64(float64(totalValue) * 0.05)
	taxAmount := int64(float64(totalValue+dutyAmount) * 0.10)
	handlingFee := int64(5000) // flat 50 JPY

	resp := &AssessmentResponse{
		AssessmentID: assessmentID,
		OrderID:      req.OrderID,
		DutyAmount:   dutyAmount,
		TaxAmount:    taxAmount,
		TotalFees:    dutyAmount + taxAmount + handlingFee,
		Currency:     "JPY",
		Breakdown: []FeeBreakdown{
			{Type: "duty", Description: "Import Duty", Amount: dutyAmount, Rate: "5%"},
			{Type: "tax", Description: "Consumption Tax", Amount: taxAmount, Rate: "10%"},
			{Type: "handling", Description: "Customs Handling Fee", Amount: handlingFee},
		},
		RequiredDocs:       []string{"Commercial Invoice", "Packing List", "Certificate of Origin"},
		EstimatedClearance: "2-5 business days",
		CalculatedAt:       time.Now(),
	}

	// Save transaction
	_, err := s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, req.OrderID, assessmentID, "completed", req, resp, time.Now(), time.Now())

	return resp, err
}

// CreateDeclaration creates a customs declaration
func (s *Service) CreateDeclaration(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req CreateDeclarationRequest) (*DeclarationResponse, error) {
	declarationID := "decl_" + uuid.New().String()[:12]
	declarationNumber := "CN" + uuid.New().String()[:10]

	resp := &DeclarationResponse{
		DeclarationID:     declarationID,
		OrderID:           req.OrderID,
		DeclarationNumber: declarationNumber,
		Status:            "submitted",
		DocumentURL:       "https://docs.example.com/" + declarationID + ".pdf",
		CreatedAt:         time.Now(),
	}
	now := time.Now()
	resp.SubmittedAt = &now

	// Save transaction
	_, err := s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, req.OrderID, declarationID, "submitted", req, resp, time.Now(), time.Now())

	return resp, err
}

// GetDeclaration gets declaration details
func (s *Service) GetDeclaration(ctx context.Context, tenantID, envID uuid.UUID, declarationID string) (*GetDeclarationResponse, error) {
	// Mock declaration status
	resp := &GetDeclarationResponse{
		DeclarationID:     declarationID,
		OrderID:           "order_123",
		DeclarationNumber: "CN" + declarationID[:10],
		Status:            "cleared",
		Origin:            "ID",
		Destination:       "JP",
		Items:             []CustomsItem{},
		TotalValue:        1000000,
		Currency:          "JPY",
		DutyPaid:          150000,
		StatusHistory: []StatusUpdate{
			{Timestamp: time.Now().Add(-48 * time.Hour), Status: "submitted", Description: "Declaration submitted"},
			{Timestamp: time.Now().Add(-24 * time.Hour), Status: "under_review", Description: "Under customs review"},
			{Timestamp: time.Now(), Status: "cleared", Description: "Cleared for delivery"},
		},
		DocumentURL: "https://docs.example.com/" + declarationID + ".pdf",
		CreatedAt:   time.Now().Add(-48 * time.Hour),
		UpdatedAt:   time.Now(),
	}

	return resp, nil
}

// ponytail: mock customs with fixed rates. Add country-specific rules, HS code validation when needed.
