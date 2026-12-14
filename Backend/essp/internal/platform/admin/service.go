package admin

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	db  *database.Pool
	log *logger.Logger
}

func NewAdminService(db *database.Pool, log *logger.Logger) *AdminService {
	return &AdminService{db: db, log: log}
}

// Tenants
func (s *AdminService) ListTenants(ctx context.Context, page, limit int) ([]*Tenant, int64, error) {
	offset := (page - 1) * limit
	rows, err := s.db.Query(ctx, `
		SELECT id, name, slug, status, metadata, created_at, updated_at
		FROM tenants
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tenants []*Tenant
	for rows.Next() {
		var t Tenant
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.Status, &t.Metadata, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, err
		}
		tenants = append(tenants, &t)
	}

	var total int64
	s.db.QueryRow(ctx, `SELECT COUNT(*) FROM tenants`).Scan(&total)
	return tenants, total, nil
}

func (s *AdminService) GetTenant(ctx context.Context, id uuid.UUID) (*Tenant, error) {
	var t Tenant
	err := s.db.QueryRow(ctx, `
		SELECT id, name, slug, status, metadata, created_at, updated_at
		FROM tenants WHERE id = $1
	`, id).Scan(&t.ID, &t.Name, &t.Slug, &t.Status, &t.Metadata, &t.CreatedAt, &t.UpdatedAt)
	return &t, err
}

func (s *AdminService) CreateTenant(ctx context.Context, req CreateTenantRequest) (*Tenant, error) {
	t := &Tenant{
		ID:        uuid.New(),
		Name:      req.Name,
		Slug:      req.Slug,
		Status:    "active",
		Metadata:  req.Metadata,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_, err := s.db.Exec(ctx, `
		INSERT INTO tenants (id, name, slug, status, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, t.ID, t.Name, t.Slug, t.Status, t.Metadata, t.CreatedAt, t.UpdatedAt)
	return t, err
}

func (s *AdminService) UpdateTenant(ctx context.Context, id uuid.UUID, req UpdateTenantRequest) (*Tenant, error) {
	t, err := s.GetTenant(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		t.Name = req.Name
	}
	if req.Status != "" {
		t.Status = req.Status
	}
	if req.Metadata != nil {
		t.Metadata = req.Metadata
	}
	t.UpdatedAt = time.Now()
	_, err = s.db.Exec(ctx, `
		UPDATE tenants SET name = $1, status = $2, metadata = $3, updated_at = $4 WHERE id = $5
	`, t.Name, t.Status, t.Metadata, t.UpdatedAt, t.ID)
	return t, err
}

// Environments
func (s *AdminService) ListEnvironments(ctx context.Context, tenantID uuid.UUID, page, limit int) ([]*Environment, int64, error) {
	offset := (page - 1) * limit
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, name, slug, status, execution_mode, settings, created_at, updated_at
		FROM environments WHERE tenant_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, tenantID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var envs []*Environment
	for rows.Next() {
		var e Environment
		if err := rows.Scan(&e.ID, &e.TenantID, &e.Name, &e.Slug, &e.Status, &e.ExecutionMode, &e.Settings, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, 0, err
		}
		envs = append(envs, &e)
	}

	var total int64
	s.db.QueryRow(ctx, `SELECT COUNT(*) FROM environments WHERE tenant_id = $1`, tenantID).Scan(&total)
	return envs, total, nil
}

func (s *AdminService) CreateEnvironment(ctx context.Context, tenantID uuid.UUID, req CreateEnvironmentRequest) (*Environment, error) {
	e := &Environment{
		ID:            uuid.New(),
		TenantID:      tenantID,
		Name:          req.Name,
		Slug:          req.Slug,
		Status:        "active",
		ExecutionMode: req.ExecutionMode,
		Settings:      req.Settings,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	_, err := s.db.Exec(ctx, `
		INSERT INTO environments (id, tenant_id, name, slug, status, execution_mode, settings, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, e.ID, e.TenantID, e.Name, e.Slug, e.Status, e.ExecutionMode, e.Settings, e.CreatedAt, e.UpdatedAt)
	return e, err
}

// API Keys
func (s *AdminService) ListAPIKeys(ctx context.Context, tenantID uuid.UUID, envID *uuid.UUID, page, limit int) ([]*APIKey, int64, error) {
	offset := (page - 1) * limit
	query := `
		SELECT id, tenant_id, environment_id, name, key_prefix, scopes, status, expires_at, last_used_at, created_at
		FROM tenant_api_keys WHERE tenant_id = $1`
	args := []interface{}{tenantID}
	countQuery := `SELECT COUNT(*) FROM tenant_api_keys WHERE tenant_id = $1`
	if envID != nil {
		query += ` AND environment_id = $2`
		countQuery += ` AND environment_id = $2`
		args = append(args, *envID)
	}
	query += ` ORDER BY created_at DESC LIMIT $` + strconv.Itoa(len(args)+1) + ` OFFSET $` + strconv.Itoa(len(args)+2)
	args = append(args, limit, offset)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var keys []*APIKey
	for rows.Next() {
		var k APIKey
		if err := rows.Scan(&k.ID, &k.TenantID, &k.EnvironmentID, &k.Name, &k.KeyPrefix, &k.Scopes, &k.Status, &k.ExpiresAt, &k.LastUsedAt, &k.CreatedAt); err != nil {
			return nil, 0, err
		}
		keys = append(keys, &k)
	}

	var total int64
	countArgs := args[:len(args)-2]
	s.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	return keys, total, nil
}

func (s *AdminService) CreateAPIKey(ctx context.Context, tenantID uuid.UUID, req CreateAPIKeyRequest) (string, *APIKey, error) {
	// Generate key
	keyBytes := make([]byte, 32)
	rand.Read(keyBytes)
	rawKey := base64.RawURLEncoding.EncodeToString(keyBytes)
	fullKey := "essp_test_" + rawKey

	// Hash it
	hash, err := bcrypt.GenerateFromPassword([]byte(fullKey), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, err
	}

	envID, err := uuid.Parse(req.EnvironmentID)
	if err != nil {
		return "", nil, err
	}

	k := &APIKey{
		ID:            uuid.New(),
		TenantID:      tenantID,
		EnvironmentID: envID,
		Name:          req.Name,
		KeyPrefix:     fullKey[:18],
		Scopes:        req.Scopes,
		Status:        "active",
		CreatedAt:     time.Now(),
	}
	if k.Scopes == nil {
		k.Scopes = []string{}
	}

	if req.ExpiresAt != nil {
		exp, _ := time.Parse(time.RFC3339, *req.ExpiresAt)
		k.ExpiresAt = &exp
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO tenant_api_keys (id, tenant_id, environment_id, name, key_prefix, key_hash, scopes, status, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, k.ID, k.TenantID, k.EnvironmentID, k.Name, k.KeyPrefix, string(hash), k.Scopes, k.Status, k.ExpiresAt, k.CreatedAt)
	return fullKey, k, err
}

func (s *AdminService) RevokeAPIKey(ctx context.Context, tenantID, keyID uuid.UUID) error {
	_, err := s.db.Exec(ctx, `UPDATE tenant_api_keys SET status = 'revoked' WHERE id = $1 AND tenant_id = $2`, keyID, tenantID)
	return err
}

// Provider Configurations
func (s *AdminService) ListProviderConfigs(ctx context.Context, tenantID, envID uuid.UUID, page, limit int) ([]*ProviderConfiguration, int64, error) {
	offset := (page - 1) * limit
	rows, err := s.db.Query(ctx, `
		SELECT pc.id, pc.tenant_id, pc.environment_id, pc.provider_id, p.code,
		       pc.status, pc.configuration, pc.secret_reference, pc.created_at, pc.updated_at
		FROM provider_configurations pc
		JOIN providers p ON p.id = pc.provider_id
		WHERE pc.tenant_id = $1 AND pc.environment_id = $2
		ORDER BY pc.created_at DESC LIMIT $3 OFFSET $4
	`, tenantID, envID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var configs []*ProviderConfiguration
	for rows.Next() {
		var c ProviderConfiguration
		if err := rows.Scan(&c.ID, &c.TenantID, &c.EnvironmentID, &c.ProviderID, &c.ProviderCode, &c.Status, &c.Configuration, &c.SecretReference, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, err
		}
		configs = append(configs, &c)
	}

	var total int64
	s.db.QueryRow(ctx, `SELECT COUNT(*) FROM provider_configurations WHERE tenant_id = $1 AND environment_id = $2`, tenantID, envID).Scan(&total)
	return configs, total, nil
}

func (s *AdminService) CreateProviderConfig(ctx context.Context, tenantID, envID uuid.UUID, req CreateProviderConfigurationRequest) (*ProviderConfiguration, error) {
	c := &ProviderConfiguration{
		ID:              uuid.New(),
		TenantID:        tenantID,
		EnvironmentID:   envID,
		ProviderID:      req.ProviderID,
		Status:          "active",
		Configuration:   req.Configuration,
		SecretReference: req.SecretRef,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	_, err := s.db.Exec(ctx, `
		INSERT INTO provider_configurations (id, tenant_id, environment_id, provider_id, status, configuration, secret_reference, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, c.ID, c.TenantID, c.EnvironmentID, c.ProviderID, c.Status, c.Configuration, c.SecretReference, c.CreatedAt, c.UpdatedAt)
	return c, err
}

// Transactions
func (s *AdminService) ListTransactions(ctx context.Context, tenantID *uuid.UUID, page, limit int) ([]*TransactionSummary, int64, error) {
	offset := (page - 1) * limit
	query := `
		SELECT t.id, t.tenant_id, tn.name, t.environment_id, t.module_id, m.code,
		       t.transaction_reference, t.provider_reference, t.status,
		       t.amount_minor, t.currency, t.created_at, t.updated_at
		FROM transactions t
		JOIN tenants tn ON tn.id = t.tenant_id
		JOIN modules m ON m.id = t.module_id
	`
	args := []interface{}{limit, offset}
	var total int64

	if tenantID != nil {
		query += ` WHERE t.tenant_id = $3 ORDER BY t.created_at DESC LIMIT $1 OFFSET $2`
		args = append(args, *tenantID)
		s.db.QueryRow(ctx, `SELECT COUNT(*) FROM transactions WHERE tenant_id = $1`, *tenantID).Scan(&total)
	} else {
		query += ` ORDER BY t.created_at DESC LIMIT $1 OFFSET $2`
		s.db.QueryRow(ctx, `SELECT COUNT(*) FROM transactions`).Scan(&total)
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var txs []*TransactionSummary
	for rows.Next() {
		var t TransactionSummary
		if err := rows.Scan(&t.ID, &t.TenantID, &t.TenantName, &t.EnvironmentID, &t.ModuleID, &t.ModuleCode, &t.TransactionRef, &t.ProviderRef, &t.Status, &t.AmountMinor, &t.Currency, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, err
		}
		txs = append(txs, &t)
	}

	return txs, total, nil
}

// Audit Logs
func (s *AdminService) ListAuditLogs(ctx context.Context, tenantID *uuid.UUID, page, limit int) ([]*AuditLogSummary, int64, error) {
	offset := (page - 1) * limit
	query := `
		SELECT id, tenant_id, actor_type, actor_id, action, resource_type, resource_id, changes, ip_address, created_at
		FROM audit_logs
	`
	args := []interface{}{limit, offset}
	var total int64

	if tenantID != nil {
		query += ` WHERE tenant_id = $3 ORDER BY created_at DESC LIMIT $1 OFFSET $2`
		args = append(args, *tenantID)
		s.db.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs WHERE tenant_id = $1`, *tenantID).Scan(&total)
	} else {
		query += ` ORDER BY created_at DESC LIMIT $1 OFFSET $2`
		s.db.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs`).Scan(&total)
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*AuditLogSummary
	for rows.Next() {
		var l AuditLogSummary
		if err := rows.Scan(&l.ID, &l.TenantID, &l.ActorType, &l.ActorID, &l.Action, &l.ResourceType, &l.ResourceID, &l.Changes, &l.IPAddress, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		logs = append(logs, &l)
	}

	return logs, total, nil
}

// Admin Users
func (s *AdminService) ListAdminUsers(ctx context.Context, page, limit int) ([]*AdminUser, int64, error) {
	offset := (page - 1) * limit
	rows, err := s.db.Query(ctx, `
		SELECT id, username, email, role, status, created_at, updated_at, last_login_at
		FROM admins
		ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*AdminUser
	for rows.Next() {
		var u AdminUser
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt); err != nil {
			return nil, 0, err
		}
		users = append(users, &u)
	}

	var total int64
	s.db.QueryRow(ctx, `SELECT COUNT(*) FROM admins`).Scan(&total)
	return users, total, nil
}

func (s *AdminService) GetAdminUser(ctx context.Context, id uuid.UUID) (*AdminUser, error) {
	var u AdminUser
	err := s.db.QueryRow(ctx, `
		SELECT id, username, email, role, status, created_at, updated_at, last_login_at
		FROM admins WHERE id = $1
	`, id).Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt)
	return &u, err
}

// LoginAdminUser verifies admin credentials and returns user with updated last_login_at
func (s *AdminService) LoginAdminUser(ctx context.Context, email, password string) (*AdminUser, error) {
	var u AdminUser
	var passwordHash string
	err := s.db.QueryRow(ctx, `
		SELECT id, username, email, password_hash, role, status, created_at, updated_at, last_login_at
		FROM admins WHERE email = $1
	`, email).Scan(&u.ID, &u.Username, &u.Email, &passwordHash, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt)
	if err != nil {
		return nil, err
	}

	if u.Status != "active" {
		return nil, ErrAdminInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Update last_login_at
	now := time.Now()
	_, err = s.db.Exec(ctx, `UPDATE admins SET last_login_at = $1 WHERE id = $2`, now, u.ID)
	if err != nil {
		s.log.Warn("failed to update last_login_at", "error", err.Error())
	}
	u.LastLoginAt = &now

	return &u, nil
}

// StoreAdminToken stores a token for an admin user
func (s *AdminService) StoreAdminToken(ctx context.Context, adminID uuid.UUID, token string, expiresAt time.Time) error {
	_, err := s.db.Exec(ctx, `
		UPDATE admins SET token = $1, token_expires_at = $2 WHERE id = $3
	`, token, expiresAt, adminID)
	return err
}

// ValidateAdminToken validates an admin token and returns the admin user
func (s *AdminService) ValidateAdminToken(ctx context.Context, token string) (*AdminUser, error) {
	var u AdminUser
	var tokenExpiresAt *time.Time
	err := s.db.QueryRow(ctx, `
		SELECT id, username, email, role, status, created_at, updated_at, last_login_at, token_expires_at
		FROM admins WHERE token = $1
	`, token).Scan(&u.ID, &u.Username, &u.Email, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt, &tokenExpiresAt)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if u.Status != "active" {
		return nil, ErrAdminInactive
	}

	if tokenExpiresAt != nil && tokenExpiresAt.Before(time.Now()) {
		return nil, ErrTokenExpired
	}

	return &u, nil
}

// RevokeAdminToken revokes an admin token
func (s *AdminService) RevokeAdminToken(ctx context.Context, adminID uuid.UUID) error {
	_, err := s.db.Exec(ctx, `
		UPDATE admins SET token = NULL, token_expires_at = NULL WHERE id = $1
	`, adminID)
	return err
}

var (
	ErrAdminInactive      = errors.New("admin user is inactive")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
)

func (s *AdminService) CreateAdminUser(ctx context.Context, req CreateAdminUserRequest) (*AdminUser, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &AdminUser{
		ID:        uuid.New(),
		Username:  req.Username,
		Email:     req.Email,
		Role:      req.Role,
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO admins (id, username, email, password_hash, role, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, u.ID, u.Username, u.Email, string(hash), u.Role, u.Status, u.CreatedAt, u.UpdatedAt)
	return u, err
}

func (s *AdminService) UpdateAdminUser(ctx context.Context, id uuid.UUID, req UpdateAdminUserRequest) (*AdminUser, error) {
	u, err := s.GetAdminUser(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Email != "" {
		u.Email = req.Email
	}
	if req.Role != "" {
		u.Role = req.Role
	}
	if req.Status != "" {
		u.Status = req.Status
	}
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		u.UpdatedAt = time.Now()
		_, err = s.db.Exec(ctx, `
			UPDATE admins SET email = $1, role = $2, status = $3, password_hash = $4, updated_at = $5 WHERE id = $6
		`, u.Email, u.Role, u.Status, string(hash), u.UpdatedAt, u.ID)
		return u, err
	}
	u.UpdatedAt = time.Now()
	_, err = s.db.Exec(ctx, `
		UPDATE admins SET email = $1, role = $2, status = $3, updated_at = $4 WHERE id = $5
	`, u.Email, u.Role, u.Status, u.UpdatedAt, u.ID)
	return u, err
}

func (s *AdminService) DeleteAdminUser(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM admins WHERE id = $1`, id)
	return err
}

// Modules & Providers (read-only)
func (s *AdminService) ListModules(ctx context.Context) ([]*Module, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, code, name, description, status
		FROM modules
		ORDER BY code
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var modules []*Module
	for rows.Next() {
		var m Module
		if err := rows.Scan(&m.ID, &m.Code, &m.Name, &m.Description, &m.Status); err != nil {
			return nil, err
		}
		modules = append(modules, &m)
	}
	return modules, nil
}

func (s *AdminService) ListProviders(ctx context.Context, moduleID *uuid.UUID) ([]*Provider, error) {
	query := `
		SELECT id, module_id, code, name, adapter_type, status
		FROM providers
	`
	args := []interface{}{}
	if moduleID != nil {
		query += ` WHERE module_id = $1`
		args = append(args, *moduleID)
	}
	query += ` ORDER BY code`

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var providers []*Provider
	for rows.Next() {
		var p Provider
		if err := rows.Scan(&p.ID, &p.ModuleID, &p.Code, &p.Name, &p.AdapterType, &p.Status); err != nil {
			return nil, err
		}
		providers = append(providers, &p)
	}
	return providers, nil
}

// Scenarios
// scenarioSelect reads the scenario row plus the current published version's
// definition. Rules are stored on scenario_versions (immutable per ADR-002),
// not on the scenarios row, so the admin view aggregates them for display.
const scenarioSelect = `
	SELECT s.id, s.tenant_id, s.module_id, m.code, s.provider_id, s.code, s.name,
	       COALESCE(s.description, ''), s.scope, s.status,
	       COALESCE(
	           (SELECT sv.definition FROM scenario_versions sv
	            WHERE sv.scenario_id = s.id AND sv.status = 'published'
	            ORDER BY sv.version DESC LIMIT 1),
	           '{}'::jsonb
	       ) AS rules,
	       s.created_at, s.updated_at
	FROM scenarios s
	JOIN modules m ON m.id = s.module_id
`

func scanScenario(row interface {
	Scan(dest ...interface{}) error
}) (*Scenario, error) {
	var sc Scenario
	var rules []byte
	if err := row.Scan(&sc.ID, &sc.TenantID, &sc.ModuleID, &sc.ModuleCode, &sc.ProviderID, &sc.Code,
		&sc.Name, &sc.Description, &sc.Scope, &sc.Status, &rules, &sc.CreatedAt, &sc.UpdatedAt); err != nil {
		return nil, err
	}
	sc.Rules = map[string]interface{}{}
	if len(rules) > 0 {
		if err := json.Unmarshal(rules, &sc.Rules); err != nil {
			return nil, err
		}
	}
	return &sc, nil
}

func (s *AdminService) ListScenarios(ctx context.Context, tenantID *uuid.UUID, page, limit int) ([]*Scenario, int64, error) {
	offset := (page - 1) * limit
	query := scenarioSelect
	args := []interface{}{}
	var total int64

	if tenantID != nil {
		query += ` WHERE s.tenant_id = $1 OR s.tenant_id IS NULL`
		args = append(args, *tenantID)
		s.db.QueryRow(ctx, `SELECT COUNT(*) FROM scenarios WHERE tenant_id = $1 OR tenant_id IS NULL`, *tenantID).Scan(&total)
	} else {
		s.db.QueryRow(ctx, `SELECT COUNT(*) FROM scenarios`).Scan(&total)
	}
	query += ` ORDER BY s.created_at DESC LIMIT $` + strconv.Itoa(len(args)+1) + ` OFFSET $` + strconv.Itoa(len(args)+2)
	args = append(args, limit, offset)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var scenarios []*Scenario
	for rows.Next() {
		sc, err := scanScenario(rows)
		if err != nil {
			return nil, 0, err
		}
		scenarios = append(scenarios, sc)
	}
	return scenarios, total, nil
}

func (s *AdminService) GetScenario(ctx context.Context, id uuid.UUID) (*Scenario, error) {
	return scanScenario(s.db.QueryRow(ctx, scenarioSelect+` WHERE s.id = $1`, id))
}

func (s *AdminService) CreateScenario(ctx context.Context, req CreateScenarioRequest) (*Scenario, error) {
	sc := &Scenario{
		ID:          uuid.New(),
		ModuleID:    req.ModuleID,
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		Status:      "active",
		Rules:       req.Rules,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	// Scope is derived from tenant_id: no tenant means a system scenario.
	if req.TenantID != nil {
		sc.TenantID = req.TenantID
		sc.Scope = "tenant"
	} else {
		sc.Scope = "system"
	}
	if req.ProviderID != nil {
		sc.ProviderID = req.ProviderID
	}
	if sc.Rules == nil {
		sc.Rules = map[string]interface{}{}
	}
	rulesJSON, err := json.Marshal(sc.Rules)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		INSERT INTO scenarios (id, tenant_id, module_id, provider_id, code, name, description, scope, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, sc.ID, sc.TenantID, sc.ModuleID, sc.ProviderID, sc.Code, sc.Name, sc.Description, sc.Scope, sc.Status, sc.CreatedAt, sc.UpdatedAt); err != nil {
		return nil, err
	}
	// A scenario without a published version would be unusable by the engine,
	// so create version 1 as published alongside it.
	if _, err := tx.Exec(ctx, `
		INSERT INTO scenario_versions (id, scenario_id, version, status, definition, published_at, created_at, updated_at)
		VALUES ($1, $2, 1, 'published', $3, $4, $4, $4)
	`, uuid.New(), sc.ID, rulesJSON, time.Now()); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetScenario(ctx, sc.ID)
}

func (s *AdminService) UpdateScenario(ctx context.Context, id uuid.UUID, req UpdateScenarioRequest) (*Scenario, error) {
	sc, err := s.GetScenario(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		sc.Name = req.Name
	}
	if req.Description != "" {
		sc.Description = req.Description
	}
	if req.Status != "" {
		sc.Status = req.Status
	}
	sc.UpdatedAt = time.Now()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		UPDATE scenarios SET name = $1, description = $2, status = $3, updated_at = $4 WHERE id = $5
	`, sc.Name, sc.Description, sc.Status, sc.UpdatedAt, sc.ID); err != nil {
		return nil, err
	}

	// Rules live in an immutable version. If the caller supplied new rules,
	// publish a new version incremented from the highest existing version.
	if req.Rules != nil {
		rulesJSON, err := json.Marshal(req.Rules)
		if err != nil {
			return nil, err
		}
		var nextVersion int
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(MAX(version), 0) + 1 FROM scenario_versions WHERE scenario_id = $1
		`, sc.ID).Scan(&nextVersion); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO scenario_versions (id, scenario_id, version, status, definition, published_at, created_at, updated_at)
			VALUES ($1, $2, $3, 'published', $4, $5, $5, $5)
		`, uuid.New(), sc.ID, nextVersion, rulesJSON, time.Now()); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetScenario(ctx, sc.ID)
}

func (s *AdminService) DeleteScenario(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM scenarios WHERE id = $1`, id)
	return err
}

// Webhooks
func (s *AdminService) ListWebhooks(ctx context.Context, tenantID, envID uuid.UUID, page, limit int) ([]*WebhookEndpoint, int64, error) {
	offset := (page - 1) * limit
	rows, err := s.db.Query(ctx, `
		SELECT we.id, we.tenant_id, we.environment_id, we.name, we.url,
		       COALESCE(string_agg(ws.event_type, ',' ORDER BY ws.event_type) FILTER (WHERE ws.status = 'active'), '') AS events,
		       COALESCE(we.secret_reference, ''), we.status, we.created_at, we.updated_at
		FROM webhook_endpoints we
		LEFT JOIN webhook_subscriptions ws ON ws.endpoint_id = we.id
		WHERE we.tenant_id = $1 AND we.environment_id = $2
		GROUP BY we.id
		ORDER BY we.created_at DESC LIMIT $3 OFFSET $4
	`, tenantID, envID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var webhooks []*WebhookEndpoint
	for rows.Next() {
		var w WebhookEndpoint
		if err := rows.Scan(&w.ID, &w.TenantID, &w.EnvironmentID, &w.Name, &w.URL, &w.Events, &w.SecretReference, &w.Status, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, 0, err
		}
		webhooks = append(webhooks, &w)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int64
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM webhook_endpoints WHERE tenant_id = $1 AND environment_id = $2`, tenantID, envID).Scan(&total); err != nil {
		return nil, 0, err
	}
	return webhooks, total, nil
}

func (s *AdminService) CreateWebhook(ctx context.Context, tenantID, envID uuid.UUID, req CreateWebhookRequest) (*WebhookEndpoint, error) {
	w := &WebhookEndpoint{
		ID:              uuid.New(),
		TenantID:        tenantID,
		EnvironmentID:   envID,
		Name:            req.Name,
		URL:             req.URL,
		Events:          strings.Join(req.Events, ","),
		SecretReference: req.SecretRef,
		Status:          "active",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		INSERT INTO webhook_endpoints (id, tenant_id, environment_id, name, url, secret_reference, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, $9)
	`, w.ID, w.TenantID, w.EnvironmentID, w.Name, w.URL, w.SecretReference, w.Status, w.CreatedAt, w.UpdatedAt); err != nil {
		return nil, err
	}

	for _, eventType := range req.Events {
		if eventType == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO webhook_subscriptions (id, endpoint_id, event_type, status, created_at)
			VALUES ($1, $2, $3, 'active', $4)
		`, uuid.New(), w.ID, eventType, time.Now()); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *AdminService) UpdateWebhook(ctx context.Context, tenantID, envID, id uuid.UUID, req UpdateWebhookRequest) (*WebhookEndpoint, error) {
	var w WebhookEndpoint
	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, environment_id, name, url, COALESCE(secret_reference, ''), status, created_at, updated_at
		FROM webhook_endpoints WHERE id = $1 AND tenant_id = $2 AND environment_id = $3
	`, id, tenantID, envID).Scan(&w.ID, &w.TenantID, &w.EnvironmentID, &w.Name, &w.URL, &w.SecretReference, &w.Status, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		w.Name = req.Name
	}
	if req.URL != "" {
		w.URL = req.URL
	}
	if req.Status != "" {
		w.Status = req.Status
	}
	if req.SecretRef != "" {
		w.SecretReference = req.SecretRef
	}
	w.UpdatedAt = time.Now()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `
		UPDATE webhook_endpoints SET name = $1, url = $2, status = $3, secret_reference = NULLIF($4, ''), updated_at = $5 WHERE id = $6
	`, w.Name, w.URL, w.Status, w.SecretReference, w.UpdatedAt, w.ID); err != nil {
		return nil, err
	}

	// Only replace subscriptions when the caller supplied an events list;
	// otherwise leave existing subscriptions untouched.
	if req.Events != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM webhook_subscriptions WHERE endpoint_id = $1`, w.ID); err != nil {
			return nil, err
		}
		var active []string
		for _, eventType := range req.Events {
			if eventType == "" {
				continue
			}
			active = append(active, eventType)
			if _, err := tx.Exec(ctx, `
				INSERT INTO webhook_subscriptions (id, endpoint_id, event_type, status, created_at)
				VALUES ($1, $2, $3, 'active', $4)
			`, uuid.New(), w.ID, eventType, time.Now()); err != nil {
				return nil, err
			}
		}
		w.Events = strings.Join(active, ",")
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *AdminService) DeleteWebhook(ctx context.Context, tenantID, envID, id uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM webhook_endpoints WHERE id = $1 AND tenant_id = $2 AND environment_id = $3`, id, tenantID, envID)
	return err
}

// Update/Delete for Environments
func (s *AdminService) UpdateEnvironment(ctx context.Context, tenantID, id uuid.UUID, req UpdateEnvironmentRequest) (*Environment, error) {
	var e Environment
	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, name, slug, status, execution_mode, settings, created_at, updated_at
		FROM environments WHERE id = $1 AND tenant_id = $2
	`, id, tenantID).Scan(&e.ID, &e.TenantID, &e.Name, &e.Slug, &e.Status, &e.ExecutionMode, &e.Settings, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		e.Name = req.Name
	}
	if req.Slug != "" {
		e.Slug = req.Slug
	}
	if req.Status != "" {
		e.Status = req.Status
	}
	if req.ExecutionMode != "" {
		e.ExecutionMode = req.ExecutionMode
	}
	if req.Settings != nil {
		e.Settings = req.Settings
	}
	e.UpdatedAt = time.Now()
	_, err = s.db.Exec(ctx, `
		UPDATE environments SET name = $1, slug = $2, status = $3, execution_mode = $4, settings = $5, updated_at = $6 WHERE id = $7
	`, e.Name, e.Slug, e.Status, e.ExecutionMode, e.Settings, e.UpdatedAt, e.ID)
	return &e, err
}

func (s *AdminService) DeleteEnvironment(ctx context.Context, tenantID, id uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM environments WHERE id = $1 AND tenant_id = $2`, id, tenantID)
	return err
}

// Update/Delete for Provider Configs
func (s *AdminService) UpdateProviderConfig(ctx context.Context, tenantID, envID, id uuid.UUID, req UpdateProviderConfigurationRequest) (*ProviderConfiguration, error) {
	var c ProviderConfiguration
	err := s.db.QueryRow(ctx, `
		SELECT pc.id, pc.tenant_id, pc.environment_id, pc.provider_id, p.code, pc.status, pc.configuration, pc.secret_reference, pc.created_at, pc.updated_at
		FROM provider_configurations pc
		JOIN providers p ON p.id = pc.provider_id
		WHERE pc.id = $1 AND pc.tenant_id = $2 AND pc.environment_id = $3
	`, id, tenantID, envID).Scan(&c.ID, &c.TenantID, &c.EnvironmentID, &c.ProviderID, &c.ProviderCode, &c.Status, &c.Configuration, &c.SecretReference, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if req.Status != "" {
		c.Status = req.Status
	}
	if req.Configuration != nil {
		c.Configuration = req.Configuration
	}
	c.UpdatedAt = time.Now()
	_, err = s.db.Exec(ctx, `
		UPDATE provider_configurations SET status = $1, configuration = $2, updated_at = $3 WHERE id = $4
	`, c.Status, c.Configuration, c.UpdatedAt, c.ID)
	return &c, err
}

func (s *AdminService) DeleteProviderConfig(ctx context.Context, tenantID, envID, id uuid.UUID) error {
	_, err := s.db.Exec(ctx, `DELETE FROM provider_configurations WHERE id = $1 AND tenant_id = $2 AND environment_id = $3`, id, tenantID, envID)
	return err
}

// Overview aggregates the dashboard summary in one round trip. Transaction
// counts are grouped by status so the client does not have to page through
// every row to compute success/failure.
func (s *AdminService) Overview(ctx context.Context) (*Overview, error) {
	o := &Overview{StatusBreakdown: map[string]int64{}}

	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM tenants`).Scan(&o.Tenants); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE status = 'active') FROM modules
	`).Scan(&o.TotalModules, &o.ActiveModules); err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, `
		SELECT status, COUNT(*) FROM transactions GROUP BY status
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		o.StatusBreakdown[status] = count
		o.Transactions += count
		switch status {
		case "failed", "rejected":
			o.Failure += count
		case "completed", "captured", "authorized", "sent", "delivered", "submitted":
			o.Success += count
		default:
			o.OtherStatus += count
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	activity, err := s.recentActivity(ctx, 8)
	if err != nil {
		return nil, err
	}
	o.RecentActivity = activity
	return o, nil
}

// recentActivity merges the newest transactions and audit entries into one
// list, newest first. Each source is read in its own query and merged in Go
// because the two tables have unrelated shapes.
func (s *AdminService) recentActivity(ctx context.Context, limit int) ([]*RecentActivity, error) {
	out := make([]*RecentActivity, 0, limit*2)

	txRows, err := s.db.Query(ctx, `
		SELECT t.id, t.transaction_reference, COALESCE(m.code, ''), t.status, t.created_at
		FROM transactions t
		LEFT JOIN modules m ON m.id = t.module_id
		ORDER BY t.created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer txRows.Close()
	for txRows.Next() {
		var a RecentActivity
		a.Kind = "transaction"
		if err := txRows.Scan(&a.ID, &a.Label, &a.Detail, &a.Status, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &a)
	}
	if err := txRows.Err(); err != nil {
		return nil, err
	}

	auditRows, err := s.db.Query(ctx, `
		SELECT id, action, resource_type, created_at
		FROM audit_logs
		ORDER BY created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer auditRows.Close()
	for auditRows.Next() {
		var a RecentActivity
		a.Kind = "audit"
		if err := auditRows.Scan(&a.ID, &a.Label, &a.Detail, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &a)
	}
	if err := auditRows.Err(); err != nil {
		return nil, err
	}

	// Both queries are already newest-first; sort the merged slice by time.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].CreatedAt.After(out[j-1].CreatedAt); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// WebhookDeliveries lists delivery attempts for an endpoint, newest first.
// The architecture document requires delivery history, retry status and
// failure details for webhook monitoring.
func (s *AdminService) WebhookDeliveries(ctx context.Context, tenantID, envID, endpointID uuid.UUID, page, limit int) ([]*WebhookDeliverySummary, int64, error) {
	offset := (page - 1) * limit
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, environment_id, endpoint_id, event_id, attempt_number,
		       status, COALESCE(response_status, 0), COALESCE(error_message, ''),
		       scheduled_at, delivered_at, created_at
		FROM webhook_deliveries
		WHERE tenant_id = $1 AND environment_id = $2 AND endpoint_id = $3
		ORDER BY created_at DESC LIMIT $4 OFFSET $5
	`, tenantID, envID, endpointID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var deliveries []*WebhookDeliverySummary
	for rows.Next() {
		var d WebhookDeliverySummary
		if err := rows.Scan(&d.ID, &d.TenantID, &d.EnvironmentID, &d.EndpointID, &d.EventID,
			&d.AttemptNumber, &d.Status, &d.ResponseStatus, &d.ErrorMessage,
			&d.ScheduledAt, &d.DeliveredAt, &d.CreatedAt); err != nil {
			return nil, 0, err
		}
		deliveries = append(deliveries, &d)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int64
	if err := s.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM webhook_deliveries
		WHERE tenant_id = $1 AND environment_id = $2 AND endpoint_id = $3
	`, tenantID, envID, endpointID).Scan(&total); err != nil {
		return nil, 0, err
	}
	return deliveries, total, nil
}

// ponytail: simplified - no filters, subscriptions separate from webhooks, no event validation. Add when needed.
