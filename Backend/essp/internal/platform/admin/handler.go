package admin

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"time"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/platform/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	db      *database.Pool
	log     *logger.Logger
	service *AdminService
}

func NewHandler(db *database.Pool, log *logger.Logger, service *AdminService) *Handler {
	return &Handler{db: db, log: log, service: service}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/admin", func(r chi.Router) {
		// Auth endpoints (public)
		r.Post("/auth/login", h.Login)
		r.Post("/auth/logout", h.Logout)
		r.Get("/auth/me", h.Me)

		// Tenants
		r.Get("/tenants", h.ListTenants)
		r.Post("/tenants", h.CreateTenant)
		r.Get("/tenants/{id}", h.GetTenant)
		r.Put("/tenants/{id}", h.UpdateTenant)

		// Environments
		r.Get("/tenants/{tenant_id}/environments", h.ListEnvironments)
		r.Post("/tenants/{tenant_id}/environments", h.CreateEnvironment)
		r.Put("/tenants/{tenant_id}/environments/{id}", h.UpdateEnvironment)
		r.Delete("/tenants/{tenant_id}/environments/{id}", h.DeleteEnvironment)

		// API Keys
		r.Get("/tenants/{tenant_id}/api-keys", h.ListAPIKeys)
		r.Post("/tenants/{tenant_id}/api-keys", h.CreateAPIKey)
		r.Delete("/tenants/{tenant_id}/api-keys/{key_id}", h.RevokeAPIKey)

		// Provider Configurations
		r.Get("/tenants/{tenant_id}/environments/{env_id}/provider-configs", h.ListProviderConfigs)
		r.Post("/tenants/{tenant_id}/environments/{env_id}/provider-configs", h.CreateProviderConfig)
		r.Put("/tenants/{tenant_id}/environments/{env_id}/provider-configs/{id}", h.UpdateProviderConfig)
		r.Delete("/tenants/{tenant_id}/environments/{env_id}/provider-configs/{id}", h.DeleteProviderConfig)

		// Overview (dashboard summary)
		r.Get("/overview", h.Overview)

		// Transactions (read-only)
		r.Get("/transactions", h.ListTransactions)
		r.Get("/tenants/{tenant_id}/transactions", h.ListTenantTransactions)

		// Audit Logs (read-only)
		r.Get("/audit-logs", h.ListAuditLogs)
		r.Get("/tenants/{tenant_id}/audit-logs", h.ListTenantAuditLogs)

		// Admin Users
		r.Get("/users", h.ListAdminUsers)
		r.Post("/users", h.CreateAdminUser)
		r.Get("/users/{id}", h.GetAdminUser)
		r.Put("/users/{id}", h.UpdateAdminUser)
		r.Delete("/users/{id}", h.DeleteAdminUser)

		// Modules & Providers (read-only)
		r.Get("/modules", h.ListModules)
		r.Get("/providers", h.ListProviders)

		// Scenarios
		r.Get("/scenarios", h.ListScenarios)
		r.Post("/scenarios", h.CreateScenario)
		r.Get("/scenarios/{id}", h.GetScenario)
		r.Put("/scenarios/{id}", h.UpdateScenario)
		r.Delete("/scenarios/{id}", h.DeleteScenario)

		// Webhooks
		r.Get("/tenants/{tenant_id}/environments/{env_id}/webhooks", h.ListWebhooks)
		r.Post("/tenants/{tenant_id}/environments/{env_id}/webhooks", h.CreateWebhook)
		r.Get("/tenants/{tenant_id}/environments/{env_id}/webhooks/{id}/deliveries", h.ListWebhookDeliveries)
		r.Put("/tenants/{tenant_id}/environments/{env_id}/webhooks/{id}", h.UpdateWebhook)
		r.Delete("/tenants/{tenant_id}/environments/{env_id}/webhooks/{id}", h.DeleteWebhook)
	})
}

// Auth handlers
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req AdminAuthLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "email and password are required")
		return
	}

	user, err := h.service.LoginAdminUser(r.Context(), req.Email, req.Password)
	if err != nil {
		h.log.Warn("admin login failed", "email", req.Email, "error", err.Error())
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid credentials")
		return
	}

	// Generate simple token (in production, use JWT)
	token := generateAdminToken(user.ID.String())
	expiresAt := time.Now().Add(24 * time.Hour)

	// Store token in database
	if err := h.service.StoreAdminToken(r.Context(), user.ID, token, expiresAt); err != nil {
		h.log.Error("failed to store admin token", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create session")
		return
	}

	writeSuccess(w, http.StatusOK, AdminAuthLoginResponse{
		Token:     token,
		ExpiresAt: expiresAt.Format(time.RFC3339),
		Admin:     user,
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	// Get admin context from middleware (set by AdminAuth)
	adminCtx := middleware.GetAdminAuthContext(r.Context())
	if adminCtx == nil {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Not authenticated")
		return
	}

	id, err := uuid.Parse(adminCtx.AdminID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Invalid admin id in token")
		return
	}
	user, err := h.service.GetAdminUser(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Admin not found")
		return
	}
	writeSuccess(w, http.StatusOK, AdminAuthMeResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	// Revoke the admin's token server-side so it can no longer be used.
	if adminCtx := middleware.GetAdminAuthContext(r.Context()); adminCtx != nil {
		if id, err := uuid.Parse(adminCtx.AdminID); err == nil {
			_ = h.service.RevokeAdminToken(r.Context(), id)
		}
	}
	writeSuccess(w, http.StatusOK, map[string]bool{"logged_out": true})
}

// generateAdminToken generates a simple admin token
// ponytail: replace with proper JWT when needed
func generateAdminToken(userID string) string {
	hash := sha256.Sum256([]byte(userID + time.Now().String()))
	return hex.EncodeToString(hash[:])
}

// Tenants
func (h *Handler) ListTenants(w http.ResponseWriter, r *http.Request) {
	params := parsePagination(r)
	tenants, total, err := h.service.ListTenants(r.Context(), params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(tenants, params.Page, params.Limit, total))
}

func (h *Handler) GetTenant(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	tenant, err := h.service.GetTenant(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Tenant not found")
		return
	}
	writeSuccess(w, http.StatusOK, tenant)
}

func (h *Handler) CreateTenant(w http.ResponseWriter, r *http.Request) {
	var req CreateTenantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if req.Name == "" || req.Slug == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "name and slug are required")
		return
	}
	tenant, err := h.service.CreateTenant(r.Context(), req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusCreated, tenant)
}

func (h *Handler) UpdateTenant(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	var req UpdateTenantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if err := validate("status", req.Status, validTenantStatus); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	tenant, err := h.service.UpdateTenant(r.Context(), id, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, tenant)
}

// Environments
func (h *Handler) ListEnvironments(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	params := parsePagination(r)
	envs, total, err := h.service.ListEnvironments(r.Context(), tenantID, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(envs, params.Page, params.Limit, total))
}

func (h *Handler) CreateEnvironment(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	var req CreateEnvironmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if req.Name == "" || req.Slug == "" || req.ExecutionMode == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "name, slug, and execution_mode are required")
		return
	}
	if err := validate("name", req.Name, validEnvironmentName); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	if err := validate("execution_mode", req.ExecutionMode, validExecutionMode); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	env, err := h.service.CreateEnvironment(r.Context(), tenantID, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusCreated, env)
}

// API Keys
func (h *Handler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	// Environment scope is optional: the route can include {env_id} or not.
	var envID *uuid.UUID
	if envParam := chi.URLParam(r, "env_id"); envParam != "" {
		parsed, err := uuid.Parse(envParam)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
			return
		}
		envID = &parsed
	}
	params := parsePagination(r)
	keys, total, err := h.service.ListAPIKeys(r.Context(), tenantID, envID, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(keys, params.Page, params.Limit, total))
}

func (h *Handler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	var req CreateAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	// Environment-scoped routes carry env_id in the path; use it when the body
	// omits environment_id.
	if req.EnvironmentID == "" {
		req.EnvironmentID = chi.URLParam(r, "env_id")
	}
	if req.Name == "" || req.EnvironmentID == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "name and environment_id are required")
		return
	}
	fullKey, key, err := h.service.CreateAPIKey(r.Context(), tenantID, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusCreated, map[string]interface{}{
		"key":        fullKey,
		"key_prefix": key.KeyPrefix,
		"api_key":    key,
	})
}

func (h *Handler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	keyID, err := uuid.Parse(chi.URLParam(r, "key_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid key ID")
		return
	}
	if err := h.service.RevokeAPIKey(r.Context(), tenantID, keyID); err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, map[string]bool{"revoked": true})
}

// Provider Configurations
func (h *Handler) ListProviderConfigs(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	envID, err := uuid.Parse(chi.URLParam(r, "env_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	params := parsePagination(r)
	configs, total, err := h.service.ListProviderConfigs(r.Context(), tenantID, envID, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(configs, params.Page, params.Limit, total))
}

func (h *Handler) CreateProviderConfig(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	envID, err := uuid.Parse(chi.URLParam(r, "env_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	var req CreateProviderConfigurationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	config, err := h.service.CreateProviderConfig(r.Context(), tenantID, envID, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusCreated, config)
}

// Transactions
func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	params := parsePagination(r)
	txs, total, err := h.service.ListTransactions(r.Context(), nil, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(txs, params.Page, params.Limit, total))
}

func (h *Handler) ListTenantTransactions(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	params := parsePagination(r)
	txs, total, err := h.service.ListTransactions(r.Context(), &tenantID, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(txs, params.Page, params.Limit, total))
}

// Audit Logs
func (h *Handler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	params := parsePagination(r)
	logs, total, err := h.service.ListAuditLogs(r.Context(), nil, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(logs, params.Page, params.Limit, total))
}

func (h *Handler) ListTenantAuditLogs(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	params := parsePagination(r)
	logs, total, err := h.service.ListAuditLogs(r.Context(), &tenantID, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(logs, params.Page, params.Limit, total))
}

// Helpers
func parsePagination(r *http.Request) PaginationParams {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	params := PaginationParams{Page: page, Limit: limit}
	params.Normalize()
	return params
}

func paginated(data interface{}, page, limit int, total int64) PaginatedResponse {
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	return PaginatedResponse{
		Data:       normalizeSlice(data),
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

// normalizeSlice guarantees the payload serializes as a JSON array, never
// null. Services commonly return a nil slice when there are no rows; without
// this, clients receive "data": null and every consumer needs a null guard.
func normalizeSlice(data interface{}) interface{} {
	if data == nil {
		return []interface{}{}
	}
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Slice && v.IsNil() {
		return []interface{}{}
	}
	return data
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

// writeInternalError logs the technical error and returns a stable message to
// the client. Internal errors (database, encoding, unexpected state) must not
// be forwarded: they leak schema details and read as noise to an operator.
func (h *Handler) writeInternalError(w http.ResponseWriter, err error, publicMessage string) {
	h.log.Error("admin request failed", "error", err.Error())
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", publicMessage)
}

// Admin Users
func (h *Handler) ListAdminUsers(w http.ResponseWriter, r *http.Request) {
	params := parsePagination(r)
	users, total, err := h.service.ListAdminUsers(r.Context(), params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(users, params.Page, params.Limit, total))
}

func (h *Handler) GetAdminUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID")
		return
	}
	user, err := h.service.GetAdminUser(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "User not found")
		return
	}
	writeSuccess(w, http.StatusOK, user)
}

func (h *Handler) CreateAdminUser(w http.ResponseWriter, r *http.Request) {
	var req CreateAdminUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if req.Username == "" || req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "username, email and password are required")
		return
	}
	if err := validate("role", req.Role, validAdminRole); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	user, err := h.service.CreateAdminUser(r.Context(), req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusCreated, user)
}

func (h *Handler) UpdateAdminUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID")
		return
	}
	var req UpdateAdminUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if err := validate("role", req.Role, validAdminRole); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	if err := validate("status", req.Status, validAdminStatus); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	user, err := h.service.UpdateAdminUser(r.Context(), id, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, user)
}

func (h *Handler) DeleteAdminUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID")
		return
	}
	if err := h.service.DeleteAdminUser(r.Context(), id); err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, map[string]bool{"deleted": true})
}

// Modules & Providers
func (h *Handler) ListModules(w http.ResponseWriter, r *http.Request) {
	modules, err := h.service.ListModules(r.Context())
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(modules, 1, len(modules), int64(len(modules))))
}

func (h *Handler) ListProviders(w http.ResponseWriter, r *http.Request) {
	var moduleID *uuid.UUID
	if m := r.URL.Query().Get("module_id"); m != "" {
		id, err := uuid.Parse(m)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid module ID")
			return
		}
		moduleID = &id
	}
	providers, err := h.service.ListProviders(r.Context(), moduleID)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(providers, 1, len(providers), int64(len(providers))))
}

// Scenarios
func (h *Handler) ListScenarios(w http.ResponseWriter, r *http.Request) {
	var tenantID *uuid.UUID
	if t := r.URL.Query().Get("tenant_id"); t != "" {
		id, err := uuid.Parse(t)
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
			return
		}
		tenantID = &id
	}
	params := parsePagination(r)
	scenarios, total, err := h.service.ListScenarios(r.Context(), tenantID, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(scenarios, params.Page, params.Limit, total))
}

func (h *Handler) GetScenario(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid scenario ID")
		return
	}
	scenario, err := h.service.GetScenario(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Scenario not found")
		return
	}
	writeSuccess(w, http.StatusOK, scenario)
}

func (h *Handler) CreateScenario(w http.ResponseWriter, r *http.Request) {
	var req CreateScenarioRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if req.ModuleID == uuid.Nil || req.Code == "" || req.Name == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "module_id, code and name are required")
		return
	}
	scenario, err := h.service.CreateScenario(r.Context(), req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusCreated, scenario)
}

func (h *Handler) UpdateScenario(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid scenario ID")
		return
	}
	var req UpdateScenarioRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if err := validate("status", req.Status, validScenarioStatus); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	scenario, err := h.service.UpdateScenario(r.Context(), id, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, scenario)
}

func (h *Handler) DeleteScenario(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid scenario ID")
		return
	}
	if err := h.service.DeleteScenario(r.Context(), id); err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, map[string]bool{"deleted": true})
}

// Overview returns the dashboard summary: totals, transaction success/failure
// breakdown and recent simulation activity.
func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	overview, err := h.service.Overview(r.Context())
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, overview)
}

// ListWebhookDeliveries returns delivery attempts for one endpoint, including
// retry attempt number and failure details.
func (h *Handler) ListWebhookDeliveries(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	envID, err := uuid.Parse(chi.URLParam(r, "env_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	endpointID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid webhook ID")
		return
	}
	params := parsePagination(r)
	deliveries, total, err := h.service.WebhookDeliveries(r.Context(), tenantID, envID, endpointID, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(deliveries, params.Page, params.Limit, total))
}

// Webhooks
func (h *Handler) ListWebhooks(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	envID, err := uuid.Parse(chi.URLParam(r, "env_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	params := parsePagination(r)
	webhooks, total, err := h.service.ListWebhooks(r.Context(), tenantID, envID, params.Page, params.Limit)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, paginated(webhooks, params.Page, params.Limit, total))
}

func (h *Handler) CreateWebhook(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	envID, err := uuid.Parse(chi.URLParam(r, "env_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	var req CreateWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if req.Name == "" || req.URL == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "name and url are required")
		return
	}
	webhook, err := h.service.CreateWebhook(r.Context(), tenantID, envID, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusCreated, webhook)
}

func (h *Handler) UpdateWebhook(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	envID, err := uuid.Parse(chi.URLParam(r, "env_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid webhook ID")
		return
	}
	var req UpdateWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if err := validate("status", req.Status, validResourceStatus); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	webhook, err := h.service.UpdateWebhook(r.Context(), tenantID, envID, id, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, webhook)
}

func (h *Handler) DeleteWebhook(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	envID, err := uuid.Parse(chi.URLParam(r, "env_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid webhook ID")
		return
	}
	if err := h.service.DeleteWebhook(r.Context(), tenantID, envID, id); err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, map[string]bool{"deleted": true})
}

// Update/Delete for Environments
func (h *Handler) UpdateEnvironment(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	var req UpdateEnvironmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if err := validate("status", req.Status, validEnvironmentStatus); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	if err := validate("execution_mode", req.ExecutionMode, validExecutionMode); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	env, err := h.service.UpdateEnvironment(r.Context(), tenantID, id, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, env)
}

func (h *Handler) DeleteEnvironment(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	if err := h.service.DeleteEnvironment(r.Context(), tenantID, id); err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, map[string]bool{"deleted": true})
}

// Update/Delete for Provider Configs
func (h *Handler) UpdateProviderConfig(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	envID, err := uuid.Parse(chi.URLParam(r, "env_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid provider config ID")
		return
	}
	var req UpdateProviderConfigurationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if err := validate("status", req.Status, validResourceStatus); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_VALUE", err.Error())
		return
	}
	config, err := h.service.UpdateProviderConfig(r.Context(), tenantID, envID, id, req)
	if err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, config)
}

func (h *Handler) DeleteProviderConfig(w http.ResponseWriter, r *http.Request) {
	tenantID, err := uuid.Parse(chi.URLParam(r, "tenant_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid tenant ID")
		return
	}
	envID, err := uuid.Parse(chi.URLParam(r, "env_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid environment ID")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "Invalid provider config ID")
		return
	}
	if err := h.service.DeleteProviderConfig(r.Context(), tenantID, envID, id); err != nil {
		h.writeInternalError(w, err, "The request could not be completed")
		return
	}
	writeSuccess(w, http.StatusOK, map[string]bool{"deleted": true})
}
