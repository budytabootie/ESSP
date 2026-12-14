package currency

import (
	"encoding/json"
	"net/http"

	"github.com/essp/essp/internal/api/handler"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service           *Service
	log               *logger.Logger
	db                *database.Pool
	moduleResolver    *handler.ModuleProviderResolver
}

func NewHandler(service *Service, log *logger.Logger, db *database.Pool) *Handler {
	return &Handler{
		service:        service,
		log:            log,
		db:             db,
		moduleResolver: handler.NewModuleProviderResolver(db),
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/currency/convert", h.Convert)
	r.Post("/currency/rate", h.GetRate)
	r.Post("/currency/simulate", h.SimulateRate)
}

// Convert handles POST /v1/currency/convert
// @Summary Convert currency
// @Description Convert an amount from one currency to another
// @Tags Currency
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body ConvertRequest true "Currency conversion request"
// @Success 200 {object} ConvertResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /currency/convert [post]
func (h *Handler) Convert(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req ConvertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	// Validate currencies
	if !IsValidCurrency(req.FromCurrency) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_CURRENCY", "Invalid from_currency: "+req.FromCurrency)
		return
	}
	if !IsValidCurrency(req.ToCurrency) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_CURRENCY", "Invalid to_currency: "+req.ToCurrency)
		return
	}
	if req.FromCurrency == req.ToCurrency {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "from_currency and to_currency cannot be the same")
		return
	}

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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "currency", "mock_currency")
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "CONFIG_ERROR", "Failed to resolve module/provider")
		return
	}

	resp, err := h.service.Convert(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		h.log.Error("request failed", "code", "CONVERSION_FAILED", "error", err.Error())
		handler.WriteInternalError(w, "CONVERSION_FAILED", "The request could not be completed")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// GetRate handles POST /v1/currency/rate
// @Summary Get exchange rate
// @Description Get the current exchange rate between two currencies
// @Tags Currency
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body RateRequest true "Exchange rate request"
// @Success 200 {object} RateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /currency/rate [post]
func (h *Handler) GetRate(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req RateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	// Validate currencies
	if !IsValidCurrency(req.FromCurrency) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_CURRENCY", "Invalid from_currency: "+req.FromCurrency)
		return
	}
	if !IsValidCurrency(req.ToCurrency) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_CURRENCY", "Invalid to_currency: "+req.ToCurrency)
		return
	}
	if req.FromCurrency == req.ToCurrency {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "from_currency and to_currency cannot be the same")
		return
	}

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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "currency", "mock_currency")
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "CONFIG_ERROR", "Failed to resolve module/provider")
		return
	}

	resp, err := h.service.GetRate(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		h.log.Error("request failed", "code", "RATE_FAILED", "error", err.Error())
		handler.WriteInternalError(w, "RATE_FAILED", "The request could not be completed")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// SimulateRate handles POST /v1/currency/simulate
// @Summary Simulate exchange rate
// @Description Set a simulated exchange rate for testing
// @Tags Currency
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body SimulateRequest true "Exchange rate simulation request"
// @Success 200 {object} SimulateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /currency/simulate [post]
func (h *Handler) SimulateRate(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req SimulateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	// Validate currencies
	if !IsValidCurrency(req.FromCurrency) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_CURRENCY", "Invalid from_currency: "+req.FromCurrency)
		return
	}
	if !IsValidCurrency(req.ToCurrency) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_CURRENCY", "Invalid to_currency: "+req.ToCurrency)
		return
	}
	if req.FromCurrency == req.ToCurrency {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "from_currency and to_currency cannot be the same")
		return
	}
	if req.Rate <= 0 {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_RATE", "Rate must be greater than 0")
		return
	}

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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "currency", "mock_currency")
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "CONFIG_ERROR", "Failed to resolve module/provider")
		return
	}

	resp, err := h.service.SimulateRate(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		h.log.Error("request failed", "code", "SIMULATION_FAILED", "error", err.Error())
		handler.WriteInternalError(w, "SIMULATION_FAILED", "The request could not be completed")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}