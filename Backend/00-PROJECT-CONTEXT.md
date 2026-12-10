# ESSP — Project Context

**Document:** `00-PROJECT-CONTEXT.md`  
**Project:** External Service Simulation Platform (ESSP)  
**Version:** 1.0  
**Last Updated:** 2026-12-07  
**Status:** Initial Architecture Planning

---

## 1. Project Overview

ESSP (External Service Simulation Platform) is a centralized and reusable platform designed to simulate external service providers through configurable APIs.

The platform allows applications to integrate with simulated external services without requiring immediate access to real provider environments.

ESSP aims to reproduce relevant provider behaviors, including:

- API request and response contracts.
- Provider-specific authentication and response formats.
- Transaction lifecycle and state transitions.
- Configurable success and failure scenarios.
- Network latency, timeouts, and fault injection.
- Webhook events and delivery behavior.
- Provider-specific business rules.

ESSP is intended to be reusable across multiple applications and business domains.

### Initial Use Case

The first intended use case is a food e-commerce application that ships food products from Indonesia to customers in Japan.

This use case will help validate ESSP's capabilities across:

- Payment processing.
- International shipping.
- Tax calculation.
- Customs assessment and declaration.
- Food import compliance.
- Shipment tracking and notifications.

The initial use case must not restrict ESSP to food e-commerce or Indonesia-Japan trade.

---

## 2. Project Goals

### Primary Goals

1. Provide a centralized external-service simulation platform.
2. Support reusable and configurable provider simulations.
3. Provide both unified and provider-compatible API interfaces.
4. Simulate realistic transaction lifecycles and state transitions.
5. Support configurable scenarios and fault injection.
6. Provide webhook simulation and event delivery.
7. Support multiple tenants and isolated environments.
8. Provide an administrative interface for managing simulations.
9. Allow future integration with real external providers.

### Non-Goals for Initial Development

- Building a production payment gateway.
- Replacing actual customs authorities or regulatory agencies.
- Guaranteeing real-world tax or customs outcomes.
- Implementing every external provider API.
- Starting with a microservices architecture.
- Supporting every possible business domain in the MVP.

---

## 3. Approved Architectural Decisions

The following decisions represent the currently agreed baseline.

| Area | Decision |
|---|---|
| Project name | ESSP |
| Backend language | Go |
| Architecture | Modular Monolith |
| Deployment model | Centralized |
| Application model | Multi-tenant |
| API approach | Hybrid API |
| API protocol | REST / JSON |
| API documentation | OpenAPI |
| Primary database | PostgreSQL |
| Cache / queue | Redis, optional |
| Deployment | Docker / Docker Compose |
| Admin Dashboard | Separate frontend application |
| Scenario management | Automatic defaults + request-level override |
| Initial development strategy | Incremental MVP |

### Architecture Principles

- Provider independence.
- Contract-first API design.
- State-driven simulation.
- Tenant isolation.
- Environment isolation.
- Configurable simulation behavior.
- Explicit domain boundaries.
- Extensibility without premature microservices.
- Testability and observability.

---

## 4. API Architecture

ESSP will support two API approaches.

### 4.1 Unified API

A consistent API interface using ESSP's canonical domain models.

Purpose:
- Provide a stable integration contract.
- Reduce dependency on specific providers.
- Simplify application integration.
- Allow provider implementations to change without changing consumer contracts.

### 4.2 Provider Compatibility API

An API interface designed to mimic selected external provider APIs.

Compatibility may include:
- Endpoint structures.
- Authentication patterns.
- Request and response schemas.
- Error codes and response formats.
- Idempotency behavior.
- Webhook payload formats.
- Relevant transaction lifecycle behavior.

Provider compatibility does not imply complete implementation of every feature offered by the original provider.

### 4.3 Internal Mapping

Both API approaches must map to canonical internal domain models.

Provider adapters are responsible for translating provider-specific formats into and out of ESSP's internal models.

---

## 5. Platform Modules

### Core Modules

| Module | Responsibility | Priority |
|---|---|---|
| Payment | Authorization, capture, void, refund | Core |
| Shipping | Rate quotes, shipment creation, tracking | Core |
| Tax | Tax calculation and tax rules | Core |
| Customs | Customs assessment and declaration simulation | Core |

### Additional Modules

| Module | Responsibility |
|---|---|
| Food Compliance | Food import requirements and compliance validation |
| Currency | Currency conversion and exchange-rate simulation |
| Notification | Email, SMS, and notification provider simulation |
| Identity | Identity verification and related provider simulation |

### Domain Boundaries

- Tax and Customs are separate domains.
- Food Compliance is separate from Customs.
- Customs simulation must not be represented as an official customs decision.
- Food import requirements must support product-specific and jurisdiction-specific rules.

---

## 6. Shared Simulation Engine

The platform will use shared components across its business modules.

| Component | Responsibility |
|---|---|
| Scenario Engine | Selects and evaluates simulation scenarios |
| Provider Registry | Registers and resolves provider implementations |
| State Manager | Manages transaction states and transitions |
| Response Engine | Generates simulated responses |
| Webhook Engine | Handles event generation and webhook delivery |
| Configuration Manager | Manages tenant, environment, and provider configurations |
| Fault Injection | Simulates failures and abnormal behavior |
| Transaction Management | Maintains transaction consistency and history |

### Scenario Selection Precedence

1. Request-level override, if permitted by tenant policy.
2. Tenant scenario configuration.
3. Environment default scenario.
4. Module default scenario.

Production environments must not allow simulation overrides.

### Scenario Capabilities

Scenarios should support:

- Configurable HTTP status and response body.
- Conditional behavior based on request data.
- Transaction state transitions.
- Response delays.
- Provider errors and unavailable states.
- HTTP 429 and HTTP 500 responses.
- Timeouts and network latency.
- Randomized outcomes.
- Duplicate responses.
- Partial failures.
- Webhook triggers and delivery failures.

---

## 7. Environment Model

ESSP should distinguish between its own execution environments and external provider environments.

### ESSP Environments

- Development
- Testing
- Demo
- Sandbox
- Production

### Provider Execution Modes

- ESSP Simulation
- Official Provider Sandbox
- Live Provider

These concepts must not be treated as interchangeable.

Production must not permit request-level simulation overrides.

---

## 8. Security and Tenant Isolation

The initial security baseline includes:

- API key authentication.
- Tenant isolation.
- API key scopes and permissions.
- Environment-level separation.
- Rate limiting.
- Request validation.
- Idempotency protection.
- Webhook signature verification.
- Secure provider credential storage.
- Administrative authentication separate from consumer API authentication.
- Audit logging.
- TLS for external communication.

PostgreSQL Row-Level Security may be considered as defense-in-depth alongside tenant-scoped application queries.

Provider credentials must never be committed to source control or embedded in container images.

---

## 9. Initial Data Architecture

The initial database design is expected to cover the following entities:

### Platform

- tenants
- tenant_api_keys
- environments
- modules
- providers
- provider_configurations

### Simulation

- scenarios
- scenario_executions
- scenario_rules
- transactions
- transaction_events

### Webhooks

- webhook_endpoints
- webhook_subscriptions
- webhook_deliveries

### Platform Operations

- audit_logs
- idempotency_records

### Business Rules

- rulesets
- ruleset_versions
- tax_rules
- customs_rules
- compliance_rules

### Database Principles

- UUID identifiers.
- Foreign-key integrity.
- Tenant-scoped data access.
- UTC timestamps.
- JSONB for flexible configuration, not as a replacement for relational modeling.
- Integer minor units or appropriate decimal types for monetary values; never floating-point money calculations.
- Separate transaction event history.
- Appropriate indexes for tenant, environment, and transaction queries.
- Explicit concurrency and transaction consistency strategies.

The final schema, constraints, indexes, and retention policies remain subject to the Database Design phase.

---

## 10. Initial API Scope

### Payment

- `POST /v1/payment/transactions`
- `GET /v1/payment/transactions/{id}`
- `POST /v1/payment/transactions/{id}/capture`
- `POST /v1/payment/transactions/{id}/void`
- `POST /v1/payment/transactions/{id}/refund`

### Shipping

- `POST /v1/shipping/quotes`
- `POST /v1/shipping/shipments`
- `GET /v1/shipping/shipments/{id}`
- `GET /v1/shipping/shipments/{id}/tracking`

### Tax

- `POST /v1/tax/calculate`

### Customs

- `POST /v1/customs/assessments`
- `POST /v1/customs/declarations`
- `GET /v1/customs/declarations/{id}`

### Food Compliance

- `POST /v1/compliance/validations`
- `POST /v1/compliance/notifications`
- `GET /v1/compliance/notifications/{id}`

These endpoints are an initial proposal, not yet a finalized API contract.

---

## 11. Technology Baseline

| Component | Initial Direction |
|---|---|
| Language | Go |
| HTTP Router | Chi |
| PostgreSQL Driver | pgx |
| Database Migration | Goose |
| Logging | slog |
| API Contract | OpenAPI |
| Testing | Go testing |
| Database | PostgreSQL |
| Cache / Queue | Redis, optional |
| Containerization | Docker |
| Orchestration | Docker Compose |

The Admin Dashboard frontend framework remains undecided.

The database access approach (`sqlc` or manual repository implementation) also remains undecided.

---

## 12. Repository Structure Proposal

```text
essp/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
│
├── internal/
│   ├── platform/
│   │   ├── auth/
│   │   ├── tenant/
│   │   ├── environment/
│   │   ├── config/
│   │   └── middleware/
│   │
│   ├── core/
│   │   ├── scenario/
│   │   ├── provider/
│   │   ├── state/
│   │   ├── response/
│   │   ├── webhook/
│   │   └── fault/
│   │
│   ├── modules/
│   │   ├── payment/
│   │   ├── shipping/
│   │   ├── tax/
│   │   ├── customs/
│   │   └── compliance/
│   │
│   ├── api/
│   │   ├── unified/
│   │   ├── compatibility/
│   │   └── admin/
│   │
│   └── infrastructure/
│       ├── database/
│       ├── cache/
│       ├── logger/
│       └── persistence/
│
├── migrations/
├── api/
│   └── openapi/
├── configs/
├── deployments/
├── tests/
│   └── integration/
├── docs/
├── go.mod
└── go.sum
```

This is a proposed structure. It should be refined as implementation details become clearer.

---

## 13. Development Roadmap

| Phase | Scope | Status |
|---|---|---|
| 1 | Foundation: Go project, HTTP server, PostgreSQL, migrations, logging, health checks | Planned |
| 2 | Platform Core: tenant, API keys, environments, provider registry | Planned |
| 3 | Simulation Engine: scenarios, state management, response engine, fault injection | Planned |
| 4 | First Modules: Payment, Shipping, webhooks, idempotency | Planned |
| 5 | Business Rules: Tax, Customs, Food Compliance | Planned |
| 6 | Hybrid API: Unified API and Provider Compatibility API | Planned |
| 7 | Admin Dashboard and observability | Planned |
| 8 | Real provider integration: Sandbox and Live | Planned |

### MVP Definition

The initial MVP should include:

- Docker Compose deployment.
- API authentication.
- Multi-tenant isolation.
- Unified Payment API.
- Unified Shipping API.
- Configurable scenarios.
- Request-level scenario override with policy enforcement.
- Payment and shipping lifecycle simulation.
- Webhook support.
- PostgreSQL transaction history.
- Initial Admin API.
- End-to-end checkout and shipment simulation.

No phase should be considered implemented merely because it is documented.

---

## 14. Open Architectural Decisions

The following decisions still require discussion and approval.

| ID | Topic | Status |
|---|---|---|
| OPEN-001 | Admin Dashboard frontend framework | Open |
| OPEN-002 | Admin authentication strategy | Open |
| OPEN-003 | Database access approach: sqlc vs manual repositories | Open |
| OPEN-004 | Scenario storage: database, YAML, or hybrid | Open |
| OPEN-005 | Asynchronous processing strategy | Open |
| OPEN-006 | First provider compatibility API | Open |
| OPEN-007 | Initial payment provider target | Open |
| OPEN-008 | Initial shipping provider target | Open |
| OPEN-009 | Tax and customs ruleset sources | Open |
| OPEN-010 | Regulatory scope for Indonesia-Japan food shipments | Open |

These decisions must not be silently assumed or treated as finalized.

---

## 15. Next Development Activities

The next documentation activities are:

1. Database Design & ERD.
2. API Specification.
3. Core Simulation Engine Design.
4. Security Design.
5. Infrastructure & Deployment Design.

The immediate next task is **Database Design & ERD**, covering tenant, environment, provider, scenario, transaction, event, and webhook relationships.

---

## 16. Documentation Governance

This document is the primary project context entry point.

### Source of Truth

The latest approved project documentation takes precedence over older conversation history.

### Change Management

When a significant decision changes:

1. Identify the affected documents.
2. Record the decision and rationale.
3. Update the relevant technical documentation.
4. Update this Project Context document.
5. Record the change in `CHANGELOG.md`.
6. Preserve superseded decisions for historical reference.

### Decision Status

Use these labels consistently:

- **Proposed:** Suggested but not yet accepted.
- **Approved:** Explicitly agreed.
- **Implemented:** Implemented and verified.
- **Deprecated:** No longer recommended.
- **Superseded:** Replaced by a newer decision.
- **Open:** Requires further discussion.

### Important Rule

Always distinguish between:

- What has been agreed.
- What has been proposed.
- What has been implemented.
- What has been verified.

A documented design is not proof of an implemented feature.

---

**End of Document**