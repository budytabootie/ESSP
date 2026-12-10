package payment

import (
	"time"

	"github.com/google/uuid"
)

// TransactionStatus represents payment transaction states
type TransactionStatus string

const (
	StatusCreated     TransactionStatus = "created"
	StatusAuthorized  TransactionStatus = "authorized"
	StatusCaptured    TransactionStatus = "captured"
	StatusVoided      TransactionStatus = "voided"
	StatusRefunded    TransactionStatus = "refunded"
	StatusFailed      TransactionStatus = "failed"
	StatusPending     TransactionStatus = "pending"
)

// PaymentMethodType represents payment method types
type PaymentMethodType string

const (
	PaymentMethodCreditCard PaymentMethodType = "credit_card"
	PaymentMethodDebitCard  PaymentMethodType = "debit_card"
	PaymentMethodBankTransfer PaymentMethodType = "bank_transfer"
	PaymentMethodWallet     PaymentMethodType = "wallet"
)

// CreateTransactionRequest represents the request to create a payment transaction
type CreateTransactionRequest struct {
	ReferenceID     string            `json:"reference_id"`
	AmountMinor     int64             `json:"amount"`
	Currency        string            `json:"currency"`
	PaymentMethod   PaymentMethodType `json:"payment_method"`
	PaymentDetails  map[string]string `json:"payment_details,omitempty"`
	ReturnURL       string            `json:"return_url,omitempty"`
	Description     string            `json:"description,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

// TransactionResponse represents the payment transaction response
type TransactionResponse struct {
	TransactionID     string            `json:"transaction_id"`
	ReferenceID       string            `json:"reference_id"`
	Status            TransactionStatus `json:"status"`
	AmountMinor       int64             `json:"amount"`
	Currency          string            `json:"currency"`
	PaymentMethod     PaymentMethodType `json:"payment_method"`
	AuthorizationRef  string            `json:"authorization_reference,omitempty"`
	CapturedAmount    int64             `json:"captured_amount,omitempty"`
	RefundedAmount    int64             `json:"refunded_amount,omitempty"`
	Environment       string            `json:"environment"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	Metadata          map[string]string `json:"metadata,omitempty"`
}

// CaptureRequest represents a capture request
type CaptureRequest struct {
	AmountMinor int64 `json:"amount,omitempty"` // partial capture
}

// RefundRequest represents a refund request
type RefundRequest struct {
	AmountMinor int64  `json:"amount,omitempty"` // partial refund
	Reason      string `json:"reason,omitempty"`
}

// RefundResponse represents a refund response
type RefundResponse struct {
	RefundID       string `json:"refund_id"`
	TransactionID  string `json:"transaction_id"`
	AmountMinor    int64  `json:"amount"`
	Status         string `json:"status"`
	ProcessedAt    time.Time `json:"processed_at"`
}

// Transaction represents a payment transaction in the system
type Transaction struct {
	ID                 uuid.UUID
	TenantID           uuid.UUID
	EnvironmentID      uuid.UUID
	ModuleID           uuid.UUID
	ProviderID         uuid.UUID
	ProviderConfigID   uuid.UUID
	ReferenceID        string
	ProviderRef        string
	Status             TransactionStatus
	AmountMinor        int64
	Currency           string
	PaymentMethod      PaymentMethodType
	AuthorizationRef   string
	CapturedAmountMinor int64
	RefundedAmountMinor int64
	PaymentDetails     map[string]string
	Metadata           map[string]string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// NewTransaction creates a new payment transaction
func NewTransaction(tenantID, environmentID, moduleID, providerID, providerConfigID uuid.UUID, req CreateTransactionRequest) *Transaction {
	return &Transaction{
		ID:                 uuid.New(),
		TenantID:           tenantID,
		EnvironmentID:      environmentID,
		ModuleID:           moduleID,
		ProviderID:         providerID,
		ProviderConfigID:   providerConfigID,
		ReferenceID:        req.ReferenceID,
		Status:             StatusCreated,
		AmountMinor:        req.AmountMinor,
		Currency:           req.Currency,
		PaymentMethod:      req.PaymentMethod,
		PaymentDetails:     req.PaymentDetails,
		Metadata:           req.Metadata,
		CreatedAt:          time.Now().UTC(),
		UpdatedAt:          time.Now().UTC(),
	}
}

// CanTransitionTo checks if status transition is valid
func (t *Transaction) CanTransitionTo(newStatus TransactionStatus) bool {
	validTransitions := map[TransactionStatus][]TransactionStatus{
		StatusCreated:    {StatusAuthorized, StatusFailed, StatusVoided},
		StatusAuthorized: {StatusCaptured, StatusVoided, StatusFailed},
		StatusCaptured:   {StatusRefunded, StatusFailed},
		StatusVoided:     {}, // terminal
		StatusRefunded:   {}, // terminal
		StatusFailed:     {}, // terminal
		StatusPending:    {StatusAuthorized, StatusFailed},
	}

	allowed, ok := validTransitions[t.Status]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == newStatus {
			return true
		}
	}
	return false
}

// TransitionTo performs status transition
func (t *Transaction) TransitionTo(newStatus TransactionStatus) error {
	if !t.CanTransitionTo(newStatus) {
		return ErrInvalidTransition
	}
	t.Status = newStatus
	t.UpdatedAt = time.Now().UTC()
	return nil
}

// ErrInvalidTransition is returned when status transition is invalid
var ErrInvalidTransition = &TransitionError{}

// TransitionError represents an invalid state transition error
type TransitionError struct{}

func (e *TransitionError) Error() string {
	return "invalid status transition"
}

// ModuleInfo represents module information
type ModuleInfo struct {
	ID          uuid.UUID
	Code        string
	Name        string
	Description string
}

// ProviderConfigInfo represents provider configuration info
type ProviderConfigInfo struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	EnvironmentID   uuid.UUID
	ProviderID      uuid.UUID
	ProviderCode    string
	ModuleID        uuid.UUID
	ModuleCode      string
	Configuration   map[string]interface{}
	SecretReference string
}