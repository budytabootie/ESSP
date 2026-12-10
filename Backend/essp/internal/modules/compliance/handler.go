package compliance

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
	r.Post("/compliance/validations", h.Validate)
	r.Post("/compliance/notifications", h.CreateNotification)
	r.Get("/compliance/notifications/{id}", h.GetNotification)
}

// Validate handles POST /v1/compliance/validations
// @Summary Validate food compliance
// @Description Validate food products for import compliance
// @Tags Compliance
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body ValidationRequest true "Compliance validation request"
// @Success 200 {object} ValidationResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /compliance/validations [post]
func (h *Handler) Validate(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req ValidationRequest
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

	moduleID, providerID := h.getModuleProvider("compliance", "mock_compliance")
	resp, err := h.service.Validate(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "VALIDATION_FAILED", err.Error())
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// CreateNotification handles POST /v1/compliance/notifications
// @Summary Create compliance notification
// @Description Create a new compliance notification
// @Tags Compliance
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body CreateNotificationRequest true "Compliance notification request"
// @Success 201 {object} NotificationResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /compliance/notifications [post]
func (h *Handler) CreateNotification(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req CreateNotificationRequest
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

	moduleID, providerID := h.getModuleProvider("compliance", "mock_compliance")
	resp, err := h.service.CreateNotification(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "NOTIFICATION_FAILED", err.Error())
		return
	}

	handler.WriteSuccess(w, http.StatusCreated, resp)
}

// GetNotification handles GET /v1/compliance/notifications/{id}
// @Summary Get compliance notification
// @Description Retrieve a compliance notification by ID
// @Tags Compliance
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Notification ID"
// @Success 200 {object} GetNotificationResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /compliance/notifications/{id} [get]
func (h *Handler) GetNotification(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	notificationID := chi.URLParam(r, "id")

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

	resp, err := h.service.GetNotification(r.Context(), tenantID, envID, notificationID)
	if err != nil {
		handler.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Notification not found")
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