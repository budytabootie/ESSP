package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/essp/essp/internal/infrastructure/config"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"golang.org/x/crypto/bcrypt"
)

// Service handles API key authentication
type Service struct {
	db     *database.Pool
	log    *logger.Logger
	cfg    *config.AuthConfig
}

// NewService creates a new auth service
func NewService(db *database.Pool, log *logger.Logger, cfg *config.AuthConfig) *Service {
	return &Service{
		db:  db,
		log: log,
		cfg: cfg,
	}
}

// APIKeyInfo holds validated API key information
type APIKeyInfo struct {
	ID             string
	TenantID       string
	EnvironmentID  string
	Scopes         []string
	ExpiresAt      *time.Time
	LastUsedAt     *time.Time
}

// ValidateAPIKey validates an API key and returns its info
func (s *Service) ValidateAPIKey(ctx context.Context, apiKey string) (*APIKeyInfo, error) {
	// Extract prefix (first N chars)
	prefixLen := s.cfg.APIKeyPrefixLength
	if len(apiKey) < prefixLen {
		return nil, errors.New("invalid key format")
	}
	prefix := apiKey[:prefixLen]

	// Look up by prefix
	var keyHash string
	var keyID, tenantID, environmentID string
	var scopesJSON []byte
	var status string
	var expiresAt *time.Time
	var lastUsedAt *time.Time

	err := s.db.QueryRow(ctx, `
		SELECT id, tenant_id, environment_id, key_hash, scopes, status, expires_at, last_used_at
		FROM tenant_api_keys
		WHERE key_prefix = $1
	`, prefix).Scan(&keyID, &tenantID, &environmentID, &keyHash, &scopesJSON, &status, &expiresAt, &lastUsedAt)

	if err != nil {
		return nil, errors.New("invalid key")
	}

	// Check status
	if status != "active" {
		return nil, errors.New("key not active")
	}

	// Check expiration
	if expiresAt != nil && expiresAt.Before(time.Now()) {
		return nil, errors.New("key expired")
	}

	// Verify hash
	if err := bcrypt.CompareHashAndPassword([]byte(keyHash), []byte(apiKey)); err != nil {
		return nil, errors.New("invalid key")
	}

	// Update last_used_at asynchronously (fire and forget)
	go func() {
		_, _ = s.db.Exec(context.Background(), `
			UPDATE tenant_api_keys SET last_used_at = NOW() WHERE id = $1
		`, keyID)
	}()

	// Parse scopes
	var scopes []string
	// Simple JSON array parsing - in production use json.Unmarshal
	scopesStr := strings.Trim(string(scopesJSON), "[]")
	if scopesStr != "" {
		for _, s := range strings.Split(scopesStr, ",") {
			scopes = append(scopes, strings.Trim(s, ` "`))
		}
	}

	return &APIKeyInfo{
		ID:            keyID,
		TenantID:      tenantID,
		EnvironmentID: environmentID,
		Scopes:        scopes,
		ExpiresAt:     expiresAt,
	}, nil
}

// HashAPIKey hashes an API key for storage
func (s *Service) HashAPIKey(apiKey string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(apiKey), s.cfg.APIKeyHashCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// GenerateAPIKey generates a new API key with prefix
func (s *Service) GenerateAPIKey() (string, string, error) {
	// Generate random bytes
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", err
	}

	// Encode to base64 URL-safe
	key := base64.URLEncoding.EncodeToString(randomBytes)
	key = strings.TrimRight(key, "=")

	// Add prefix
	prefix := generatePrefix(s.cfg.APIKeyPrefixLength)
	fullKey := prefix + "_" + key

	return fullKey, prefix, nil
}

// generatePrefix generates a random prefix
func generatePrefix(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "essp"
	}
	for i := range bytes {
		bytes[i] = charset[bytes[i]%byte(len(charset))]
	}
	return string(bytes)
}

// VerifyAPIKey verifies an API key against a hash (constant-time)
func (s *Service) VerifyAPIKey(apiKey, hash string) bool {
	return subtle.ConstantTimeCompare([]byte(hash), []byte(apiKey)) == 1
}

// CreateAPIKey creates a new API key record
func (s *Service) CreateAPIKey(ctx context.Context, tenantID, environmentID, name string, scopes []string, expiresAt *time.Time) (string, string, error) {
	apiKey, prefix, err := s.GenerateAPIKey()
	if err != nil {
		return "", "", err
	}

	hash, err := s.HashAPIKey(apiKey)
	if err != nil {
		return "", "", err
	}

	// Convert scopes to JSON array string
	scopesJSON := "[\"" + strings.Join(scopes, "\",\"") + "\"]"

	_, err = s.db.Exec(ctx, `
		INSERT INTO tenant_api_keys (tenant_id, environment_id, name, key_prefix, key_hash, scopes, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, tenantID, environmentID, name, prefix, hash, scopesJSON, expiresAt)

	if err != nil {
		return "", "", fmt.Errorf("create api key: %w", err)
	}

	return apiKey, prefix, nil
}

// RevokeAPIKey revokes an API key
func (s *Service) RevokeAPIKey(ctx context.Context, keyID, tenantID string) error {
	result, err := s.db.Exec(ctx, `
		UPDATE tenant_api_keys SET status = 'revoked' WHERE id = $1 AND tenant_id = $2
	`, keyID, tenantID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errors.New("key not found")
	}
	return nil
}

// ListAPIKeys lists API keys for a tenant
func (s *Service) ListAPIKeys(ctx context.Context, tenantID string) ([]*APIKeyInfo, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, tenant_id, environment_id, key_prefix, scopes, status, expires_at, last_used_at, created_at
		FROM tenant_api_keys
		WHERE tenant_id = $1 AND status != 'revoked'
		ORDER BY created_at DESC
	`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []*APIKeyInfo
	for rows.Next() {
		var key APIKeyInfo
		var scopesJSON []byte
		var createdAt time.Time
		if err := rows.Scan(&key.ID, &key.TenantID, &key.EnvironmentID, &key.Scopes, &scopesJSON, &key.ExpiresAt, &key.LastUsedAt, &createdAt); err != nil {
			return nil, err
		}
		keys = append(keys, &key)
	}
	return keys, nil
}