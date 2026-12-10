package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/essp/essp/internal/infrastructure/config"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/platform/auth"
	"github.com/essp/essp/internal/platform/tenant"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// Context keys
type ctxKey string

const (
	RequestIDKey     ctxKey = "request_id"
	AuthContextKey   ctxKey = "auth_context"
	TenantContextKey ctxKey = "tenant_context"
)

// AuthContext holds authenticated API key info (middleware internal type)
type AuthContext struct {
	APIKeyID     string
	TenantID     string
	EnvironmentID string
	Scopes       []string
}

// authToMiddlewareContext converts auth.APIKeyInfo to middleware.AuthContext
func authToMiddlewareContext(ak *auth.APIKeyInfo) *AuthContext {
	return &AuthContext{
		APIKeyID:      ak.ID,
		TenantID:      ak.TenantID,
		EnvironmentID: ak.EnvironmentID,
		Scopes:        ak.Scopes,
	}
}

// TenantContext holds resolved tenant and environment
type TenantContext struct {
	TenantID      string
	EnvironmentID string
	Tenant        *tenant.Tenant
	Environment   *tenant.Environment
}

// tenantToMiddlewareContext converts tenant.TenantContext to middleware.TenantContext
func tenantToMiddlewareContext(tc *tenant.TenantContext) *TenantContext {
	return &TenantContext{
		TenantID:      tc.TenantID,
		EnvironmentID: tc.EnvironmentID,
		Tenant:        tc.Tenant,
		Environment:   tc.Environment,
	}
}

// Middleware holds dependencies for middleware chain
type Middleware struct {
	log            *logger.Logger
	authSvc        *auth.Service
	tenantSvc      *tenant.Service
	adminTokenSvc  AdminTokenValidatorFunc
	authCfg        *config.AuthConfig
	rateLimitCfg   *config.RateLimitConfig
	rateLimiter    *RateLimiter
}

// NewMiddleware creates a new middleware chain
func NewMiddleware(log *logger.Logger, authSvc *auth.Service, tenantSvc *tenant.Service, authCfg *config.AuthConfig, rateLimitCfg *config.RateLimitConfig, rateLimiter *RateLimiter, adminTokenSvc AdminTokenValidatorFunc) *Middleware {
	return &Middleware{
		log:            log,
		authSvc:        authSvc,
		tenantSvc:      tenantSvc,
		adminTokenSvc:  adminTokenSvc,
		authCfg:        authCfg,
		rateLimitCfg:   rateLimitCfg,
		rateLimiter:    rateLimiter,
	}
}

// RequestID adds a unique request ID to each request
func (m *Middleware) RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		w.Header().Set("X-Request-ID", requestID)

		ctx := context.WithValue(r.Context(), RequestIDKey, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Logger logs request/response details
func (m *Middleware) Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := GetRequestID(r.Context())

		// Wrap response writer to capture status code
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		duration := time.Since(start)
		m.log.Info("request completed",
			"request_id", requestID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", duration.Milliseconds(),
			"remote_addr", r.RemoteAddr,
		)
	})
}

// Recoverer recovers from panics
func (m *Middleware) Recoverer(next http.Handler) http.Handler {
	return middleware.Recoverer(next)
}

// Auth authenticates the request using API key
func (m *Middleware) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := GetRequestID(r.Context())

		apiKey := extractAPIKey(r)
		if apiKey == "" {
			m.log.Warn("missing API key", "request_id", requestID)
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing API key")
			return
		}

		authInfo, err := m.authSvc.ValidateAPIKey(r.Context(), apiKey)
		if err != nil {
			m.log.Warn("invalid API key", "request_id", requestID, "error", err.Error())
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid API key")
			return
		}

		authCtx := authToMiddlewareContext(authInfo)
		ctx := context.WithValue(r.Context(), AuthContextKey, authCtx)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// TenantResolver resolves tenant and environment from authenticated context
func (m *Middleware) TenantResolver(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := GetRequestID(r.Context())

		authCtx := GetAuthContext(r.Context())
		if authCtx == nil {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
			return
		}

		tenantInfo, err := m.tenantSvc.Resolve(r.Context(), authCtx.TenantID, authCtx.EnvironmentID)
		if err != nil {
			m.log.Warn("tenant resolution failed", "request_id", requestID, "error", err.Error())
			writeError(w, http.StatusForbidden, "FORBIDDEN", "Invalid tenant or environment")
			return
		}

		tenantCtx := tenantToMiddlewareContext(tenantInfo)
		ctx := context.WithValue(r.Context(), TenantContextKey, tenantCtx)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RateLimit applies rate limiting per API key
func (m *Middleware) RateLimit(next http.Handler) http.Handler {
	if m.rateLimiter == nil || !m.rateLimitCfg.Enabled {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authCtx := GetAuthContext(r.Context())
		if authCtx == nil {
			next.ServeHTTP(w, r)
			return
		}

		allowed, retryAfter := m.rateLimiter.Allow(authCtx.APIKeyID)
		if !allowed {
			w.Header().Set("Retry-After", retryAfter)
			writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "Rate limit exceeded")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequireScope checks if the authenticated key has required scope
func (m *Middleware) RequireScope(scope string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authCtx := GetAuthContext(r.Context())
			if authCtx == nil {
				writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
				return
			}

			hasScope := false
			for _, s := range authCtx.Scopes {
				if s == scope || s == "*" {
					hasScope = true
					break
				}
			}

			if !hasScope {
				writeError(w, http.StatusForbidden, "FORBIDDEN", "Insufficient scope: "+scope)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// AdminAuth returns admin authentication middleware
func (m *Middleware) AdminAuth(log *logger.Logger, adminToken string, adminSvc AdminTokenValidatorFunc) func(http.Handler) http.Handler {
	return AdminAuth(log, adminToken, adminSvc)
}

// GetRequestID extracts request ID from context
func GetRequestID(ctx context.Context) string {
	if v := ctx.Value(RequestIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// GetAuthContext extracts auth context from context
func GetAuthContext(ctx context.Context) *AuthContext {
	if v := ctx.Value(AuthContextKey); v != nil {
		return v.(*AuthContext)
	}
	return nil
}

// GetTenantContext extracts tenant context from context
func GetTenantContext(ctx context.Context) *TenantContext {
	if v := ctx.Value(TenantContextKey); v != nil {
		return v.(*TenantContext)
	}
	return nil
}

// extractAPIKey extracts API key from Authorization header
func extractAPIKey(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return ""
	}
	// Support "Bearer <key>" and "ApiKey <key>"
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 {
		return ""
	}
	if strings.EqualFold(parts[0], "Bearer") || strings.EqualFold(parts[0], "ApiKey") {
		return parts[1]
	}
	return ""
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"success":false,"error":{"code":"` + code + `","message":"` + message + `"}}`))
}