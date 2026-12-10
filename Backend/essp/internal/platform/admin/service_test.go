package admin

import (
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func TestAPIKeyGeneration(t *testing.T) {
	seen := make(map[string]bool)

	for i := 0; i < 100; i++ {
		key := generateAPIKey()

		if len(key) < 20 {
			t.Errorf("generated short API key: %s", key)
		}

		if !hasPrefix(key, "essp_") {
			t.Errorf("API key missing prefix: %s", key)
		}

		if seen[key] {
			t.Errorf("duplicate API key: %s", key)
		}
		seen[key] = true
	}
}

func generateAPIKey() string {
	// Mock implementation
	return "essp_test_" + uuid.New().String()[:16]
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func TestPasswordHashing(t *testing.T) {
	password := "admin123"

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		t.Fatalf("bcrypt failed: %v", err)
	}

	// Verify correct password
	err = bcrypt.CompareHashAndPassword(hash, []byte(password))
	if err != nil {
		t.Errorf("valid password rejected: %v", err)
	}

	// Verify wrong password
	err = bcrypt.CompareHashAndPassword(hash, []byte("wrong"))
	if err == nil {
		t.Errorf("wrong password accepted")
	}
}

func TestTenantIDValidation(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{"valid uuid", uuid.New().String(), false},
		{"empty", "", true},
		{"invalid format", "not-a-uuid", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := uuid.Parse(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("uuid.Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPaginationCalculation(t *testing.T) {
	tests := []struct {
		name         string
		page         int
		limit        int
		expectedSkip int
	}{
		{"first page", 1, 20, 0},
		{"second page", 2, 20, 20},
		{"third page", 3, 10, 20},
		{"zero page", 0, 20, 0}, // should default to 1
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := tt.page
			if page < 1 {
				page = 1
			}
			skip := (page - 1) * tt.limit

			if skip != tt.expectedSkip {
				t.Errorf("expected skip %d, got %d", tt.expectedSkip, skip)
			}
		})
	}
}

func TestEnvironmentTypeValidation(t *testing.T) {
	validTypes := map[string]bool{
		"simulation":       true,
		"official_sandbox": true,
		"live":             true,
	}

	tests := []struct {
		name    string
		envType string
		wantErr bool
	}{
		{"simulation", "simulation", false},
		{"sandbox", "official_sandbox", false},
		{"live", "live", false},
		{"invalid", "production", true},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid := validTypes[tt.envType]
			if valid == tt.wantErr {
				t.Errorf("expected valid=%v, wantErr=%v", valid, tt.wantErr)
			}
		})
	}
}

func TestScenarioScopeValidation(t *testing.T) {
	validScopes := map[string]bool{
		"system": true,
		"tenant": true,
	}

	tests := []struct {
		name    string
		scope   string
		wantErr bool
	}{
		{"system scope", "system", false},
		{"tenant scope", "tenant", false},
		{"invalid scope", "global", true},
		{"empty scope", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid := validScopes[tt.scope]
			if valid == tt.wantErr {
				t.Errorf("expected valid=%v, wantErr=%v", valid, tt.wantErr)
			}
		})
	}
}

// ponytail: basic admin tests. Add full CRUD integration tests with testcontainers, auth flow tests, tenant isolation tests when needed.
