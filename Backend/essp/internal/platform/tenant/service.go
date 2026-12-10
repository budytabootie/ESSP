package tenant

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
)

// Service handles tenant and environment resolution
type Service struct {
	db  *database.Pool
	log *logger.Logger
}

// NewService creates a new tenant service
func NewService(db *database.Pool, log *logger.Logger) *Service {
	return &Service{db: db, log: log}
}

// Tenant represents a tenant
type Tenant struct {
	ID        string
	Name      string
	Slug      string
	Status    string
	Metadata  map[string]interface{}
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Environment represents an environment
type Environment struct {
	ID             string
	TenantID       string
	Name           string
	Slug           string
	Status         string
	ExecutionMode  string
	Settings       map[string]interface{}
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// TenantContext holds resolved tenant and environment
type TenantContext struct {
	TenantID      string
	EnvironmentID string
	Tenant        *Tenant
	Environment   *Environment
}

// Resolve resolves tenant and environment by IDs
func (s *Service) Resolve(ctx context.Context, tenantID, environmentID string) (*TenantContext, error) {
	// Fetch tenant
	t, err := s.getTenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant: %w", err)
	}

	// Fetch environment
	env, err := s.getEnvironment(ctx, tenantID, environmentID)
	if err != nil {
		return nil, fmt.Errorf("environment: %w", err)
	}

	// Check status
	if t.Status != "active" {
		return nil, errors.New("tenant not active")
	}
	if env.Status != "active" {
		return nil, errors.New("environment not active")
	}

	return &TenantContext{
		TenantID:      tenantID,
		EnvironmentID: environmentID,
		Tenant:        t,
		Environment:   env,
	}, nil
}

func (s *Service) getTenant(ctx context.Context, id string) (*Tenant, error) {
	var t Tenant
	var metadata []byte
	err := s.db.QueryRow(ctx, `
		SELECT id, name, slug, status, metadata, created_at, updated_at
		FROM tenants WHERE id = $1
	`, id).Scan(&t.ID, &t.Name, &t.Slug, &t.Status, &metadata, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Service) getEnvironment(ctx context.Context, tenantID, envID string) (*Environment, error) {
	var env Environment
	var settings []byte
	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, name, slug, status, execution_mode, settings, created_at, updated_at
		FROM environments WHERE id = $1 AND tenant_id = $2
	`, envID, tenantID).Scan(&env.ID, &env.TenantID, &env.Name, &env.Slug, &env.Status, &env.ExecutionMode, &settings, &env.CreatedAt, &env.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &env, nil
}

// GetTenantBySlug fetches tenant by slug
func (s *Service) GetTenantBySlug(ctx context.Context, slug string) (*Tenant, error) {
	var t Tenant
	var metadata []byte
	err := s.db.QueryRow(ctx, `
		SELECT id, name, slug, status, metadata, created_at, updated_at
		FROM tenants WHERE slug = $1
	`, slug).Scan(&t.ID, &t.Name, &t.Slug, &t.Status, &metadata, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// GetEnvironmentBySlug fetches environment by slug within tenant
func (s *Service) GetEnvironmentBySlug(ctx context.Context, tenantID, slug string) (*Environment, error) {
	var env Environment
	var settings []byte
	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, name, slug, status, execution_mode, settings, created_at, updated_at
		FROM environments WHERE tenant_id = $1 AND slug = $2
	`, tenantID, slug).Scan(&env.ID, &env.TenantID, &env.Name, &env.Slug, &env.Status, &env.ExecutionMode, &settings, &env.CreatedAt, &env.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &env, nil
}

// ListTenants lists all tenants (admin only)
func (s *Service) ListTenants(ctx context.Context) ([]*Tenant, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, name, slug, status, metadata, created_at, updated_at
		FROM tenants ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []*Tenant
	for rows.Next() {
		var t Tenant
		var metadata []byte
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Status, &metadata, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tenants = append(tenants, &t)
	}
	return tenants, nil
}

// CreateTenant creates a new tenant
func (s *Service) CreateTenant(ctx context.Context, name, slug string) (*Tenant, error) {
	var t Tenant
	err := s.db.QueryRow(ctx, `
		INSERT INTO tenants (name, slug) VALUES ($1, $2)
		RETURNING id, name, slug, status, metadata, created_at, updated_at
	`, name, slug).Scan(&t.ID, &t.Name, &t.Slug, &t.Status, &t.Metadata, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// CreateEnvironment creates a new environment for a tenant
func (s *Service) CreateEnvironment(ctx context.Context, tenantID, name, slug, executionMode string) (*Environment, error) {
	var env Environment
	err := s.db.QueryRow(ctx, `
		INSERT INTO environments (tenant_id, name, slug, execution_mode) VALUES ($1, $2, $3, $4)
		RETURNING id, tenant_id, name, slug, status, execution_mode, settings, created_at, updated_at
	`, tenantID, name, slug, executionMode).Scan(&env.ID, &env.TenantID, &env.Name, &env.Slug, &env.Status, &env.ExecutionMode, &env.Settings, &env.CreatedAt, &env.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &env, nil
}