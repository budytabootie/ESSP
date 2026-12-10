package stripe

import (
	"encoding/json"
	"net/http"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// StripeHandler handles Stripe-compatible payment endpoints
type StripeHandler struct {
	adapter *StripeAdapter
	log     *logger.Logger
	db      *database.Pool
}

// NewStripeHandler creates a new Stripe compatibility handler
func NewStripeHandler(adapter *StripeAdapter, log *logger.Logger, db *database.Pool) *StripeHandler {
	return &StripeHandler{adapter: adapter, log: log, db: db}
}

// RegisterRoutes registers Stripe-compatible routes
func (h *StripeHandler) RegisterRoutes(r chi.Router) {
	r.Post("/payment_intents", h.CreatePaymentIntent)
	r.Get("/payment_intents/{id}", h.GetPaymentIntent)
	r.Post("/payment_intents/{id}/capture", h.CapturePaymentIntent)
	r.Post("/payment_intents/{id}/cancel", h.CancelPaymentIntent)
	r.Post("/payment_intents/{id}/confirm", h.ConfirmPaymentIntent)
	r.Post("/refunds", h.CreateRefund)
	r.Get("/refunds", h.ListRefunds)
	r.Get("/refunds/{id}", h.GetRefund)
}

// CreatePaymentIntent handles POST /v1/payment_intents
func (h *StripeHandler) CreatePaymentIntent(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeStripeError(w, http.StatusUnauthorized, "authentication_required", "No authentication provided", "")
		return
	}

	authCtx := middleware.GetAuthContext(r.Context())
	if authCtx == nil {
		h.writeStripeError(w, http.StatusUnauthorized, "authentication_required", "Authentication required", "")
		return
	}

	var req StripePaymentIntentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "Invalid JSON body", "")
		return
	}

	// Validate required fields
	if req.Amount <= 0 || req.Currency == "" {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "amount and currency are required", "amount")
		return
	}

	tenantID := uuid.MustParse(tenantCtx.TenantID)
	envID := uuid.MustParse(tenantCtx.EnvironmentID)

	resp, err := h.adapter.CreatePaymentIntent(r.Context(), tenantID, envID, &req)
	if err != nil {
		h.log.Error("create payment intent failed", "error", err.Error())
		h.writeStripeError(w, http.StatusInternalServerError, "api_error", "Failed to create payment intent", "")
		return
	}

	h.writeStripeSuccess(w, http.StatusOK, resp)
}

// GetPaymentIntent handles GET /v1/payment_intents/{id}
func (h *StripeHandler) GetPaymentIntent(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeStripeError(w, http.StatusUnauthorized, "authentication_required", "No authentication provided", "")
		return
	}

	paymentIntentID := chi.URLParam(r, "id")
	if paymentIntentID == "" {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "PaymentIntent ID is required", "id")
		return
	}

	tenantID := uuid.MustParse(tenantCtx.TenantID)
	resp, err := h.adapter.GetPaymentIntent(r.Context(), tenantID, paymentIntentID)
	if err != nil {
		h.log.Error("get payment intent failed", "error", err.Error(), "id", paymentIntentID)
		h.writeStripeError(w, http.StatusNotFound, "invalid_request_error", "PaymentIntent not found", "id")
		return
	}

	h.writeStripeSuccess(w, http.StatusOK, resp)
}

// CapturePaymentIntent handles POST /v1/payment_intents/{id}/capture
func (h *StripeHandler) CapturePaymentIntent(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeStripeError(w, http.StatusUnauthorized, "authentication_required", "No authentication provided", "")
		return
	}

	paymentIntentID := chi.URLParam(r, "id")
	if paymentIntentID == "" {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "PaymentIntent ID is required", "id")
		return
	}

	var req StripePaymentIntentCaptureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "Invalid JSON body", "")
		return
	}

	tenantID := uuid.MustParse(tenantCtx.TenantID)
	resp, err := h.adapter.CapturePaymentIntent(r.Context(), tenantID, paymentIntentID, &req)
	if err != nil {
		h.log.Error("capture payment intent failed", "error", err.Error(), "id", paymentIntentID)
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "Failed to capture PaymentIntent", "id")
		return
	}

	h.writeStripeSuccess(w, http.StatusOK, resp)
}

// CancelPaymentIntent handles POST /v1/payment_intents/{id}/cancel
func (h *StripeHandler) CancelPaymentIntent(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeStripeError(w, http.StatusUnauthorized, "authentication_required", "No authentication provided", "")
		return
	}

	paymentIntentID := chi.URLParam(r, "id")
	if paymentIntentID == "" {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "PaymentIntent ID is required", "id")
		return
	}

	tenantID := uuid.MustParse(tenantCtx.TenantID)
	resp, err := h.adapter.CancelPaymentIntent(r.Context(), tenantID, paymentIntentID)
	if err != nil {
		h.log.Error("cancel payment intent failed", "error", err.Error(), "id", paymentIntentID)
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "Failed to cancel PaymentIntent", "id")
		return
	}

	h.writeStripeSuccess(w, http.StatusOK, resp)
}

// ConfirmPaymentIntent handles POST /v1/payment_intents/{id}/confirm
func (h *StripeHandler) ConfirmPaymentIntent(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeStripeError(w, http.StatusUnauthorized, "authentication_required", "No authentication provided", "")
		return
	}

	paymentIntentID := chi.URLParam(r, "id")
	if paymentIntentID == "" {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "PaymentIntent ID is required", "id")
		return
	}

	// For confirmation, we just return the current state
	// In a full implementation, this would handle 3DS, etc.
	tenantID := uuid.MustParse(tenantCtx.TenantID)
	resp, err := h.adapter.GetPaymentIntent(r.Context(), tenantID, paymentIntentID)
	if err != nil {
		h.log.Error("confirm payment intent failed", "error", err.Error(), "id", paymentIntentID)
		h.writeStripeError(w, http.StatusNotFound, "invalid_request_error", "PaymentIntent not found", "id")
		return
	}

	h.writeStripeSuccess(w, http.StatusOK, resp)
}

// CreateRefund handles POST /v1/refunds
func (h *StripeHandler) CreateRefund(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeStripeError(w, http.StatusUnauthorized, "authentication_required", "No authentication provided", "")
		return
	}

	var req StripeRefundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "Invalid JSON body", "")
		return
	}

	if req.PaymentIntent == "" && req.Charge == "" {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "payment_intent or charge is required", "payment_intent")
		return
	}

	tenantID := uuid.MustParse(tenantCtx.TenantID)
	resp, err := h.adapter.CreateRefund(r.Context(), tenantID, &req)
	if err != nil {
		h.log.Error("create refund failed", "error", err.Error())
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "Failed to create refund", "")
		return
	}

	h.writeStripeSuccess(w, http.StatusOK, resp)
}

// ListRefunds handles GET /v1/refunds
func (h *StripeHandler) ListRefunds(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeStripeError(w, http.StatusUnauthorized, "authentication_required", "No authentication provided", "")
		return
	}

	paymentIntentID := r.URL.Query().Get("payment_intent")
	tenantID := uuid.MustParse(tenantCtx.TenantID)

	refunds, err := h.adapter.ListRefunds(r.Context(), tenantID, paymentIntentID)
	if err != nil {
		h.log.Error("list refunds failed", "error", err.Error())
		h.writeStripeError(w, http.StatusInternalServerError, "api_error", "Failed to list refunds", "")
		return
	}

	h.writeStripeSuccess(w, http.StatusOK, map[string]interface{}{
		"object": "list",
		"data":   refunds,
		"has_more": false,
		"url":    "/v1/refunds",
	})
}

// GetRefund handles GET /v1/refunds/{id}
func (h *StripeHandler) GetRefund(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeStripeError(w, http.StatusUnauthorized, "authentication_required", "No authentication provided", "")
		return
	}

	refundID := chi.URLParam(r, "id")
	if refundID == "" {
		h.writeStripeError(w, http.StatusBadRequest, "invalid_request_error", "Refund ID is required", "id")
		return
	}

	// In a full implementation, query refund by ID
	// For now, return not found
	h.writeStripeError(w, http.StatusNotFound, "invalid_request_error", "Refund not found", "id")
}

// Stripe-compatible response helpers

func (h *StripeHandler) writeStripeSuccess(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *StripeHandler) writeStripeError(w http.ResponseWriter, status int, code, message, param string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(StripeErrorResponse{
		Error: StripeErrorDetail{
			Type:    code,
			Code:    code,
			Message: message,
			Param:   param,
		},
	})
}