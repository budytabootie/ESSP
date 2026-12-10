package shipping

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

// GetQuotes returns shipping quotes
func (s *Service) GetQuotes(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req QuoteRequest) (*QuoteResponse, error) {
	quoteID := "quote_" + uuid.New().String()[:12]

	// Mock shipping rates
	rates := []ShippingRate{
		{
			ServiceCode:  "STANDARD",
			ServiceName:  "Standard Shipping",
			Cost:         50000, // 500 JPY
			Currency:     "JPY",
			DeliveryDays: 7,
			Carrier:      "Japan Post",
		},
		{
			ServiceCode:  "EXPRESS",
			ServiceName:  "Express Shipping",
			Cost:         120000, // 1200 JPY
			Currency:     "JPY",
			DeliveryDays: 3,
			Carrier:      "DHL",
		},
	}

	resp := &QuoteResponse{
		QuoteID:      quoteID,
		OrderID:      req.OrderID,
		Rates:        rates,
		Currency:     "JPY",
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		CalculatedAt: time.Now(),
	}

	// Save transaction
	_, err := s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, req.OrderID, quoteID, "completed", req, resp, time.Now(), time.Now())

	return resp, err
}

// CreateShipment creates a shipment
func (s *Service) CreateShipment(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req CreateShipmentRequest) (*ShipmentResponse, error) {
	shipmentID := "ship_" + uuid.New().String()[:12]
	trackingNumber := "TRK" + uuid.New().String()[:10]

	resp := &ShipmentResponse{
		ShipmentID:        shipmentID,
		OrderID:           req.OrderID,
		TrackingNumber:    trackingNumber,
		LabelURL:          "https://labels.example.com/" + shipmentID + ".pdf",
		Status:            "created",
		ServiceCode:       req.ServiceCode,
		Carrier:           "Japan Post",
		Cost:              50000,
		Currency:          "JPY",
		EstimatedDelivery: time.Now().Add(7 * 24 * time.Hour),
		CreatedAt:         time.Now(),
	}

	// Save to shipping_shipments table
	_, err := s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, req.OrderID, shipmentID, "created", req, resp, time.Now(), time.Now())

	return resp, err
}

// GetShipment gets shipment details
func (s *Service) GetShipment(ctx context.Context, tenantID, envID uuid.UUID, shipmentID string) (*GetShipmentResponse, error) {
	// Mock tracking events
	resp := &GetShipmentResponse{
		ShipmentID:     shipmentID,
		OrderID:        "order_123",
		TrackingNumber: "TRK" + shipmentID[:10],
		Status:         "in_transit",
		Carrier:        "Japan Post",
		Origin: Address{
			Country: "ID",
			City:    "Jakarta",
		},
		Destination: Address{
			Country: "JP",
			City:    "Tokyo",
		},
		TrackingEvents: []TrackingEvent{
			{
				Timestamp:   time.Now().Add(-48 * time.Hour),
				Status:      "picked_up",
				Location:    "Jakarta, ID",
				Description: "Package picked up",
			},
			{
				Timestamp:   time.Now().Add(-24 * time.Hour),
				Status:      "in_transit",
				Location:    "Singapore, SG",
				Description: "In transit",
			},
		},
		EstimatedDelivery: time.Now().Add(5 * 24 * time.Hour),
		CreatedAt:         time.Now().Add(-48 * time.Hour),
		UpdatedAt:         time.Now(),
	}

	return resp, nil
}

// ponytail: mock shipping with fixed rates. Add real carrier integration, rate shopping when needed.
