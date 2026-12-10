package notification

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

// Service handles notification operations
type Service struct {
	db             *database.Pool
	log            *logger.Logger
	scenarioEngine *scenario.Engine
}

// NewService creates a new notification service
func NewService(db *database.Pool, log *logger.Logger, scenarioEngine *scenario.Engine) *Service {
	return &Service{db: db, log: log, scenarioEngine: scenarioEngine}
}

// Send sends a notification
func (s *Service) Send(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req SendRequest) (*SendResponse, error) {
	txRef := uuid.New().String()
	providerRef := "notif_" + uuid.New().String()[:8]

	// Select scenario for notification sending
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "send", map[string]interface{}{
		"channel":   req.Channel,
		"recipient": req.Recipient,
		"subject":   req.Subject,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	now := time.Now()
	status := "queued"
	var sentAt *time.Time
	var respErr string

	// Execute scenario for simulation behavior
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"channel":   req.Channel,
			"recipient": req.Recipient,
			"subject":   req.Subject,
		})
		if err != nil {
			s.log.Warn("scenario execution failed", "error", err)
		} else if execResult != nil {
			// Apply scenario execution results
			if statusVal, ok := execResult["status"].(string); ok {
				status = statusVal
			}
			if errMsg, ok := execResult["error_message"].(string); ok {
				respErr = errMsg
			}
			if fc, ok := execResult["fault_config"].(*fault.FaultConfig); ok && fc != nil {
				// Webhook failure fault
				if fc.WebhookFailure && req.Channel == "webhook" {
					status = "failed"
					respErr = "webhook delivery failed (injected)"
				}
			}
			if delayMs, ok := execResult["delay_applied"].(float64); ok && delayMs > 0 {
				// Simulate delay by adjusting sent time
				delay := time.Duration(delayMs) * time.Millisecond
				sentAtVal := now.Add(-delay)
				sentAt = &sentAtVal
			}
		}
	}

	// Default to sent if no scenario override
	if status == "queued" {
		status = "sent"
		sentAt = &now
	}

	resp := &SendResponse{
		NotificationID: providerRef,
		Channel:        req.Channel,
		Recipient:      req.Recipient,
		Status:         status,
		ProviderRef:    providerRef,
		SentAt:         sentAt,
		Error:          respErr,
		CreatedAt:      now,
	}

	// Save transaction with status reflecting notification outcome
	txStatus := status
	if txStatus == "queued" {
		txStatus = "processing"
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO transactions (id, tenant_id, environment_id, module_id, provider_id, transaction_reference, provider_reference, status, request_data, response_data, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, moduleID, providerID, txRef, providerRef, txStatus, req, resp, now, now)

	// Also save to notifications table with provider_status
	providerStatus := ""
	if status == "failed" {
		providerStatus = "failed"
	} else if status == "sent" || status == "delivered" {
		providerStatus = status
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO notifications (id, tenant_id, environment_id, module_id, provider_id, notification_id, channel, recipient, subject, body, template_id, template_data, status, provider_ref, provider_status, error_message, metadata, sent_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
	`, uuid.New(), tenantID, envID, moduleID, providerID, providerRef, req.Channel, req.Recipient, req.Subject, req.Body, req.TemplateID, req.TemplateData, status, providerRef, providerStatus, respErr, req.Metadata, sentAt, now, now)

	return resp, err
}

// Get retrieves notification status
func (s *Service) Get(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, notificationID string) (*GetResponse, error) {
	// Select scenario for status lookup
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "status", map[string]interface{}{
		"notification_id": notificationID,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	// Try to fetch from database first
	var resp GetResponse
	err = s.db.QueryRow(ctx, `
		SELECT notification_id, channel, recipient, subject, body, status, provider_ref, provider_status, sent_at, delivered_at, failed_at, error_message, metadata, created_at, updated_at
		FROM notifications
		WHERE tenant_id = $1 AND environment_id = $2 AND notification_id = $3
	`, tenantID, envID, notificationID).Scan(
		&resp.NotificationID, &resp.Channel, &resp.Recipient, &resp.Subject, &resp.Body,
		&resp.Status, &resp.ProviderRef, &resp.ProviderStatus,
		&resp.SentAt, &resp.DeliveredAt, &resp.FailedAt, &resp.Error, &resp.Metadata,
		&resp.CreatedAt, &resp.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("notification not found")
		}
		return nil, err
	}

	// Execute scenario for additional effects
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"notification_id": notificationID,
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

// List retrieves notifications with filters
func (s *Service) List(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req ListRequest) (*ListResponse, error) {
	// Select scenario for list
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "list", map[string]interface{}{
		"channel":   req.Channel,
		"status":    req.Status,
		"recipient": req.Recipient,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	// Build query with filters
	query := `
		SELECT notification_id, channel, recipient, subject, body, status, provider_ref, provider_status, sent_at, delivered_at, failed_at, error_message, metadata, created_at, updated_at
		FROM notifications
		WHERE tenant_id = $1 AND environment_id = $2
	`
	args := []interface{}{tenantID, envID}
	argIdx := 3

	if req.Channel != "" {
		query += " AND channel = $" + fmt.Sprintf("$%d", argIdx)
		args = append(args, req.Channel)
		argIdx++
	}
	if req.Status != "" {
		query += " AND status = $" + fmt.Sprintf("$%d", argIdx)
		args = append(args, req.Status)
		argIdx++
	}
	if req.Recipient != "" {
		query += " AND recipient = $" + fmt.Sprintf("$%d", argIdx)
		args = append(args, req.Recipient)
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

	var notifications []GetResponse
	for rows.Next() {
		var n GetResponse
		err := rows.Scan(
			&n.NotificationID, &n.Channel, &n.Recipient, &n.Subject, &n.Body,
			&n.Status, &n.ProviderRef, &n.ProviderStatus,
			&n.SentAt, &n.DeliveredAt, &n.FailedAt, &n.Error, &n.Metadata,
			&n.CreatedAt, &n.UpdatedAt,
		)
		if err != nil {
			s.log.Error("failed to scan notification row", "error", err)
			continue
		}
		notifications = append(notifications, n)
	}

	// Get total count
	var total int
	countQuery := `
		SELECT COUNT(*) FROM notifications
		WHERE tenant_id = $1 AND environment_id = $2
	`
	countArgs := []interface{}{tenantID, envID}
	countArgIdx := 3

	if req.Channel != "" {
		countQuery += " AND channel = $" + fmt.Sprintf("$%d", countArgIdx)
		countArgs = append(countArgs, req.Channel)
		countArgIdx++
	}
	if req.Status != "" {
		countQuery += " AND status = $" + fmt.Sprintf("$%d", countArgIdx)
		countArgs = append(countArgs, req.Status)
		countArgIdx++
	}
	if req.Recipient != "" {
		countQuery += " AND recipient = $" + fmt.Sprintf("$%d", countArgIdx)
		countArgs = append(countArgs, req.Recipient)
		countArgIdx++
	}

	err = s.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		total = 0
	}

	resp := &ListResponse{
		Notifications: notifications,
		Total:         total,
		Limit:         limit,
		Offset:        req.Offset,
	}

	// Execute scenario for additional effects
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"channel":   req.Channel,
			"status":    req.Status,
			"recipient": req.Recipient,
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

// CreateTemplate creates a notification template
func (s *Service) CreateTemplate(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, req TemplateRequest) (*TemplateResponse, error) {
	now := time.Now()

	// Select scenario for template creation
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "create_template", map[string]interface{}{
		"template_id": req.TemplateID,
		"channel":     req.Channel,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	resp := &TemplateResponse{
		TemplateID: req.TemplateID,
		Name:       req.Name,
		Channel:    req.Channel,
		Subject:    req.Subject,
		Body:       req.Body,
		Variables:  req.Variables,
		Metadata:   req.Metadata,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// Execute scenario for additional effects
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"template_id": req.TemplateID,
			"channel":     req.Channel,
		})
		if err != nil {
			s.log.Warn("scenario execution failed", "error", err)
		} else if execResult != nil {
			if status, ok := execResult["status"].(string); ok && status == "failed" {
				return nil, errors.New(execResult["error_message"].(string))
			}
		}
	}

	// Save to database
	_, err = s.db.Exec(ctx, `
		INSERT INTO notification_templates (id, tenant_id, environment_id, template_id, name, channel, subject, body, variables, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, uuid.New(), tenantID, envID, req.TemplateID, req.Name, req.Channel, req.Subject, req.Body, req.Variables, req.Metadata, now, now)

	return resp, err
}

// GetTemplate retrieves a notification template
func (s *Service) GetTemplate(ctx context.Context, tenantID, envID, moduleID, providerID uuid.UUID, templateID string) (*TemplateResponse, error) {
	// Select scenario for template retrieval
	sc, err := s.scenarioEngine.Select(ctx, tenantID, envID, moduleID, "get_template", map[string]interface{}{
		"template_id": templateID,
	})
	if err != nil {
		s.log.Warn("scenario selection failed, using default", "error", err)
	}

	// Try to fetch from database
	var resp TemplateResponse
	err = s.db.QueryRow(ctx, `
		SELECT template_id, name, channel, subject, body, variables, metadata, created_at, updated_at
		FROM notification_templates
		WHERE tenant_id = $1 AND environment_id = $2 AND template_id = $3
	`, tenantID, envID, templateID).Scan(
		&resp.TemplateID, &resp.Name, &resp.Channel, &resp.Subject, &resp.Body, &resp.Variables, &resp.Metadata, &resp.CreatedAt, &resp.UpdatedAt,
	)

	if err != nil {
		// Fallback to mock response
		now := time.Now()
		resp = TemplateResponse{
			TemplateID: templateID,
			Name:       "Welcome Email",
			Channel:    "email",
			Subject:    "Welcome to our service!",
			Body:       "Hello {{.name}}, welcome to {{.service_name}}!",
			Variables:  []string{"name", "service_name"},
			Metadata:   map[string]interface{}{},
			CreatedAt:  now.Add(-24 * time.Hour),
			UpdatedAt:  now.Add(-24 * time.Hour),
		}
	}

	// Execute scenario for additional effects
	if sc != nil {
		execResult, err := s.scenarioEngine.Execute(ctx, sc, map[string]interface{}{
			"template_id": templateID,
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

// ponytail: basic notification simulation. Add real provider integrations (SendGrid, Twilio, FCM, etc.), template engine, retry logic, webhook callbacks when needed.