package tax

import (
	"encoding/json"
	"net/http"

	"github.com/essp/essp/internal/api/handler"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
	log     *logger.Logger
	db      *database.Pool
}

func NewHandler(service *Service, log *logger.Logger, db *database.Pool) *Handler {
	return &Handler{service: service, log: log, db: db}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/tax/calculate", h.Calculate)
}

// Calculate handles POST /v1/tax/calculate
// @Summary Calculate tax
// @Description Calculate tax for an order
// @Tags Tax
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body CalculateRequest true "Tax calculation request"
// @Success 200 {object} CalculateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /tax/calculate [post]
func (h *Handler) Calculate(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req CalculateRequest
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

	// Get module and provider IDs
	var moduleID, providerID uuid.UUID
	h.db.QueryRow(r.Context(), `SELECT id FROM modules WHERE code = 'tax' LIMIT 1`).Scan(&moduleID)
	h.db.QueryRow(r.Context(), `SELECT id FROM providers WHERE code = 'mock_tax' LIMIT 1`).Scan(&providerID)

	resp, err := h.service.Calculate(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		h.log.Error("request failed", "code", "CALCULATION_FAILED", "error", err.Error())
		handler.WriteInternalError(w, "CALCULATION_FAILED", "The request could not be completed")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}