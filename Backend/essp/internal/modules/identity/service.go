package identity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/essp/essp/internal/core/fault"
	"github.com/essp/essp/internal/core/scenario"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Service handles identity verification operations
type Service struct {
	db             *database.Pool
	log            *logger.Logger
	scenarioEngine *scenario.Engine
}

// NewService creates a new identity service
func NewService(db *database.Pool, log *logger.Logger, scenarioEngine *scenario.Engine) *Service {
	return &Service{db: db, log: log, scenarioEngine: scenarioEngine}
}

// Verify performs identity verification
func (s *Service) Verify(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req VerifyRequest) (*VerifyResponse, error) {
	txRef := uuid.New().String()
	providerRef := "idv_" + uuid.New().String()[:8]

	// Select scenario for identity verification
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "verify", map[string]interface{}{
		"identity_type": req.IdentityType,
		"subject_type":  req.Subject.Type,
		"email":         req.Subject.Email,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	now := time.Now()
	status := "pending"
	var score float64
	var completedAt *time.Time
	var checks []VerificationCheck
	var respErr string

	// Execute scenario for simulation behavior
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"identity_type": req.IdentityType,
			"subject_type":  req.Subject.Type,
			"email":         req.Subject.Email,
			"documents":     len(req.Documents),
			"biometrics":    len(req.Biometrics),
		})
		if err != nil {
			s.log.Warn("scenario execution failed", "error", err)
		} else if execResult != nil {
			// Apply scenario execution results
			if statusVal, ok := execResult["status"].(string); ok {
				status = statusVal
			}
			if scoreVal, ok := execResult["score"].(float64); ok {
				score = scoreVal
			}
			if errMsg, ok := execResult["error_message"].(string); ok {
				respErr = errMsg
			}
			if fc, ok := execResult["fault_config"].(*fault.FaultConfig); ok && fc != nil {
				// Apply fault injection
				if fc.ProviderUnavailable {
					status = "rejected"
					respErr = "provider unavailable (injected)"
				}
				if fc.FailureRate > 0 {
					status = "rejected"
					respErr = "random failure injected"
				}
			}
			if checksVal, ok := execResult["checks"].([]VerificationCheck); ok {
				checks = checksVal
			}
		}
	}

	// Default behavior if no scenario override
	if status == "pending" {
		// Simulate basic verification logic
		status = "approved"
		score = 0.95
		completedAtVal := now.Add(5 * time.Second)
		completedAt = &completedAtVal

		// Generate default checks based on request
		checks = s.generateDefaultChecks(req)
	}

	resp := &VerifyResponse{
		VerificationID: providerRef,
		IdentityType:   req.IdentityType,
		Subject:        req.Subject,
		Status:         status,
		Score:          score,
		ProviderRef:    providerRef,
		Checks:         checks,
		Error:          respErr,
		CreatedAt:      now,
		CompletedAt:    completedAt,
	}

	// Save transaction
	txStatus := status
	if txStatus == "pending" {
		txStatus = "processing"
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, txRef, providerRef, txStatus, req, resp, now, now)

	// Also save to identity_verifications table for detailed tracking
	_, err = s.db.Exec(ctx, `
		INSERT INTO identity_verifications (id, tenant_id, environment_id, module_id, provider_id, verification_id, identity_type, subject_type, subject_data, documents, biometrics, status, provider_ref, score, checks, error_message, metadata, completed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
	`, uuid.New(), tenantID, envID, moduleID, providerID, providerRef, req.IdentityType, req.Subject.Type, req.Subject, req.Documents, req.Biometrics, status, providerRef, score, checks, respErr, req.Metadata, completedAt, now, now)

	return resp, err
}

// generateDefaultChecks generates default verification checks based on request
func (s *Service) generateDefaultChecks(req VerifyRequest) []VerificationCheck {
	var checks []VerificationCheck

	// Document verification check
	if len(req.Documents) > 0 {
		checks = append(checks, VerificationCheck{
			Type:   "document",
			Status: "passed",
			Score:  0.95,
			Details: fmt.Sprintf("Verified %d document(s)", len(req.Documents)),
		})
	} else {
		checks = append(checks, VerificationCheck{
			Type:   "document",
			Status: "skipped",
			Details: "No documents provided",
		})
	}

	// Biometric verification check
	if len(req.Biometrics) > 0 {
		checks = append(checks, VerificationCheck{
			Type:   "biometric",
			Status: "passed",
			Score:  0.92,
			Details: fmt.Sprintf("Verified %d biometric sample(s)", len(req.Biometrics)),
		})
	} else {
		checks = append(checks, VerificationCheck{
			Type:   "biometric",
			Status: "skipped",
			Details: "No biometrics provided",
		})
	}

	// Database check (watchlist, sanctions, etc.)
	checks = append(checks, VerificationCheck{
		Type:   "database",
		Status: "passed",
		Score:  1.0,
		Details: "No matches found in watchlist/sanctions databases",
	})

	// KYC check
	if req.IdentityType == "kyc" {
		checks = append(checks, VerificationCheck{
			Type:   "kyc",
			Status: "passed",
			Score:  0.90,
			Details: "KYC verification completed",
		})
	}

	return checks
}

// Get retrieves verification status
func (s *Service) Get(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, verificationID string) (*GetResponse, error) {
	// Select scenario for status lookup
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "get_status", map[string]interface{}{
		"verification_id": verificationID,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	// Try to fetch from database first
	var resp GetResponse
	err = s.db.QueryRow(ctx, `
		SELECT verification_id, identity_type, subject_type, subject_data, status, provider_ref, score, checks, error_message, completed_at, created_at, updated_at
		FROM identity_verifications
		WHERE tenant_id = $1 AND environment_id = $2 AND verification_id = $3
	`, tenantID, envID, verificationID).Scan(
		&resp.VerificationID, &resp.IdentityType, &resp.Subject.Type, &resp.Subject,
		&resp.Status, &resp.ProviderRef, &resp.Score, &resp.Checks,
		&resp.Error, &resp.CompletedAt, &resp.CreatedAt, &resp.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("verification not found")
		}
		return nil, err
	}

	// Execute scenario for additional effects
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"verification_id": verificationID,
		})
		if err != nil {
			s.log.Warn("scenario execution failed", "error", err)
		} else if execResult != nil {
			if status, ok := execResult["status"].(string); ok && status == "failed" {
				return nil, errors.New(execResult["error_message"].(string))
			}
		}
	}

	return &resp, nil
}

// List retrieves verifications with filters
func (s *Service) List(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req ListRequest) (*ListResponse, error) {
	// Select scenario for list
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "list_verify", map[string]interface{}{
		"identity_type": req.IdentityType,
		"status":        req.Status,
		"subject_type":  req.SubjectType,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	// Build query with filters
	query := `
		SELECT verification_id, identity_type, subject_type, subject_data, status, provider_ref, score, checks, error_message, completed_at, created_at, updated_at
		FROM identity_verifications
		WHERE tenant_id = $1 AND environment_id = $2
	`
	args := []interface{}{tenantID, envID}
	argIdx := 3

	if req.IdentityType != "" {
		query += " AND identity_type = $" + fmt.Sprintf("$%d", argIdx)
		args = append(args, req.IdentityType)
		argIdx++
	}
	if req.Status != "" {
		query += " AND status = $" + fmt.Sprintf("$%d", argIdx)
		args = append(args, req.Status)
		argIdx++
	}
	if req.SubjectType != "" {
		query += " AND subject_type = $" + fmt.Sprintf("$%d", argIdx)
		args = append(args, req.SubjectType)
		argIdx++
	}
	if req.Email != "" {
		query += " AND subject_data->>'email' = $" + fmt.Sprintf("$%d", argIdx)
		args = append(args, req.Email)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	limit := req.Limit
	if limit == 0 {
		limit = 20
	}
	query += " LIMIT $" + fmt.Sprintf("$%d", argIdx)
	args = append(args, limit)
	argIdx++

	query += " OFFSET $" + fmt.Sprintf("$%d", argIdx)
	args = append(args, req.Offset)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var verifications []GetResponse
	for rows.Next() {
		var v GetResponse
		err := rows.Scan(
			&v.VerificationID, &v.IdentityType, &v.Subject.Type, &v.Subject,
			&v.Status, &v.ProviderRef, &v.Score, &v.Checks,
			&v.Error, &v.CompletedAt, &v.CreatedAt, &v.UpdatedAt,
		)
		if err != nil {
			s.log.Error("failed to scan verification row", "error", err)
			continue
		}
		verifications = append(verifications, v)
	}

	// Get total count
	var total int
	countQuery := `
		SELECT COUNT(*) FROM identity_verifications
		WHERE tenant_id = $1 AND environment_id = $2
	`
	countArgs := []interface{}{tenantID, envID}
	countArgIdx := 3

	if req.IdentityType != "" {
		countQuery += " AND identity_type = $" + fmt.Sprintf("$%d", countArgIdx)
		countArgs = append(countArgs, req.IdentityType)
		countArgIdx++
	}
	if req.Status != "" {
		countQuery += " AND status = $" + fmt.Sprintf("$%d", countArgIdx)
		countArgs = append(countArgs, req.Status)
		countArgIdx++
	}
	if req.SubjectType != "" {
		countQuery += " AND subject_type = $" + fmt.Sprintf("$%d", countArgIdx)
		countArgs = append(countArgs, req.SubjectType)
		countArgIdx++
	}
	if req.Email != "" {
		countQuery += " AND subject_data->>'email' = $" + fmt.Sprintf("$%d", countArgIdx)
		countArgs = append(countArgs, req.Email)
		countArgIdx++
	}

	err = s.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		total = 0
	}

	resp := &ListResponse{
		Verifications: verifications,
		Total:         total,
		Limit:         limit,
		Offset:        req.Offset,
	}

	// Execute scenario for additional effects
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"identity_type": req.IdentityType,
			"status":        req.Status,
			"subject_type":  req.SubjectType,
		})
		if err != nil {
			s.log.Warn("scenario execution failed", "error", err)
		} else if execResult != nil {
			if status, ok := execResult["status"].(string); ok && status == "failed" {
				return nil, errors.New(execResult["error_message"].(string))
			}
		}
	}

	return resp, nil
}

// ponytail: basic identity verification simulation. Add real provider integrations (Onfido, Jumio, Veriff, etc.), AML screening, ongoing monitoring, webhook callbacks when needed.