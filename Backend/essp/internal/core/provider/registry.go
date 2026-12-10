package provider

import (
	"context"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/google/uuid"
)

// Registry handles provider and module lookups
type Registry struct {
	db *database.Pool
}

// NewRegistry creates a new provider registry
func NewRegistry(db *database.Pool) *Registry {
	return &Registry{db: db}
}

// ModuleInfo represents a module
type ModuleInfo struct {
	ID          uuid.UUID
	Code        string
	Name        string
	Description string
}

// GetModuleByCode returns module by code
func (r *Registry) GetModuleByCode(ctx context.Context, code string) (*ModuleInfo, error) {
	var m ModuleInfo
	err := r.db.QueryRow(ctx, `
		SELECT id, code, name, description
		FROM modules WHERE code = $1 AND status = 'active'
	`, code).Scan(&m.ID, &m.Code, &m.Name, &m.Description)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ProviderConfigInfo represents a provider configuration
type ProviderConfigInfo struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	EnvironmentID   uuid.UUID
	ProviderID      uuid.UUID
	ProviderCode    string
	ModuleID        uuid.UUID
	ModuleCode      string
	Configuration   map[string]interface{}
	SecretReference string
}

// GetActiveProviderConfig returns the active provider configuration for a tenant/environment/module
func (r *Registry) GetActiveProviderConfig(ctx context.Context, tenantID, environmentID, moduleID uuid.UUID) (*ProviderConfigInfo, error) {
	var pc ProviderConfigInfo
	var config []byte
	err := r.db.QueryRow(ctx, `
		SELECT pc.id, pc.tenant_id, pc.environment_id, pc.provider_id, p.code,
		       pc.module_id, m.code, pc.configuration, pc.secret_reference
		FROM provider_configurations pc
		JOIN providers p ON p.id = pc.provider_id
		JOIN modules m ON m.id = p.module_id
		WHERE pc.tenant_id = $1 AND pc.environment_id = $2 AND m.id = $3 AND pc.status = 'active'
		LIMIT 1
	`, tenantID, environmentID, moduleID).Scan(&pc.ID, &pc.TenantID, &pc.EnvironmentID, &pc.ProviderID, &pc.ProviderCode,
		&pc.ModuleID, &pc.ModuleCode, &config, &pc.SecretReference)
	if err != nil {
		return nil, err
	}
	// configuration is JSONB, we can leave it as bytes or unmarshal
	return &pc, nil
}

// GetProviderConfig returns a specific provider configuration by ID
func (r *Registry) GetProviderConfig(ctx context.Context, configID uuid.UUID) (*ProviderConfigInfo, error) {
	var pc ProviderConfigInfo
	var config []byte
	err := r.db.QueryRow(ctx, `
		SELECT pc.id, pc.tenant_id, pc.environment_id, pc.provider_id, p.code,
		       pc.module_id, m.code, pc.configuration, pc.secret_reference
		FROM provider_configurations pc
		JOIN providers p ON p.id = pc.provider_id
		JOIN modules m ON m.id = p.module_id
		WHERE pc.id = $1
	`, configID).Scan(&pc.ID, &pc.TenantID, &pc.EnvironmentID, &pc.ProviderID, &pc.ProviderCode,
		&pc.ModuleID, &pc.ModuleCode, &config, &pc.SecretReference)
	if err != nil {
		return nil, err
	}
	return &pc, nil
}

// ListProviderConfigs lists all provider configs for a tenant/environment
func (r *Registry) ListProviderConfigs(ctx context.Context, tenantID, environmentID uuid.UUID) ([]*ProviderConfigInfo, error) {
	rows, err := r.db.Query(ctx, `
		SELECT pc.id, pc.tenant_id, pc.environment_id, pc.provider_id, p.code,
		       pc.module_id, m.code, pc.configuration, pc.secret_reference, pc.status
		FROM provider_configurations pc
		JOIN providers p ON p.id = pc.provider_id
		JOIN modules m ON m.id = p.module_id
		WHERE pc.tenant_id = $1 AND pc.environment_id = $2
		ORDER BY pc.created_at DESC
	`, tenantID, environmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []*ProviderConfigInfo
	for rows.Next() {
		var pc ProviderConfigInfo
		var config []byte
		var status string
		if err := rows.Scan(&pc.ID, &pc.TenantID, &pc.EnvironmentID, &pc.ProviderID, &pc.ProviderCode,
			&pc.ModuleID, &pc.ModuleCode, &config, &pc.SecretReference, &status); err != nil {
			return nil, err
		}
		configs = append(configs, &pc)
	}
	return configs, nil
}

// GetProvidersByModule returns all providers for a module
func (r *Registry) GetProvidersByModule(ctx context.Context, moduleID uuid.UUID) ([]Provider, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, module_id, code, name, adapter_type, status, capabilities, metadata
		FROM providers WHERE module_id = $1 AND status = 'active'
	`, moduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var providers []Provider
	for rows.Next() {
		var p Provider
		var capabilities, metadata []byte
		if err := rows.Scan(&p.ID, &p.ModuleID, &p.Code, &p.Name, &p.AdapterType, &p.Status, &capabilities, &metadata); err != nil {
			return nil, err
		}
		providers = append(providers, p)
	}
	return providers, nil
}

// Provider represents a provider definition
type Provider struct {
	ID           uuid.UUID
	ModuleID     uuid.UUID
	Code         string
	Name         string
	AdapterType  string
	Status       string
	Capabilities map[string]interface{}
	Metadata     map[string]interface{}
}