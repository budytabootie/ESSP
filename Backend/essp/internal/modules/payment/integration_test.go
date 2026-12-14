package payment_test

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/essp/essp/internal/core/scenario"
	"github.com/essp/essp/internal/infrastructure/config"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/modules/payment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// setupTestDB returns a connection to a scratch PostgreSQL database with the
// real schema applied (goose migrations, not a hand-written copy).
//
// Two modes:
//   - ESSP_TEST_DB_HOST + ESSP_TEST_DB_NAME set: connect to that pre-migrated
//     PostgreSQL. Used on machines without Docker.
//   - unset: start a testcontainers PostgreSQL and apply the test tables.
//
// The external mode exists because testcontainers cannot run without Docker.
func setupTestDB(t *testing.T) (*database.Pool, func()) {
	ctx := context.Background()
	log := logger.New(&config.LoggingConfig{Level: "error"})

	if host := os.Getenv("ESSP_TEST_DB_HOST"); host != "" {
		dbName := os.Getenv("ESSP_TEST_DB_NAME")
		if dbName == "" {
			t.Skip("ESSP_TEST_DB_HOST set but ESSP_TEST_DB_NAME missing: point it at a pre-migrated test database")
		}
		cfg := &config.DatabaseConfig{
			Host:         host,
			Port:         atoiDefault(os.Getenv("ESSP_TEST_DB_PORT"), 5432),
			User:         os.Getenv("ESSP_TEST_DB_USER"),
			Password:     os.Getenv("ESSP_TEST_DB_PASSWORD"),
			Name:         dbName,
			SSLMode:      "disable",
			MaxOpenConns: 2,
			MaxIdleConns: 1,
		}
		db, err := database.NewPool(ctx, cfg, log)
		require.NoError(t, err)

		// Clear rows from previous runs. The schema itself comes from goose
		// migrations run once against the test database. CASCADE is needed
		// because other tables reference transactions.
		_, err = db.Exec(ctx, "TRUNCATE payment_transactions, transaction_events, transactions CASCADE")
		require.NoError(t, err)

		cleanup := func() {
			_, _ = db.Exec(ctx, "TRUNCATE payment_transactions, transaction_events, transactions CASCADE")
			db.Close()
		}
		return db, cleanup
	}

	// Start PostgreSQL container
	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("essp_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second)),
	)
	require.NoError(t, err)

	// Connect to database
	dbCfg := &config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		Name:     "essp_test",
		User:     "test",
		Password: "test",
	}

	db, err := database.NewPool(ctx, dbCfg, log)
	require.NoError(t, err)

	createTestTables(t, ctx, db)

	cleanup := func() {
		db.Close()
		pgContainer.Terminate(ctx)
	}

	return db, cleanup
}

func atoiDefault(s string, fallback int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return fallback
}

// seedScope creates the tenant, environment, module, provider and provider
// config rows a transaction requires. The real schema has foreign keys, so the
// test cannot invent bare UUIDs the way the old hand-written tables allowed.
func seedScope(t *testing.T, ctx context.Context, db *database.Pool) (tenantID, envID, moduleID, providerID, configID uuid.UUID) {
	tenantID = uuid.New()
	envID = uuid.New()
	moduleID = uuid.New()
	providerID = uuid.New()
	configID = uuid.New()

	// One statement per call: pgx prepares parameterized queries, and a
	// prepared statement cannot hold several commands.
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenants (id, name, slug, status) VALUES ($1, $2, $3, 'active')`,
			[]any{tenantID, "test tenant", "test-tenant-" + tenantID.String()[:8]}},
		{`INSERT INTO environments (id, tenant_id, name, slug, status, execution_mode)
			VALUES ($1, $2, 'testing', $3, 'active', 'simulation')`,
			[]any{envID, tenantID, "test-" + envID.String()[:8]}},
		{`INSERT INTO modules (id, code, name, status) VALUES ($1, $2, 'Payment', 'active')`,
			[]any{moduleID, "payment-" + moduleID.String()[:8]}},
		{`INSERT INTO providers (id, module_id, code, name, adapter_type, status)
			VALUES ($1, $2, $3, 'Mock Payment', 'mock', 'active')`,
			[]any{providerID, moduleID, "mock-payment-" + providerID.String()[:8]}},
		{`INSERT INTO provider_configurations (id, tenant_id, environment_id, provider_id, configuration, status)
			VALUES ($1, $2, $3, $4, '{}', 'active')`,
			[]any{configID, tenantID, envID, providerID}},
	}
	for _, s := range stmts {
		_, err := db.Exec(ctx, s.sql, s.args...)
		require.NoError(t, err)
	}
	return tenantID, envID, moduleID, providerID, configID
}

// createTestTables creates the payment tables for the testcontainers path.
// Columns mirror migrations/00001_initial_platform.sql; the external path
// uses the real migrations instead, so this copy only exists for Docker runs.
func createTestTables(t *testing.T, ctx context.Context, db *database.Pool) {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS transactions (
			id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id               UUID NOT NULL,
			environment_id          UUID NOT NULL,
			module_id               UUID NOT NULL,
			provider_id             UUID NOT NULL,
			provider_config_id      UUID NOT NULL,
			transaction_reference   VARCHAR(255) NOT NULL,
			provider_reference      VARCHAR(255),
			status                  VARCHAR(50) NOT NULL DEFAULT 'created',
			amount_minor            BIGINT,
			currency                CHAR(3),
			metadata                JSONB NOT NULL DEFAULT '{}',
			created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (tenant_id, transaction_reference)
		);

		CREATE TABLE IF NOT EXISTS payment_transactions (
			transaction_id            UUID PRIMARY KEY REFERENCES transactions(id) ON DELETE CASCADE,
			authorization_reference   VARCHAR(255),
			captured_amount_minor     BIGINT NOT NULL DEFAULT 0,
			refunded_amount_minor     BIGINT NOT NULL DEFAULT 0,
			payment_method_type       VARCHAR(50),
			payment_details           JSONB NOT NULL DEFAULT '{}',
			created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS transaction_events (
			id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			tenant_id           UUID NOT NULL,
			environment_id      UUID NOT NULL,
			transaction_id      UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
			event_type          VARCHAR(100) NOT NULL,
			previous_status     VARCHAR(50),
			new_status          VARCHAR(50),
			payload             JSONB NOT NULL DEFAULT '{}',
			occurred_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	require.NoError(t, err)
}

func TestPaymentIntegration_CreateAndCapture(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	log := logger.New(&config.LoggingConfig{Level: "error"})
	scenarioEngine := scenario.NewEngine(nil)
	service := payment.NewService(db, log, scenarioEngine)

	// Setup test data
	tenantID, envID, moduleID, providerID, configID := seedScope(t, ctx, db)

	// Create transaction
	req := payment.CreateTransactionRequest{
		ReferenceID:   "order_" + uuid.New().String(),
		AmountMinor:   100000,
		Currency:      "JPY",
		PaymentMethod: payment.PaymentMethodCreditCard,
	}

	tx, err := service.CreateTransaction(ctx, tenantID, envID, moduleID, providerID, configID, req)
	require.NoError(t, err)
	assert.NotEmpty(t, tx.TransactionID)
	assert.Equal(t, payment.StatusAuthorized, tx.Status)
	assert.Equal(t, int64(100000), tx.AmountMinor)

	// Verify idempotency
	tx2, err := service.CreateTransaction(ctx, tenantID, envID, moduleID, providerID, configID, req)
	require.NoError(t, err)
	assert.Equal(t, tx.TransactionID, tx2.TransactionID, "should return same transaction")

	// Capture transaction - service expects uuid.UUID and int64
	txID, _ := uuid.Parse(tx.TransactionID)
	captured, err := service.CaptureTransaction(ctx, tenantID, txID, 100000)
	require.NoError(t, err)
	assert.Equal(t, payment.StatusCaptured, captured.Status)
	assert.Equal(t, int64(100000), captured.CapturedAmount)
}

func TestPaymentIntegration_PartialRefund(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	log := logger.New(&config.LoggingConfig{Level: "error"})
	scenarioEngine := scenario.NewEngine(nil)
	service := payment.NewService(db, log, scenarioEngine)

	// Setup test data
	tenantID, envID, moduleID, providerID, configID := seedScope(t, ctx, db)

	// Create and capture transaction
	req := payment.CreateTransactionRequest{
		ReferenceID:   "order_" + uuid.New().String(),
		AmountMinor:   100000,
		Currency:      "JPY",
		PaymentMethod: payment.PaymentMethodCreditCard,
	}

	tx, err := service.CreateTransaction(ctx, tenantID, envID, moduleID, providerID, configID, req)
	require.NoError(t, err)

	txID, _ := uuid.Parse(tx.TransactionID)
	_, err = service.CaptureTransaction(ctx, tenantID, txID, 100000)
	require.NoError(t, err)

	// Partial refund - service expects (ctx, tenantID, id, amountMinor, reason)
	refund, err := service.RefundTransaction(ctx, tenantID, txID, 30000, "partial refund")
	require.NoError(t, err)
	assert.Equal(t, int64(30000), refund.RefundedAmount)

	// Check transaction status
	updated, err := service.GetTransaction(ctx, tenantID, txID)
	require.NoError(t, err)
	assert.Equal(t, int64(30000), updated.RefundedAmount)
	assert.Equal(t, payment.StatusCaptured, updated.Status) // still captured, not fully refunded
}

func TestPaymentIntegration_StateMachine(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	log := logger.New(&config.LoggingConfig{Level: "error"})
	scenarioEngine := scenario.NewEngine(nil)
	service := payment.NewService(db, log, scenarioEngine)

	tenantID, envID, moduleID, providerID, configID := seedScope(t, ctx, db)

	// Create transaction (authorized)
	req := payment.CreateTransactionRequest{
		ReferenceID:   "order_" + uuid.New().String(),
		AmountMinor:   100000,
		Currency:      "JPY",
		PaymentMethod: payment.PaymentMethodCreditCard,
	}

	tx, err := service.CreateTransaction(ctx, tenantID, envID, moduleID, providerID, configID, req)
	require.NoError(t, err)

	txID, _ := uuid.Parse(tx.TransactionID)

	// Try to refund before capture (should fail)
	_, err = service.RefundTransaction(ctx, tenantID, txID, 10000, "refund before capture")
	assert.Error(t, err, "cannot refund before capture")

	// Void instead
	voided, err := service.VoidTransaction(ctx, tenantID, txID)
	require.NoError(t, err)
	assert.Equal(t, payment.StatusVoided, voided.Status)

	// Try to capture after void (should fail)
	_, err = service.CaptureTransaction(ctx, tenantID, txID, 100000)
	assert.Error(t, err, "cannot capture after void")
}

// ponytail: basic integration tests with real DB. Add concurrent transactions, timeout scenarios, DB failure handling when needed.