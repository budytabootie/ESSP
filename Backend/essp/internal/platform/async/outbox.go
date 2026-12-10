package async

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/essp/essp/internal/core/webhook"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/google/uuid"
)

// outboxEvent represents an event from the outbox table
type outboxEvent struct {
	ID            string
	TenantID      string
	EnvironmentID string
	EventType     string
	Payload       []byte
	CreatedAt     time.Time
}

// DatabaseOutboxProcessor processes outbox events for reliable delivery
type DatabaseOutboxProcessor struct {
	db     *database.Pool
	log    *logger.Logger
	config ProcessorConfig
	engine *webhook.Engine
}

// NewDatabaseOutboxProcessor creates a new database-backed outbox processor
func NewDatabaseOutboxProcessor(db *database.Pool, log *logger.Logger, config ProcessorConfig) *DatabaseOutboxProcessor {
	return &DatabaseOutboxProcessor{db: db, log: log, config: config}
}

// SetWebhookEngine sets the webhook engine for event dispatch
func (p *DatabaseOutboxProcessor) SetWebhookEngine(engine *webhook.Engine) {
	p.engine = engine
}

// ProcessOutboxEvents processes pending outbox events. Events are claimed with a
// single atomic UPDATE ... RETURNING so two workers running concurrently cannot
// dispatch the same event twice (a SELECT ... FOR UPDATE outside a transaction
// releases its locks as soon as the statement completes).
func (p *DatabaseOutboxProcessor) ProcessOutboxEvents(ctx context.Context) error {
	rows, err := p.db.Query(ctx, `
		WITH claimed AS (
			SELECT id FROM outbox_events
			WHERE processed_at IS NULL
			ORDER BY created_at ASC
			LIMIT 100
			FOR UPDATE SKIP LOCKED
		)
		UPDATE outbox_events oe
		SET processed_at = NOW()
		FROM claimed c
		WHERE oe.id = c.id
		RETURNING oe.id, oe.tenant_id, oe.environment_id, oe.event_type, oe.payload, oe.created_at
	`)
	if err != nil {
		return fmt.Errorf("claim outbox events: %w", err)
	}
	defer rows.Close()

	var events []outboxEvent
	for rows.Next() {
		var e outboxEvent
		var tenantID uuid.UUID
		var environmentID *uuid.UUID
		if err := rows.Scan(&e.ID, &tenantID, &environmentID, &e.EventType, &e.Payload, &e.CreatedAt); err != nil {
			p.log.Error("failed to scan outbox event", "error", err.Error())
			continue
		}
		e.TenantID = tenantID.String()
		if environmentID != nil {
			e.EnvironmentID = environmentID.String()
		}
		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate outbox events: %w", err)
	}

	if len(events) == 0 {
		return nil // No events to process
	}

	p.log.Info("processing outbox events", "count", len(events))

	for _, e := range events {
		if err := p.processEvent(ctx, e); err != nil {
			p.log.Error("failed to process outbox event", "event_id", e.ID, "error", err.Error())
			// Un-claim so a later poll can retry this event.
			if _, uerr := p.db.Exec(ctx, `UPDATE outbox_events SET processed_at = NULL WHERE id = $1`, e.ID); uerr != nil {
				p.log.Error("failed to release outbox event", "event_id", e.ID, "error", uerr.Error())
			}
			continue
		}
	}

	return nil
}

// processEvent processes a single outbox event
func (p *DatabaseOutboxProcessor) processEvent(ctx context.Context, e outboxEvent) error {
	var payload map[string]interface{}
	if err := json.Unmarshal(e.Payload, &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	// Dispatch to webhook engine if available
	if p.engine != nil {
		// Prefer the column value; fall back to the payload for events written
		// before migration 00011, whose environment_id column is NULL.
		envID := parseUUIDOrNil(e.EnvironmentID)
		if envID == uuid.Nil {
			envID = parseUUIDOrNil(getString(payload, "environment_id"))
		}
		event := &webhook.Event{
			ID:            parseUUIDOrNil(e.ID),
			TenantID:      parseUUIDOrNil(e.TenantID),
			EnvironmentID: envID,
			EventType:     e.EventType,
			ResourceType:  getString(payload, "resource_type"),
			ResourceID:    parseUUIDOrNil(getString(payload, "resource_id")),
			Payload:       payload,
			OccurredAt:    e.CreatedAt,
		}

		if err := p.engine.Dispatch(ctx, event); err != nil {
			p.log.Error("webhook dispatch failed", "event_id", e.ID, "error", err.Error())
			// Don't return error - we still mark event as processed to avoid infinite retry
			// In production, might want a dead letter queue
		}
	}

	// In a full implementation, this could also:
	// - Publish to message brokers (Kafka, RabbitMQ, NATS)
	// - Trigger workflow engines
	// - Update search indexes
	// - Send to analytics pipelines

	return nil
}

// parseUUIDOrNil parses s as a UUID, returning uuid.Nil when s is empty or invalid.
func parseUUIDOrNil(s string) uuid.UUID {
	if s == "" {
		return uuid.Nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil
	}
	return id
}

// getString safely extracts a string from a map
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// DBEventPublisher writes events directly to the outbox table. It is a slim
// alternative to Processor for services (e.g. the API) that only produce events
// and do not run the async processor themselves.
type DBEventPublisher struct {
	db *database.Pool
}

// NewDBEventPublisher creates a new database-backed event publisher.
func NewDBEventPublisher(db *database.Pool) *DBEventPublisher {
	return &DBEventPublisher{db: db}
}

// PublishEvent writes an event to the outbox. When payload["environment_id"] is
// set, it is persisted so the dispatcher can match environment-scoped webhooks.
func (p *DBEventPublisher) PublishEvent(ctx context.Context, tenantID, eventType string, payload map[string]interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	var environmentID *string
	if env, ok := payload["environment_id"].(string); ok && env != "" {
		environmentID = &env
	}

	_, err = p.db.Exec(ctx, `
		INSERT INTO outbox_events (id, tenant_id, environment_id, event_type, payload, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, uuid.New().String(), tenantID, environmentID, eventType, payloadBytes, time.Now())

	return err
}

// EventPublisher interface implementation for Processor
// (already defined in processor.go, this is the implementation)

// WebhookEventPublisher publishes webhook events to the outbox
type WebhookEventPublisher struct {
	processor *Processor
}

// NewWebhookEventPublisher creates a new webhook event publisher
func NewWebhookEventPublisher(processor *Processor) *WebhookEventPublisher {
	return &WebhookEventPublisher{processor: processor}
}

// PublishWebhookEvent publishes a webhook event to the outbox
func (p *WebhookEventPublisher) PublishWebhookEvent(ctx context.Context, tenantID, eventType string, payload map[string]interface{}) error {
	// Add webhook-specific metadata
	payload["_webhook"] = true
	payload["_event_type"] = eventType

	return p.processor.PublishEvent(ctx, tenantID, eventType, payload)
}

// TransactionalOutboxHelper helps with transactional outbox pattern
type TransactionalOutboxHelper struct {
	db  *database.Pool
	log *logger.Logger
}

// NewTransactionalOutboxHelper creates a new helper
func NewTransactionalOutboxHelper(db *database.Pool, log *logger.Logger) *TransactionalOutboxHelper {
	return &TransactionalOutboxHelper{db: db, log: log}
}

// WithOutboxEvent executes a function within a transaction and adds an outbox event
func (h *TransactionalOutboxHelper) WithOutboxEvent(ctx context.Context, tenantID, eventType string, payload map[string]interface{}, fn func(context.Context) error) error {
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Execute the business logic
	if err := fn(ctx); err != nil {
		return err
	}

	// Add outbox event in the same transaction
	eventID := uuid.New().String()
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	var environmentID *string
	if env, ok := payload["environment_id"].(string); ok && env != "" {
		environmentID = &env
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events (id, tenant_id, environment_id, event_type, payload, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, eventID, tenantID, environmentID, eventType, payloadBytes, time.Now())
	if err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}

	// Commit transaction (both business logic and outbox event)
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
