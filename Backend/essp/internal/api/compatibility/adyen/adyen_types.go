package adyen

import (
	"time"

	"github.com/google/uuid"
)

// AdyenPaymentRequest represents Adyen's /payments request
// https://docs.adyen.com/api-explorer/#/PaymentSetupAndVerificationApi/post/payments
type AdyenPaymentRequest struct {
	Amount                  AdyenAmount              `json:"amount"`
	Reference               string                   `json:"reference"`
	PaymentMethod           AdyenPaymentMethod       `json:"paymentMethod"`
	ReturnURL               string                   `json:"returnUrl,omitempty"`
	MerchantAccount         string                   `json:"merchantAccount"`
	CountryCode             string                   `json:"countryCode,omitempty"`
	ShopperLocale           string                   `json:"shopperLocale,omitempty"`
	ShopperReference        string                   `json:"shopperReference,omitempty"`
	ShopperEmail            string                   `json:"shopperEmail,omitempty"`
	ShopperIP               string                   `json:"shopperIP,omitempty"`
	Channel                 string                   `json:"channel,omitempty"` // Web, iOS, Android
	Origin                  string                   `json:"origin,omitempty"`
	BrowserInfo             *AdyenBrowserInfo        `json:"browserInfo,omitempty"`
	DeviceFingerprint       string                   `json:"deviceFingerprint,omitempty"`
	RecurringProcessingModel string                  `json:"recurringProcessingModel,omitempty"` // CardOnFile, Subscription, UnscheduledCardOnFile
	EnableRecurring         bool                     `json:"enableRecurring,omitempty"`
	StorePaymentMethod      bool                     `json:"storePaymentMethod,omitempty"`
	RecurringContract       string                   `json:"recurringContract,omitempty"` // RECURRING, ONECLICK
	AdditionalData          map[string]string        `json:"additionalData,omitempty"`
	LineItems               []AdyenLineItem          `json:"lineItems,omitempty"`
	BillingAddress          *AdyenAddress            `json:"billingAddress,omitempty"`
	DeliveryAddress         *AdyenAddress            `json:"deliveryAddress,omitempty"`
	ShopperName             *AdyenShopperName        `json:"shopperName,omitempty"`
	TelephoneNumber         string                   `json:"telephoneNumber,omitempty"`
	SocialSecurityNumber    string                   `json:"socialSecurityNumber,omitempty"`
	DateOfBirth             string                   `json:"dateOfBirth,omitempty"` // YYYY-MM-DD
	EntityType              string                   `json:"entityType,omitempty"` // NaturalPerson, Company
	SplitCardFundingSources bool                     `json:"splitCardFundingSources,omitempty"`
	RiskData                *AdyenRiskData           `json:"riskData,omitempty"`
	MerchantOrderReference  string                   `json:"merchantOrderReference,omitempty"`
}

type AdyenAmount struct {
	Value    int64  `json:"value"`    // Minor units
	Currency string `json:"currency"` // ISO 4217
}

type AdyenPaymentMethod struct {
	Type       string                 `json:"type"`                 // scheme, ideal, sepa, paypal, etc.
	Brand      string                 `json:"brand,omitempty"`      // visa, mc, amex
	Number     string                 `json:"number,omitempty"`     // Card number
	ExpiryMonth string                `json:"expiryMonth,omitempty"` // MM
	ExpiryYear  string                 `json:"expiryYear,omitempty"`  // YYYY
	HolderName string                 `json:"holderName,omitempty"`
	CVC        string                 `json:"cvc,omitempty"`
	StoredPaymentMethodID string     `json:"storedPaymentMethodId,omitempty"`
	IssuingCountry string             `json:"issuingCountry,omitempty"`
	// For local payment methods
	IssuerID   string                 `json:"issuerId,omitempty"`
	BankAccountNumber string          `json:"bankAccountNumber,omitempty"`
	BankLocationID   string           `json:"bankLocationId,omitempty"`
	BankName   string                 `json:"bankName,omitempty"`
	BIC        string                 `json:"bic,omitempty"`
	IBAN       string                 `json:"iban,omitempty"`
	OwnerName  string                 `json:"ownerName,omitempty"`
	Email      string                 `json:"email,omitempty"`
	CountryCode string                `json:"countryCode,omitempty"`
	DateOfBirth string                `json:"dateOfBirth,omitempty"`
	Gender     string                 `json:"gender,omitempty"`
	Nationality string                `json:"nationality,omitempty"`
	TelephoneNumber string            `json:"telephoneNumber,omitempty"`
	ShopperName *AdyenShopperName     `json:"shopperName,omitempty"`
	BillingAddress *AdyenAddress      `json:"billingAddress,omitempty"`
	// Additional fields for various payment methods
	EncodedData string                `json:"encodedData,omitempty"`
	PublicKeyHash string              `json:"publicKeyHash,omitempty"`
}

type AdyenBrowserInfo struct {
	UserAgent       string `json:"userAgent"`
	AcceptHeader    string `json:"acceptHeader"`
	Language        string `json:"language"`
	ColorDepth      int    `json:"colorDepth"`
	ScreenHeight    int    `json:"screenHeight"`
	ScreenWidth     int    `json:"screenWidth"`
	TimeZoneOffset  int    `json:"timeZoneOffset"`
	JavaEnabled     bool   `json:"javaEnabled"`
}

type AdyenLineItem struct {
	ID              string `json:"id"`
	Description     string `json:"description"`
	AmountIncludingTax int64  `json:"amountIncludingTax"`
	Quantity        int    `json:"quantity"`
	TaxAmount       int64  `json:"taxAmount"`
	TaxPercentage   int64  `json:"taxPercentage"`
	TaxCategory     string `json:"taxCategory"` // High, Low, Zero, None
}

type AdyenAddress struct {
	City         string `json:"city"`
	Country      string `json:"country"`
	HouseNumberOrName string `json:"houseNumberOrName"`
	PostalCode   string `json:"postalCode"`
	StateOrProvince string `json:"stateOrProvince"`
	Street       string `json:"street"`
}

type AdyenShopperName struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Gender    string `json:"gender,omitempty"`
}

type AdyenRiskData struct {
	ClientData string `json:"clientData"`
}

// AdyenPaymentResponse represents Adyen's /payments response
type AdyenPaymentResponse struct {
	PSPReference     string                  `json:"pspReference"`
	ResultCode       string                  `json:"resultCode"` // Authorised, Refused, Cancelled, Pending, Received, RedirectShopper, IdentifyShopper, ChallengeShopper
	AuthCode         string                  `json:"authCode,omitempty"`
	RefusalReason    string                  `json:"refusalReason,omitempty"`
	AdditionalData   map[string]string       `json:"additionalData,omitempty"`
	Action           *AdyenAction            `json:"action,omitempty"`
	Order            *AdyenOrder             `json:"order,omitempty"`
	PaymentMethod    *AdyenPaymentMethod     `json:"paymentMethod,omitempty"`
	MerchantReference string                 `json:"merchantReference,omitempty"`
}

type AdyenAction struct {
	Type            string             `json:"type"` // redirect, threeDS2, threeDS2Fingerprint, sdk, qrCode, webhook
	Method          string             `json:"method,omitempty"` // GET, POST
	URL             string             `json:"url,omitempty"`
	PaymentData     string             `json:"paymentData,omitempty"`
	PaymentMethodType string           `json:"paymentMethodType,omitempty"`
	Token           string             `json:"token,omitempty"`
	Data            map[string]string  `json:"data,omitempty"`
}

type AdyenOrder struct {
	PSPReference string `json:"pspReference"`
	ExpiresAt    string `json:"expiresAt"`
	Amount       AdyenAmount `json:"amount"`
	RemainingAmount AdyenAmount `json:"remainingAmount"`
}

// AdyenCaptureRequest represents Adyen's /payments/{id}/captures request
type AdyenCaptureRequest struct {
	Amount         *AdyenAmount `json:"amount,omitempty"` // Optional, partial capture
	Reference      string       `json:"reference,omitempty"`
	MerchantAccount string      `json:"merchantAccount"`
}

// AdyenCancelRequest represents Adyen's /payments/{id}/cancels request
type AdyenCancelRequest struct {
	MerchantAccount string `json:"merchantAccount"`
	Reference       string `json:"reference,omitempty"`
}

// AdyenRefundRequest represents Adyen's /payments/{id}/refunds request
type AdyenRefundRequest struct {
	Amount         *AdyenAmount `json:"amount,omitempty"` // Optional, partial refund
	Reference      string       `json:"reference,omitempty"`
	Reason         string       `json:"reason,omitempty"`
	MerchantAccount string      `json:"merchantAccount"`
}

// AdyenRefundResponse represents Adyen's refund response
type AdyenRefundResponse struct {
	PSPReference     string            `json:"pspReference"`
	ResultCode       string            `json:"resultCode"` // Received, Refunded, Refused
	RefusalReason    string            `json:"refusalReason,omitempty"`
	AdditionalData   map[string]string `json:"additionalData,omitempty"`
}

// AdyenErrorResponse represents Adyen's error response format
type AdyenErrorResponse struct {
	ErrorCode    string `json:"errorCode"`
	Message      string `json:"message"`
	ErrorType    string `json:"errorType"` // validation, security, system, etc.
	PSPReference string `json:"pspReference,omitempty"`
}

// AdyenNotificationRequest represents Adyen's webhook notification
type AdyenNotificationRequest struct {
	Live                  string                    `json:"live"`
	NotificationItems     []AdyenNotificationItem   `json:"notificationItems"`
}

type AdyenNotificationItem struct {
	NotificationRequestItem AdyenNotificationRequestItem `json:"NotificationRequestItem"`
}

type AdyenNotificationRequestItem struct {
	Amount              AdyenAmount `json:"amount"`
	EventCode           string      `json:"eventCode"` // AUTHORISATION, CANCELLATION, REFUND, etc.
	EventDate           time.Time   `json:"eventDate"`
	MerchantAccountCode string      `json:"merchantAccountCode"`
	MerchantReference   string      `json:"merchantReference"`
	OriginalReference   string      `json:"originalReference"`
	PaymentMethod       string      `json:"paymentMethod"`
	PSPReference        string      `json:"pspReference"`
	Reason              string      `json:"reason,omitempty"`
	Success             string      `json:"success"` // true, false
}

// Helper to generate Adyen-style IDs
func GenerateAdyenPSPReference() string {
	return "ADYEN_" + uuid.New().String()[:28]
}

func GenerateAdyenMerchantReference() string {
	return "MERCH_" + uuid.New().String()[:24]
}