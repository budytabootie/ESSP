# ADR-002 — Immutable Published Scenario Versions

**Status:** Accepted  
**Date:** 2026-12-07  
**Decision Owners:** ESSP Project

## 1. Context

ESSP scenarios define simulated provider behavior, including responses, conditions, state transitions, delays, faults, and events.

If a published scenario can be modified in place, historical executions may become difficult to reproduce. A configuration change could also affect tenants without preserving which definition was previously used.

## 2. Decision Drivers

- Reproducibility of simulation executions.
- Historical traceability.
- Safe scenario updates.
- Tenant stability.
- Clear draft and publication lifecycle.
- Ability to investigate previous simulation results.

## 3. Considered Options

### Option A — Mutable Scenarios

Scenario definitions can be edited directly, including after publication.

**Kelebihan:**
- Simple editing workflow.
- Fewer version records.

**Kekurangan:**
- Historical behavior can become ambiguous.
- Previous executions may no longer be reproducible.
- Changes can unintentionally affect existing consumers.

### Option B — Immutable Published Versions

Drafts remain editable. Once published, a version cannot be changed. Updates create a new version.

**Kelebihan:**
- Historical definitions remain available.
- Executions can reference exact versions.
- Changes can be reviewed before publication.

**Kekurangan:**
- More records and lifecycle management.
- Requires version selection and retention policies.

## 4. Decision

**Option B is accepted.**

Scenario lifecycle:

`Draft → Published → Superseded → Archived`

Rules:

- Draft versions may be edited.
- Published versions are immutable.
- Changes to published scenarios create a new draft/version.
- Every scenario execution references the exact published version used.
- Historical versions must remain available while required for reproducibility or auditability.

## 5. Rationale

Simulation results must be explainable and reproducible.

An execution should not depend on the current scenario definition if that definition has changed since the execution occurred.

## 6. Consequences

### Positive
- Historical executions remain traceable.
- Scenario changes can be reviewed before publication.
- Tenants can pin a known version.
- Debugging and regression testing become more reliable.

### Negative
- Version lifecycle requires additional implementation.
- Storage usage increases.
- Version selection must be defined.

### Risks
- Old versions may accumulate.
- Incorrect version selection could cause unexpected simulation behavior.
- Application-level immutability must be supported by appropriate database permissions or constraints.

## 7. Impacted Documents

- `00-PROJECT-CONTEXT.md`
- `01-SYSTEM-ARCHITECTURE.md`
- `02-DATABASE-DESIGN.md`
- Future: `04-CORE-ENGINE-DESIGN.md`

## 8. Implementation Status

- [x] Decision approved.
- [x] Database design updated.
- [ ] Implementation completed.
- [ ] Implementation verified.

## 9. References

- ESSP Database Design, Section 5.3.
- ESSP Simulation Engine baseline.
