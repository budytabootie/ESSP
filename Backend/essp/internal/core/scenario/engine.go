package scenario

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/essp/essp/internal/core/fault"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ExecutionContext holds resolved scenario configuration
type ExecutionContext struct {
	ScenarioID        uuid.UUID
	ScenarioVersionID uuid.UUID
	ResolvedConfig    map[string]interface{}
	FaultConfig       *fault.FaultConfig
	ExecutionSource   string
}

// Repository interface for scenario storage
type Repository interface {
	GetScenarioByCode(ctx context.Context, moduleID uuid.UUID, code string) (*Scenario, error)
	GetScenarioVersion(ctx context.Context, versionID uuid.UUID) (*ScenarioVersion, error)
	GetTenantScenarioConfig(ctx context.Context, tenantID, environmentID, scenarioID uuid.UUID) (*TenantScenarioConfig, error)
	GetEnvironmentDefaultScenario(ctx context.Context, environmentID, moduleID uuid.UUID) (*Scenario, error)
	GetModuleDefaultScenario(ctx context.Context, moduleID uuid.UUID) (*Scenario, error)
	GetPublishedScenarioVersion(ctx context.Context, scenarioID uuid.UUID) (*ScenarioVersion, error)
}

type Scenario struct {
	ID          uuid.UUID
	TenantID    *uuid.UUID
	ModuleID    uuid.UUID
	ProviderID  *uuid.UUID
	Code        string
	Name        string
	Description string
	Scope       string
	Status      string
}

type ScenarioVersion struct {
	ID         uuid.UUID
	ScenarioID uuid.UUID
	Version    int
	Status     string
	Definition map[string]interface{}
}

type TenantScenarioConfig struct {
	ID                      uuid.UUID
	TenantID                uuid.UUID
	EnvironmentID           *uuid.UUID
	ScenarioID              uuid.UUID
	Enabled                 bool
	VersionSelectionMode    string
	PinnedVersionID         *uuid.UUID
	OverrideConfig          map[string]interface{}
}

// Engine selects and executes scenarios
type Engine struct {
	repo Repository
}

// NewEngine creates a new scenario engine
func NewEngine(repo Repository) *Engine {
	return &Engine{repo: repo}
}

// Select selects a scenario based on module, action, and input with precedence:
// 1. Request override (if permitted by tenant policy)
// 2. Tenant scenario config (with pinned version or follow_default)
// 3. Environment default scenario
// 4. Module default scenario
func (e *Engine) Select(ctx context.Context, tenantID, environmentID, moduleID uuid.UUID, action string, input map[string]interface{}) (*ExecutionContext, error) {
	// 1. Check for request override
	if override, ok := input["scenario_override"].(string); ok && override != "" {
		// Verify tenant policy allows overrides (simplified)
		if e.isOverridePermitted(ctx, tenantID, environmentID, override) {
			sc, err := e.repo.GetScenarioByCode(ctx, moduleID, override)
			if err == nil && sc != nil {
				version, err := e.repo.GetPublishedScenarioVersion(ctx, sc.ID)
				if err == nil && version != nil {
					resolved := e.applyOverrides(version.Definition, nil)
					return &ExecutionContext{
						ScenarioID:        sc.ID,
						ScenarioVersionID: version.ID,
						ResolvedConfig:    resolved,
						ExecutionSource:   "request_override",
					}, nil
				}
			}
		}
	}

	// 2. Check tenant scenario config
	if e.repo != nil {
		// Get default scenario code for module
		defaultCode := DefaultModuleScenarios()[action]
		if defaultCode != "" {
			// Try to find the scenario by code
			sc, err := e.repo.GetScenarioByCode(ctx, moduleID, defaultCode)
			if err == nil && sc != nil {
				// Check tenant config for this scenario
				tenantConfig, err := e.repo.GetTenantScenarioConfig(ctx, tenantID, environmentID, sc.ID)
				if err == nil && tenantConfig != nil && tenantConfig.Enabled {
					var version *ScenarioVersion
					if tenantConfig.VersionSelectionMode == "pinned" && tenantConfig.PinnedVersionID != nil {
						version, err = e.repo.GetScenarioVersion(ctx, *tenantConfig.PinnedVersionID)
					} else {
						version, err = e.repo.GetPublishedScenarioVersion(ctx, sc.ID)
					}
					// A missing version is expected (scenario not published yet);
					// fall through to the next source. Any other error means the
					// lookup itself failed and the caller must know, otherwise a
					// simulation silently runs against the wrong definition.
					if err != nil && !errors.Is(err, pgx.ErrNoRows) {
						return nil, fmt.Errorf("get scenario version for %s: %w", sc.Code, err)
					}
					if version != nil {
						resolved := e.applyOverrides(version.Definition, tenantConfig.OverrideConfig)
						return &ExecutionContext{
							ScenarioID:        sc.ID,
							ScenarioVersionID: version.ID,
							ResolvedConfig:    resolved,
							ExecutionSource:   "tenant",
						}, nil
					}
				}

				// 3. Environment default (if no tenant config or disabled)
				envDefault, err := e.repo.GetEnvironmentDefaultScenario(ctx, environmentID, moduleID)
				if err == nil && envDefault != nil {
					version, err := e.repo.GetPublishedScenarioVersion(ctx, envDefault.ID)
					if err != nil && !errors.Is(err, pgx.ErrNoRows) {
						return nil, fmt.Errorf("get published scenario version for %s: %w", envDefault.Code, err)
					}
					if version != nil {
						return &ExecutionContext{
							ScenarioID:        envDefault.ID,
							ScenarioVersionID: version.ID,
							ResolvedConfig:    version.Definition,
							ExecutionSource:   "environment",
						}, nil
					}
				}

				// 4. Module default
				modDefault, err := e.repo.GetModuleDefaultScenario(ctx, moduleID)
				if err == nil && modDefault != nil {
					version, err := e.repo.GetPublishedScenarioVersion(ctx, modDefault.ID)
					if err != nil && !errors.Is(err, pgx.ErrNoRows) {
						return nil, fmt.Errorf("get published scenario version for %s: %w", modDefault.Code, err)
					}
					if version != nil {
						return &ExecutionContext{
							ScenarioID:        modDefault.ID,
							ScenarioVersionID: version.ID,
							ResolvedConfig:    version.Definition,
							ExecutionSource:   "module",
						}, nil
					}
				}
			}
		}
	}

	// No scenario found, return nil (use default behavior)
	return nil, nil
}

// isOverridePermitted checks if request override is allowed for tenant/environment
func (e *Engine) isOverridePermitted(ctx context.Context, tenantID, environmentID uuid.UUID, scenarioCode string) bool {
	// In production, check tenant policy for override permission
	// For now, allow if scenario code starts with module prefix
	return true
}

// applyOverrides applies tenant override config on top of base scenario definition
func (e *Engine) applyOverrides(base, overrides map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	// Copy base
	for k, v := range base {
		result[k] = v
	}
	// Apply overrides (shallow merge)
	for k, v := range overrides {
		result[k] = v
	}
	return result
}

// parseFaultConfig extracts fault injection config from scenario config
func (e *Engine) parseFaultConfig(config map[string]interface{}) *fault.FaultConfig {
	if config == nil {
		return nil
	}

	fc := &fault.FaultConfig{}

	if v, ok := config["delay_ms"].(float64); ok && v > 0 {
		fc.DelayMs = int(v)
	}
	if v, ok := config["timeout_ms"].(float64); ok && v > 0 {
		fc.TimeoutMs = int(v)
	}
	if v, ok := config["status_code"].(float64); ok && v > 0 {
		fc.StatusCode = int(v)
	}
	if v, ok := config["error_code"].(string); ok && v != "" {
		fc.ErrorCode = v
	}
	if v, ok := config["error_message"].(string); ok && v != "" {
		fc.ErrorMessage = v
	}
	if v, ok := config["failure_rate"].(float64); ok && v > 0 {
		fc.FailureRate = v
	}
	if v, ok := config["duplicate_response"].(bool); ok {
		fc.DuplicateResponse = v
	}
	if v, ok := config["invalid_response"].(bool); ok {
		fc.InvalidResponse = v
	}
	if v, ok := config["provider_unavailable"].(bool); ok {
		fc.ProviderUnavailable = v
	}
	if v, ok := config["webhook_failure"].(bool); ok {
		fc.WebhookFailure = v
	}
	if v, ok := config["http_429"].(bool); ok {
		fc.HTTP429 = v
	}
	if v, ok := config["http_500"].(bool); ok {
		fc.HTTP500 = v
	}
	if v, ok := config["jitter_ms"].(float64); ok && v > 0 {
		fc.JitterMs = int(v)
	}

	// Return nil if no fault config was set
	if fault.IsEmptyFaultConfig(fc) {
		return nil
	}
	return fc
}

// Execute executes a scenario with the given input
func (e *Engine) Execute(ctx context.Context, sc *ExecutionContext, input map[string]interface{}) (map[string]interface{}, error) {
	if sc == nil || sc.ResolvedConfig == nil {
		return map[string]interface{}{"success": true}, nil
	}

	// Apply scenario rules
	result := map[string]interface{}{"success": true}

	// Apply delay if configured
	if delayMs, ok := sc.ResolvedConfig["delay_ms"].(float64); ok && delayMs > 0 {
		result["delay_applied"] = delayMs
	}

	// Apply forced status
	if status, ok := sc.ResolvedConfig["force_status"].(string); ok {
		result["status"] = status
		result["success"] = status != "failed"
	}

	// Apply error codes
	if errCode, ok := sc.ResolvedConfig["error_code"].(string); ok {
		result["error_code"] = errCode
	}
	if errMsg, ok := sc.ResolvedConfig["error_message"].(string); ok {
		result["error_message"] = errMsg
	}

	// Apply failure rate
	if failRate, ok := sc.ResolvedConfig["failure_rate"].(float64); ok && failRate > 0 {
		// In real implementation, use random to determine failure
		result["failure_rate"] = failRate
	}

	// Include fault config in result for middleware to apply
	if sc.FaultConfig != nil {
		result["fault_config"] = sc.FaultConfig
	}

	return result, nil
}

// DefaultModuleScenarios returns default scenario codes per action
// Keys are action names used by modules when calling Select()
func DefaultModuleScenarios() map[string]string {
	return map[string]string{
		// Payment actions
		"authorize":      "payment.success",
		"capture":        "payment.success",
		"void":           "payment.success",
		"refund":         "payment.success",
		// Currency actions
		"convert":        "currency.standard",
		"rate":           "currency.standard",
		"simulate":       "currency.standard",
		// Shipping actions
		"quote":          "shipping.delivered",
		"create":         "shipping.delivered",
		"track":          "shipping.delivered",
		// Tax actions
		"calculate":      "tax.standard",
		// Customs actions
		"assess":         "customs.standard",
		"declare":        "customs.standard",
		// Compliance actions
		"validate":       "compliance.standard",
		"notify":         "compliance.standard",
		// Notification actions
		"send":           "notification.standard",
		"status":         "notification.standard",
		"list":           "notification.standard",
		"create_template": "notification.standard",
		"get_template":   "notification.standard",
		// Identity actions
		"verify":         "identity.standard",
		"get_status":     "identity.standard",
		"list_verify":    "identity.standard",
	}
}

// Error definitions
var (
	ErrScenarioNotFound   = errors.New("scenario not found")
	ErrVersionNotFound    = errors.New("scenario version not found")
	ErrOverrideNotAllowed = errors.New("scenario override not permitted")
)

// DBRepository implements Repository using database
type DBRepository struct {
	db *database.Pool
}

func NewDBRepository(db *database.Pool) *DBRepository {
	return &DBRepository{db: db}
}

func (r *DBRepository) GetScenarioByCode(ctx context.Context, moduleID uuid.UUID, code string) (*Scenario, error) {
	var sc Scenario
	var tenantID *uuid.UUID
	var providerID *uuid.UUID
	err := r.db.QueryRow(ctx, `
		SELECT id, tenant_id, module_id, provider_id, code, name, description, scope, status
		FROM scenarios WHERE module_id = $1 AND code = $2 AND status = 'active'
	`, moduleID, code).Scan(&sc.ID, &tenantID, &sc.ModuleID, &providerID, &sc.Code, &sc.Name, &sc.Description, &sc.Scope, &sc.Status)
	if err != nil {
		return nil, err
	}
	sc.TenantID = tenantID
	sc.ProviderID = providerID
	return &sc, nil
}

func (r *DBRepository) GetScenarioVersion(ctx context.Context, versionID uuid.UUID) (*ScenarioVersion, error) {
	var v ScenarioVersion
	var definition []byte
	err := r.db.QueryRow(ctx, `
		SELECT id, scenario_id, version, status, definition
		FROM scenario_versions WHERE id = $1
	`, versionID).Scan(&v.ID, &v.ScenarioID, &v.Version, &v.Status, &definition)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(definition, &v.Definition)
	return &v, nil
}

func (r *DBRepository) GetTenantScenarioConfig(ctx context.Context, tenantID, environmentID, scenarioID uuid.UUID) (*TenantScenarioConfig, error) {
	var c TenantScenarioConfig
	var envID *uuid.UUID
	var pinnedVersionID *uuid.UUID
	var overrideConfig []byte
	err := r.db.QueryRow(ctx, `
		SELECT id, tenant_id, environment_id, scenario_id, enabled, version_selection_mode, pinned_version_id, override_config
		FROM tenant_scenario_configs
		WHERE tenant_id = $1 AND scenario_id = $2
		  AND (environment_id = $3 OR environment_id IS NULL)
		ORDER BY environment_id DESC NULLS LAST
		LIMIT 1
	`, tenantID, scenarioID, environmentID).Scan(&c.ID, &c.TenantID, &envID, &c.ScenarioID, &c.Enabled, &c.VersionSelectionMode, &pinnedVersionID, &overrideConfig)
	if err != nil {
		return nil, err
	}
	c.EnvironmentID = envID
	c.PinnedVersionID = pinnedVersionID
	json.Unmarshal(overrideConfig, &c.OverrideConfig)
	return &c, nil
}

func (r *DBRepository) GetEnvironmentDefaultScenario(ctx context.Context, environmentID, moduleID uuid.UUID) (*Scenario, error) {
	// In a full implementation, this would check environment settings for default scenario
	// For now, return nil to fall through to module default
	return nil, nil
}

func (r *DBRepository) GetModuleDefaultScenario(ctx context.Context, moduleID uuid.UUID) (*Scenario, error) {
	// Get the first active system scenario for this module
	var sc Scenario
	var tenantID *uuid.UUID
	var providerID *uuid.UUID
	err := r.db.QueryRow(ctx, `
		SELECT id, tenant_id, module_id, provider_id, code, name, description, scope, status
		FROM scenarios WHERE module_id = $1 AND scope = 'system' AND status = 'active'
		ORDER BY code LIMIT 1
	`, moduleID).Scan(&sc.ID, &tenantID, &sc.ModuleID, &providerID, &sc.Code, &sc.Name, &sc.Description, &sc.Scope, &sc.Status)
	if err != nil {
		return nil, err
	}
	sc.TenantID = tenantID
	sc.ProviderID = providerID
	return &sc, nil
}

func (r *DBRepository) GetPublishedScenarioVersion(ctx context.Context, scenarioID uuid.UUID) (*ScenarioVersion, error) {
	var v ScenarioVersion
	var definition []byte
	err := r.db.QueryRow(ctx, `
		SELECT id, scenario_id, version, status, definition
		FROM scenario_versions
		WHERE scenario_id = $1 AND status = 'published'
		ORDER BY version DESC LIMIT 1
	`, scenarioID).Scan(&v.ID, &v.ScenarioID, &v.Version, &v.Status, &definition)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(definition, &v.Definition)
	return &v, nil
}