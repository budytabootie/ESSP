# ESSP — System Architecture & Technical Design Document

**Document ID:** ESSP-SATD-001  
**Version:** 1.0  
**Status:** Architecture Baseline  
**Project:** External Service Simulation Platform  
**Backend:** Go  
**Deployment:** Docker / Docker Compose

---

# 1. Project Overview

## 1.1. Background

External Service Simulation Platform (ESSP) merupakan platform terpusat yang dirancang untuk menyediakan simulasi layanan eksternal melalui API.

Platform ini bertujuan membantu aplikasi yang membutuhkan integrasi dengan layanan pihak ketiga tanpa harus langsung terhubung dengan provider sebenarnya selama tahap development, testing, dan demonstration.

Contoh layanan yang menjadi target simulasi:

- Payment Gateway.
- Shipping & Logistics.
- Tax Calculation.
- Customs & Import Duty.
- Food Import Compliance.
- Currency Exchange.
- Notification Services.

ESSP akan dikembangkan menggunakan pendekatan reusable, sehingga setiap module dapat digunakan oleh berbagai aplikasi consumer.

Implementasi pertama ESSP akan digunakan untuk mendukung aplikasi Food E-commerce dengan model bisnis ekspor produk makanan dari Indonesia ke Jepang.

## 1.2. Objectives

Tujuan utama ESSP:

1. Menyediakan simulasi API yang menyerupai perilaku layanan eksternal sebenarnya.
2. Menyediakan API standar yang dapat digunakan oleh berbagai aplikasi.
3. Mendukung kompatibilitas API provider tertentu.
4. Mengelola skenario simulasi secara terpusat.
5. Mendukung simulasi lifecycle transaksi.
6. Menyediakan environment terpisah untuk development, testing, demo, sandbox, dan production.
7. Mempermudah migrasi dari provider simulasi menuju provider sungguhan.
8. Menyediakan platform integrasi yang reusable dan extensible.

## 1.3. Scope

### In Scope

- Centralized simulation platform.
- Multi-tenant management.
- API key authentication.
- Simulation engine.
- Scenario management.
- Provider abstraction.
- Payment simulation.
- Shipping simulation.
- Tax calculation.
- Customs simulation.
- Food compliance simulation.
- Webhook simulation.
- Transaction management.
- Admin dashboard.
- Docker deployment.
- API documentation.

### Out of Scope

Untuk tahap awal, ESSP tidak bertujuan menjadi:

- Payment processor sungguhan.
- Perusahaan ekspedisi.
- Otoritas perpajakan.
- Otoritas bea cukai.
- Otoritas karantina makanan.
- Platform fulfillment atau warehouse management.

ESSP hanya mensimulasikan perilaku dan proses layanan tersebut.

---

# 2. Architecture Decisions

## 2.1. Architecture Style

ESSP menggunakan kombinasi:

| Architecture | Implementation |
|---|---|
| Application Architecture | Modular Monolith |
| Deployment Architecture | Centralized Service |
| Tenant Architecture | Multi-tenant |
| API Architecture | Hybrid API |
| Integration Architecture | Provider Adapter |
| Simulation Architecture | Scenario-driven |
| Frontend Architecture | Separate Application |

## 2.2. Architectural Principles

**Modularity**

Setiap domain memiliki tanggung jawab dan batas implementasi sendiri.

**Provider Independence**

Business logic tidak bergantung pada implementasi provider tertentu.

**Contract First**

API contract harus ditentukan sebelum implementasi endpoint.

**State Driven Simulation**

Simulasi harus memiliki lifecycle dan perubahan state yang konsisten.

**Tenant Isolation**

Data, konfigurasi, transaksi, dan skenario setiap tenant harus terisolasi.

**Extensibility**

Penambahan module atau provider baru tidak boleh mengharuskan perubahan besar pada core platform.

**Environment Isolation**

Simulation, Official Sandbox, dan Live harus memiliki konfigurasi dan credential yang terpisah.

---

# 3. High-Level System Architecture

## 3.1. Logical Architecture

ESSP terdiri dari lima lapisan utama.

### Layer 1 — Consumer Applications

Aplikasi yang menggunakan ESSP.

Contoh:

- Food E-commerce.
- Inventory Application.
- Retail Application.
- Logistics Application.
- Other Enterprise Applications.

Consumer mengakses ESSP melalui HTTP API.

### Layer 2 — API Access Layer

Bertanggung jawab atas komunikasi dengan consumer.

Komponen:

- Unified API.
- Provider Compatibility API.
- Admin API.
- Authentication Middleware.
- Tenant Resolver.
- Request Validation.
- Rate Limiting.

### Layer 3 — Core Platform

Komponen inti yang digunakan bersama seluruh simulation module.

- Scenario Engine.
- Provider Registry.
- State Manager.
- Response Engine.
- Webhook Engine.
- Configuration Manager.
- Fault Injection.
- Transaction Management.

### Layer 4 — Simulation Modules

Module yang mewakili layanan eksternal.

- Payment.
- Shipping.
- Tax.
- Customs.
- Food Compliance.

### Layer 5 — Infrastructure

Infrastruktur penyimpanan dan operasional.

- PostgreSQL.
- Redis (optional).
- Docker.
- Logging.
- Monitoring.

## 3.2. Component Interaction

Alur umum:

1. Consumer mengirim request.
2. API Layer melakukan autentikasi.
3. Tenant Resolver menentukan tenant dan environment.
4. API Layer melakukan validasi request.
5. Module menentukan provider yang digunakan.
6. Scenario Engine menentukan skenario.
7. Domain Service menjalankan business logic.
8. State Manager memperbarui state transaksi.
9. Response Engine menghasilkan response.
10. Transaction Repository menyimpan transaksi.
11. Webhook Engine mengirim event jika diperlukan.

---

# 4. Hybrid API Architecture

ESSP menyediakan dua pendekatan API.

## 4.1. Unified API

Unified API merupakan kontrak API standar milik ESSP.

Semua consumer dapat menggunakan struktur request dan response yang sama.

Contoh:

`POST /v1/payment/transactions`

Request:

    {
      "reference_id": "ORDER-001",
      "amount": 15000,
      "currency": "JPY",
      "payment_method": "credit_card"
    }

Response:

    {
      "transaction_id": "txn_sim_001",
      "reference_id": "ORDER-001",
      "status": "authorized",
      "amount": 15000,
      "currency": "JPY",
      "environment": "simulation"
    }

Unified API menjadi interface utama untuk integrasi aplikasi baru.

## 4.2. Provider Compatibility API

Compatibility API bertujuan menyediakan kontrak yang menyerupai provider eksternal tertentu.

Contoh implementasi:

- Stripe-compatible endpoints.
- Adyen-compatible endpoints.
- Shipping provider-compatible endpoints.

Compatibility harus memperhatikan:

- Endpoint structure.
- HTTP methods.
- Authentication.
- Request schema.
- Response schema.
- Error codes.
- HTTP status codes.
- Idempotency.
- Webhook format.
- Transaction lifecycle.

Kompatibilitas tidak otomatis berarti mendukung seluruh API provider. ESSP harus mendokumentasikan subset API yang didukung.

## 4.3. Internal Canonical Model

Kedua API akan diterjemahkan ke internal domain model.

Contoh:

    Stripe API Request
           |
           v
    Stripe Compatibility Adapter
           |
           v
    Canonical Payment Model
           |
           v
    Payment Domain Service

    Unified API Request
           |
           v
    Unified API Adapter
           |
           v
    Canonical Payment Model

Dengan pendekatan ini, business logic tidak bergantung pada bentuk API eksternal.

---

# 5. Core Platform Design

## 5.1. Tenant Management

Tenant merepresentasikan aplikasi atau organisasi yang menggunakan ESSP.

Setiap tenant memiliki:

- Tenant ID.
- Tenant Name.
- API Credentials.
- Enabled Modules.
- Environment Configuration.
- Provider Configuration.
- Scenario Configuration.
- Webhook Configuration.

Semua transaksi harus memiliki tenant ownership.

## 5.2. Environment Management

ESSP mendukung lima environment:

| Environment | Purpose |
|---|---|
| Development | Local development |
| Testing | Automated integration testing |
| Demo | Demonstration |
| Sandbox | Official provider sandbox |
| Production | Real provider |

Environment merupakan batas konfigurasi dan credential.

Simulation mode tidak sama dengan Official Sandbox.

## 5.3. Provider Registry

Provider Registry menyimpan daftar provider yang dapat digunakan oleh module.

Contoh:

    Payment
      ├── Mock Payment
      ├── Stripe
      └── Adyen

    Shipping
      ├── Mock Shipping
      └── External Shipping Provider

Provider memiliki:

- Provider ID.
- Provider Name.
- Provider Type.
- Supported Module.
- Supported Environment.
- Configuration.
- Enabled Status.

## 5.4. Scenario Engine

Scenario Engine merupakan pusat pengendalian perilaku simulasi.

Tanggung jawab:

- Scenario selection.
- Scenario execution.
- Conditional behavior.
- Response generation.
- State transition.
- Delay simulation.
- Failure simulation.
- Event triggering.

Scenario harus dapat dikonfigurasi melalui Admin Dashboard maupun konfigurasi sistem.

## 5.5. Scenario Selection Priority

Scenario Management menggunakan dua mekanisme:

1. Automatic Scenario Selection.
2. Request-level Scenario Override.

Urutan prioritas:

    Request Override
          |
          v
    Tenant Scenario Configuration
          |
          v
    Environment Default Scenario
          |
          v
    Module Default Scenario

Request override harus diaktifkan melalui kebijakan tenant dan hanya boleh menggunakan skenario yang diizinkan.

Untuk production, override simulasi tidak boleh digunakan.

## 5.6. State Manager

State Manager mengelola lifecycle transaksi.

Contoh Payment:

    created
       |
       v
    authorized
       |
       v
    captured
       |
       v
    refunded

Contoh Shipping:

    created
       |
       v
    picked_up
       |
       v
    in_transit
       |
       v
    customs_clearance
       |
       v
    out_for_delivery
       |
       v
    delivered

State transition harus divalidasi berdasarkan aturan domain.

Transisi yang tidak valid harus menghasilkan error.

## 5.7. Webhook Engine

Webhook Engine bertugas mengirimkan event ke consumer.

Fitur:

- Webhook registration.
- Event subscription.
- Signature generation.
- Retry mechanism.
- Delivery history.
- Timeout handling.
- Duplicate event protection.

Contoh event:

    payment.authorized
    payment.captured
    payment.failed
    payment.refunded

    shipment.created
    shipment.picked_up
    shipment.in_transit
    shipment.delivered

Webhook harus diperlakukan sebagai mekanisme asynchronous, bukan sekadar bagian dari HTTP response transaksi.

## 5.8. Fault Injection

Menyediakan simulasi kondisi kegagalan.

Contoh:

- Response delay.
- Timeout.
- HTTP 500.
- HTTP 429.
- Provider unavailable.
- Duplicate response.
- Random failure rate.
- Invalid response.
- Webhook delivery failure.

Fault injection digunakan untuk menguji resilience aplikasi consumer.

---

# 6. Simulation Module Design

## 6.1. Payment Module

Responsibilities:

- Payment authorization.
- Payment capture.
- Payment void.
- Refund.
- Transaction status.
- Payment failure.
- Webhook notification.

Initial endpoints:

    POST /v1/payment/transactions
    GET  /v1/payment/transactions/{id}
    POST /v1/payment/transactions/{id}/capture
    POST /v1/payment/transactions/{id}/void
    POST /v1/payment/transactions/{id}/refund

## 6.2. Shipping Module

Responsibilities:

- Shipping rate calculation.
- Shipment creation.
- Tracking number generation.
- Shipment tracking.
- Delivery estimation.
- Delivery status simulation.

Initial endpoints:

    POST /v1/shipping/quotes
    POST /v1/shipping/shipments
    GET  /v1/shipping/shipments/{id}
    GET  /v1/shipping/shipments/{id}/tracking

## 6.3. Tax Module

Responsibilities:

- Tax category management.
- Tax rule management.
- Tax rate configuration.
- Taxable amount calculation.
- Tax breakdown.

Initial endpoint:

    POST /v1/tax/calculate

Tax Engine harus menggunakan ruleset yang memiliki country, jurisdiction, effective date, dan version.

## 6.4. Customs Module

Responsibilities:

- HS Code validation.
- Customs value estimation.
- Import duty calculation.
- Import consumption tax estimation.
- Declaration simulation.
- Customs clearance status.

Initial endpoints:

    POST /v1/customs/assessments
    POST /v1/customs/declarations
    GET  /v1/customs/declarations/{id}

Customs assessment harus dapat membedakan estimasi dari keputusan resmi kepabeanan.

## 6.5. Food Compliance Module

Responsibilities:

- Food category validation.
- Import requirement simulation.
- Document validation.
- Food import notification simulation.
- Inspection simulation.
- Approval / rejection.

Initial endpoints:

    POST /v1/compliance/validations
    POST /v1/compliance/notifications
    GET  /v1/compliance/notifications/{id}

Ruleset perlu mendukung product category, country of origin, destination country, ingredient information, dan document requirements.

---

# 7. Database Architecture

## 7.1. Database

Primary database: PostgreSQL.

Redis bersifat optional untuk kebutuhan cache dan asynchronous processing.

## 7.2. Initial Entity Structure

### Platform Entities

    tenants
    tenant_api_keys
    environments
    modules
    providers
    provider_configurations

### Simulation Entities

    scenarios
    scenario_executions
    scenario_rules
    transactions
    transaction_events

### Webhook Entities

    webhook_endpoints
    webhook_subscriptions
    webhook_deliveries

### Operational Entities

    audit_logs
    idempotency_records

### Business Rules Entities

    rulesets
    ruleset_versions
    tax_rules
    customs_rules
    compliance_rules

## 7.3. Entity Relationships

    tenants
       |
       +---- tenant_api_keys
       |
       +---- tenant_environments
       |
       +---- provider_configurations
       |
       +---- scenarios
       |
       +---- transactions
                 |
                 +---- transaction_events
                 |
                 +---- scenario_executions

    providers
       |
       +---- provider_configurations

    environments
       |
       +---- provider_configurations

    webhook_endpoints
       |
       +---- webhook_subscriptions
       |
       +---- webhook_deliveries

    rulesets
       |
       +---- ruleset_versions

## 7.4. Database Design Principles

- Gunakan UUID sebagai identifier utama.
- Gunakan foreign key untuk menjaga integritas relasi.
- Setiap data tenant harus mempunyai tenant_id.
- Gunakan JSONB untuk konfigurasi dinamis, bukan untuk menggantikan seluruh struktur relasional.
- Simpan timestamp dalam UTC.
- Simpan nominal uang menggunakan integer dalam minor units atau numeric sesuai kebutuhan mata uang.
- Jangan menggunakan floating-point untuk perhitungan uang.
- Simpan riwayat transaksi dan event secara terpisah.
- Terapkan database indexing berdasarkan tenant_id, environment_id, dan transaction_id.
- Pertimbangkan PostgreSQL Row-Level Security sebagai lapisan tambahan tenant isolation.

---

# 8. Go Backend Architecture

## 8.1. Technology Stack

| Component | Technology |
|---|---|
| Programming Language | Go |
| HTTP Router | Chi |
| Database | PostgreSQL |
| Database Driver | pgx |
| Migration | Goose |
| Cache | Redis |
| API Specification | OpenAPI |
| Logging | slog |
| Testing | Go testing |
| Container | Docker |

## 8.2. Project Structure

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
    ├── docs/
    ├── go.mod
    └── go.sum

## 8.3. Provider Interface

Contoh interface untuk Payment:

    type PaymentProvider interface {
        Authorize(
            ctx context.Context,
            req PaymentRequest,
        ) (*PaymentResponse, error)

        Capture(
            ctx context.Context,
            transactionID string,
        ) (*PaymentResponse, error)

        Void(
            ctx context.Context,
            transactionID string,
        ) (*PaymentResponse, error)

        Refund(
            ctx context.Context,
            req RefundRequest,
        ) (*RefundResponse, error)

        GetTransaction(
            ctx context.Context,
            transactionID string,
        ) (*PaymentResponse, error)
    }

Implementasi:

    MockPaymentProvider
    StripePaymentProvider
    AdyenPaymentProvider

Interface di atas merupakan contoh awal dan perlu disesuaikan dengan domain model final.

Provider adapter bertanggung jawab menerjemahkan request dan response provider menjadi canonical model ESSP.

---

# 9. API Design Standards

## 9.1. API Versioning

Format:

    /v1/{module}/{resource}

Contoh:

    /v1/payment/transactions
    /v1/shipping/shipments
    /v1/tax/calculate

## 9.2. Response Standards

Unified API harus memiliki struktur response konsisten.

Success:

    {
      "success": true,
      "data": {},
      "meta": {
        "request_id": "req_001",
        "environment": "simulation"
      }
    }

Error:

    {
      "success": false,
      "error": {
        "code": "INVALID_REQUEST",
        "message": "Request validation failed"
      },
      "meta": {
        "request_id": "req_001"
      }
    }

Provider Compatibility API harus mengikuti response format provider yang ditirunya.

## 9.3. Idempotency

Endpoint yang berpotensi menghasilkan transaksi harus mendukung idempotency.

Contoh header:

    Idempotency-Key: order-001-payment-01

Request yang sama dengan key yang sama tidak boleh membuat transaksi duplikat dalam tenant dan scope yang sama.

---

# 10. Admin Dashboard Architecture

## 10.1. Architecture

Admin Dashboard merupakan aplikasi frontend terpisah.

Komunikasi dilakukan melalui Admin API.

    Admin Browser
         |
         v
    Admin Dashboard
         |
         v
    ESSP Admin API
         |
         v
    ESSP Backend
         |
         v
    PostgreSQL

Frontend framework belum ditentukan dan akan diputuskan pada tahap implementation planning.

## 10.2. Dashboard Features

### Overview

- Total tenants.
- Active modules.
- Total transactions.
- Transaction success/failure.
- Recent simulation activity.

### Tenant Management

- Create tenant.
- Update tenant.
- API key management.
- Module permissions.
- Environment configuration.

### Provider Management

- Provider registration.
- Provider configuration.
- Provider status.
- Provider environment.

### Scenario Management

- Create scenario.
- Update scenario.
- Enable / disable scenario.
- Configure response.
- Configure delay.
- Configure failure behavior.
- Assign scenario to tenant/environment.

### Transaction Monitoring

- Transaction list.
- Transaction detail.
- Request/response logs.
- State history.
- Scenario execution history.

### Webhook Monitoring

- Endpoint management.
- Delivery history.
- Retry status.
- Failure details.

---

# 11. Docker Deployment Architecture

## 11.1. Deployment Components

Initial Docker deployment:

    ESSP
    |
    +-- essp-api
    |
    +-- essp-worker
    |
    +-- essp-dashboard
    |
    +-- essp-postgres
    |
    +-- essp-redis (optional)

Admin Dashboard dan API merupakan dua aplikasi berbeda.

Worker juga merupakan entry point terpisah, tetapi menggunakan codebase dan domain logic Go yang sama.

Untuk MVP, worker dapat ditunda jika asynchronous processing belum diperlukan.

## 11.2. Docker Compose

Deployment menggunakan Docker Compose.

Setiap service memiliki konfigurasi environment dan health check.

Data PostgreSQL harus menggunakan persistent volume.

Redis juga menggunakan persistence apabila nantinya menyimpan data yang perlu dipertahankan.

Credential dan secret tidak boleh ditulis langsung ke image Docker atau repository.

---

# 12. Security Architecture

Security baseline:

1. API key authentication.
2. Tenant isolation.
3. API key hashing.
4. API scopes and permissions.
5. Rate limiting.
6. Request validation.
7. Idempotency.
8. Webhook signature verification.
9. Secret encryption.
10. Audit logging.
11. TLS for external communication.
12. Admin authentication and authorization.

Admin Dashboard harus menggunakan autentikasi tersendiri. API key consumer tidak boleh digunakan sebagai kredensial administrator.

Semua credential provider sungguhan harus disimpan secara aman dan dipisahkan berdasarkan tenant dan environment.

---

# 13. Reliability & Observability

ESSP harus menyediakan:

- Structured logging.
- Request ID.
- Transaction ID.
- Health endpoint.
- Readiness endpoint.
- Error tracking.
- Request latency metrics.
- Transaction metrics.
- Webhook delivery metrics.
- Provider availability metrics.

Target operasional awal:

- Setiap request dapat ditelusuri melalui request_id.
- Setiap transaksi memiliki identifier unik.
- Semua state transition tercatat.
- Webhook delivery dapat diperiksa dan di-retry.
- Kegagalan provider tidak menyebabkan kerusakan data transaksi.
- Database backup dan recovery harus tersedia.

---

# 14. Development Roadmap

| Phase | Scope | Deliverable |
|---|---|---|
| 1 | Foundation | Go project, HTTP server, database |
| 2 | Platform Core | Tenant, API key, environment, provider registry |
| 3 | Simulation Engine | Scenario, state, response, fault injection |
| 4 | First Modules | Payment & Shipping |
| 5 | Business Modules | Tax, Customs, Compliance |
| 6 | Hybrid API | Unified & compatibility API |
| 7 | Admin Dashboard | Management & monitoring UI |
| 8 | Real Integration | Official Sandbox & Live adapters |

## 14.1. MVP Definition

MVP dianggap berhasil apabila:

1. ESSP dapat dijalankan melalui Docker Compose.
2. Consumer dapat melakukan autentikasi menggunakan API key.
3. Multi-tenant isolation berfungsi.
4. Consumer dapat menggunakan Unified Payment API.
5. Consumer dapat menggunakan Unified Shipping API.
6. Scenario dapat ditentukan melalui konfigurasi.
7. Request-level override berfungsi sesuai permission.
8. Payment memiliki lifecycle transaksi.
9. Shipping memiliki lifecycle pengiriman.
10. Webhook dapat dikirim ke consumer.
11. Transaction history tersimpan di PostgreSQL.
12. Admin dapat mengelola konfigurasi melalui Admin API.
13. Aplikasi e-commerce dapat menyelesaikan simulasi transaksi end-to-end.

---

# 15. Architecture Risks & Considerations

| Risk | Mitigation |
|---|---|
| Overengineering | Modular monolith dan implementasi bertahap |
| Provider API changes | Adapter dan contract testing |
| Tenant data leakage | Tenant-scoped queries dan isolation testing |
| Duplicate transactions | Idempotency |
| Webhook delivery failure | Retry dan delivery tracking |
| Incorrect tax calculation | Versioned rulesets |
| Incorrect customs estimation | Source-based rules dan effective dates |
| Regulatory changes | Ruleset versioning dan audit |
| Simulation differs from reality | Contract testing terhadap provider sandbox |
| Platform overload | Rate limiting dan observability |

---

# 16. Initial Implementation Priorities

Development dimulai dengan urutan berikut:

**Step 1 — Repository & Project Initialization**

- Create Go module.
- Initialize folder structure.
- Configure Chi router.
- Setup configuration management.
- Setup structured logging.

**Step 2 — Infrastructure**

- PostgreSQL connection.
- Goose migration.
- Dockerfile.
- Docker Compose.
- Health checks.

**Step 3 — Platform Core**

- Tenant domain.
- API key authentication.
- Environment management.
- Provider registry.

**Step 4 — Simulation Engine**

- Scenario model.
- Scenario selection.
- Response generation.
- State management.

**Step 5 — First Module**

- Payment domain.
- Mock Payment Provider.
- Transaction persistence.
- Payment lifecycle.

Shipping menjadi module berikutnya setelah fondasi payment selesai dan teruji.

---

# 17. Open Decisions

Hal-hal berikut belum dianggap final dan akan diputuskan sebelum implementasi masing-masing bagian:

| Area | Open Decision |
|---|---|
| Dashboard Frontend | React, Vue, atau alternatif |
| Admin Authentication | OIDC/SSO atau mekanisme awal yang lebih sederhana |
| Database Access | sqlc atau pendekatan repository manual |
| Scenario Storage | Database configuration, YAML templates, atau kombinasi |
| Async Processing | PostgreSQL outbox, Redis queue, atau alternatif |
| Compatibility API | Provider pertama yang akan didukung |
| Payment Provider | Provider target untuk integrasi Jepang |
| Shipping Provider | Provider target Indonesia–Jepang |
| Tax Ruleset | Sumber aturan dan cakupan yurisdiksi |
| Customs Ruleset | HS Code dan sumber data tarif |
| Food Compliance | Cakupan produk dan persyaratan impor |

Keputusan tersebut tidak menghalangi pembangunan foundation.

---

# 18. Final Architecture Statement

ESSP akan dikembangkan sebagai centralized, multi-tenant, reusable external service simulation platform menggunakan Go dengan pendekatan Modular Monolith.

Platform menyediakan Unified API sebagai standar integrasi internal dan Provider Compatibility API untuk meniru kontrak provider eksternal tertentu.

Seluruh module menggunakan Shared Core Engine untuk mengelola scenario execution, state management, response generation, webhook, dan fault injection.

Admin Dashboard dikembangkan sebagai aplikasi terpisah yang berkomunikasi dengan ESSP melalui Admin API.

Deployment menggunakan Docker Compose dengan PostgreSQL sebagai primary database.

Implementasi pertama difokuskan pada kebutuhan Food E-commerce Indonesia–Jepang, tetapi desain domain dan core platform harus tetap generik sehingga dapat digunakan oleh aplikasi lain.

**Primary architectural objective:**

Build once, simulate consistently, integrate progressively, and reuse across applications.

---

**Document End — ESSP SATD v1.0**