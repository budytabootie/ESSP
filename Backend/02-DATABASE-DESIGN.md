# ESSP — Database Design & ERD

**Document:** `02-DATABASE-DESIGN.md`  
**Project:** External Service Simulation Platform (ESSP)  
**Version:** 0.2  
**Last Updated:** 2026-12-07  
**Status:** Initial Database Design Proposal — Revised

---

# 1. Purpose

This document defines the initial database architecture and data model for ESSP.

It establishes the primary entities, relationships, constraints, and persistence strategies required to support:

- Multi-tenant architecture.
- Environment isolation.
- Provider management.
- Scenario configuration, inheritance, versioning, and execution.
- Transaction lifecycle management.
- Domain-specific resource data.
- Event history.
- Webhook delivery.
- Idempotency.
- Business ruleset versioning.
- Audit logging.

This document is a design proposal. Final database schemas and implementation details must be validated against the API Specification and Core Engine Design.

# 2. Database Technology

## 2.1 Primary Database

**PostgreSQL** is the primary relational database.

Reasons:

- Strong relational integrity.
- Transaction support.
- JSONB for flexible configuration.
- Indexing capabilities.
- Row-Level Security.
- Reliable concurrency control.
- Support for future data growth.

## 2.2 Optional Infrastructure

Redis may be introduced for:

- Caching.
- Rate limiting.
- Temporary distributed coordination.
- Background job processing.

Redis is not the primary source of truth for transactions, scenarios, or provider configurations.

# 3. Database Design Principles

| Principle | Description |
|---|---|
| Tenant isolation | Tenant-owned records must be isolated |
| Environment isolation | Sandbox and Production data must not mix |
| Referential integrity | Relationships must use foreign keys |
| Explicit domain ownership | Each domain owns its business-specific data |
| Flexible configuration | JSONB is allowed for dynamic configuration |
| Normalized core data | Avoid storing the entire application model in JSONB |
| Transaction consistency | State changes must be atomic where required |
| Event history | Important state transitions must be recorded |
| Monetary precision | Never use floating-point types for money |
| Auditability | Important administrative actions must be traceable |
| Versioned business rules | Regulatory and tax rules must support versioning |
| Immutable published definitions | Published scenario and ruleset versions must be reproducible |
| Resolved execution snapshots | Each simulation execution must preserve the configuration actually used |

## 3.1 Identifier Strategy

Use UUID identifiers for primary entities.

Recommended PostgreSQL type:

```sql
UUID
```

UUIDs reduce the need for centralized identifier generation and are suitable for distributed integrations.

## 3.2 Timestamp Strategy

All timestamps must use UTC.

Recommended type:

```sql
TIMESTAMPTZ
```

Standard fields:

- `created_at`
- `updated_at`
- `deleted_at`, only where soft deletion is justified.

Use explicit deletion policies rather than applying soft deletion to every table.

## 3.3 Monetary Data

Monetary values must not use `FLOAT` or `DOUBLE PRECISION`.

Recommended options:

- Integer minor units, when currency precision is well-defined.
- `NUMERIC`, when decimal precision is required.

Every monetary value must be associated with a currency code.

Example:

```text
amount_minor = 150000
currency = JPY
```

The interpretation of the amount depends on the currency's supported minor-unit precision.

# 4. Database Domain Groups

The initial database is divided into seven logical groups.

| Group | Responsibility |
|---|---|
| Platform | Tenants, environments, API keys |
| Provider | Provider definitions and configurations |
| Simulation | Scenarios, scenario versions, tenant overrides, executions |
| Transaction and Resources | Shared transaction identity and domain-specific resource data |
| Webhook | Subscriptions, events, deliveries, outbox |
| Business Rules | Tax, Customs, Compliance rulesets |
| Operations | Idempotency, audit logs |

These are logical groups, not separate databases.

# 5. Entity Design

## 5.1 Platform Entities

### 5.1.1 `tenants`

Stores registered ESSP consumers.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| name | VARCHAR | Tenant name |
| slug | VARCHAR | Unique tenant identifier |
| status | VARCHAR | active, suspended, disabled |
| metadata | JSONB | Optional tenant metadata |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Constraints:

- `id` is primary key.
- `slug` must be unique.
- Status must use an approved set of values.

### 5.1.2 `environments`

Stores environments belonging to a tenant.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| name | VARCHAR | Development, Testing, Demo, Sandbox, Production |
| slug | VARCHAR | Environment identifier |
| status | VARCHAR | active, disabled |
| execution_mode | VARCHAR | simulation, provider_sandbox, live |
| settings | JSONB | Environment-specific settings |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Constraints:

- Foreign key to `tenants`.
- Unique `(tenant_id, slug)`.
- A tenant cannot access another tenant's environment.

Important:

`environment` and `execution_mode` represent different concepts.

An environment describes the operational context. Execution mode describes whether a request uses ESSP simulation or an external provider environment.

Production execution policies must be enforced by the application, not merely by frontend restrictions. Production must not permit simulation scenario overrides.

### 5.1.3 `tenant_api_keys`

Stores consumer API key metadata.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| environment_id | UUID | Environment reference |
| name | VARCHAR | Key label |
| key_prefix | VARCHAR | Non-secret identifier prefix |
| key_hash | TEXT | Hashed API key |
| scopes | JSONB | Authorized operations |
| status | VARCHAR | active, revoked, expired |
| expires_at | TIMESTAMPTZ | Optional expiration |
| last_used_at | TIMESTAMPTZ | Last successful use |
| created_at | TIMESTAMPTZ | Creation timestamp |

Security requirements:

- Store only a secure hash of the API key.
- Never store plaintext API keys.
- Display the full key only once during creation.
- Support revocation.
- Restrict keys to their assigned tenant and environment.

The exact hashing strategy will be defined in Security Design.

## 5.2 Provider Entities

### 5.2.1 `modules`

Stores ESSP module definitions.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| code | VARCHAR | payment, shipping, tax, customs, compliance |
| name | VARCHAR | Display name |
| description | TEXT | Module description |
| status | VARCHAR | active, disabled |
| created_at | TIMESTAMPTZ | Creation timestamp |

Module codes must be unique.

### 5.2.2 `providers`

Stores supported provider definitions.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| module_id | UUID | Associated module |
| code | VARCHAR | Provider identifier |
| name | VARCHAR | Provider name |
| adapter_type | VARCHAR | Internal adapter identifier |
| status | VARCHAR | active, disabled |
| capabilities | JSONB | Supported provider capabilities |
| metadata | JSONB | Additional provider metadata |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Examples:

- Payment: Stripe, Adyen.
- Shipping: DHL, FedEx.
- Tax: ESSP internal tax simulator.
- Customs: ESSP customs simulator.

The initial provider list is illustrative and does not indicate a finalized integration commitment.

### 5.2.3 `provider_configurations`

Stores provider settings for individual tenants and environments.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| environment_id | UUID | Environment reference |
| provider_id | UUID | Provider reference |
| status | VARCHAR | active, disabled |
| configuration | JSONB | Non-secret provider configuration |
| secret_reference | TEXT | Reference to secure secret storage |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Constraints:

- Tenant and environment relationship must be valid.
- A provider configuration belongs to a specific tenant and environment.
- Unique `(tenant_id, environment_id, provider_id)` unless a later requirement supports multiple configurations per provider.

Do not store plaintext provider credentials inside ordinary JSONB configuration.

## 5.3 Simulation Entities

The simulation data model separates:

1. Scenario identity.
2. Versioned scenario definition.
3. Tenant-specific scenario configuration.
4. Scenario execution history.

This separation supports reusable global scenarios, controlled tenant customization, and reproducible execution.

### 5.3.1 `scenarios`

Stores scenario identities, not mutable published definitions.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Nullable; NULL for ESSP global scenarios |
| module_id | UUID | Associated module |
| provider_id | UUID | Optional provider restriction |
| code | VARCHAR | Scenario identifier |
| name | VARCHAR | Scenario name |
| description | TEXT | Scenario description |
| scope | VARCHAR | system, tenant |
| status | VARCHAR | active, disabled, archived |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Examples:

- `payment.success`
- `payment.declined`
- `payment.timeout`
- `shipping.delivered`
- `shipping.delivery_failed`

Constraints and behavior:

- Global scenarios belong to ESSP and have no tenant owner.
- Tenant-created scenarios belong to one tenant.
- Scenario identity remains stable while its definitions evolve through versions.
- A tenant must not modify a global scenario's identity or published definitions.
- Scenario ownership and scope must be validated consistently.

### 5.3.2 `scenario_versions`

Stores versioned scenario definitions.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| scenario_id | UUID | Scenario identity reference |
| version | INTEGER | Sequential version number |
| status | VARCHAR | draft, published, superseded, archived |
| definition | JSONB | Versioned scenario configuration |
| created_by | UUID | Optional actor reference |
| published_at | TIMESTAMPTZ | Publication timestamp |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update to draft |

Versioning rules:

- Draft versions may be edited.
- A published version is immutable.
- A change to a published scenario must create a new draft/version.
- Publishing a new version does not delete previous versions.
- Superseded versions remain available for historical execution and reproducibility.
- Version numbers must be unique within a scenario.

Recommended uniqueness:

`UNIQUE (scenario_id, version)`

The application must enforce immutability after publication. Database-level protections, such as restricted update permissions or triggers, should be evaluated during implementation.

### 5.3.3 `scenario_rules`

Stores individual conditions and actions belonging to a specific scenario version.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| scenario_version_id | UUID | Scenario version reference |
| rule_type | VARCHAR | condition, response, transition, fault, event |
| sequence | INTEGER | Execution order |
| condition | JSONB | Rule evaluation conditions |
| action | JSONB | Rule action configuration |
| status | VARCHAR | active, disabled |
| created_at | TIMESTAMPTZ | Creation timestamp |

Rules must reference `scenario_versions`, not only `scenarios`. This prevents a published version's behavior from changing when a later draft is edited.

Example:

A payment scenario may define:

1. Condition: payment amount exceeds a threshold.
2. Action: return a decline response.
3. Action: persist a failed transaction state.
4. Action: generate a payment failure event.

The rule execution engine must define ordering, conflict resolution, validation, and publication-time consistency.

The implementation may alternatively store all rules inside the version's `definition` JSONB. A separate `scenario_rules` table is retained in this proposal for structured rule management. The final choice must be validated against Core Engine Design.

### 5.3.4 `tenant_scenario_configs`

Stores tenant-level configuration for ESSP global scenarios.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| environment_id | UUID | Optional environment scope |
| scenario_id | UUID | Global scenario reference |
| enabled | BOOLEAN | Whether the tenant enables this scenario |
| version_selection_mode | VARCHAR | follow_default, pinned |
| pinned_version_id | UUID | Optional pinned scenario version |
| override_config | JSONB | Allowed tenant-specific overrides |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Behavior:

- A tenant may inherit the ESSP global scenario without creating a separate copy.
- A tenant may override only fields permitted by ESSP policy.
- Tenant overrides must never modify the global scenario or its versions.
- `follow_default` uses the ESSP-selected default published version according to the platform's version-selection policy.
- `pinned` uses the explicitly selected published version.
- A pinned version must belong to the referenced scenario.
- Environment-specific configuration may take precedence over a tenant-wide configuration.
- A missing tenant configuration means the platform default applies, subject to tenant and environment policy.

Recommended uniqueness:

- Unique `(tenant_id, scenario_id)` for tenant-wide configuration.
- A separate uniqueness scope is required for environment-specific configuration, such as `(tenant_id, environment_id, scenario_id)`.
- The final schema must define how tenant-wide and environment-specific rows coexist without ambiguous duplicates.

Tenant-created scenarios are stored as tenant-owned `scenarios` with their own `scenario_versions`. They do not need to be represented as overrides of a global scenario.

### 5.3.5 Scenario Resolution and Precedence

The scenario selection precedence is:

1. Request override, only when tenant policy permits it and the requested scenario/version is allowed.
2. Tenant scenario configuration, including an explicitly pinned version and permitted overrides.
3. Environment default scenario configuration.
4. Module default scenario.

Production must not permit simulation scenario overrides.

When a global scenario follows the platform default, a platform version change may affect future executions. Tenants that require stable behavior should pin a version.

The exact mechanism for selecting the platform's default published version remains part of Core Engine Design.

### 5.3.6 `scenario_executions`

Records each scenario evaluation and the resolved configuration used.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| environment_id | UUID | Environment reference |
| scenario_id | UUID | Selected scenario identity |
| scenario_version_id | UUID | Exact published version executed |
| transaction_id | UUID | Optional transaction reference |
| request_id | UUID | Request correlation ID |
| execution_source | VARCHAR | request_override, tenant, environment, module |
| override_snapshot | JSONB | Tenant/request override applied |
| resolved_config_snapshot | JSONB | Fully resolved configuration used |
| input_snapshot | JSONB | Relevant input data |
| result_snapshot | JSONB | Execution result |
| status | VARCHAR | success, failed |
| started_at | TIMESTAMPTZ | Execution start |
| completed_at | TIMESTAMPTZ | Execution completion |

Requirements:

- Each execution must reference the exact scenario version used.
- The resolved configuration snapshot must preserve the effective configuration at execution time.
- Later changes to tenant overrides or platform defaults must not alter historical execution records.
- Sensitive information must be removed or masked before snapshots are persisted.

This provides reproducibility even when the tenant configuration or global default changes later.

## 5.4 Transaction and Domain Resource Entities

The database uses a **generic transaction model with domain-specific detail tables**, but not every module resource is automatically a transaction.

A resource should use the shared `transactions` table when it has a meaningful transaction identity and lifecycle that benefits from common state management, event history, idempotency, and provider association.

Examples likely to use the shared transaction model:

- Payment transactions.
- Shipping shipments, when managed as provider-backed lifecycle resources.

Examples that should not automatically be forced into `transactions`:

- Shipping quotes.
- Tax calculations.
- Customs assessments.
- Compliance validation results.

These may have their own resource tables and lifecycle models. A resource can become transaction-backed later if its requirements justify it.

### 5.4.1 `transactions`

Stores common metadata for lifecycle-bearing transactions shared across modules.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| environment_id | UUID | Environment reference |
| module_id | UUID | Transaction domain |
| provider_id | UUID | Selected provider |
| provider_config_id | UUID | Selected provider configuration |
| transaction_reference | VARCHAR | ESSP transaction reference |
| provider_reference | VARCHAR | External/provider reference |
| status | VARCHAR | Current lifecycle status |
| amount_minor | BIGINT | Optional transaction amount |
| currency | CHAR(3) | Optional currency code |
| metadata | JSONB | Non-sensitive additional metadata |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Constraints:

- Tenant and environment relationship must be valid.
- Transaction reference must be unique within its intended scope.
- Provider and module must be compatible.
- Amount and currency must be validated according to module requirements.
- Domain-specific records must reference the corresponding transaction.

This table provides common transaction identity and lifecycle metadata. It must not become a replacement for domain-specific transaction tables.

### 5.4.2 `payment_transactions`

Stores Payment-specific transaction data.

| Column | Type | Description |
|---|---|---|
| transaction_id | UUID | Primary key and transaction reference |
| authorization_reference | VARCHAR | Authorization reference |
| captured_amount_minor | BIGINT | Captured amount |
| refunded_amount_minor | BIGINT | Refunded amount |
| payment_method_type | VARCHAR | Card, bank transfer, etc. |
| payment_details | JSONB | Non-sensitive payment metadata |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Sensitive cardholder data must not be stored unless explicitly required and properly protected. The initial design should avoid storing raw card numbers and security codes.

Refund operations may later require a separate `payment_refunds` table.

### 5.4.3 `shipping_shipments`

Stores Shipping-specific shipment data.

| Column | Type | Description |
|---|---|---|
| transaction_id | UUID | Primary key and transaction reference |
| shipment_reference | VARCHAR | Shipment reference |
| tracking_number | VARCHAR | Tracking identifier |
| service_code | VARCHAR | Shipping service |
| origin_country | CHAR(2) | Origin country |
| destination_country | CHAR(2) | Destination country |
| shipment_details | JSONB | Shipment-specific metadata |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Shipment addresses and personal information require separate data protection and retention decisions.

The final Shipping model may introduce additional tables for packages, labels, tracking events, and address records.

### 5.4.4 `transaction_events`

Stores transaction lifecycle history.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| environment_id | UUID | Environment reference |
| transaction_id | UUID | Transaction reference |
| event_type | VARCHAR | Event identifier |
| previous_status | VARCHAR | Previous transaction status |
| new_status | VARCHAR | New transaction status |
| payload | JSONB | Event data |
| occurred_at | TIMESTAMPTZ | Event occurrence time |
| created_at | TIMESTAMPTZ | Persistence time |

Examples:

- `payment.authorized`
- `payment.captured`
- `payment.refunded`
- `shipping.picked_up`
- `shipping.in_transit`
- `shipping.delivered`

Events should be append-only under normal application operations.

Corrections should be represented through additional events rather than silently rewriting historical events.

## 5.5 Webhook Entities

### 5.5.1 `webhook_endpoints`

Stores tenant webhook destinations.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| environment_id | UUID | Environment reference |
| name | VARCHAR | Endpoint name |
| url | TEXT | Destination URL |
| secret_reference | TEXT | Signing secret reference |
| status | VARCHAR | active, disabled |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Webhook URLs must be validated and protected against server-side request forgery.

### 5.5.2 `webhook_subscriptions`

Stores event subscriptions.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| endpoint_id | UUID | Endpoint reference |
| event_type | VARCHAR | Subscribed event |
| status | VARCHAR | active, disabled |
| created_at | TIMESTAMPTZ | Creation timestamp |

An endpoint may subscribe to multiple event types.

### 5.5.3 `webhook_deliveries`

Stores individual delivery attempts and outcomes.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| environment_id | UUID | Environment reference |
| endpoint_id | UUID | Endpoint reference |
| event_id | UUID | Source event reference |
| attempt_number | INTEGER | Delivery attempt |
| status | VARCHAR | pending, delivered, failed |
| response_status | INTEGER | HTTP response status |
| response_body | JSONB | Sanitized response information |
| error_message | TEXT | Delivery error |
| scheduled_at | TIMESTAMPTZ | Scheduled delivery |
| delivered_at | TIMESTAMPTZ | Successful delivery time |
| created_at | TIMESTAMPTZ | Creation timestamp |

Each retry should be recorded.

A webhook event must have a stable event identifier so consumers can detect duplicate deliveries.

### 5.5.4 Outbox

Webhook event delivery should use a transactional outbox pattern.

The initial logical design does not yet prescribe whether outbox data will be stored in a dedicated `outbox_events` table or whether a carefully designed event table will serve both event history and dispatch purposes.

The final design must guarantee:

- Business state and event/outbox record are committed atomically.
- Workers can safely claim pending events.
- Failed delivery can be retried.
- Duplicate dispatch does not create duplicate business events.
- Delivery attempts remain observable.

This physical design remains open for Core Engine and Infrastructure Design.

## 5.6 Business Rules Entities

### 5.6.1 `rulesets`

Stores business rule collections.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| code | VARCHAR | Ruleset identifier |
| name | VARCHAR | Ruleset name |
| domain | VARCHAR | tax, customs, compliance |
| jurisdiction | VARCHAR | Applicable jurisdiction |
| status | VARCHAR | active, disabled |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last update |

Examples:

- Indonesia export rules.
- Japan import rules.
- Japan food import requirements.
- Tax rules for a specific jurisdiction.

### 5.6.2 `ruleset_versions`

Stores immutable versions of rulesets.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| ruleset_id | UUID | Ruleset reference |
| version | VARCHAR | Version identifier |
| effective_from | TIMESTAMPTZ | Effective start |
| effective_until | TIMESTAMPTZ | Optional effective end |
| rules | JSONB | Versioned rule definitions |
| source_reference | TEXT | Source or legal reference |
| status | VARCHAR | draft, published, retired |
| created_at | TIMESTAMPTZ | Creation timestamp |

Published versions should be immutable.

A new rule change should create a new version rather than overwrite an existing published ruleset.

### 5.6.3 Domain Rule Tables

The following domain-specific tables are possible extensions:

- `tax_rules`
- `customs_rules`
- `compliance_rules`

Their exact structures will be designed after defining the business rules and source data requirements.

The initial proposal allows versioned JSONB rule definitions, but highly structured or frequently queried rules should eventually use relational tables.

## 5.7 Operations Entities

### 5.7.1 `idempotency_records`

Stores idempotency information for API operations.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Tenant reference |
| environment_id | UUID | Environment reference |
| idempotency_key | VARCHAR | Client-provided key |
| endpoint | VARCHAR | Operation identifier |
| request_hash | TEXT | Normalized request hash |
| response_status | INTEGER | Original HTTP status |
| response_body | JSONB | Original response |
| resource_id | UUID | Created resource reference |
| status | VARCHAR | processing, completed, failed |
| expires_at | TIMESTAMPTZ | Expiration |
| created_at | TIMESTAMPTZ | Creation timestamp |

Recommended uniqueness:

`(tenant_id, environment_id, endpoint, idempotency_key)`

The request hash prevents reuse of the same key with a different payload.

The exact behavior for concurrent requests and retryable failures must be defined in API Specification.

### 5.7.2 `audit_logs`

Stores administrative and security-relevant activity.

| Column | Type | Description |
|---|---|---|
| id | UUID | Primary key |
| tenant_id | UUID | Optional tenant reference |
| actor_type | VARCHAR | user, api_key, system |
| actor_id | UUID | Optional actor reference |
| action | VARCHAR | Action identifier |
| resource_type | VARCHAR | Affected resource |
| resource_id | UUID | Affected resource ID |
| changes | JSONB | Sanitized change summary |
| ip_address | INET | Source IP, when appropriate |
| created_at | TIMESTAMPTZ | Event timestamp |

Audit records should be append-only for ordinary application roles.

Sensitive information must not be copied into audit payloads.

# 6. Entity Relationship Diagram

The following diagram shows the revised logical relationship model.

```mermaid
erDiagram
    TENANTS ||--o{ ENVIRONMENTS : owns
    TENANTS ||--o{ TENANT_API_KEYS : has
    ENVIRONMENTS ||--o{ TENANT_API_KEYS : scopes

    MODULES ||--o{ PROVIDERS : supports
    TENANTS ||--o{ PROVIDER_CONFIGURATIONS : configures
    ENVIRONMENTS ||--o{ PROVIDER_CONFIGURATIONS : scopes
    PROVIDERS ||--o{ PROVIDER_CONFIGURATIONS : uses

    MODULES ||--o{ SCENARIOS : defines
    PROVIDERS o|--o{ SCENARIOS : restricts
    SCENARIOS ||--o{ SCENARIO_VERSIONS : versions
    SCENARIO_VERSIONS ||--o{ SCENARIO_RULES : contains
    SCENARIOS ||--o{ TENANT_SCENARIO_CONFIGS : inherited_by
    SCENARIO_VERSIONS o|--o{ TENANT_SCENARIO_CONFIGS : pinned_to
    SCENARIOS ||--o{ SCENARIO_EXECUTIONS : executes
    SCENARIO_VERSIONS ||--o{ SCENARIO_EXECUTIONS : executes_version

    TENANTS ||--o{ TRANSACTIONS : owns
    ENVIRONMENTS ||--o{ TRANSACTIONS : scopes
    MODULES ||--o{ TRANSACTIONS : categorizes
    PROVIDERS ||--o{ TRANSACTIONS : processes
    PROVIDER_CONFIGURATIONS o|--o{ TRANSACTIONS : configures

    TRANSACTIONS ||--o| PAYMENT_TRANSACTIONS : payment_detail
    TRANSACTIONS ||--o| SHIPPING_SHIPMENTS : shipping_detail
    TRANSACTIONS ||--o{ TRANSACTION_EVENTS : records
    TRANSACTIONS o|--o{ SCENARIO_EXECUTIONS : associated_with

    TENANTS ||--o{ WEBHOOK_ENDPOINTS : owns
    ENVIRONMENTS ||--o{ WEBHOOK_ENDPOINTS : scopes
    WEBHOOK_ENDPOINTS ||--o{ WEBHOOK_SUBSCRIPTIONS : subscribes
    WEBHOOK_ENDPOINTS ||--o{ WEBHOOK_DELIVERIES : receives
    TRANSACTION_EVENTS ||--o{ WEBHOOK_DELIVERIES : triggers

    RULESETS ||--o{ RULESET_VERSIONS : versions

    TENANTS ||--o{ IDEMPOTENCY_RECORDS : owns
    ENVIRONMENTS ||--o{ IDEMPOTENCY_RECORDS : scopes
    TENANTS ||--o{ AUDIT_LOGS : records
```

Note:

- This is a logical ERD, not a final physical schema.
- Global scenarios have no tenant owner; tenant scenario configuration references those global scenario identities.
- `scenario_executions` references the exact scenario version used.
- The transaction relationship is optional for scenario executions because some simulations may not create a transaction.
- Tax calculations, customs assessments, quotes, and compliance results may have independent resource models.
- Physical foreign keys, composite constraints, optional relationships, and domain-specific tables must be finalized during schema implementation.

# 7. Tenant and Environment Isolation

Tenant isolation is a critical database requirement.

## 7.1 Tenant Ownership

Tenant-owned records should include `tenant_id` either directly or through a strictly enforced parent relationship.

For sensitive and operationally important records, direct tenant and environment references are recommended to simplify authorization and query filtering.

Global ESSP-owned records must be distinguishable from tenant-owned records. A nullable `tenant_id` must not be treated as permission to access a global record.

## 7.2 Composite Foreign Keys

Where appropriate, use composite foreign keys to prevent cross-tenant references.

Conceptual example:

```sql
UNIQUE (tenant_id, id)
```

A child record can then reference the parent using:

```sql
FOREIGN KEY (tenant_id, environment_id)
REFERENCES environments (tenant_id, id)
```

Actual constraints must match the final key definitions.

The same principle should be applied to tenant-owned scenario configuration and provider configuration. A tenant must not reference another tenant's resources.

## 7.3 PostgreSQL Row-Level Security

PostgreSQL RLS should be evaluated as defense-in-depth.

Application-level tenant filtering remains mandatory.

RLS policies must account for connection pooling and transaction-scoped tenant context. The application must never rely on a session variable that can leak between pooled connections.

# 8. Indexing Strategy

Initial index recommendations:

| Table | Index |
|---|---|
| environments | `(tenant_id, slug)` UNIQUE |
| tenant_api_keys | `(key_prefix)` and unique key hash strategy |
| provider_configurations | `(tenant_id, environment_id, provider_id)` |
| scenarios | `(tenant_id, module_id, status)` |
| scenario_versions | `(scenario_id, version)` UNIQUE |
| scenario_versions | `(scenario_id, status)` |
| scenario_rules | `(scenario_version_id, sequence)` |
| tenant_scenario_configs | Tenant, environment, and scenario configuration scope |
| scenario_executions | `(tenant_id, environment_id, started_at)` |
| scenario_executions | `(scenario_version_id, started_at)` |
| transactions | `(tenant_id, environment_id, created_at)` |
| transactions | `(tenant_id, transaction_reference)` UNIQUE |
| transaction_events | `(transaction_id, occurred_at)` |
| webhook_deliveries | `(status, scheduled_at)` |
| webhook_deliveries | `(endpoint_id, created_at)` |
| idempotency_records | Unique idempotency scope |
| audit_logs | `(tenant_id, created_at)` |
| ruleset_versions | `(ruleset_id, version)` UNIQUE |

Additional indexes should be based on actual query patterns and measured performance.

Avoid creating indexes without a known query or integrity requirement.

# 9. Transaction Consistency and Concurrency

## 9.1 Transaction State Updates

State transitions must be performed atomically.

A state update should:

1. Load the current transaction state.
2. Validate the requested transition.
3. Apply the state change.
4. Insert the corresponding transaction event.
5. Commit both operations together.

Use row-level locking or optimistic concurrency control where appropriate.

## 9.2 Webhook Reliability

Webhook generation should use a transactional outbox pattern.

The business transaction and corresponding event/outbox record must be committed together.

A worker can then deliver the event asynchronously.

This avoids losing events when the application crashes after committing a transaction but before sending a webhook.

The exact outbox implementation and whether it uses a dedicated table or extends transaction events remain open for detailed design.

## 9.3 Idempotency Concurrency

Concurrent requests using the same idempotency key must not create duplicate transactions.

Use a database uniqueness constraint and an explicit processing state.

The application must define how duplicate requests behave while the original request is still processing.

## 9.4 Scenario Version Consistency

Scenario publication and execution must use a consistent version reference.

Requirements:

- A scenario execution must reference a published version.
- A version must not be modified after publication.
- A tenant's pinned version must remain available while referenced by configuration or historical execution.
- The resolved configuration snapshot must be stored with the execution.
- Version selection and override resolution must be performed consistently so a concurrent configuration update cannot produce an ambiguous execution record.

# 10. Data Lifecycle and Retention

Data retention policies must be defined per category.

| Data | Initial recommendation |
|---|---|
| Tenant records | Retain while tenant exists |
| API key metadata | Retain revocation history |
| Provider configurations | Retain according to operational requirements |
| Scenario identities | Retain while referenced |
| Published scenario versions | Retain for historical reproducibility |
| Tenant scenario configurations | Retain change history where auditability requires it |
| Transactions | Retain according to operational and legal requirements |
| Transaction events | Retain with transaction history |
| Scenario executions | Configurable retention, subject to reproducibility needs |
| Webhook deliveries | Configurable retention |
| Audit logs | Long-term retention policy |
| Idempotency records | Expire after configured period |
| Published rulesets | Retain historical versions |

Do not delete transaction, published scenario version, or audit history solely because an environment is disabled.

Retention periods must be finalized after security, operational, and regulatory requirements are established.

# 11. Data Security Considerations

1. API keys must be stored as secure hashes.
2. Provider credentials must use a secure secret storage mechanism.
3. Webhook signing secrets must not be exposed through Admin API responses.
4. Payment card security data must not be stored unnecessarily.
5. Personal information must have defined access and retention policies.
6. JSONB snapshots must be sanitized.
7. Audit logs must not contain plaintext credentials.
8. Tenant-scoped authorization must be enforced for every relevant query.
9. Database backups must be protected.
10. Administrative access must be auditable.
11. Tenants must not be able to modify ESSP global scenario definitions.
12. Published scenario versions must not be mutable through ordinary application operations.
13. Scenario execution snapshots must not expose secrets or unnecessary personal data.

# 12. Open Database Design Decisions

| ID | Topic | Status |
|---|---|---|
| DB-001 | Database access: sqlc vs manual repositories | Open |
| DB-002 | Scenario versioning strategy | Decided — immutable published versions |
| DB-003 | Global and tenant scenario inheritance | Decided — global defaults with tenant overrides |
| DB-004 | Provider configuration multiplicity | Open |
| DB-005 | Generic transaction and domain-specific resource boundaries | Decided — shared transaction model where lifecycle applies |
| DB-006 | PostgreSQL RLS implementation | Open |
| DB-007 | Transaction event and outbox relationship | Open |
| DB-008 | Idempotency expiration and retry policy | Open |
| DB-009 | Ruleset storage: JSONB vs relational tables | Open |
| DB-010 | Data retention periods | Open |
| DB-011 | Address and personal data storage | Open |
| DB-012 | Payment refund data model | Open |
| DB-013 | Tenant scenario configuration scope and precedence | Proposed for Core Engine Design |
| DB-014 | Scenario rule storage: JSONB definition vs relational rules | Open |
| DB-015 | Platform default scenario version selection | Open |

The decisions recorded as Decided are architectural decisions for the database baseline. Their physical schema details remain subject to validation during API and Core Engine Design.

# 13. Recommended Implementation Order

Database implementation should follow this order:

## Phase 1 — Platform Foundation

- `tenants`
- `environments`
- `tenant_api_keys`
- `modules`
- `providers`
- `provider_configurations`

## Phase 2 — Simulation Foundation

- `scenarios`
- `scenario_versions`
- `scenario_rules`, if relational rule storage is retained
- `tenant_scenario_configs`
- `scenario_executions`

## Phase 3 — Transaction and Resource Foundation

- `transactions`
- `transaction_events`
- `payment_transactions`
- `shipping_shipments`
- `idempotency_records`

Non-transaction resources such as quotes, tax calculations, customs assessments, and compliance validation results should be introduced with their own domain models when their requirements are defined.

## Phase 4 — Webhook Foundation

- `webhook_endpoints`
- `webhook_subscriptions`
- `webhook_deliveries`
- Outbox mechanism

## Phase 5 — Business Rules

- `rulesets`
- `ruleset_versions`
- Tax and Customs rule structures
- Compliance rule structures

## Phase 6 — Operations

- `audit_logs`
- Retention mechanisms
- Indexes and query optimization
- RLS policies, if adopted

# 14. Next Design Activities

After this document is reviewed, the next activities are:

1. Finalize core entity relationships and physical constraints.
2. Define PostgreSQL DDL and migration conventions.
3. Define the transaction and event model.
4. Define scenario publication, version selection, inheritance, and override resolution in Core Engine Design.
5. Define webhook outbox and retry behavior.
6. Produce the initial database migration set after the API and core contracts are sufficiently stable.

The next major documentation artifact is:

**`03-API-SPECIFICATION.md`**

The database model remains a design baseline. It should not be treated as a finalized schema until the API and Core Engine contracts have been reviewed.

---

**End of Document**