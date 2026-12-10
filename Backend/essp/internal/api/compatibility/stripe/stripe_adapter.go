package stripe

import (
	"context"
	"fmt"

	"github.com/essp/essp/internal/core/provider"
	"github.com/essp/essp/internal/core/scenario"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/modules/payment"
	"github.com/google/uuid"
)

// StripeAdapter translates between Stripe API format and ESSP canonical model
type StripeAdapter struct {
	db       *database.Pool
	log      *logger.Logger
	svc      *payment.Service
	scenario *scenario.Engine
	registry *provider.Registry
}

// NewStripeAdapter creates a new Stripe compatibility adapter
func NewStripeAdapter(db *database.Pool, log *logger.Logger, svc *payment.Service, scenarioEngine *scenario.Engine) *StripeAdapter {
	return &StripeAdapter{
		db:       db,
		log:      log,
		svc:      svc,
		scenario: scenarioEngine,
		registry: provider.NewRegistry(db),
	}
}

// CreatePaymentIntent handles POST /v1/payment_intents (Stripe compatible)
func (a *StripeAdapter) CreatePaymentIntent(ctx context.Context, tenantID, environmentID uuid.UUID, req *StripePaymentIntentRequest) (*StripePaymentIntentResponse, error) {
	// Look up provider configuration
	module, err := a.registry.GetModuleByCode(ctx, "payment")
	if err != nil {
		return nil, fmt.Errorf("payment module: %w", err)
	}

	pc, err := a.registry.GetActiveProviderConfig(ctx, tenantID, environmentID, module.ID)
	if err != nil {
		return nil, fmt.Errorf("provider config: %w", err)
	}

	// Convert Stripe request to ESSP request
	esspReq := a.toESSPCreateRequest(req)

	// Create transaction via ESSP service
	resp, err := a.svc.CreateTransaction(ctx, tenantID, environmentID, module.ID, pc.ProviderID, pc.ID, esspReq)
	if err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}

	// Convert ESSP response to Stripe format
	return a.toStripeResponse(resp, req), nil
}

// GetPaymentIntent handles GET /v1/payment_intents/:id (Stripe compatible)
func (a *StripeAdapter) GetPaymentIntent(ctx context.Context, tenantID uuid.UUID, paymentIntentID string) (*StripePaymentIntentResponse, error) {
	// Extract ESSP transaction ID from Stripe format (pi_xxx)
	esspID, err := a.extractESSPTransactionID(paymentIntentID)
	if err != nil {
		return nil, err
	}

	resp, err := a.svc.GetTransaction(ctx, tenantID, esspID)
	if err != nil {
		return nil, err
	}

	return a.toStripeResponseFromESSP(resp), nil
}

// CapturePaymentIntent handles POST /v1/payment_intents/:id/capture (Stripe compatible)
func (a *StripeAdapter) CapturePaymentIntent(ctx context.Context, tenantID uuid.UUID, paymentIntentID string, req *StripePaymentIntentCaptureRequest) (*StripePaymentIntentResponse, error) {
	esspID, err := a.extractESSPTransactionID(paymentIntentID)
	if err != nil {
		return nil, err
	}

	amount := req.AmountToCapture
	if amount == 0 {
		// Get full amount from transaction
		tx, err := a.svc.GetTransaction(ctx, tenantID, esspID)
		if err != nil {
			return nil, err
		}
		amount = tx.AmountMinor
	}

	captured, err := a.svc.CaptureTransaction(ctx, tenantID, esspID, amount)
	if err != nil {
		return nil, err
	}

	return a.toStripeResponseFromESSP(captured), nil
}

// CancelPaymentIntent handles POST /v1/payment_intents/:id/cancel (Stripe compatible)
func (a *StripeAdapter) CancelPaymentIntent(ctx context.Context, tenantID uuid.UUID, paymentIntentID string) (*StripePaymentIntentResponse, error) {
	esspID, err := a.extractESSPTransactionID(paymentIntentID)
	if err != nil {
		return nil, err
	}

	voided, err := a.svc.VoidTransaction(ctx, tenantID, esspID)
	if err != nil {
		return nil, err
	}

	return a.toStripeResponseFromESSP(voided), nil
}

// CreateRefund handles POST /v1/refunds (Stripe compatible)
func (a *StripeAdapter) CreateRefund(ctx context.Context, tenantID uuid.UUID, req *StripeRefundRequest) (*StripeRefundResponse, error) {
	var paymentIntentID string
	if req.PaymentIntent != "" {
		paymentIntentID = req.PaymentIntent
	} else if req.Charge != "" {
		paymentIntentID = req.Charge
	} else {
		return nil, fmt.Errorf("payment_intent or charge is required")
	}

	esspID, err := a.extractESSPTransactionID(paymentIntentID)
	if err != nil {
		return nil, err
	}

	amount := req.Amount
	if amount == 0 {
		tx, err := a.svc.GetTransaction(ctx, tenantID, esspID)
		if err != nil {
			return nil, err
		}
		amount = tx.AmountMinor - tx.RefundedAmount
	}

	reason := req.Reason
	if reason == "" {
		reason = "requested_by_customer"
	}

	refunded, err := a.svc.RefundTransaction(ctx, tenantID, esspID, amount, reason)
	if err != nil {
		return nil, err
	}

	return a.toStripeRefundResponse(refunded, req, amount), nil
}

// ListRefunds handles GET /v1/refunds (Stripe compatible)
func (a *StripeAdapter) ListRefunds(ctx context.Context, tenantID uuid.UUID, paymentIntentID string) ([]*StripeRefundResponse, error) {
	// In a full implementation, this would query refund records
	// For now, return empty list
	return []*StripeRefundResponse{}, nil
}

// Private helper methods

func (a *StripeAdapter) toESSPCreateRequest(req *StripePaymentIntentRequest) payment.CreateTransactionRequest {
	paymentMethod := payment.PaymentMethodCreditCard
	if len(req.PaymentMethodTypes) > 0 {
		switch req.PaymentMethodTypes[0] {
		case "card":
			paymentMethod = payment.PaymentMethodCreditCard
		case "bank_transfer":
			paymentMethod = payment.PaymentMethodBankTransfer
		}
	}

	// Fall back to a generated reference when the caller does not supply one,
	// otherwise every intent would share the empty reference and be treated as
	// an idempotent replay of the first transaction.
	referenceID := req.Metadata["reference_id"]
	if referenceID == "" {
		referenceID = uuid.New().String()
	}

	return payment.CreateTransactionRequest{
		ReferenceID:   referenceID,
		AmountMinor:   req.Amount,
		Currency:      req.Currency,
		PaymentMethod: paymentMethod,
		Description:   req.Description,
		Metadata:      req.Metadata,
	}
}

func (a *StripeAdapter) toStripeResponse(resp *payment.TransactionResponse, req *StripePaymentIntentRequest) *StripePaymentIntentResponse {
	// Derive the Stripe-style ID from the ESSP transaction UUID so the ID
	// returned to the caller can be resolved back by extractESSPTransactionID.
	stripeID := "pi_" + resp.TransactionID

	status := "requires_payment_method"
	switch resp.Status {
	case payment.StatusAuthorized:
		status = "requires_capture"
	case payment.StatusCaptured:
		status = "succeeded"
	case payment.StatusFailed:
		status = "requires_payment_method"
	case payment.StatusVoided:
		status = "canceled"
	}

	captureMethod := "automatic"
	if req.Confirm {
		captureMethod = "manual"
	}

	return &StripePaymentIntentResponse{
		ID:                 stripeID,
		Object:             "payment_intent",
		Amount:             resp.AmountMinor,
		AmountCapturable:   resp.AmountMinor - resp.CapturedAmount,
		AmountReceived:     resp.CapturedAmount,
		CaptureMethod:      captureMethod,
		ClientSecret:       GenerateStripeClientSecret(stripeID),
		ConfirmationMethod: "automatic",
		Created:            UnixNow(),
		Currency:           resp.Currency,
		Customer:           req.Customer,
		Description:        resp.ReferenceID,
		Livemode:           false,
		Metadata:           resp.Metadata,
		PaymentMethod:      req.PaymentMethod,
		PaymentMethodTypes: req.PaymentMethodTypes,
		Status:             status,
		ReceiptEmail:       req.ReceiptEmail,
		Shipping:           req.Shipping,
	}
}

func (a *StripeAdapter) toStripeResponseFromESSP(resp *payment.TransactionResponse) *StripePaymentIntentResponse {
	stripeID := "pi_" + resp.TransactionID

	status := "requires_payment_method"
	switch resp.Status {
	case payment.StatusAuthorized:
		status = "requires_capture"
	case payment.StatusCaptured:
		status = "succeeded"
	case payment.StatusFailed:
		status = "requires_payment_method"
	case payment.StatusVoided:
		status = "canceled"
	case payment.StatusRefunded:
		status = "succeeded"
	}

	return &StripePaymentIntentResponse{
		ID:                 stripeID,
		Object:             "payment_intent",
		Amount:             resp.AmountMinor,
		AmountCapturable:   resp.AmountMinor - resp.CapturedAmount,
		AmountReceived:     resp.CapturedAmount,
		CaptureMethod:      "automatic",
		ClientSecret:       GenerateStripeClientSecret(stripeID),
		ConfirmationMethod: "automatic",
		Created:            resp.CreatedAt.Unix(),
		Currency:           resp.Currency,
		Description:        resp.ReferenceID,
		Livemode:           false,
		Metadata:           resp.Metadata,
		Status:             status,
	}
}

func (a *StripeAdapter) toStripeRefundResponse(resp *payment.TransactionResponse, req *StripeRefundRequest, amount int64) *StripeRefundResponse {
	stripeID := GenerateStripeRefundID()

	status := "succeeded"
	if resp.Status == payment.StatusFailed {
		status = "failed"
	}

	return &StripeRefundResponse{
		ID:            stripeID,
		Object:        "refund",
		Amount:        amount,
		Charge:        req.Charge,
		Created:       UnixNow(),
		Currency:      resp.Currency,
		Metadata:      req.Metadata,
		PaymentIntent: req.PaymentIntent,
		Reason:        req.Reason,
		Status:        status,
	}
}

func (a *StripeAdapter) extractESSPTransactionID(stripeID string) (uuid.UUID, error) {
	// Strip "pi_" prefix if present
	if len(stripeID) > 3 && stripeID[:3] == "pi_" {
		stripeID = stripeID[3:]
	}
	return uuid.Parse(stripeID)
}
