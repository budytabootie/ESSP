package stripe

import (
	"time"

	"github.com/google/uuid"
)

// StripePaymentIntentRequest represents Stripe's PaymentIntent create request
// https://stripe.com/docs/api/payment_intents/create
type StripePaymentIntentRequest struct {
	Amount                  int64                  `json:"amount"`
	Currency                string                 `json:"currency"`
	AutomaticPaymentMethods *StripeAutoPaymentMethods `json:"automatic_payment_methods,omitempty"`
	PaymentMethod           string                 `json:"payment_method,omitempty"`
	PaymentMethodTypes      []string               `json:"payment_method_types,omitempty"`
	Confirm                 bool                   `json:"confirm,omitempty"`
	ReturnURL               string                 `json:"return_url,omitempty"`
	Description             string                 `json:"description,omitempty"`
	Metadata                map[string]string      `json:"metadata,omitempty"`
	ReceiptEmail            string                 `json:"receipt_email,omitempty"`
	Shipping                *StripeShipping        `json:"shipping,omitempty"`
	StatementDescriptor     string                 `json:"statement_descriptor,omitempty"`
	StatementDescriptorSuffix string               `json:"statement_descriptor_suffix,omitempty"`
	TransferData            *StripeTransferData    `json:"transfer_data,omitempty"`
	ApplicationFeeAmount    int64                  `json:"application_fee_amount,omitempty"`
	OnBehalfOf              string                 `json:"on_behalf_of,omitempty"`
	Customer                string                 `json:"customer,omitempty"`
	SetupFutureUsage        string                 `json:"setup_future_usage,omitempty"`
	RadarOptions            *StripeRadarOptions    `json:"radar_options,omitempty"`
	PaymentMethodOptions    map[string]interface{} `json:"payment_method_options,omitempty"`
	PaymentMethodData       *StripePaymentMethodData `json:"payment_method_data,omitempty"`
	UseStripeSDK            bool                   `json:"use_stripe_sdk,omitempty"`
}

type StripeAutoPaymentMethods struct {
	Enabled bool `json:"enabled"`
}

type StripeShipping struct {
	Name    string              `json:"name"`
	Address StripeAddress       `json:"address"`
	Carrier string              `json:"carrier,omitempty"`
	TrackingNumber string       `json:"tracking_number,omitempty"`
}

type StripeAddress struct {
	City       string `json:"city"`
	Country    string `json:"country"`
	Line1      string `json:"line1"`
	Line2      string `json:"line2,omitempty"`
	PostalCode string `json:"postal_code"`
	State      string `json:"state"`
}

type StripeTransferData struct {
	Destination string `json:"destination"`
	Amount      int64  `json:"amount,omitempty"`
}

type StripeRadarOptions struct {
	SessionID string `json:"session_id,omitempty"`
}

type StripePaymentMethodData struct {
	Type       string                 `json:"type"`
	Card       *StripeCardData        `json:"card,omitempty"`
	BillingDetails *StripeBillingDetails `json:"billing_details,omitempty"`
}

type StripeCardData struct {
	Number         string `json:"number"`
	ExpMonth       int    `json:"exp_month"`
	ExpYear        int    `json:"exp_year"`
	CVC            string `json:"cvc"`
}

type StripeBillingDetails struct {
	Address *StripeAddress `json:"address,omitempty"`
	Email   string         `json:"email,omitempty"`
	Name    string         `json:"name,omitempty"`
	Phone   string         `json:"phone,omitempty"`
}

// StripePaymentIntentResponse represents Stripe's PaymentIntent response
// https://stripe.com/docs/api/payment_intents/object
type StripePaymentIntentResponse struct {
	ID                      string                     `json:"id"`
	Object                  string                     `json:"object"`
	Amount                  int64                      `json:"amount"`
	AmountCapturable        int64                      `json:"amount_capturable"`
	AmountReceived          int64                      `json:"amount_received"`
	Application             string                     `json:"application,omitempty"`
	ApplicationFeeAmount    int64                      `json:"application_fee_amount,omitempty"`
	CanceledAt              int64                      `json:"canceled_at,omitempty"`
	CancellationReason      string                     `json:"cancellation_reason,omitempty"`
	CaptureMethod           string                     `json:"capture_method"`
	ClientSecret            string                     `json:"client_secret"`
	ConfirmationMethod      string                     `json:"confirmation_method"`
	Created                 int64                      `json:"created"`
	Currency                string                     `json:"currency"`
	Customer                string                     `json:"customer,omitempty"`
	Description             string                     `json:"description,omitempty"`
	Invoice                 string                     `json:"invoice,omitempty"`
	LastPaymentError        *StripePaymentError        `json:"last_payment_error,omitempty"`
	Livemode                bool                       `json:"livemode"`
	Metadata                map[string]string          `json:"metadata"`
	NextAction              *StripeNextAction          `json:"next_action,omitempty"`
	OnBehalfOf              string                     `json:"on_behalf_of,omitempty"`
	PaymentMethod           string                     `json:"payment_method,omitempty"`
	PaymentMethodOptions    map[string]interface{}     `json:"payment_method_options"`
	PaymentMethodTypes      []string                   `json:"payment_method_types"`
	Processing              *StripeProcessing          `json:"processing,omitempty"`
	ReceiptEmail            string                     `json:"receipt_email,omitempty"`
	Review                  string                     `json:"review,omitempty"`
	SetupFutureUsage        string                     `json:"setup_future_usage,omitempty"`
	Shipping                *StripeShipping            `json:"shipping,omitempty"`
	Source                  string                     `json:"source,omitempty"`
	StatementDescriptor     string                     `json:"statement_descriptor,omitempty"`
	StatementDescriptorSuffix string                   `json:"statement_descriptor_suffix,omitempty"`
	Status                  string                     `json:"status"`
	TransferData            *StripeTransferData        `json:"transfer_data,omitempty"`
	TransferGroup           string                     `json:"transfer_group,omitempty"`
}

type StripePaymentError struct {
	Code               string `json:"code"`
	DeclineCode        string `json:"decline_code,omitempty"`
	DocURL             string `json:"doc_url,omitempty"`
	Message            string `json:"message,omitempty"`
	Param              string `json:"param,omitempty"`
	PaymentMethodType  string `json:"payment_method_type,omitempty"`
	PaymentMethod      *StripePaymentMethod `json:"payment_method,omitempty"`
	Type               string `json:"type"`
}

type StripePaymentMethod struct {
	ID       string `json:"id"`
	Object   string `json:"object"`
	BillingDetails StripeBillingDetails `json:"billing_details"`
	Card     *StripeCard `json:"card,omitempty"`
	Created  int64  `json:"created"`
	Customer string `json:"customer,omitempty"`
	Livemode bool   `json:"livemode"`
	Metadata map[string]string `json:"metadata"`
	Type     string `json:"type"`
}

type StripeCard struct {
	Brand                 string `json:"brand"`
	Checks                StripeCardChecks `json:"checks"`
	Country               string `json:"country"`
	ExpMonth              int    `json:"exp_month"`
	ExpYear               int    `json:"exp_year"`
	Fingerprint           string `json:"fingerprint"`
	Funding               string `json:"funding"`
	GeneratedFrom         string `json:"generated_from,omitempty"`
	Last4                 string `json:"last4"`
	Networks              StripeCardNetworks `json:"networks"`
	ThreeDSecureUsage     Stripe3DSecureUsage `json:"three_d_secure_usage"`
	Wallet                string `json:"wallet,omitempty"`
}

type StripeCardChecks struct {
	AddressLine1Check string `json:"address_line1_check"`
	AddressPostalCodeCheck string `json:"address_postal_code_check"`
	CVCCheck          string `json:"cvc_check"`
}

type StripeCardNetworks struct {
	Available []string `json:"available"`
	Preferred string   `json:"preferred"`
}

type Stripe3DSecureUsage struct {
	Supported bool `json:"supported"`
}

type StripeNextAction struct {
	Type                 string `json:"type"`
	RedirectToURL        *StripeRedirectToURL `json:"redirect_to_url,omitempty"`
	UseStripeSDK         *StripeUseStripeSDK `json:"use_stripe_sdk,omitempty"`
}

type StripeRedirectToURL struct {
	URL         string `json:"url"`
	ReturnURL   string `json:"return_url"`
}

type StripeUseStripeSDK struct {
	Type string `json:"type"`
}

type StripeProcessing struct {
	P2P *StripeP2P `json:"p2p,omitempty"`
}

type StripeP2P struct {
	ArrivalDate int64 `json:"arrival_date"`
}

// StripePaymentIntentCaptureRequest represents Stripe's capture request
// https://stripe.com/docs/api/payment_intents/capture
type StripePaymentIntentCaptureRequest struct {
	AmountToCapture int64 `json:"amount_to_capture,omitempty"`
	ApplicationFeeAmount int64 `json:"application_fee_amount,omitempty"`
	StatementDescriptor string `json:"statement_descriptor,omitempty"`
	StatementDescriptorSuffix string `json:"statement_descriptor_suffix,omitempty"`
	TransferData *StripeTransferData `json:"transfer_data,omitempty"`
}

// StripeRefundRequest represents Stripe's refund create request
// https://stripe.com/docs/api/refunds/create
type StripeRefundRequest struct {
	Amount int64 `json:"amount,omitempty"`
	Reason string `json:"reason,omitempty"` // duplicate, fraudulent, requested_by_customer
	Metadata map[string]string `json:"metadata,omitempty"`
	PaymentIntent string `json:"payment_intent,omitempty"`
	Charge string `json:"charge,omitempty"`
	RefundApplicationFee bool `json:"refund_application_fee,omitempty"`
	ReverseTransfer bool `json:"reverse_transfer,omitempty"`
}

// StripeRefundResponse represents Stripe's refund response
// https://stripe.com/docs/api/refunds/object
type StripeRefundResponse struct {
	ID              string `json:"id"`
	Object          string `json:"object"`
	Amount          int64  `json:"amount"`
	BalanceTransaction string `json:"balance_transaction,omitempty"`
	Charge          string `json:"charge"`
	Created         int64  `json:"created"`
	Currency        string `json:"currency"`
	Metadata        map[string]string `json:"metadata"`
	PaymentIntent   string `json:"payment_intent,omitempty"`
	Reason          string `json:"reason,omitempty"`
	ReceiptNumber   string `json:"receipt_number,omitempty"`
	Status          string `json:"status"`
	SourceTransferReversal string `json:"source_transfer_reversal,omitempty"`
	TransferReversal string `json:"transfer_reversal,omitempty"`
}

// StripeErrorResponse represents Stripe's error response format
type StripeErrorResponse struct {
	Error StripeErrorDetail `json:"error"`
}

type StripeErrorDetail struct {
	Type     string `json:"type"`     // api_error, card_error, idempotency_error, invalid_request_error
	Code     string `json:"code,omitempty"`
	Message  string `json:"message"`
	Param    string `json:"param,omitempty"`
	DeclineCode string `json:"decline_code,omitempty"`
	DocURL   string `json:"doc_url,omitempty"`
}

// Helper to generate Stripe-style IDs
func GenerateStripePaymentIntentID() string {
	return "pi_" + uuid.New().String()[:24]
}

func GenerateStripeRefundID() string {
	return "re_" + uuid.New().String()[:24]
}

func GenerateStripePaymentMethodID() string {
	return "pm_" + uuid.New().String()[:24]
}

func GenerateStripeClientSecret(paymentIntentID string) string {
	return paymentIntentID + "_secret_" + uuid.New().String()[:16]
}

func UnixNow() int64 {
	return time.Now().Unix()
}