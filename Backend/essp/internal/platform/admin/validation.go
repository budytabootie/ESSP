package admin

import "fmt"

// Value sets below mirror the CHECK constraints in the database schema
// (migrations/00001_initial_platform.sql). Validating at the API boundary turns
// a would-be 500 (constraint violation) into a clear 400 with the allowed
// values, and keeps the dashboard's dropdowns and the DB in sync.

var (
	validTenantStatus      = set("active", "suspended", "disabled")
	validEnvironmentName   = set("development", "testing", "demo", "sandbox", "production")
	validEnvironmentStatus = set("active", "disabled")
	validExecutionMode     = set("simulation", "provider_sandbox", "live")
	validAdminRole         = set("super_admin", "admin", "support")
	validAdminStatus       = set("active", "disabled")
	validScenarioStatus    = set("active", "disabled", "archived")
	validResourceStatus    = set("active", "disabled") // provider configs, webhooks
)

func set(values ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(values))
	for _, v := range values {
		m[v] = struct{}{}
	}
	return m
}

// validate returns an error when value is non-empty and not in allowed.
// An empty string is accepted so partial-update payloads skip the field.
func validate(field string, value string, allowed map[string]struct{}) error {
	if value == "" {
		return nil
	}
	if _, ok := allowed[value]; !ok {
		return fmt.Errorf("invalid %s %q (allowed: %s)", field, value, keys(allowed))
	}
	return nil
}

func keys(m map[string]struct{}) string {
	out := ""
	for k := range m {
		if out != "" {
			out += ", "
		}
		out += k
	}
	return out
}
