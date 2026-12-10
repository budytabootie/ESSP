package payment

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/google/uuid"
)

// Repository handles payment transaction persistence
type Repository struct {
	db *database.Pool
}

// NewRepository creates a new payment repository
func NewRepository(db *database.Pool) *Repository {
	return &Repository{db: db}
}

// Create inserts a new payment transaction
func (r *Repository) Create(ctx context.Context, tx *Transaction) error {
	paymentDetails, _ := json.Marshal(tx.PaymentDetails)
	metadata, _ := json.Marshal(tx.Metadata)

	_, err := r.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, provider_config_id, transaction_reference, provider_reference, status, amount_minor, currency, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, tx.ID, tx.TenantID, tx.EnvironmentID, tx.ModuleID, tx.ProviderID, tx.ProviderConfigID, tx.ReferenceID, "", tx.Status, tx.AmountMinor, tx.Currency, metadata, tx.CreatedAt, tx.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}

	_, err = r.db.Exec(ctx, `
		INSERT INTO payment_transactions (transaction_id, authorization_reference, captured_amount_minor, refunded_amount_minor, payment_method_type, payment_details, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, tx.ID, tx.AuthorizationRef, tx.CapturedAmountMinor, tx.RefundedAmountMinor, tx.PaymentMethod, paymentDetails, tx.CreatedAt, tx.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create payment transaction: %w", err)
	}

	return nil
}

// GetByID retrieves a transaction by ID
func (r *Repository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*Transaction, error) {
	var tx Transaction
	var paymentDetailsJSON, metadataJSON []byte
	var moduleID, providerID, providerConfigID uuid.UUID
	var providerRef sql.NullString

	err := r.db.QueryRow(ctx, `
		SELECT t.id, t.tenant_id, t.environment_id, t.module_id, t.provider_id, t.provider_config_id,
		       t.transaction_reference, t.provider_reference, t.status, t.amount_minor, t.currency, t.metadata,
		       t.created_at, t.updated_at,
		       pt.authorization_reference, pt.captured_amount_minor, pt.refunded_amount_minor,
		       pt.payment_method_type, pt.payment_details, pt.created_at, pt.updated_at
		FROM transactions t
		LEFT JOIN payment_transactions pt ON pt.transaction_id = t.id
		WHERE t.id = $1 AND t.tenant_id = $2
	`, id, tenantID).Scan(
		&tx.ID, &tx.TenantID, &tx.EnvironmentID, &moduleID, &providerID, &providerConfigID,
		&tx.ReferenceID, &providerRef, &tx.Status, &tx.AmountMinor, &tx.Currency, &metadataJSON,
		&tx.CreatedAt, &tx.UpdatedAt,
		&tx.AuthorizationRef, &tx.CapturedAmountMinor, &tx.RefundedAmountMinor,
		&tx.PaymentMethod, &paymentDetailsJSON, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTransactionNotFound
		}
		return nil, fmt.Errorf("get transaction: %w", err)
	}

	if providerRef.Valid {
		tx.ProviderRef = providerRef.String
	}

	if err := json.Unmarshal(paymentDetailsJSON, &tx.PaymentDetails); err != nil {
		tx.PaymentDetails = map[string]string{}
	}
	if err := json.Unmarshal(metadataJSON, &tx.Metadata); err != nil {
		tx.Metadata = map[string]string{}
	}

	tx.ProviderID = providerID
	tx.ProviderConfigID = providerConfigID

	return &tx, nil
}

// GetByReference retrieves a transaction by reference ID
func (r *Repository) GetByReference(ctx context.Context, tenantID uuid.UUID, referenceID string) (*Transaction, error) {
	var tx Transaction
	var paymentDetailsJSON, metadataJSON []byte
	var moduleID, providerID, providerConfigID uuid.UUID
	var providerRef sql.NullString

	err := r.db.QueryRow(ctx, `
		SELECT t.id, t.tenant_id, t.environment_id, t.module_id, t.provider_id, t.provider_config_id,
		       t.transaction_reference, t.provider_reference, t.status, t.amount_minor, t.currency, t.metadata,
		       t.created_at, t.updated_at,
		       pt.authorization_reference, pt.captured_amount_minor, pt.refunded_amount_minor,
		       pt.payment_method_type, pt.payment_details, pt.created_at, pt.updated_at
		FROM transactions t
		LEFT JOIN payment_transactions pt ON pt.transaction_id = t.id
		WHERE t.transaction_reference = $1 AND t.tenant_id = $2
	`, referenceID, tenantID).Scan(
		&tx.ID, &tx.TenantID, &tx.EnvironmentID, &moduleID, &providerID, &providerConfigID,
		&tx.ReferenceID, &providerRef, &tx.Status, &tx.AmountMinor, &tx.Currency, &metadataJSON,
		&tx.CreatedAt, &tx.UpdatedAt,
		&tx.AuthorizationRef, &tx.CapturedAmountMinor, &tx.RefundedAmountMinor,
		&tx.PaymentMethod, &paymentDetailsJSON, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTransactionNotFound
		}
		return nil, fmt.Errorf("get transaction by reference: %w", err)
	}

	if providerRef.Valid {
		tx.ProviderRef = providerRef.String
	}

	if err := json.Unmarshal(paymentDetailsJSON, &tx.PaymentDetails); err != nil {
		tx.PaymentDetails = map[string]string{}
	}
	if err := json.Unmarshal(metadataJSON, &tx.Metadata); err != nil {
		tx.Metadata = map[string]string{}
	}

	tx.ProviderID = providerID
	tx.ProviderConfigID = providerConfigID

	return &tx, nil
}

// UpdateStatus updates transaction status
func (r *Repository) UpdateStatus(ctx context.Context, id uuid.UUID, status TransactionStatus, authorizationRef string, capturedAmount, refundedAmount int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE transactions SET status = $1, provider_reference = $2, updated_at = NOW() WHERE id = $3
	`, status, authorizationRef, id)
	if err != nil {
		return fmt.Errorf("update transaction status: %w", err)
	}

	_, err = r.db.Exec(ctx, `
		UPDATE payment_transactions
		SET authorization_reference = $1, captured_amount_minor = $2, refunded_amount_minor = $3, updated_at = NOW()
		WHERE transaction_id = $4
	`, authorizationRef, capturedAmount, refundedAmount, id)
	if err != nil {
		return fmt.Errorf("update payment transaction: %w", err)
	}

	return nil
}

// RecordEvent records a transaction event
func (r *Repository) RecordEvent(ctx context.Context, tenantID, transactionID uuid.UUID, eventType string, prevStatus, newStatus TransactionStatus, payload map[string]interface{}) error {
	payloadJSON, _ := json.Marshal(payload)
	_, err := r.db.Exec(ctx, `
		INSERT INTO transaction_events (id, tenant_id, environment_id, transaction_id, event_type, previous_status, new_status, payload, occurred_at, created_at)
		VALUES ($1, $2, (SELECT environment_id FROM transactions WHERE id = $3), $3, $4, $5, $6, $7, NOW(), NOW())
	`, uuid.New(), tenantID, transactionID, eventType, prevStatus, newStatus, payloadJSON)
	if err != nil {
		return fmt.Errorf("record event: %w", err)
	}
	return nil
}

// ErrTransactionNotFound is returned when transaction is not found
var ErrTransactionNotFound = errors.New("transaction not found")