package fault

import (
	"context"
	"errors"
	"math/rand"
	"net/http"
	"time"
)

// FaultConfig defines fault injection configuration
type FaultConfig struct {
	// Delay adds latency to response
	DelayMs int `json:"delay_ms,omitempty"`

	// Timeout simulates request timeout
	TimeoutMs int `json:"timeout_ms,omitempty"`

	// StatusCode forces specific HTTP status code
	StatusCode int `json:"status_code,omitempty"`

	// ErrorCode custom error code in response
	ErrorCode string `json:"error_code,omitempty"`

	// ErrorMessage custom error message
	ErrorMessage string `json:"error_message,omitempty"`

	// FailureRate probability of failure (0.0 to 1.0)
	FailureRate float64 `json:"failure_rate,omitempty"`

	// DuplicateResponse returns same response multiple times
	DuplicateResponse bool `json:"duplicate_response,omitempty"`

	// InvalidResponse returns malformed response
	InvalidResponse bool `json:"invalid_response,omitempty"`

	// ProviderUnavailable simulates provider being down
	ProviderUnavailable bool `json:"provider_unavailable,omitempty"`

	// WebhookFailure simulates webhook delivery failure
	WebhookFailure bool `json:"webhook_failure,omitempty"`

	// HTTP429 simulates rate limiting
	HTTP429 bool `json:"http_429,omitempty"`

	// HTTP500 simulates server error
	HTTP500 bool `json:"http_500,omitempty"`

	// JitterMs adds random jitter to delay (0-100% of DelayMs)
	JitterMs int `json:"jitter_ms,omitempty"`
}

// Injector applies fault injection based on config
type Injector struct {
	rand *rand.Rand
}

// NewInjector creates a new fault injector
func NewInjector() *Injector {
	return &Injector{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Apply applies fault injection before request processing
// Returns (shouldAbort, error, responseHeaders, delay)
func (i *Injector) Apply(ctx context.Context, config *FaultConfig) (bool, error, http.Header, time.Duration) {
	if config == nil {
		return false, nil, nil, 0
	}

	var delay time.Duration

	// Apply delay with jitter
	if config.DelayMs > 0 {
		delay = time.Duration(config.DelayMs) * time.Millisecond
		if config.JitterMs > 0 {
			jitter := time.Duration(i.rand.Intn(config.JitterMs)) * time.Millisecond
			delay += jitter
		}
	}

	// Check for provider unavailable
	if config.ProviderUnavailable {
		return true, errors.New("provider unavailable"), nil, delay
	}

	// Check for forced timeout
	if config.TimeoutMs > 0 {
		timeout := time.Duration(config.TimeoutMs) * time.Millisecond
		return true, context.DeadlineExceeded, nil, timeout
	}

	// Check for HTTP 429 (rate limit)
	if config.HTTP429 {
		h := http.Header{}
		h.Set("Retry-After", "60")
		return true, &FaultError{
			StatusCode: http.StatusTooManyRequests,
			Code:       "RATE_LIMITED",
			Message:    "Rate limit exceeded",
		}, h, delay
	}

	// Check for HTTP 500
	if config.HTTP500 {
		return true, &FaultError{
			StatusCode: http.StatusInternalServerError,
			Code:       "INTERNAL_ERROR",
			Message:    "Internal server error",
		}, nil, delay
	}

	// Check for random failure rate
	if config.FailureRate > 0 && i.rand.Float64() < config.FailureRate {
		status := http.StatusInternalServerError
		code := "RANDOM_FAILURE"
		message := "Random failure injected"

		if config.StatusCode != 0 {
			status = config.StatusCode
		}
		if config.ErrorCode != "" {
			code = config.ErrorCode
		}
		if config.ErrorMessage != "" {
			message = config.ErrorMessage
		}

		return true, &FaultError{
			StatusCode: status,
			Code:       code,
			Message:    message,
		}, nil, delay
	}

	// Check for forced status code
	if config.StatusCode != 0 {
		code := config.ErrorCode
		if code == "" {
			code = "FORCED_ERROR"
		}
		message := config.ErrorMessage
		if message == "" {
			message = http.StatusText(config.StatusCode)
		}

		return true, &FaultError{
			StatusCode: config.StatusCode,
			Code:       code,
			Message:    message,
		}, nil, delay
	}

	return false, nil, nil, delay
}

// ApplyWebhookFault applies fault injection for webhook delivery
func (i *Injector) ApplyWebhookFault(ctx context.Context, config *FaultConfig) (bool, error, time.Duration) {
	if config == nil || !config.WebhookFailure {
		return false, nil, 0
	}

	var delay time.Duration

	// Apply delay
	if config.DelayMs > 0 {
		delay = time.Duration(config.DelayMs) * time.Millisecond
	}

	// Check failure rate for webhooks
	if config.FailureRate > 0 && i.rand.Float64() < config.FailureRate {
		return true, errors.New("webhook delivery failed (injected)"), delay
	}

	return false, nil, delay
}

// FaultError represents an injected fault error with HTTP status
type FaultError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *FaultError) Error() string {
	return e.Message
}

// FaultErrorFromError extracts FaultError from error chain
func FaultErrorFromError(err error) *FaultError {
	var faultErr *FaultError
	if errors.As(err, &faultErr) {
		return faultErr
	}
	return nil
}

// MergeFaultConfigs merges multiple fault configs (later overrides earlier)
func MergeFaultConfigs(configs ...*FaultConfig) *FaultConfig {
	if len(configs) == 0 {
		return nil
	}

	result := &FaultConfig{}
	for _, c := range configs {
		if c == nil {
			continue
		}
		if c.DelayMs > 0 {
			result.DelayMs = c.DelayMs
		}
		if c.TimeoutMs > 0 {
			result.TimeoutMs = c.TimeoutMs
		}
		if c.StatusCode != 0 {
			result.StatusCode = c.StatusCode
		}
		if c.ErrorCode != "" {
			result.ErrorCode = c.ErrorCode
		}
		if c.ErrorMessage != "" {
			result.ErrorMessage = c.ErrorMessage
		}
		if c.FailureRate > 0 {
			result.FailureRate = c.FailureRate
		}
		if c.DuplicateResponse {
			result.DuplicateResponse = c.DuplicateResponse
		}
		if c.InvalidResponse {
			result.InvalidResponse = c.InvalidResponse
		}
		if c.ProviderUnavailable {
			result.ProviderUnavailable = c.ProviderUnavailable
		}
		if c.WebhookFailure {
			result.WebhookFailure = c.WebhookFailure
		}
		if c.HTTP429 {
			result.HTTP429 = c.HTTP429
		}
		if c.HTTP500 {
			result.HTTP500 = c.HTTP500
		}
		if c.JitterMs > 0 {
			result.JitterMs = c.JitterMs
		}
	}

	// If no fields were set, return nil
	if isEmptyFaultConfig(result) {
		return nil
	}
	return result
}

func isEmptyFaultConfig(c *FaultConfig) bool {
	return c.DelayMs == 0 &&
		c.TimeoutMs == 0 &&
		c.StatusCode == 0 &&
		c.ErrorCode == "" &&
		c.ErrorMessage == "" &&
		c.FailureRate == 0 &&
		!c.DuplicateResponse &&
		!c.InvalidResponse &&
		!c.ProviderUnavailable &&
		!c.WebhookFailure &&
		!c.HTTP429 &&
		!c.HTTP500 &&
		c.JitterMs == 0
}

// IsEmptyFaultConfig checks if a fault config is empty (exported)
func IsEmptyFaultConfig(c *FaultConfig) bool {
	return isEmptyFaultConfig(c)
}

// Predefined fault scenarios
var (
	// NetworkLatency500ms adds 500ms delay
	NetworkLatency500ms = &FaultConfig{DelayMs: 500}

	// NetworkLatency2s adds 2 second delay
	NetworkLatency2s = &FaultConfig{DelayMs: 2000}

	// ProviderTimeout simulates 30s timeout
	ProviderTimeout = &FaultConfig{TimeoutMs: 30000}

	// Random5PercentFailure 5% random failure rate
	Random5PercentFailure = &FaultConfig{FailureRate: 0.05}

	// Random10PercentFailure 10% random failure rate
	Random10PercentFailure = &FaultConfig{FailureRate: 0.10}

	// RateLimited simulates HTTP 429
	RateLimited = &FaultConfig{HTTP429: true}

	// ServerError simulates HTTP 500
	ServerError = &FaultConfig{HTTP500: true}

	// ProviderDown simulates provider unavailable
	ProviderDown = &FaultConfig{ProviderUnavailable: true}

	// WebhookDeliveryFailure simulates webhook failure
	WebhookDeliveryFailure = &FaultConfig{WebhookFailure: true, FailureRate: 0.2}

	// InvalidResponseFormat returns malformed response
	InvalidResponseFormat = &FaultConfig{InvalidResponse: true}

	// ChaosMode combines multiple faults for stress testing
	ChaosMode = &FaultConfig{
		DelayMs:          1000,
		JitterMs:         500,
		FailureRate:      0.15,
		HTTP429:          false,
		HTTP500:          false,
		ProviderUnavailable: false,
	}
)