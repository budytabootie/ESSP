package admin

import (
	"time"

	"github.com/google/uuid"
)

// AdminUser represents an admin user
type AdminUser struct {
	ID          uuid.UUID  `json:"id"`
	Username    string     `json:"username"`
	Email       string     `json:"email"`
	Role        string     `json:"role"` // super_admin, admin, support
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

// GetID returns the admin user ID as string
func (u *AdminUser) GetID() string {
	return u.ID.String()
}

// GetUsername returns the admin username
func (u *AdminUser) GetUsername() string {
	return u.Username
}

// GetRole returns the admin role
func (u *AdminUser) GetRole() string {
	return u.Role
}

// Tenant represents a tenant (admin view)
type Tenant struct {
	ID        uuid.UUID              `json:"id"`
	Name      string                 `json:"name"`
	Slug      string                 `json:"slug"`
	Status    string                 `json:"status"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// Environment represents an environment (admin view)
type Environment struct {
	ID            uuid.UUID              `json:"id"`
	TenantID      uuid.UUID              `json:"tenant_id"`
	Name          string                 `json:"name"`
	Slug          string                 `json:"slug"`
	Status        string                 `json:"status"`
	ExecutionMode string                 `json:"execution_mode"`
	Settings      map[string]interface{} `json:"settings"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// APIKey represents an API key (admin view)
type APIKey struct {
	ID            uuid.UUID  `json:"id"`
	TenantID      uuid.UUID  `json:"tenant_id"`
	EnvironmentID uuid.UUID  `json:"environment_id"`
	Name          string     `json:"name"`
	KeyPrefix     string     `json:"key_prefix"`
	Scopes        []string   `json:"scopes"`
	Status        string     `json:"status"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	LastUsedAt    *time.Time `json:"last_used_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// Module represents a module (admin view)
type Module struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// Provider represents a provider (admin view)
type Provider struct {
	ID           uuid.UUID              `json:"id"`
	ModuleID     uuid.UUID              `json:"module_id"`
	ModuleCode   string                 `json:"module_code,omitempty"`
	Code         string                 `json:"code"`
	Name         string                 `json:"name"`
	AdapterType  string                 `json:"adapter_type"`
	Status       string                 `json:"status"`
	Capabilities map[string]interface{} `json:"capabilities"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// ProviderConfiguration represents a provider configuration (admin view)
type ProviderConfiguration struct {
	ID              uuid.UUID              `json:"id"`
	TenantID        uuid.UUID              `json:"tenant_id"`
	EnvironmentID   uuid.UUID              `json:"environment_id"`
	ProviderID      uuid.UUID              `json:"provider_id"`
	ProviderCode    string                 `json:"provider_code,omitempty"`
	Status          string                 `json:"status"`
	Configuration   map[string]interface{} `json:"configuration"`
	SecretReference string                 `json:"secret_reference,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

// Scenario represents a scenario (admin view)
type Scenario struct {
	ID          uuid.UUID              `json:"id"`
	TenantID    *uuid.UUID             `json:"tenant_id,omitempty"` // null = system scenario
	ModuleID    uuid.UUID              `json:"module_id"`
	ModuleCode  string                 `json:"module_code,omitempty"`
	ProviderID  *uuid.UUID             `json:"provider_id,omitempty"`
	Code        string                 `json:"code"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Scope       string                 `json:"scope"` // system, tenant
	Status      string                 `json:"status"`
	Rules       map[string]interface{} `json:"rules"` // latest version definition
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// ScenarioVersion represents a scenario version (admin view)
type ScenarioVersion struct {
	ID          uuid.UUID              `json:"id"`
	ScenarioID  uuid.UUID              `json:"scenario_id"`
	Version     int                    `json:"version"`
	Status      string                 `json:"status"` // draft, published, superseded, archived
	Definition  map[string]interface{} `json:"definition"`
	CreatedBy   *uuid.UUID             `json:"created_by,omitempty"`
	PublishedAt *time.Time             `json:"published_at,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// TenantScenarioConfig represents a tenant's scenario configuration (admin view)
type TenantScenarioConfig struct {
	ID                   uuid.UUID              `json:"id"`
	TenantID             uuid.UUID              `json:"tenant_id"`
	EnvironmentID        *uuid.UUID             `json:"environment_id,omitempty"`
	ScenarioID           uuid.UUID              `json:"scenario_id"`
	ScenarioCode         string                 `json:"scenario_code,omitempty"`
	Enabled              bool                   `json:"enabled"`
	VersionSelectionMode string                 `json:"version_selection_mode"` // follow_default, pinned
	PinnedVersionID      *uuid.UUID             `json:"pinned_version_id,omitempty"`
	OverrideConfig       map[string]interface{} `json:"override_config"`
	CreatedAt            time.Time              `json:"created_at"`
	UpdatedAt            time.Time              `json:"updated_at"`
}

// TransactionSummary represents a transaction (admin view)
type TransactionSummary struct {
	ID             uuid.UUID `json:"id"`
	TenantID       uuid.UUID `json:"tenant_id"`
	TenantName     string    `json:"tenant_name,omitempty"`
	EnvironmentID  uuid.UUID `json:"environment_id"`
	ModuleID       uuid.UUID `json:"module_id"`
	ModuleCode     string    `json:"module_code,omitempty"`
	TransactionRef string    `json:"transaction_ref"`
	ProviderRef    string    `json:"provider_ref,omitempty"`
	Status         string    `json:"status"`
	AmountMinor    int64     `json:"amount_minor"`
	Currency       string    `json:"currency"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// TransactionEventSummary represents a transaction event (admin view)
type TransactionEventSummary struct {
	ID             uuid.UUID              `json:"id"`
	TransactionID  uuid.UUID              `json:"transaction_id"`
	EventType      string                 `json:"event_type"`
	PreviousStatus string                 `json:"previous_status"`
	NewStatus      string                 `json:"new_status"`
	Payload        map[string]interface{} `json:"payload"`
	OccurredAt     time.Time              `json:"occurred_at"`
}

// WebhookEndpoint represents a webhook endpoint (admin view)
type WebhookEndpoint struct {
	ID              uuid.UUID `json:"id"`
	TenantID        uuid.UUID `json:"tenant_id"`
	EnvironmentID   uuid.UUID `json:"environment_id"`
	Name            string    `json:"name"`
	URL             string    `json:"url"`
	Events          string    `json:"events"` // comma-separated subscribed event types
	SecretReference string    `json:"secret_reference,omitempty"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// WebhookSubscription represents a webhook subscription (admin view)
type WebhookSubscription struct {
	ID         uuid.UUID `json:"id"`
	EndpointID uuid.UUID `json:"endpoint_id"`
	EventType  string    `json:"event_type"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// WebhookDeliverySummary represents a webhook delivery (admin view)
type WebhookDeliverySummary struct {
	ID             uuid.UUID  `json:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	EnvironmentID  uuid.UUID  `json:"environment_id"`
	EndpointID     uuid.UUID  `json:"endpoint_id"`
	EventID        uuid.UUID  `json:"event_id"`
	AttemptNumber  int        `json:"attempt_number"`
	Status         string     `json:"status"`
	ResponseStatus int        `json:"response_status,omitempty"`
	ErrorMessage   string     `json:"error_message,omitempty"`
	ScheduledAt    time.Time  `json:"scheduled_at"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// AuditLogSummary represents an audit log (admin view)
type AuditLogSummary struct {
	ID           uuid.UUID              `json:"id"`
	TenantID     *uuid.UUID             `json:"tenant_id,omitempty"`
	ActorType    string                 `json:"actor_type"`
	ActorID      *uuid.UUID             `json:"actor_id,omitempty"`
	Action       string                 `json:"action"`
	ResourceType string                 `json:"resource_type"`
	ResourceID   uuid.UUID              `json:"resource_id"`
	Changes      map[string]interface{} `json:"changes,omitempty"`
	IPAddress    string                 `json:"ip_address,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
}

// PaginationParams represents pagination parameters
type PaginationParams struct {
	Page  int `json:"page" query:"page"`
	Limit int `json:"limit" query:"limit"`
}

// Normalize sets defaults for pagination
func (p *PaginationParams) Normalize() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.Limit <= 0 {
		p.Limit = 20
	}
	if p.Limit > 100 {
		p.Limit = 100
	}
}

// PaginatedResponse represents a paginated response
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}

// CreateTenantRequest represents a request to create a tenant
type CreateTenantRequest struct {
	Name     string                 `json:"name"`
	Slug     string                 `json:"slug"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// UpdateTenantRequest represents a request to update a tenant
type UpdateTenantRequest struct {
	Name     string                 `json:"name,omitempty"`
	Status   string                 `json:"status,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// CreateEnvironmentRequest represents a request to create an environment
type CreateEnvironmentRequest struct {
	Name          string                 `json:"name"`
	Slug          string                 `json:"slug"`
	ExecutionMode string                 `json:"execution_mode"`
	Settings      map[string]interface{} `json:"settings,omitempty"`
}

// UpdateEnvironmentRequest represents a request to update an environment
type UpdateEnvironmentRequest struct {
	Name          string                 `json:"name,omitempty"`
	Slug          string                 `json:"slug,omitempty"`
	Status        string                 `json:"status,omitempty"`
	ExecutionMode string                 `json:"execution_mode,omitempty"`
	Settings      map[string]interface{} `json:"settings,omitempty"`
}

// CreateAdminUserRequest represents a request to create an admin user
type CreateAdminUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// UpdateAdminUserRequest represents a request to update an admin user
type UpdateAdminUserRequest struct {
	Email    string `json:"email,omitempty"`
	Password string `json:"password,omitempty"`
	Role     string `json:"role,omitempty"`
	Status   string `json:"status,omitempty"`
}

// UpdateProviderConfigurationRequest represents a request to update provider config
type UpdateProviderConfigurationRequest struct {
	Status        string                 `json:"status,omitempty"`
	Configuration map[string]interface{} `json:"configuration,omitempty"`
}

// CreateWebhookRequest represents a request to create a webhook
type CreateWebhookRequest struct {
	Name      string   `json:"name"`
	URL       string   `json:"url"`
	SecretRef string   `json:"secret_reference,omitempty"`
	Events    []string `json:"events,omitempty"`
}

// UpdateWebhookRequest represents a request to update a webhook
type UpdateWebhookRequest struct {
	Name      string   `json:"name,omitempty"`
	URL       string   `json:"url,omitempty"`
	Status    string   `json:"status,omitempty"`
	SecretRef string   `json:"secret_reference,omitempty"`
	Events    []string `json:"events,omitempty"`
}

// CreateAPIKeyRequest represents a request to create an API key
type CreateAPIKeyRequest struct {
	Name          string   `json:"name"`
	Scopes        []string `json:"scopes"`
	ExpiresAt     *string  `json:"expires_at,omitempty"` // ISO 8601
	EnvironmentID string   `json:"environment_id"`
}

// CreateProviderConfigurationRequest represents a request to create provider config
type CreateProviderConfigurationRequest struct {
	ProviderID    uuid.UUID              `json:"provider_id"`
	Configuration map[string]interface{} `json:"configuration"`
	SecretRef     string                 `json:"secret_reference,omitempty"`
}

// CreateScenarioRequest represents a request to create a scenario
type CreateScenarioRequest struct {
	TenantID    *uuid.UUID             `json:"tenant_id,omitempty"` // null = system scenario
	ModuleID    uuid.UUID              `json:"module_id"`
	ProviderID  *uuid.UUID             `json:"provider_id,omitempty"`
	Code        string                 `json:"code"`
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Rules       map[string]interface{} `json:"rules,omitempty"` // initial version definition
}

// UpdateScenarioRequest represents a request to update a scenario
type UpdateScenarioRequest struct {
	Name        string                 `json:"name,omitempty"`
	Description string                 `json:"description,omitempty"`
	Status      string                 `json:"status,omitempty"`
	Rules       map[string]interface{} `json:"rules,omitempty"`
}

// CreateScenarioVersionRequest represents a request to create a scenario version
type CreateScenarioVersionRequest struct {
	Definition map[string]interface{} `json:"definition"`
	Status     string                 `json:"status"` // draft, published
}

// TenantScenarioConfigRequest represents a request to configure tenant scenario
type TenantScenarioConfigRequest struct {
	EnvironmentID        *uuid.UUID             `json:"environment_id,omitempty"`
	ScenarioID           uuid.UUID              `json:"scenario_id"`
	Enabled              bool                   `json:"enabled"`
	VersionSelectionMode string                 `json:"version_selection_mode"` // follow_default, pinned
	PinnedVersionID      *uuid.UUID             `json:"pinned_version_id,omitempty"`
	OverrideConfig       map[string]interface{} `json:"override_config,omitempty"`
}

// CreateWebhookEndpointRequest represents a request to create a webhook endpoint
type CreateWebhookEndpointRequest struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	SecretRef string `json:"secret_reference,omitempty"`
}

// UpdateWebhookEndpointRequest represents a request to update a webhook endpoint
type UpdateWebhookEndpointRequest struct {
	Name      string `json:"name,omitempty"`
	URL       string `json:"url,omitempty"`
	Status    string `json:"status,omitempty"`
	SecretRef string `json:"secret_reference,omitempty"`
}

// CreateWebhookSubscriptionRequest represents a request to create a webhook subscription
type CreateWebhookSubscriptionRequest struct {
	EndpointID uuid.UUID `json:"endpoint_id"`
	EventType  string    `json:"event_type"`
}

// AdminAuthLoginRequest represents admin login request
type AdminAuthLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AdminAuthLoginResponse represents admin login response
type AdminAuthLoginResponse struct {
	Token     string     `json:"token"`
	ExpiresAt string     `json:"expires_at"`
	Admin     *AdminUser `json:"admin"`
}

// AdminAuthMeResponse represents current admin user response
type AdminAuthMeResponse struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// Overview is the admin dashboard summary: the numbers the architecture
// document lists for the Overview screen (total tenants, active modules,
// total transactions, transaction success/failure, recent activity).
type Overview struct {
	Tenants          int64            `json:"tenants"`
	ActiveModules    int64            `json:"active_modules"`
	TotalModules     int64            `json:"total_modules"`
	Transactions     int64            `json:"transactions"`
	Success          int64            `json:"success"`
	Failure          int64            `json:"failure"`
	OtherStatus      int64            `json:"other_status"`
	StatusBreakdown  map[string]int64 `json:"status_breakdown"`
	RecentActivity   []*RecentActivity `json:"recent_activity"`
}

// RecentActivity is one row of the dashboard's recent simulation activity:
// either a transaction or an audit log entry, newest first.
type RecentActivity struct {
	Kind      string    `json:"kind"` // transaction, audit
	ID        uuid.UUID `json:"id"`
	Label     string    `json:"label"`
	Detail    string    `json:"detail"`
	Status    string    `json:"status,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
