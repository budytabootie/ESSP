package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/essp/essp/internal/infrastructure/logger"
)

// AdminAuthContext holds admin authentication info
type AdminAuthContext struct {
	AdminID  string
	Username string
	Role     string
}

const adminAuthKey = "admin_auth_context"

// AdminTokenValidatorFunc is a function type for validating admin tokens
// This avoids import cycles with the admin package
type AdminTokenValidatorFunc func(ctx context.Context, token string) (AdminTokenUser, error)

// AdminTokenValidator is an interface for validating admin tokens
type AdminTokenValidator interface {
	ValidateAdminToken(ctx context.Context, token string) (AdminTokenUser, error)
}

// AdminTokenUser is the minimal interface for admin user info in tokens
type AdminTokenUser interface {
	GetID() string
	GetUsername() string
	GetRole() string
}

// AdminAuth middleware for admin endpoints
// Supports both static token (backwards compat) and database-validated tokens
func AdminAuth(log *logger.Logger, adminToken string, adminSvc AdminTokenValidatorFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeAdminError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing Authorization header")
				return
			}

			// Check Bearer token format
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				writeAdminError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid Authorization header format")
				return
			}

			token := parts[1]

			// First check static token (backwards compatibility). Skip when no
			// static token is configured, otherwise an empty token would match.
			if adminToken != "" && token == adminToken {
				ctx := context.WithValue(r.Context(), adminAuthKey, &AdminAuthContext{
					AdminID:  "static",
					Username: "admin",
					Role:     "super_admin",
				})
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// Validate against database tokens
			if adminSvc != nil {
				user, err := adminSvc(r.Context(), token)
				if err == nil {
					ctx := context.WithValue(r.Context(), adminAuthKey, &AdminAuthContext{
						AdminID:  user.GetID(),
						Username: user.GetUsername(),
						Role:     user.GetRole(),
					})
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
				log.Debug("admin token validation failed", "error", err.Error())
			}

			writeAdminError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid admin token")
		})
	}
}

// GetAdminAuthContext retrieves admin auth context from request context
func GetAdminAuthContext(ctx context.Context) *AdminAuthContext {
	if val := ctx.Value(adminAuthKey); val != nil {
		return val.(*AdminAuthContext)
	}
	return nil
}

func writeAdminError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write([]byte(`{"success":false,"error":{"code":"` + code + `","message":"` + message + `"}}`))
}
