package payment_test

import (
	"context"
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

func setupTestDB(t *testing.T) (*database.Pool, func()) {
	ctx := context.Background()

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

	// Get connection string (used by container but we connect via config)
	_, err = pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	// Connect to database
	dbCfg := &config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		Name:     "essp_test",
		User:     "test",
		Password: "test",
	}

	log := logger.New(&config.LoggingConfig{Level: "error"})
	db, err := database.NewPool(ctx, dbCfg, log)
	require.NoError(t, err)

	// Run migrations (simplified for test)
	_, err = db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS transactions (
			id UUID PRIMARY KEY,
			tenant_id UUID NOT NULL,
			environment_id UUID NOT NULL,
			module_id UUID NOT NULL,
			provider_id UUID NOT NULL,
			provider_config_id UUID NOT NULL,
			transaction_reference TEXT NOT NULL,
			provider_reference TEXT,
			status TEXT NOT NULL,
			amount_minor BIGINT NOT NULL,
			currency TEXT NOT NULL,
			payment_method TEXT,
			authorization_reference TEXT,
			captured_amount_minor BIGINT DEFAULT 0,
			refunded_amount_minor BIGINT DEFAULT 0,
			payment_details JSONB,
			metadata JSONB,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL,
			UNIQUE(tenant_id, transaction_reference)
		);

		CREATE TABLE IF NOT EXISTS transaction_events (
			id UUID PRIMARY KEY,
			tenant_id UUID NOT NULL,
			transaction_id UUID NOT NULL,
			event_type TEXT NOT NULL,
			old_status TEXT,
			new_status TEXT NOT NULL,
			payload JSONB,
			occurred_at TIMESTAMP NOT NULL
		);
	`)
	require.NoError(t, err)

	cleanup := func() {
		db.Close()
		pgContainer.Terminate(ctx)
	}

	return db, cleanup
}

func TestPaymentIntegration_CreateAndCapture(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	log := logger.New(nil)
	scenarioEngine := scenario.NewEngine(nil)
	service := payment.NewService(db, log, scenarioEngine)

	// Setup test data
	tenantID := uuid.New()
	envID := uuid.New()
	moduleID := uuid.New()
	providerID := uuid.New()
	configID := uuid.New()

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
	log := logger.New(nil)
	scenarioEngine := scenario.NewEngine(nil)
	service := payment.NewService(db, log, scenarioEngine)

	// Setup test data
	tenantID := uuid.New()
	envID := uuid.New()
	moduleID := uuid.New()
	providerID := uuid.New()
	configID := uuid.New()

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
	log := logger.New(nil)
	scenarioEngine := scenario.NewEngine(nil)
	service := payment.NewService(db, log, scenarioEngine)

	tenantID := uuid.New()
	envID := uuid.New()
	moduleID := uuid.New()
	providerID := uuid.New()
	configID := uuid.New()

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