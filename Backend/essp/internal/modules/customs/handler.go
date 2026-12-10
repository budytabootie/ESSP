package customs

import (
	"context"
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
	r.Post("/customs/assessments", h.Assess)
	r.Post("/customs/declarations", h.CreateDeclaration)
	r.Get("/customs/declarations/{id}", h.GetDeclaration)
}

// Assess handles POST /v1/customs/assessments
// @Summary Assess customs duties and taxes
// @Description Calculate customs duties and taxes for an order
// @Tags Customs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body AssessmentRequest true "Customs assessment request"
// @Success 200 {object} AssessmentResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /customs/assessments [post]
func (h *Handler) Assess(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req AssessmentRequest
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

	moduleID, providerID := h.getModuleProvider("customs", "mock_customs")
	resp, err := h.service.Assess(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "ASSESSMENT_FAILED", err.Error())
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// CreateDeclaration handles POST /v1/customs/declarations
// @Summary Create customs declaration
// @Description Create a new customs declaration
// @Tags Customs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body CreateDeclarationRequest true "Customs declaration request"
// @Success 201 {object} DeclarationResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /customs/declarations [post]
func (h *Handler) CreateDeclaration(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req CreateDeclarationRequest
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

	moduleID, providerID := h.getModuleProvider("customs", "mock_customs")
	resp, err := h.service.CreateDeclaration(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "DECLARATION_FAILED", err.Error())
		return
	}

	handler.WriteSuccess(w, http.StatusCreated, resp)
}

// GetDeclaration handles GET /v1/customs/declarations/{id}
// @Summary Get customs declaration
// @Description Retrieve a customs declaration by ID
// @Tags Customs
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Declaration ID"
// @Success 200 {object} GetDeclarationResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /customs/declarations/{id} [get]
func (h *Handler) GetDeclaration(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	declarationID := chi.URLParam(r, "id")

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

	resp, err := h.service.GetDeclaration(r.Context(), tenantID, envID, declarationID)
	if err != nil {
		handler.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Declaration not found")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

func (h *Handler) getModuleProvider(moduleCode, providerCode string) (uuid.UUID, uuid.UUID) {
	var moduleID, providerID uuid.UUID
	h.db.QueryRow(context.Background(), `SELECT id FROM modules WHERE code = $1 LIMIT 1`, moduleCode).Scan(&moduleID)
	h.db.QueryRow(context.Background(), `SELECT id FROM providers WHERE code = $1 LIMIT 1`, providerCode).Scan(&providerID)
	return moduleID, providerID
}

func parseUUID(s string) uuid.UUID {
	id, _ := uuid.Parse(s)
	return id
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