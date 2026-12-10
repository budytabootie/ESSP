package handler

import (
	"context"
	"sync"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/google/uuid"
)

// ModuleProviderResolver resolves module and provider IDs with caching per (moduleCode, providerCode) pair
type ModuleProviderResolver struct {
	db    *database.Pool
	mu    sync.RWMutex
	cache map[string]cachedEntry
}

type cachedEntry struct {
	moduleID   uuid.UUID
	providerID uuid.UUID
}

// NewModuleProviderResolver creates a new resolver
func NewModuleProviderResolver(db *database.Pool) *ModuleProviderResolver {
	return &ModuleProviderResolver{
		db:    db,
		cache: make(map[string]cachedEntry),
	}
}

// cacheKey generates a cache key from module and provider codes
// Uses a null byte separator to avoid collision if codes contain ':'
func cacheKey(moduleCode, providerCode string) string {
	return moduleCode + "\x00" + providerCode
}

// Resolve returns the module and provider IDs, loading them from DB on first call for each pair
func (r *ModuleProviderResolver) Resolve(ctx context.Context, moduleCode, providerCode string) (uuid.UUID, uuid.UUID, error) {
	key := cacheKey(moduleCode, providerCode)

	r.mu.RLock()
	if entry, ok := r.cache[key]; ok {
		moduleID := entry.moduleID
		providerID := entry.providerID
		r.mu.RUnlock()
		return moduleID, providerID, nil
	}
	r.mu.RUnlock()

	r.mu.Lock()
	defer r.mu.Unlock()

	// Double-check after acquiring write lock
	if entry, ok := r.cache[key]; ok {
		return entry.moduleID, entry.providerID, nil
	}

	var moduleID, providerID uuid.UUID
	err := r.db.QueryRow(ctx, `SELECT id FROM modules WHERE code = $1 LIMIT 1`, moduleCode).Scan(&moduleID)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	err = r.db.QueryRow(ctx, `SELECT id FROM providers WHERE code = $1 LIMIT 1`, providerCode).Scan(&providerID)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}

	r.cache[key] = cachedEntry{
		moduleID:   moduleID,
		providerID: providerID,
	}

	return moduleID, providerID, nil
}