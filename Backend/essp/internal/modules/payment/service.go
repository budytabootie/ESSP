package payment

import (
	"context"
	"errors"
	"fmt"

	"github.com/essp/essp/internal/core/scenario"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/google/uuid"
)

// EventPublisher publishes domain events (e.g. to the outbox for webhooks).
type EventPublisher interface {
	PublishEvent(ctx context.Context, tenantID, eventType string, payload map[string]interface{}) error
}

// Service handles payment business logic
type Service struct {
	repo      *Repository
	provider  Provider
	scenario  *scenario.Engine
	db        *database.Pool
	log       *logger.Logger
	publisher EventPublisher
}

// NewService creates a new payment service
func NewService(db *database.Pool, log *logger.Logger, scenarioEngine *scenario.Engine) *Service {
	return &Service{
		repo:     NewRepository(db),
		provider: NewMockProvider(),
		scenario: scenarioEngine,
		db:       db,
		log:      log,
	}
}

// SetEventPublisher wires an optional event publisher used to emit lifecycle
// events to the outbox. Safe to leave unset.
func (s *Service) SetEventPublisher(p EventPublisher) {
	s.publisher = p
}

// publish emits a lifecycle event if a publisher is configured. Failures are
// logged but never fail the business operation.
func (s *Service) publish(ctx context.Context, tenantID, environmentID uuid.UUID, eventType string, txID uuid.UUID, payload map[string]interface{}) {
	if s.publisher == nil {
		return
	}
	if payload == nil {
		payload = map[string]interface{}{}
	}
	payload["environment_id"] = environmentID.String()
	payload["resource_type"] = "payment_transaction"
	payload["resource_id"] = txID.String()
	if err := s.publisher.PublishEvent(ctx, tenantID.String(), eventType, payload); err != nil {
		s.log.Warn("publish event failed", "event_type", eventType, "transaction_id", txID, "error", err.Error())
	}
}

// CreateTransaction creates a new payment transaction
func (s *Service) CreateTransaction(ctx context.Context, tenantID, environmentID, moduleID, providerID, providerConfigID uuid.UUID, req CreateTransactionRequest) (*TransactionResponse, error) {
	// Check idempotency
	existing, err := s.repo.GetByReference(ctx, tenantID, req.ReferenceID)
	if err == nil && existing != nil {
		s.log.Info("idempotent request, returning existing transaction", "reference_id", req.ReferenceID)
		return s.toResponse(existing), nil
	}

	// Create transaction
	tx := NewTransaction(tenantID, environmentID, moduleID, providerID, providerConfigID, req)

	// Persist initial state
	if err := s.repo.Create(ctx, tx); err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}

	// Record event
	s.repo.RecordEvent(ctx, tenantID, tx.ID, "payment.created", "", StatusCreated, map[string]interface{}{
		"amount_minor": req.AmountMinor,
		"currency":     req.Currency,
	})

	// Execute authorization via scenario engine
	sc, err := s.scenario.Select(ctx, tenantID, environmentID, moduleID, "authorize", map[string]interface{}{
		"amount_minor": req.AmountMinor,
		"currency":     req.Currency,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	// Authorize
	resp, err := s.provider.Authorize(ctx, tx, sc)
	if err != nil {
		tx.TransitionTo(StatusFailed)
		s.repo.UpdateStatus(ctx, tx.ID, StatusFailed, "", 0, 0)
		s.repo.RecordEvent(ctx, tenantID, tx.ID, "payment.failed", StatusCreated, StatusFailed, map[string]interface{}{
			"error": err.Error(),
		})
		s.publish(ctx, tenantID, environmentID, "payment.failed", tx.ID, map[string]interface{}{
			"status":        string(StatusFailed),
			"error_message": err.Error(),
			"amount_minor":  req.AmountMinor,
			"currency":      req.Currency,
		})
		return nil, fmt.Errorf("authorize: %w", err)
	}

	if !resp.Success {
		tx.TransitionTo(resp.Status)
		s.repo.UpdateStatus(ctx, tx.ID, resp.Status, "", 0, 0)
		s.repo.RecordEvent(ctx, tenantID, tx.ID, "payment.failed", StatusCreated, resp.Status, map[string]interface{}{
			"error_code":    resp.ErrorCode,
			"error_message": resp.ErrorMessage,
		})
		s.publish(ctx, tenantID, environmentID, "payment.failed", tx.ID, map[string]interface{}{
			"status":        string(resp.Status),
			"error_code":    resp.ErrorCode,
			"error_message": resp.ErrorMessage,
			"amount_minor":  req.AmountMinor,
			"currency":      req.Currency,
		})
		return s.toResponse(tx), nil
	}

	// Success
	tx.AuthorizationRef = resp.AuthorizationRef
	tx.ProviderRef = resp.ProviderRef
	tx.TransitionTo(resp.Status)
	s.repo.UpdateStatus(ctx, tx.ID, resp.Status, resp.AuthorizationRef, 0, 0)
	s.repo.RecordEvent(ctx, tenantID, tx.ID, "payment.authorized", StatusCreated, resp.Status, resp.RawResponse)

	s.log.Info("payment authorized", "transaction_id", tx.ID, "auth_ref", resp.AuthorizationRef)
	s.publish(ctx, tenantID, environmentID, "payment.authorized", tx.ID, map[string]interface{}{
		"status":       string(resp.Status),
		"amount_minor": req.AmountMinor,
		"currency":     req.Currency,
	})
	return s.toResponse(tx), nil
}

// GetTransaction retrieves a transaction
func (s *Service) GetTransaction(ctx context.Context, tenantID, id uuid.UUID) (*TransactionResponse, error) {
	tx, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	return s.toResponse(tx), nil
}

// CaptureTransaction captures an authorized payment
func (s *Service) CaptureTransaction(ctx context.Context, tenantID, id uuid.UUID, amountMinor int64) (*TransactionResponse, error) {
	tx, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	if tx.Status != StatusAuthorized {
		return nil, fmt.Errorf("cannot capture: transaction status is %s", tx.Status)
	}

	if amountMinor == 0 {
		amountMinor = tx.AmountMinor
	}
	if amountMinor > tx.AmountMinor {
		return nil, errors.New("capture amount exceeds authorized amount")
	}

	prevStatus := tx.Status
	resp, err := s.provider.Capture(ctx, tx, amountMinor, nil)
	if err != nil {
		return nil, fmt.Errorf("capture: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("capture failed: %s", resp.ErrorMessage)
	}

	tx.CapturedAmountMinor = amountMinor
	tx.TransitionTo(resp.Status)
	s.repo.UpdateStatus(ctx, tx.ID, resp.Status, resp.AuthorizationRef, amountMinor, tx.RefundedAmountMinor)
	s.repo.RecordEvent(ctx, tenantID, tx.ID, "payment.captured", prevStatus, resp.Status, map[string]interface{}{
		"captured_amount": amountMinor,
	})
	s.publish(ctx, tenantID, tx.EnvironmentID, "payment.captured", tx.ID, map[string]interface{}{
		"status":          string(resp.Status),
		"captured_amount": amountMinor,
		"currency":        tx.Currency,
	})

	return s.toResponse(tx), nil
}

// VoidTransaction voids an authorized payment
func (s *Service) VoidTransaction(ctx context.Context, tenantID, id uuid.UUID) (*TransactionResponse, error) {
	tx, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	if tx.Status != StatusAuthorized && tx.Status != StatusCreated {
		return nil, fmt.Errorf("cannot void: transaction status is %s", tx.Status)
	}

	prevStatus := tx.Status
	resp, err := s.provider.Void(ctx, tx, nil)
	if err != nil {
		return nil, fmt.Errorf("void: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("void failed: %s", resp.ErrorMessage)
	}

	tx.TransitionTo(resp.Status)
	s.repo.UpdateStatus(ctx, tx.ID, resp.Status, resp.AuthorizationRef, tx.CapturedAmountMinor, tx.RefundedAmountMinor)
	s.repo.RecordEvent(ctx, tenantID, tx.ID, "payment.voided", prevStatus, resp.Status, nil)
	s.publish(ctx, tenantID, tx.EnvironmentID, "payment.voided", tx.ID, map[string]interface{}{
		"status": string(resp.Status),
	})

	return s.toResponse(tx), nil
}

// RefundTransaction refunds a captured payment
func (s *Service) RefundTransaction(ctx context.Context, tenantID, id uuid.UUID, amountMinor int64, reason string) (*TransactionResponse, error) {
	tx, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	if tx.Status != StatusCaptured {
		return nil, fmt.Errorf("cannot refund: transaction status is %s", tx.Status)
	}

	if amountMinor == 0 {
		amountMinor = tx.AmountMinor - tx.RefundedAmountMinor
	}
	if tx.RefundedAmountMinor+amountMinor > tx.CapturedAmountMinor {
		return nil, errors.New("refund amount exceeds captured amount")
	}

	prevStatus := tx.Status
	resp, err := s.provider.Refund(ctx, tx, amountMinor, reason, nil)
	if err != nil {
		return nil, fmt.Errorf("refund: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("refund failed: %s", resp.ErrorMessage)
	}

	tx.RefundedAmountMinor += amountMinor
	newStatus := StatusRefunded
	if tx.RefundedAmountMinor < tx.CapturedAmountMinor {
		newStatus = StatusCaptured // partial refund
	}
	tx.TransitionTo(newStatus)
	s.repo.UpdateStatus(ctx, tx.ID, newStatus, resp.AuthorizationRef, tx.CapturedAmountMinor, tx.RefundedAmountMinor)
	s.repo.RecordEvent(ctx, tenantID, tx.ID, "payment.refunded", prevStatus, newStatus, map[string]interface{}{
		"refunded_amount": amountMinor,
		"reason":          reason,
	})
	s.publish(ctx, tenantID, tx.EnvironmentID, "payment.refunded", tx.ID, map[string]interface{}{
		"status":          string(newStatus),
		"refunded_amount": amountMinor,
		"currency":        tx.Currency,
	})

	return s.toResponse(tx), nil
}

// toResponse converts Transaction to TransactionResponse
func (s *Service) toResponse(tx *Transaction) *TransactionResponse {
	return &TransactionResponse{
		TransactionID:    tx.ID.String(),
		ReferenceID:      tx.ReferenceID,
		Status:           tx.Status,
		AmountMinor:      tx.AmountMinor,
		Currency:         tx.Currency,
		PaymentMethod:    tx.PaymentMethod,
		AuthorizationRef: tx.AuthorizationRef,
		CapturedAmount:   tx.CapturedAmountMinor,
		RefundedAmount:   tx.RefundedAmountMinor,
		Environment:      "simulation",
		CreatedAt:        tx.CreatedAt,
		UpdatedAt:        tx.UpdatedAt,
		Metadata:         tx.Metadata,
	}
}
