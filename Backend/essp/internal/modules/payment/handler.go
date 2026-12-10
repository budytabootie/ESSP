package payment

import (
	"encoding/json"
	"net/http"

	"github.com/essp/essp/internal/api/handler"
	"github.com/essp/essp/internal/core/provider"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler handles payment HTTP requests
type Handler struct {
	service  *Service
	log      *logger.Logger
	db       *database.Pool
	registry *provider.Registry
}

// NewHandler creates a new payment handler
func NewHandler(service *Service, log *logger.Logger, db *database.Pool, registry *provider.Registry) *Handler {
	return &Handler{service: service, log: log, db: db, registry: registry}
}

// RegisterRoutes registers payment routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/payment/transactions", h.CreateTransaction)
	r.Get("/payment/transactions", h.ListTransactions)
	r.Get("/payment/transactions/{id}", h.GetTransaction)
	r.Post("/payment/transactions/{id}/capture", h.CaptureTransaction)
	r.Post("/payment/transactions/{id}/void", h.VoidTransaction)
	r.Post("/payment/transactions/{id}/refund", h.RefundTransaction)
}

// CreateTransaction handles POST /v1/payment/transactions
// @Summary Create payment transaction
// @Description Create a new payment transaction with authorization
// @Tags Payment
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body CreateTransactionRequest true "Transaction details"
// @Success 201 {object} TransactionResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /payment/transactions [post]
func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Tenant context required")
		return
	}

	authCtx := middleware.GetAuthContext(r.Context())
	if authCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}

	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	// Validate required fields
	if req.ReferenceID == "" || req.AmountMinor <= 0 || req.Currency == "" {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "reference_id, amount, and currency are required")
		return
	}

	// Look up provider configuration for this tenant/environment via registry
	tenantID, err := handler.ParseUUID(tenantCtx.TenantID)
	if err != nil {
		handler.WriteError(w, http.StatusUnauthorized, "INVALID_TENANT", "Invalid tenant ID")
		return
	}
	envID, err := handler.ParseUUID(tenantCtx.EnvironmentID)
	if err != nil {
		handler.WriteError(w, http.StatusUnauthorized, "INVALID_ENVIRONMENT", "Invalid environment ID")
		return
	}

	// Get payment module
	module, err := h.registry.GetModuleByCode(r.Context(), "payment")
	if err != nil {
		h.log.Error("payment module not found", "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Payment module not configured")
		return
	}

	// Get active provider config
	pc, err := h.registry.GetActiveProviderConfig(r.Context(), tenantID, envID, module.ID)
	if err != nil {
		h.log.Error("no provider config found", "tenant_id", tenantID, "env_id", envID, "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "No active provider configuration for this tenant/environment")
		return
	}

	resp, err := h.service.CreateTransaction(r.Context(), tenantID, envID, module.ID, pc.ProviderID, pc.ID, req)
	if err != nil {
		h.log.Error("create transaction failed", "error", err.Error(), "reference_id", req.ReferenceID)
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create transaction")
		return
	}

	handler.WriteSuccess(w, http.StatusCreated, resp)
}

// GetTransaction handles GET /v1/payment/transactions/{id}
// @Summary Get payment transaction
// @Description Retrieve a payment transaction by ID
// @Tags Payment
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Transaction ID"
// @Success 200 {object} TransactionResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /payment/transactions/{id} [get]
func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Tenant context required")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid transaction ID")
		return
	}

	tenantID, err := handler.ParseUUID(tenantCtx.TenantID)
	if err != nil {
		handler.WriteError(w, http.StatusUnauthorized, "INVALID_TENANT", "Invalid tenant ID")
		return
	}

	resp, err := h.service.GetTransaction(r.Context(), tenantID, id)
	if err != nil {
		h.log.Error("get transaction failed", "error", err.Error(), "id", idStr)
		handler.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Transaction not found")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// CaptureTransaction handles POST /v1/payment/transactions/{id}/capture
// @Summary Capture payment transaction
// @Description Capture an authorized payment transaction
// @Tags Payment
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Transaction ID"
// @Param request body CaptureRequest true "Capture amount"
// @Success 200 {object} TransactionResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /payment/transactions/{id}/capture [post]
func (h *Handler) CaptureTransaction(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Tenant context required")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid transaction ID")
		return
	}

	var req CaptureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	tenantID, err := handler.ParseUUID(tenantCtx.TenantID)
	if err != nil {
		handler.WriteError(w, http.StatusUnauthorized, "INVALID_TENANT", "Invalid tenant ID")
		return
	}

	resp, err := h.service.CaptureTransaction(r.Context(), tenantID, id, req.AmountMinor)
	if err != nil {
		h.log.Error("capture transaction failed", "error", err.Error(), "id", idStr)
		handler.WriteError(w, http.StatusBadRequest, "CAPTURE_FAILED", err.Error())
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// VoidTransaction handles POST /v1/payment/transactions/{id}/void
// @Summary Void payment transaction
// @Description Void an authorized payment transaction
// @Tags Payment
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Transaction ID"
// @Success 200 {object} TransactionResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /payment/transactions/{id}/void [post]
func (h *Handler) VoidTransaction(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Tenant context required")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid transaction ID")
		return
	}

	tenantID, err := handler.ParseUUID(tenantCtx.TenantID)
	if err != nil {
		handler.WriteError(w, http.StatusUnauthorized, "INVALID_TENANT", "Invalid tenant ID")
		return
	}

	resp, err := h.service.VoidTransaction(r.Context(), tenantID, id)
	if err != nil {
		h.log.Error("void transaction failed", "error", err.Error(), "id", idStr)
		handler.WriteError(w, http.StatusBadRequest, "VOID_FAILED", err.Error())
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// RefundTransaction handles POST /v1/payment/transactions/{id}/refund
// @Summary Refund payment transaction
// @Description Refund a captured payment transaction
// @Tags Payment
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Transaction ID"
// @Param request body RefundRequest true "Refund details"
// @Success 200 {object} TransactionResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /payment/transactions/{id}/refund [post]
func (h *Handler) RefundTransaction(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Tenant context required")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid transaction ID")
		return
	}

	var req RefundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	tenantID, err := handler.ParseUUID(tenantCtx.TenantID)
	if err != nil {
		handler.WriteError(w, http.StatusUnauthorized, "INVALID_TENANT", "Invalid tenant ID")
		return
	}

	resp, err := h.service.RefundTransaction(r.Context(), tenantID, id, req.AmountMinor, req.Reason)
	if err != nil {
		h.log.Error("refund transaction failed", "error", err.Error(), "id", idStr)
		handler.WriteError(w, http.StatusBadRequest, "REFUND_FAILED", err.Error())
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// ListTransactions handles GET /v1/payment/transactions (placeholder)
// @Summary List payment transactions
// @Description List payment transactions with pagination
// @Tags Payment
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /payment/transactions [get]
func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	handler.WriteSuccess(w, http.StatusOK, map[string]interface{}{
		"transactions": []interface{}{},
		"page":         1,
		"limit":        20,
		"total":        0,
	})
}