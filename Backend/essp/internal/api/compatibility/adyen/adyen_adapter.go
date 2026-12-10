package adyen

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

// AdyenAdapter translates between Adyen API format and ESSP canonical model
type AdyenAdapter struct {
	db       *database.Pool
	log      *logger.Logger
	svc      *payment.Service
	scenario *scenario.Engine
	registry *provider.Registry
}

// NewAdyenAdapter creates a new Adyen compatibility adapter
func NewAdyenAdapter(db *database.Pool, log *logger.Logger, svc *payment.Service, scenarioEngine *scenario.Engine) *AdyenAdapter {
	return &AdyenAdapter{
		db:       db,
		log:      log,
		svc:      svc,
		scenario: scenarioEngine,
		registry: provider.NewRegistry(db),
	}
}

// Pay handles POST /payments (Adyen compatible)
func (a *AdyenAdapter) Pay(ctx context.Context, tenantID, environmentID uuid.UUID, req *AdyenPaymentRequest) (*AdyenPaymentResponse, error) {
	// Look up provider configuration
	module, err := a.registry.GetModuleByCode(ctx, "payment")
	if err != nil {
		return nil, fmt.Errorf("payment module: %w", err)
	}

	pc, err := a.registry.GetActiveProviderConfig(ctx, tenantID, environmentID, module.ID)
	if err != nil {
		return nil, fmt.Errorf("provider config: %w", err)
	}

	// Convert Adyen request to ESSP request
	esspReq := a.toESSPCreateRequest(req)

	// Create transaction via ESSP service
	resp, err := a.svc.CreateTransaction(ctx, tenantID, environmentID, module.ID, pc.ProviderID, pc.ID, esspReq)
	if err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}

	// Convert ESSP response to Adyen format
	return a.toAdyenResponse(resp, req), nil
}

// GetPayment handles GET /payments/{id} (Adyen compatible - not standard Adyen, but useful)
func (a *AdyenAdapter) GetPayment(ctx context.Context, tenantID uuid.UUID, pspReference string) (*AdyenPaymentResponse, error) {
	// Extract ESSP transaction ID from Adyen PSP reference
	esspID, err := a.extractESSPTransactionID(pspReference)
	if err != nil {
		return nil, err
	}

	resp, err := a.svc.GetTransaction(ctx, tenantID, esspID)
	if err != nil {
		return nil, err
	}

	return a.toAdyenResponseFromESSP(resp), nil
}

// CapturePayment handles POST /payments/{id}/captures (Adyen compatible)
func (a *AdyenAdapter) CapturePayment(ctx context.Context, tenantID uuid.UUID, pspReference string, req *AdyenCaptureRequest) (*AdyenPaymentResponse, error) {
	esspID, err := a.extractESSPTransactionID(pspReference)
	if err != nil {
		return nil, err
	}

	amount := int64(0)
	if req.Amount != nil {
		amount = req.Amount.Value
	} else {
		// Get full amount from transaction
		tx, err := a.svc.GetTransaction(ctx, tenantID, esspID)
		if err != nil {
			return nil, err
		}
		amount = tx.AmountMinor - tx.CapturedAmount
	}

	captured, err := a.svc.CaptureTransaction(ctx, tenantID, esspID, amount)
	if err != nil {
		return nil, err
	}

	return a.toAdyenResponseFromESSP(captured), nil
}

// CancelPayment handles POST /payments/{id}/cancels (Adyen compatible)
func (a *AdyenAdapter) CancelPayment(ctx context.Context, tenantID uuid.UUID, pspReference string, req *AdyenCancelRequest) (*AdyenPaymentResponse, error) {
	esspID, err := a.extractESSPTransactionID(pspReference)
	if err != nil {
		return nil, err
	}

	voided, err := a.svc.VoidTransaction(ctx, tenantID, esspID)
	if err != nil {
		return nil, err
	}

	return a.toAdyenResponseFromESSP(voided), nil
}

// RefundPayment handles POST /payments/{id}/refunds (Adyen compatible)
func (a *AdyenAdapter) RefundPayment(ctx context.Context, tenantID uuid.UUID, pspReference string, req *AdyenRefundRequest) (*AdyenRefundResponse, error) {
	esspID, err := a.extractESSPTransactionID(pspReference)
	if err != nil {
		return nil, err
	}

	amount := int64(0)
	if req.Amount != nil {
		amount = req.Amount.Value
	} else {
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

	return a.toAdyenRefundResponse(refunded, req), nil
}

// Private helper methods

func (a *AdyenAdapter) toESSPCreateRequest(req *AdyenPaymentRequest) payment.CreateTransactionRequest {
	paymentMethod := payment.PaymentMethodCreditCard

	// Map Adyen payment method type to ESSP
	switch req.PaymentMethod.Type {
	case "scheme": // Card
		paymentMethod = payment.PaymentMethodCreditCard
	case "ideal":
		paymentMethod = payment.PaymentMethodBankTransfer
	case "sepa":
		paymentMethod = payment.PaymentMethodBankTransfer
	case "paypal":
		paymentMethod = payment.PaymentMethodWallet
	case "applepay", "googlepay":
		paymentMethod = payment.PaymentMethodWallet
	case "banktransfer", "banktransfer_ideal":
		paymentMethod = payment.PaymentMethodBankTransfer
	default:
		paymentMethod = payment.PaymentMethodCreditCard
	}

	// Build metadata from Adyen request
	metadata := map[string]string{
		"merchant_account":   req.MerchantAccount,
		"shopper_reference":  req.ShopperReference,
		"shopper_email":      req.ShopperEmail,
		"shopper_ip":         req.ShopperIP,
		"channel":            req.Channel,
		"origin":             req.Origin,
		"recurring_model":    req.RecurringProcessingModel,
		"merchant_order_ref": req.MerchantOrderReference,
	}

	// Copy additional data
	for k, v := range req.AdditionalData {
		metadata[k] = v
	}

	return payment.CreateTransactionRequest{
		ReferenceID:   req.Reference,
		AmountMinor:   req.Amount.Value,
		Currency:      req.Amount.Currency,
		PaymentMethod: paymentMethod,
		Description:   req.Reference,
		Metadata:      metadata,
	}
}

func (a *AdyenAdapter) toAdyenResponse(resp *payment.TransactionResponse, req *AdyenPaymentRequest) *AdyenPaymentResponse {
	// Derive the PSP reference from the ESSP transaction UUID so the reference
	// returned to the caller can be resolved back by extractESSPTransactionID.
	adyenRef := "ADYEN_" + resp.TransactionID

	resultCode := "Refused"
	switch resp.Status {
	case payment.StatusAuthorized:
		resultCode = "Authorised"
	case payment.StatusCaptured:
		resultCode = "Authorised"
	case payment.StatusFailed:
		resultCode = "Refused"
	case payment.StatusVoided:
		resultCode = "Cancelled"
	case payment.StatusPending:
		resultCode = "Pending"
	case payment.StatusRefunded:
		resultCode = "Authorised"
	}

	// Determine if 3DS action needed (simplified)
	var action *AdyenAction
	if req.PaymentMethod.Type == "scheme" && resultCode == "Authorised" {
		// In real implementation, check if 3DS is required
		// action = &AdyenAction{Type: "threeDS2", ...}
	}

	return &AdyenPaymentResponse{
		PSPReference:      adyenRef,
		ResultCode:        resultCode,
		AuthCode:          resp.AuthorizationRef,
		RefusalReason:     "",
		AdditionalData:    map[string]string{},
		Action:            action,
		MerchantReference: req.Reference,
		PaymentMethod: &AdyenPaymentMethod{
			Type:  req.PaymentMethod.Type,
			Brand: req.PaymentMethod.Brand,
		},
	}
}

func (a *AdyenAdapter) toAdyenResponseFromESSP(resp *payment.TransactionResponse) *AdyenPaymentResponse {
	resultCode := "Refused"
	switch resp.Status {
	case payment.StatusAuthorized:
		resultCode = "Authorised"
	case payment.StatusCaptured:
		resultCode = "Authorised"
	case payment.StatusFailed:
		resultCode = "Refused"
	case payment.StatusVoided:
		resultCode = "Cancelled"
	case payment.StatusPending:
		resultCode = "Pending"
	case payment.StatusRefunded:
		resultCode = "Authorised"
	}

	return &AdyenPaymentResponse{
		PSPReference:      "ADYEN_" + resp.TransactionID,
		ResultCode:        resultCode,
		AuthCode:          resp.AuthorizationRef,
		RefusalReason:     "",
		AdditionalData:    map[string]string{},
		MerchantReference: resp.ReferenceID,
	}
}

func (a *AdyenAdapter) toAdyenRefundResponse(resp *payment.TransactionResponse, req *AdyenRefundRequest) *AdyenRefundResponse {
	resultCode := "Received"
	if resp.Status == payment.StatusFailed {
		resultCode = "Refused"
	} else if resp.Status == payment.StatusRefunded {
		resultCode = "Refunded"
	}

	return &AdyenRefundResponse{
		PSPReference:   GenerateAdyenPSPReference(),
		ResultCode:     resultCode,
		RefusalReason:  "",
		AdditionalData: map[string]string{},
	}
}

func (a *AdyenAdapter) extractESSPTransactionID(pspReference string) (uuid.UUID, error) {
	// Strip "ADYEN_" prefix if present
	if len(pspReference) > 6 && pspReference[:6] == "ADYEN_" {
		pspReference = pspReference[6:]
	}
	return uuid.Parse(pspReference)
}
