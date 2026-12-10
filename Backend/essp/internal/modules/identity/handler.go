package identity

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/essp/essp/internal/api/handler"
	"github.com/essp/essp/internal/core/provider"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler handles identity HTTP requests
type Handler struct {
	service  *Service
	log      *logger.Logger
	db       *database.Pool
	registry *provider.Registry
}

// NewHandler creates a new identity handler
func NewHandler(service *Service, log *logger.Logger, db *database.Pool, registry *provider.Registry) *Handler {
	return &Handler{service: service, log: log, db: db, registry: registry}
}

// RegisterRoutes registers identity routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/identity/verify", h.Verify)
	r.Get("/identity/verify/{id}", h.GetVerification)
	r.Get("/identity/verify", h.ListVerifications)
}

// Verify handles POST /v1/identity/verify
// @Summary Verify identity
// @Description Perform identity verification (KYC, document, biometric)
// @Tags Identity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body VerifyRequest true "Verification details"
// @Success 201 {object} VerifyResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /identity/verify [post]
func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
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

	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	// Validate required fields
	if req.IdentityType == "" || req.Subject.Type == "" {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "identity_type and subject.type are required")
		return
	}

	if !IsValidIdentityType(req.IdentityType) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid identity_type: must be kyc, document, or biometric")
		return
	}

	if req.Subject.Type != "individual" && req.Subject.Type != "business" {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "subject.type must be individual or business")
		return
	}

	// Validate documents if provided
	for _, doc := range req.Documents {
		if !IsValidDocumentType(doc.Type) {
			handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid document type: "+doc.Type)
			return
		}
	}

	// Validate biometrics if provided
	for _, bio := range req.Biometrics {
		if !IsValidBiometricType(bio.Type) {
			handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid biometric type: "+bio.Type)
			return
		}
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

	// Get identity module
	module, err := h.registry.GetModuleByCode(r.Context(), "identity")
	if err != nil {
		h.log.Error("identity module not found", "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Identity module not configured")
		return
	}

	// Get active provider config
	pc, err := h.registry.GetActiveProviderConfig(r.Context(), tenantID, envID, module.ID)
	if err != nil {
		h.log.Error("no provider config found", "tenant_id", tenantID, "env_id", envID, "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "No active provider configuration for this tenant/environment")
		return
	}

	resp, err := h.service.Verify(r.Context(), tenantID, envID, module.ID, pc.ProviderID, req)
	if err != nil {
		h.log.Error("verify identity failed", "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify identity")
		return
	}

	handler.WriteSuccess(w, http.StatusCreated, resp)
}

// GetVerification handles GET /v1/identity/verify/{id}
// @Summary Get verification status
// @Description Retrieve identity verification status by ID
// @Tags Identity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Verification ID"
// @Success 200 {object} GetResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /identity/verify/{id} [get]
func (h *Handler) GetVerification(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Tenant context required")
		return
	}

	verificationID := chi.URLParam(r, "id")
	if verificationID == "" {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Verification ID is required")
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

	// Get identity module
	module, err := h.registry.GetModuleByCode(r.Context(), "identity")
	if err != nil {
		h.log.Error("identity module not found", "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Identity module not configured")
		return
	}

	// Get active provider config
	pc, err := h.registry.GetActiveProviderConfig(r.Context(), tenantID, envID, module.ID)
	if err != nil {
		h.log.Error("no provider config found", "tenant_id", tenantID, "env_id", envID, "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "No active provider configuration for this tenant/environment")
		return
	}

	resp, err := h.service.Get(r.Context(), tenantID, envID, module.ID, pc.ProviderID, verificationID)
	if err != nil {
		h.log.Error("get verification failed", "error", err.Error(), "id", verificationID)
		handler.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Verification not found")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// ListVerifications handles GET /v1/identity/verify
// @Summary List verifications
// @Description List identity verifications with filters and pagination
// @Tags Identity
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param identity_type query string false "Filter by identity type"
// @Param status query string false "Filter by status"
// @Param subject_type query string false "Filter by subject type"
// @Param email query string false "Filter by email"
// @Param limit query int false "Page size" default(20)
// @Param offset query int false "Page offset" default(0)
// @Param start_date query string false "Start date (RFC3339)"
// @Param end_date query string false "End date (RFC3339)"
// @Success 200 {object} ListResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /identity/verify [get]
func (h *Handler) ListVerifications(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Tenant context required")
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

	// Get identity module
	module, err := h.registry.GetModuleByCode(r.Context(), "identity")
	if err != nil {
		h.log.Error("identity module not found", "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Identity module not configured")
		return
	}

	// Get active provider config
	pc, err := h.registry.GetActiveProviderConfig(r.Context(), tenantID, envID, module.ID)
	if err != nil {
		h.log.Error("no provider config found", "tenant_id", tenantID, "env_id", envID, "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "No active provider configuration for this tenant/environment")
		return
	}

	// Parse query parameters
	req := ListRequest{
		IdentityType: r.URL.Query().Get("identity_type"),
		Status:       r.URL.Query().Get("status"),
		SubjectType:  r.URL.Query().Get("subject_type"),
		Email:        r.URL.Query().Get("email"),
	}

	// Parse limit
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		var limit int
		if _, err := fmt.Sscanf(limitStr, "%d", &limit); err == nil && limit > 0 {
			req.Limit = limit
		}
	}

	// Parse offset
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		var offset int
		if _, err := fmt.Sscanf(offsetStr, "%d", &offset); err == nil && offset >= 0 {
			req.Offset = offset
		}
	}

	// Parse dates
	if startDateStr := r.URL.Query().Get("start_date"); startDateStr != "" {
		if t, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			req.StartDate = &t
		}
	}
	if endDateStr := r.URL.Query().Get("end_date"); endDateStr != "" {
		if t, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			req.EndDate = &t
		}
	}

	resp, err := h.service.List(r.Context(), tenantID, envID, module.ID, pc.ProviderID, req)
	if err != nil {
		h.log.Error("list verifications failed", "error", err.Error())
		handler.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list verifications")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// Need to add imports for fmt and time