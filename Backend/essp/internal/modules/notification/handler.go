package notification

import (
	"encoding/json"
	"net/http"
	"strconv"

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
	r.Post("/notifications", h.Send)
	r.Get("/notifications", h.List)
	r.Get("/notifications/{id}", h.Get)
	r.Post("/notifications/templates", h.CreateTemplate)
	r.Get("/notifications/templates/{id}", h.GetTemplate)
}

// Send handles POST /v1/notifications
// @Summary Send notification
// @Description Send a notification via email, SMS, push, or webhook
// @Tags Notification
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body SendRequest true "Notification send request"
// @Success 200 {object} SendResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /notifications [post]
func (h *Handler) Send(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req SendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	// Validate channel
	if !IsValidChannel(req.Channel) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_CHANNEL", "Invalid channel: "+req.Channel)
		return
	}

	// Validate priority
	if !IsValidPriority(req.Priority) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_PRIORITY", "Invalid priority: "+req.Priority)
		return
	}

	// Validate recipient based on channel
	if err := validateRecipient(req.Channel, req.Recipient); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_RECIPIENT", err.Error())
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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "notification", "mock_notification")
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "CONFIG_ERROR", "Failed to resolve module/provider")
		return
	}

	resp, err := h.service.Send(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		h.log.Error("request failed", "code", "SEND_FAILED", "error", err.Error())
		handler.WriteInternalError(w, "SEND_FAILED", "The request could not be completed")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// Get handles GET /v1/notifications/{id}
// @Summary Get notification status
// @Description Get the status of a notification
// @Tags Notification
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Notification ID"
// @Success 200 {object} GetResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /notifications/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	notificationID := chi.URLParam(r, "id")
	if notificationID == "" {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Notification ID is required")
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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "notification", "mock_notification")
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "CONFIG_ERROR", "Failed to resolve module/provider")
		return
	}

	resp, err := h.service.Get(r.Context(), tenantID, envID, moduleID, providerID, notificationID)
	if err != nil {
		handler.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Notification not found")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// List handles GET /v1/notifications
// @Summary List notifications
// @Description List notifications with optional filters
// @Tags Notification
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param channel query string false "Filter by channel"
// @Param status query string false "Filter by status"
// @Param recipient query string false "Filter by recipient"
// @Param limit query int false "Limit results"
// @Param offset query int false "Offset for pagination"
// @Param start_date query string false "Start date (RFC3339)"
// @Param end_date query string false "End date (RFC3339)"
// @Success 200 {object} ListResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /notifications [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	req := ListRequest{
		Channel:   r.URL.Query().Get("channel"),
		Status:    r.URL.Query().Get("status"),
		Recipient: r.URL.Query().Get("recipient"),
	}

	// Parse limit and offset
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			req.Limit = limit
		} else {
			req.Limit = 20
		}
	}
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			req.Offset = offset
		} else {
			req.Offset = 0
		}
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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "notification", "mock_notification")
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "CONFIG_ERROR", "Failed to resolve module/provider")
		return
	}

	resp, err := h.service.List(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		h.log.Error("request failed", "code", "LIST_FAILED", "error", err.Error())
		handler.WriteInternalError(w, "LIST_FAILED", "The request could not be completed")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

// CreateTemplate handles POST /v1/notifications/templates
// @Summary Create notification template
// @Description Create a new notification template
// @Tags Notification
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body TemplateRequest true "Template creation request"
// @Success 201 {object} TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /notifications/templates [post]
func (h *Handler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	var req TemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	// Validate channel
	if !IsValidChannel(req.Channel) {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_CHANNEL", "Invalid channel: "+req.Channel)
		return
	}

	if req.TemplateID == "" {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Template ID is required")
		return
	}

	if req.Name == "" {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Template name is required")
		return
	}

	if req.Body == "" {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Template body is required")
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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "notification", "mock_notification")
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "CONFIG_ERROR", "Failed to resolve module/provider")
		return
	}

	resp, err := h.service.CreateTemplate(r.Context(), tenantID, envID, moduleID, providerID, req)
	if err != nil {
		h.log.Error("request failed", "code", "TEMPLATE_CREATE_FAILED", "error", err.Error())
		handler.WriteInternalError(w, "TEMPLATE_CREATE_FAILED", "The request could not be completed")
		return
	}

	handler.WriteSuccess(w, http.StatusCreated, resp)
}

// GetTemplate handles GET /v1/notifications/templates/{id}
// @Summary Get notification template
// @Description Get a notification template by ID
// @Tags Notification
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Template ID"
// @Success 200 {object} TemplateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /notifications/templates/{id} [get]
func (h *Handler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	tenantCtx := middleware.GetTenantContext(r.Context())
	if tenantCtx == nil {
		handler.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing tenant context")
		return
	}

	templateID := chi.URLParam(r, "id")
	if templateID == "" {
		handler.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Template ID is required")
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

	moduleID, providerID, err := h.moduleResolver.Resolve(r.Context(), "notification", "mock_notification")
	if err != nil {
		handler.WriteError(w, http.StatusInternalServerError, "CONFIG_ERROR", "Failed to resolve module/provider")
		return
	}

	resp, err := h.service.GetTemplate(r.Context(), tenantID, envID, moduleID, providerID, templateID)
	if err != nil {
		handler.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Template not found")
		return
	}

	handler.WriteSuccess(w, http.StatusOK, resp)
}

func validateRecipient(channel, recipient string) error {
	switch channel {
	case "email":
		// Basic email validation
		if len(recipient) < 3 || !contains(recipient, "@") || !contains(recipient, ".") {
			return &validationError{"invalid email format"}
		}
	case "sms":
		// Basic phone validation
		if len(recipient) < 10 {
			return &validationError{"invalid phone number"}
		}
	case "push":
		// Push token validation
		if len(recipient) < 10 {
			return &validationError{"invalid push token"}
		}
	case "webhook":
		// URL validation
		if len(recipient) < 10 || (!hasPrefix(recipient, "http://") && !hasPrefix(recipient, "https://")) {
			return &validationError{"invalid webhook URL"}
		}
	}
	return nil
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || indexOf(s, substr) >= 0))
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

type validationError struct {
	msg string
}

func (e *validationError) Error() string {
	return e.msg
}