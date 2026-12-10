package adyen

import (
	"encoding/json"
	"net/http"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// AdyenHandler handles Adyen-compatible payment endpoints
type AdyenHandler struct {
	adapter *AdyenAdapter
	log     *logger.Logger
	db      *database.Pool
}

// NewAdyenHandler creates a new Adyen compatibility handler
func NewAdyenHandler(adapter *AdyenAdapter, log *logger.Logger, db *database.Pool) *AdyenHandler {
	return &AdyenHandler{adapter: adapter, log: log, db: db}
}

// RegisterRoutes registers Adyen-compatible routes
func (h *AdyenHandler) RegisterRoutes(r chi.Router) {
	r.Post("/payments", h.Pay)
	r.Post("/payments/{id}/captures", h.CapturePayment)
	r.Post("/payments/{id}/cancels", h.CancelPayment)
	r.Post("/payments/{id}/refunds", h.RefundPayment)
	r.Post("/notifications", h.HandleNotification) // Webhook endpoint
}

// Pay handles POST /payments (Adyen compatible)
// https://docs.adyen.com/api-explorer/#/PaymentSetupAndVerificationApi/post/payments
func (h *AdyenHandler) Pay(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "No authentication provided", "Missing authentication")
		return
	}

	authCtx := middleware.GetAuthContext(r.Context())
	if authCtx == nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "Authentication required", "Missing authentication")
		return
	}

	var req AdyenPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeAdyenError(w, http.StatusBadRequest, "140", "Invalid JSON body", "Invalid request format")
		return
	}

	// Validate required fields
	if req.Amount.Value <= 0 || req.Amount.Currency == "" || req.Reference == "" || req.MerchantAccount == "" {
		h.writeAdyenError(w, http.StatusBadRequest, "140", "amount, currency, reference, and merchantAccount are required", "Missing required fields")
		return
	}

	if req.PaymentMethod.Type == "" {
		h.writeAdyenError(w, http.StatusBadRequest, "140", "paymentMethod.type is required", "Missing payment method type")
		return
	}

	tenantID, err := h.parseUUID(tenantCtx.TenantID)
	if err != nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "Invalid tenant ID", "Invalid tenant ID")
		return
	}
	envID, err := h.parseUUID(tenantCtx.EnvironmentID)
	if err != nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "Invalid environment ID", "Invalid environment ID")
		return
	}

	resp, err := h.adapter.Pay(r.Context(), tenantID, envID, &req)
	if err != nil {
		h.log.Error("adyen pay failed", "error", err.Error(), "reference", req.Reference)
		h.writeAdyenError(w, http.StatusInternalServerError, "500", "Failed to process payment", err.Error())
		return
	}

	h.writeAdyenSuccess(w, http.StatusOK, resp)
}

// CapturePayment handles POST /payments/{id}/captures (Adyen compatible)
// https://docs.adyen.com/api-explorer/#/PaymentSetupAndVerificationApi/post/payments/{paymentPspReference}/captures
func (h *AdyenHandler) CapturePayment(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "No authentication provided", "Missing authentication")
		return
	}

	pspReference := chi.URLParam(r, "id")
	if pspReference == "" {
		h.writeAdyenError(w, http.StatusBadRequest, "140", "PSP reference is required", "Missing PSP reference")
		return
	}

	var req AdyenCaptureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeAdyenError(w, http.StatusBadRequest, "140", "Invalid JSON body", "Invalid request format")
		return
	}

	tenantID, err := h.parseUUID(tenantCtx.TenantID)
	if err != nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "Invalid tenant ID", "Invalid tenant ID")
		return
	}

	resp, err := h.adapter.CapturePayment(r.Context(), tenantID, pspReference, &req)
	if err != nil {
		h.log.Error("adyen capture failed", "error", err.Error(), "psp_reference", pspReference)
		h.writeAdyenError(w, http.StatusBadRequest, "140", "Failed to capture payment", err.Error())
		return
	}

	h.writeAdyenSuccess(w, http.StatusOK, resp)
}

// CancelPayment handles POST /payments/{id}/cancels (Adyen compatible)
// https://docs.adyen.com/api-explorer/#/PaymentSetupAndVerificationApi/post/payments/{paymentPspReference}/cancels
func (h *AdyenHandler) CancelPayment(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "No authentication provided", "Missing authentication")
		return
	}

	pspReference := chi.URLParam(r, "id")
	if pspReference == "" {
		h.writeAdyenError(w, http.StatusBadRequest, "140", "PSP reference is required", "Missing PSP reference")
		return
	}

	var req AdyenCancelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeAdyenError(w, http.StatusBadRequest, "140", "Invalid JSON body", "Invalid request format")
		return
	}

	tenantID, err := h.parseUUID(tenantCtx.TenantID)
	if err != nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "Invalid tenant ID", "Invalid tenant ID")
		return
	}

	resp, err := h.adapter.CancelPayment(r.Context(), tenantID, pspReference, &req)
	if err != nil {
		h.log.Error("adyen cancel failed", "error", err.Error(), "psp_reference", pspReference)
		h.writeAdyenError(w, http.StatusBadRequest, "140", "Failed to cancel payment", err.Error())
		return
	}

	h.writeAdyenSuccess(w, http.StatusOK, resp)
}

// RefundPayment handles POST /payments/{id}/refunds (Adyen compatible)
// https://docs.adyen.com/api-explorer/#/PaymentSetupAndVerificationApi/post/payments/{paymentPspReference}/refunds
func (h *AdyenHandler) RefundPayment(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "No authentication provided", "Missing authentication")
		return
	}

	pspReference := chi.URLParam(r, "id")
	if pspReference == "" {
		h.writeAdyenError(w, http.StatusBadRequest, "140", "PSP reference is required", "Missing PSP reference")
		return
	}

	var req AdyenRefundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeAdyenError(w, http.StatusBadRequest, "140", "Invalid JSON body", "Invalid request format")
		return
	}

	tenantID, err := h.parseUUID(tenantCtx.TenantID)
	if err != nil {
		h.writeAdyenError(w, http.StatusUnauthorized, "100", "Invalid tenant ID", "Invalid tenant ID")
		return
	}

	resp, err := h.adapter.RefundPayment(r.Context(), tenantID, pspReference, &req)
	if err != nil {
		h.log.Error("adyen refund failed", "error", err.Error(), "psp_reference", pspReference)
		h.writeAdyenError(w, http.StatusBadRequest, "140", "Failed to refund payment", err.Error())
		return
	}

	h.writeAdyenSuccess(w, http.StatusOK, resp)
}

// HandleNotification handles POST /notifications (Adyen webhook)
// https://docs.adyen.com/development-resources/webhooks/understand-notifications
func (h *AdyenHandler) HandleNotification(w http.ResponseWriter, r *http.Request) {
	var req AdyenNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Error("adyen notification decode failed", "error", err.Error())
		// Adyen expects [accepted] response even on error to avoid retries
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("[accepted]"))
		return
	}

	// Process each notification item
	for _, item := range req.NotificationItems {
		h.processNotificationItem(item.NotificationRequestItem)
	}

	// Always return [accepted] to acknowledge receipt
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("[accepted]"))
}

func (h *AdyenHandler) processNotificationItem(item AdyenNotificationRequestItem) {
	// In a full implementation, this would:
	// 1. Verify HMAC signature
	// 2. Look up transaction by PSPReference
	// 3. Update transaction status based on EventCode
	// 4. Trigger webhook delivery to tenant endpoints
	h.log.Info("adyen notification received",
		"event_code", item.EventCode,
		"psp_reference", item.PSPReference,
		"merchant_reference", item.MerchantReference,
		"success", item.Success,
		"amount", item.Amount.Value,
		"currency", item.Amount.Currency,
	)
}

// Adyen response helpers

func (h *AdyenHandler) writeAdyenSuccess(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *AdyenHandler) writeAdyenError(w http.ResponseWriter, status int, errorCode, message, param string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(AdyenErrorResponse{
		ErrorCode: errorCode,
		Message:   message,
		ErrorType: h.errorTypeFromStatus(status),
	})
}

func (h *AdyenHandler) errorTypeFromStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "validation"
	case http.StatusUnauthorized:
		return "security"
	case http.StatusForbidden:
		return "security"
	case http.StatusNotFound:
		return "validation"
	case http.StatusTooManyRequests:
		return "validation"
	case http.StatusInternalServerError:
		return "system"
	default:
		return "system"
	}
}

func (h *AdyenHandler) parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}