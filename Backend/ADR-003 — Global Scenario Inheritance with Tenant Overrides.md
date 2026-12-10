# ADR-003 — Global Scenario Inheritance with Tenant Overrides

**Status:** Accepted
**Date:** 2026-12-07
**Decision Owners:** ESSP Project

## 1. Context

ESSP is a centralized multi-tenant platform. Many tenants may need the same standard simulation scenarios, such as payment success, payment declined, shipping delivered, or shipping failed.

Requiring every tenant to create and maintain independent copies would cause duplication and make platform-wide scenario improvements difficult to distribute.

However, tenants may need controlled customization to match their testing requirements.

## 2. Decision Drivers

- Reuse of common ESSP scenarios.
- Tenant-level customization.
- Tenant isolation.
- Protection of global scenario definitions.
- Predictable behavior when global scenarios change.
- Reproducibility of scenario executions.

## 3. Considered Options

### Option A — Independent Tenant Scenarios

Each tenant owns and maintains its own scenario definitions.

**Kelebihan:**

- Complete tenant independence.
- No inheritance resolution required.

**Kekurangan:**

- Duplicate scenario definitions.
- Platform improvements are not automatically reusable.
- Maintenance overhead increases with tenant count.

### Option B — Global Scenarios Only

Tenants use ESSP scenarios without customization.

**Kelebihan:**

- Centralized management.
- Consistent default behavior.

**Kekurangan:**

- Limited tenant flexibility.
- Tenant-specific testing requirements are difficult to support.

### Option C — Global Scenarios with Tenant Overrides

ESSP provides global scenarios. Tenants inherit them and may override explicitly permitted configuration fields without modifying the global definitions.

## 4. Decision

**Option C is accepted.**

Rules:

- ESSP owns global scenario definitions.
- Tenants may inherit global scenarios.
- Tenants may override only fields permitted by ESSP policy.
- Tenant overrides must not modify global scenario definitions or versions.
- Tenant-created scenarios remain separately owned by the tenant.
- A tenant may follow the platform-selected default published version or pin a specific published version.
- Each execution stores the exact scenario version and resolved configuration snapshot.
- Production must not permit simulation scenario overrides.

## 5. Rationale

This approach combines platform-level reuse with tenant-level flexibility.

Version pinning prevents an unreviewed global update from silently changing a tenant's simulation behavior. Following the platform default remains available for tenants that prefer centrally maintained scenarios.

Persisting the resolved configuration makes historical executions reproducible even if tenant overrides or platform defaults later change.

## 6. Consequences

### Positive

- Common scenarios can be reused across tenants.
- Tenants can customize permitted behavior.
- Global definitions remain protected.
- Tenants can choose between following defaults and pinning versions.
- Historical executions preserve their effective configuration.

### Negative

- Scenario resolution is more complex.
- Override validation and policy management are required.
- Configuration precedence must be deterministic.

### Risks

- Ambiguous precedence between tenant-wide and environment-specific configuration.
- An overly permissive override policy could undermine scenario consistency.
- Platform default version changes could affect tenants that follow defaults.

## 7. Impacted Documents

- `00-PROJECT-CONTEXT.md`
- `01-SYSTEM-ARCHITECTURE.md`
- `02-DATABASE-DESIGN.md`
- Future: `04-CORE-ENGINE-DESIGN.md`

## 8. Implementation Status

- [ ] Decision approved.
- [ ] Database design updated.
- [ ] Implementation completed.
- [ ] Implementation verified.

## 9. References

- ESSP Database Design, Section 5.3.
- ESSP Tenant and Environment Isolation baseline.
