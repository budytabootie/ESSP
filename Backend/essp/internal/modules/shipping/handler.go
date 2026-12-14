package shipping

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
	service        *Service
	log            *logger.Logger
	db             *database.Pool
	moduleResolver *handler.ModuleProviderResolver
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
	r.Get("/shipping/quotes", h.GetQuotes)
	r.Post("/shipping/quotes", h.GetQuotes)
	r.Post("/shipping/shipments", h.CreateShipment)
	r.Get("/shipping/shipments/{id}", h.GetShipment)
}

// GetQuotes handles GET/POST /v1/shipping/quotes
// @Summary Get shipping quotes
// @Description Get shipping rate quotes for an order
// @Tags Shipping
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body QuoteRequest true "Shipping quote request"
// @Success 200 {object} QuoteResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /shipping/quotes [post]
func (h *Handler) GetQuotes(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req QuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "shipping", "mock_shipping")
	if err != nil {
		h.log.Error("resolve module provider", "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to resolve module provider")
		return
	}
	resp, err := h.service.GetQuotes(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		h.log.Error("request failed", "code", "QUOTE_FAILED", "error", err.Error())
		handler.WriteInternalError(w, "QUOTE_FAILED", "The request could not be completed")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// CreateShipment handles POST /v1/shipping/shipments
// @Summary Create shipment
// @Description Create a new shipping shipment
// @Tags Shipping
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body CreateShipmentRequest true "Shipment creation request"
// @Success 201 {object} ShipmentResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /shipping/shipments [post]
func (h *Handler) CreateShipment(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req CreateShipmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "shipping", "mock_shipping")
	if err != nil {
		h.log.Error("resolve module provider", "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to resolve module provider")
		return
	}
	resp, err := h.service.CreateShipment(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		h.log.Error("request failed", "code", "SHIPMENT_FAILED", "error", err.Error())
		handler.WriteInternalError(w, "SHIPMENT_FAILED", "The request could not be completed")
		return
	}

	handler.WriteSuccess(w, http.StatusCreated, resp)
}

// GetShipment handles GET /v1/shipping/shipments/{id}
// @Summary Get shipment
// @Description Retrieve a shipping shipment by ID
// @Tags Shipping
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Shipment ID"
// @Success 200 {object} GetShipmentResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /shipping/shipments/{id} [get]
func (h *Handler) GetShipment(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	shipmentID := chi.URLParam(r, "id")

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

	resp, err := h.service.GetShipment(r.Context(), tenantID, envID, shipmentID)
	if err != nil {
		handler.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Shipment not found")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

func writeSuccess(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    data,
	})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}