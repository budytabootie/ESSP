package compliance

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

// Validate performs food compliance validation
func (s *Service) Validate(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req ValidationRequest) (*ValidationResponse, error) {
	validationID := "valid_" + uuid.New().String()[:12]

	// Mock validation - check for restricted items
	var results []ProductValidation
	overallRisk := "low"

	for _, product := range req.Products {
		result := ProductValidation{
			ProductID:   product.ProductID,
			ProductName: product.Name,
			Status:      "approved",
			Issues:      []Issue{},
		}

		// Mock: meat products require more docs
		if product.Category == "meat" {
			result.RequiredDocs = []string{"Veterinary Health Certificate", "Halal Certificate"}
			result.Issues = append(result.Issues, Issue{
				Severity:    "warning",
				Code:        "MEAT_IMPORT_REQS",
				Description: "Meat products require additional documentation",
				Regulation:  "Japan Food Safety Act",
			})
			overallRisk = "medium"
		}

		// Mock: check allergens
		for _, allergen := range product.Allergens {
			if allergen == "peanut" {
				result.Issues = append(result.Issues, Issue{
					Severity:    "info",
					Code:        "ALLERGEN_DISCLOSURE",
					Description: "Allergen disclosure required on packaging",
					Regulation:  "Japan Food Labeling Act",
				})
			}
		}

		results = append(results, result)
	}

	resp := &ValidationResponse{
		ValidationID: validationID,
		OrderID:      req.OrderID,
		Status:       "approved",
		Results:      results,
		OverallRisk:  overallRisk,
		ValidatedAt:  time.Now(),
	}

	// Save transaction
	_, err := s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, req.OrderID, validationID, "completed", req, resp, time.Now(), time.Now())

	return resp, err
}

// CreateNotification creates a compliance notification
func (s *Service) CreateNotification(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req CreateNotificationRequest) (*NotificationResponse, error) {
	notificationID := "notif_" + uuid.New().String()[:12]

	resp := &NotificationResponse{
		NotificationID: notificationID,
		OrderID:        req.OrderID,
		Type:           req.Type,
		Severity:       req.Severity,
		Status:         "sent",
		SentTo:         len(req.Recipients),
		CreatedAt:      time.Now(),
	}

	// Save transaction
	_, err := s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, req.OrderID, notificationID, "sent", req, resp, time.Now(), time.Now())

	return resp, err
}

// GetNotification gets notification details
func (s *Service) GetNotification(ctx context.Context, tenantID, envID uuid.UUID, notificationID string) (*GetNotificationResponse, error) {
	// Mock notification status
	now := time.Now()
	resp := &GetNotificationResponse{
		NotificationID: notificationID,
		OrderID:        "order_123",
		Type:           "alert",
		Severity:       "medium",
		Subject:        "Food Safety Alert",
		Message:        "Additional documentation required for import clearance",
		Status:         "sent",
		Recipients: []RecipientStatus{
			{Email: "importer@example.com", Status: "delivered", DeliveredAt: &now},
			{Email: "compliance@example.com", Status: "opened", DeliveredAt: &now, OpenedAt: &now},
		},
		CreatedAt: time.Now().Add(-1 * time.Hour),
		SentAt:    &now,
	}

	return resp, nil
}

// ponytail: mock compliance with basic rules. Add real food safety DB, regulation engine when needed.
