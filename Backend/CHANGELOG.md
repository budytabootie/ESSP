# ESSP — Changelog

All notable documentation and architecture changes for ESSP are recorded here.

## 2026-12-07

### Documentation

- Created `00-PROJECT-CONTEXT.md` — Version 1.0.
- Established ESSP project context and documentation governance.
- Created `01-SYSTEM-ARCHITECTURE.md` — Version 1.1.
- Created `02-DATABASE-DESIGN.md` — Version 0.1.
- Revised `02-DATABASE-DESIGN.md` — Version 0.2.
  - Added generic transaction and domain-specific resource boundaries.
  - Clarified that non-transaction resources are not forced into the generic transaction model.
  - Added immutable published scenario versioning.
  - Added tenant scenario configuration and global scenario inheritance.
  - Added scenario version references and resolved configuration snapshots to execution records.
  - Updated logical ERD, indexing recommendations, implementation order, and open decisions.

### Architecture Decisions

- Created `ADR-001` — Generic Transaction with Domain-Specific Resources.
- Created `ADR-002` — Immutable Published Scenario Versions.
- Created `ADR-003` — Global Scenario Inheritance with Tenant Overrides.

### Decision Status

- Generic transaction model with domain-specific detail tables: Accepted.
- Immutable published scenario versions: Accepted.
- Global scenario inheritance with tenant overrides: Accepted.

### Implementation Status

- No database schema has been implemented.
- No migrations have been created.
- All database structures remain design proposals pending API Specification and Core Engine Design review.
