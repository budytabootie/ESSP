package currency

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/essp/essp/internal/core/scenario"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Service handles currency operations
type Service struct {
	db             *database.Pool
	log            *logger.Logger
	scenarioEngine *scenario.Engine
}

// NewService creates a new currency service
func NewService(db *database.Pool, log *logger.Logger, scenarioEngine *scenario.Engine) *Service {
	return &Service{db: db, log: log, scenarioEngine: scenarioEngine}
}

// Convert converts currency from one to another
func (s *Service) Convert(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req ConvertRequest) (*ConvertResponse, error) {
	txRef := uuid.New().String()
	providerRef := "curr_" + uuid.New().String()[:8]

	// Select scenario for currency conversion
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "convert", map[string]interface{}{
		"from_currency": req.FromCurrency,
		"to_currency":   req.ToCurrency,
		"amount":        req.Amount,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	// Get exchange rate (priority: request rate > scenario rate > simulated rate > DB rate)
	var rate float64
	if req.Rate > 0 {
		rate = req.Rate
	} else if sc != nil && sc.ResolvedConfig != nil {
		if r, ok := sc.ResolvedConfig["rate"].(float64); ok && r > 0 {
			rate = r
		} else {
			rate = s.getSimulatedRate(ctx, tenantID, envID, req.FromCurrency, req.ToCurrency)
		}
	} else {
		rate = s.getSimulatedRate(ctx, tenantID, envID, req.FromCurrency, req.ToCurrency)
	}

	// Calculate converted amount using integer arithmetic with high precision
	// rate is expressed as to_currency units per 1 from_currency unit
	// e.g., USD->JPY rate 150 means 1 USD = 150 JPY
	// Scale rate by 1e10 to preserve precision for small rates (e.g., IDR→USD ~0.0000645)
	// Use overflow-safe multiplication with float64 fallback
	const rateScale = 1e10
	rateScaled := int64(rate * rateScale)

	var convertedAmount int64
	// Check for potential overflow: amount * rateScaled > MaxInt64
	if req.Amount > 0 && rateScaled > 0 && req.Amount > math.MaxInt64/rateScaled {
		// Fallback to float64 with rounding for very large amounts
		convertedAmount = int64(math.Round(float64(req.Amount) * rate))
	} else {
		convertedAmount = (req.Amount * rateScaled) / rateScale
	}

	// Apply conversion fee (configurable via scenario, default 0.5%)
	feeRate := 0.005 // default 0.5%
	if sc != nil && sc.ResolvedConfig != nil {
		if fr, ok := sc.ResolvedConfig["fee_rate"].(float64); ok && fr >= 0 {
			feeRate = fr
		}
	}
	// Use integer arithmetic with same scale as rate for consistency
	// feeRate is e.g. 0.005 for 0.5%, use 1e10 scale to preserve fractional bps
	feeRateScaled := int64(feeRate * rateScale)
	fee := (convertedAmount * feeRateScaled) / rateScale
	total := convertedAmount + fee

	resp := &ConvertResponse{
		ConversionID:     providerRef,
		FromCurrency:     req.FromCurrency,
		ToCurrency:       req.ToCurrency,
		OriginalAmount:   req.Amount,
		ConvertedAmount:  convertedAmount,
		Rate:             rate,
		Fee:              fee,
		Total:            total,
		ConvertedAt:      time.Now(),
	}

	// Execute scenario for additional effects (fault injection, status override, etc.)
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"from_currency": req.FromCurrency,
			"to_currency":   req.ToCurrency,
			"amount":        req.Amount,
			"rate":          rate,
		})
		if err != nil {
			s.log.Warn("scenario execution failed", "error", err)
		} else if execResult != nil {
			// Apply scenario execution results
			if status, ok := execResult["status"].(string); ok && status == "failed" {
				return nil, errors.New(execResult["error_message"].(string))
			}
		}
	}

	// Save transaction
	_, err = s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, txRef, providerRef, "completed", req, resp, time.Now(), time.Now())

	return resp, err
}

// GetRate returns the exchange rate between two currencies
func (s *Service) GetRate(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req RateRequest) (*RateResponse, error) {
	txRef := uuid.New().String()
	providerRef := "rate_" + uuid.New().String()[:8]

	// Select scenario for rate lookup
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "rate", map[string]interface{}{
		"from_currency": req.FromCurrency,
		"to_currency":   req.ToCurrency,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	// Get rate with source tracking
	rate, source := s.getRateWithSource(ctx, tenantID, envID, req.FromCurrency, req.ToCurrency, sc)

	date := req.Date
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	resp := &RateResponse{
		FromCurrency: req.FromCurrency,
		ToCurrency:   req.ToCurrency,
		Rate:         rate,
		Source:       source,
		AsOf:         date,
	}

	// Execute scenario for additional effects
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"from_currency": req.FromCurrency,
			"to_currency":   req.ToCurrency,
			"rate":          rate,
		})
		if err != nil {
			s.log.Warn("scenario execution failed", "error", err)
		} else if execResult != nil {
			if status, ok := execResult["status"].(string); ok && status == "failed" {
				return nil, errors.New(execResult["error_message"].(string))
			}
		}
	}

	// Save transaction
	_, err = s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, txRef, providerRef, "completed", req, resp, time.Now(), time.Now())

	return resp, err
}

// SimulateRate sets a simulated exchange rate for testing
func (s *Service) SimulateRate(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req SimulateRequest) (*SimulateResponse, error) {
	txRef := uuid.New().String()
	providerRef := "sim_" + uuid.New().String()[:8]

	expiresAt := time.Now().Add(time.Duration(req.Duration) * time.Second)
	if req.Duration == 0 {
		expiresAt = time.Now().Add(24 * time.Hour)
	}

	// Store simulation in database (upsert to handle existing simulation for same currency pair)
	_, err := s.db.Exec(ctx, `
		INSERT INTO currency_simulations (id, tenant_id, environment_id, from_currency, to_currency, rate, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (tenant_id, environment_id, from_currency, to_currency)
		DO UPDATE SET rate = EXCLUDED.rate, expires_at = EXCLUDED.expires_at, created_at = EXCLUDED.created_at
	`, uuid.New(), tenantID, envID, req.FromCurrency, req.ToCurrency, req.Rate, expiresAt, time.Now())
	if err != nil {
		return nil, err
	}

	resp := &SimulateResponse{
		SimulationID: providerRef,
		FromCurrency: req.FromCurrency,
		ToCurrency:   req.ToCurrency,
		Rate:         req.Rate,
		ExpiresAt:    expiresAt.Format(time.RFC3339),
	}

	// Save transaction
	_, err = s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, txRef, providerRef, "completed", req, resp, time.Now(), time.Now())

	return resp, err
}

// getSimulatedRate returns a simulated exchange rate
// Priority: 1. Active simulation in currency_simulations table, 2. Configured rate in currency_rates table, 3. Hardcoded base rates
func (s *Service) getSimulatedRate(ctx context.Context, tenantID, envID uuid.UUID, from, to string) float64 {
	rate, _ := s.getRateWithSourceInternal(ctx, tenantID, envID, from, to, nil)
	return rate
}

// getRateWithSource returns the exchange rate and its source, considering scenario override
func (s *Service) getRateWithSource(ctx context.Context, tenantID, envID uuid.UUID, from, to string, sc *scenario.ExecutionContext) (float64, string) {
	// 1. Check scenario override first
	if sc != nil && sc.ResolvedConfig != nil {
		if r, ok := sc.ResolvedConfig["rate"].(float64); ok && r > 0 {
			return r, "scenario"
		}
	}

	// 2. Check for active simulation override
	var simRate float64
	err := s.db.QueryRow(ctx, `
		SELECT rate FROM currency_simulations
		WHERE tenant_id = $1 AND environment_id = $2
		  AND from_currency = $3 AND to_currency = $4
		  AND expires_at > NOW()
		ORDER BY created_at DESC LIMIT 1
	`, tenantID, envID, from, to).Scan(&simRate)
	if err == nil && simRate > 0 {
		return simRate, "simulation"
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.log.Error("failed to query currency_simulations", "error", err, "tenant_id", tenantID, "from", from, "to", to)
	}

	// 3. Check for configured rate in currency_rates table
	var cfgRate float64
	err = s.db.QueryRow(ctx, `
		SELECT rate FROM currency_rates
		WHERE tenant_id = $1 AND environment_id = $2
		  AND from_currency = $3 AND to_currency = $4
		  AND valid_from <= NOW()
		  AND (valid_until IS NULL OR valid_until > NOW())
		ORDER BY valid_from DESC LIMIT 1
	`, tenantID, envID, from, to).Scan(&cfgRate)
	if err == nil && cfgRate > 0 {
		return cfgRate, "configured"
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.log.Error("failed to query currency_rates", "error", err, "tenant_id", tenantID, "from", from, "to", to)
	}

	// 4. Fallback to hardcoded base rates
	baseRates := map[string]float64{
		"USD": 1.0,
		"JPY": 150.0,
		"IDR": 15500.0,
		"EUR": 0.92,
		"GBP": 0.79,
		"SGD": 1.35,
		"AUD": 1.52,
		"CNY": 7.24,
		"KRW": 1320.0,
		"THB": 36.5,
		"MYR": 4.65,
		"PHP": 56.0,
		"VND": 24500.0,
		"HKD": 7.8,
		"TWD": 31.5,
		"NZD": 1.64,
		"CHF": 0.89,
		"CAD": 1.36,
		"INR": 83.0,
		"BRL": 4.95,
		"MXN": 17.0,
		"ZAR": 18.5,
		"AED": 3.67,
		"SAR": 3.75,
	}

	fromRate := baseRates[from]
	toRate := baseRates[to]

	if fromRate == 0 || toRate == 0 {
		return 1.0, "fallback"
	}

	return toRate / fromRate, "simulated"
}

// getRateWithSourceInternal is the internal implementation without scenario check
func (s *Service) getRateWithSourceInternal(ctx context.Context, tenantID, envID uuid.UUID, from, to string, sc *scenario.ExecutionContext) (float64, string) {
	return s.getRateWithSource(ctx, tenantID, envID, from, to, sc)
}

// ponytail: basic simulated rates. Add real provider integration, historical rates, rate locking when needed.