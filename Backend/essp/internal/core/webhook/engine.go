package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/google/uuid"
)

// Engine handles webhook delivery
type Engine struct {
	db     *database.Pool
	log    *logger.Logger
	client *http.Client
}

// NewEngine creates a new webhook engine
func NewEngine(db *database.Pool, log *logger.Logger) *Engine {
	return &Engine{
		db:  db,
		log: log,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Event represents a webhook event
type Event struct {
	ID            uuid.UUID              `json:"id"`
	TenantID      uuid.UUID              `json:"tenant_id"`
	EnvironmentID uuid.UUID              `json:"environment_id"`
	EventType     string                 `json:"event_type"`
	ResourceType  string                 `json:"resource_type"`
	ResourceID    uuid.UUID              `json:"resource_id"`
	Payload       map[string]interface{} `json:"payload"`
	OccurredAt    time.Time              `json:"occurred_at"`
}

// Delivery represents a webhook delivery attempt
type Delivery struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	EnvironmentID uuid.UUID
	EndpointID    uuid.UUID
	EventID       uuid.UUID
	Attempt       int
	Status        string // pending, delivered, failed
	StatusCode    int
	ResponseBody  string
	Error         string
	DeliveredAt   *time.Time
	CreatedAt     time.Time
}

// Dispatch sends event to all subscribed webhooks
func (e *Engine) Dispatch(ctx context.Context, event *Event) error {
	// Find all webhook endpoints subscribed to this event type
	rows, err := e.db.Query(ctx, `
		SELECT we.id, we.url, we.status
		FROM webhook_endpoints we
		JOIN webhook_subscriptions ws ON ws.endpoint_id = we.id
		WHERE we.tenant_id = $1
		  AND we.environment_id = $2
		  AND we.status = 'active'
		  AND ws.event_type = $3
		  AND ws.status = 'active'
	`, event.TenantID, event.EnvironmentID, event.EventType)
	if err != nil {
		return fmt.Errorf("query webhooks: %w", err)
	}
	defer rows.Close()

	var endpoints []struct {
		ID     uuid.UUID
		URL    string
		Status string
	}

	for rows.Next() {
		var ep struct {
			ID     uuid.UUID
			URL    string
			Status string
		}
		if err := rows.Scan(&ep.ID, &ep.URL, &ep.Status); err != nil {
			e.log.Error("scan webhook endpoint", "error", err.Error())
			continue
		}
		endpoints = append(endpoints, ep)
	}

	// Deliver to each endpoint
	for _, ep := range endpoints {
		delivery := &Delivery{
			ID:            uuid.New(),
			TenantID:      event.TenantID,
			EnvironmentID: event.EnvironmentID,
			EndpointID:    ep.ID,
			EventID:       event.ID,
			Attempt:       1,
			Status:        "pending",
			CreatedAt:     time.Now(),
		}
		if err := e.deliver(ctx, ep.ID, event, delivery, false); err != nil {
			e.log.Error("webhook delivery failed", "endpoint_id", ep.ID, "error", err.Error())
			// Continue to other endpoints even if one fails
		}
	}

	return nil
}

// deliver sends webhook to a single endpoint. The caller supplies the delivery
// record (new for Dispatch, the existing row for retries) and whether the
// record already exists so it can be updated in place rather than duplicated.
func (e *Engine) deliver(ctx context.Context, endpointID uuid.UUID, event *Event, delivery *Delivery, existing bool) error {
	// Get endpoint details
	var url, secretRef string
	err := e.db.QueryRow(ctx, `
		SELECT url, secret_reference FROM webhook_endpoints WHERE id = $1
	`, endpointID).Scan(&url, &secretRef)
	if err != nil {
		return fmt.Errorf("get endpoint: %w", err)
	}

	// Prepare payload
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-ESSP-Event-ID", event.ID.String())
	req.Header.Set("X-ESSP-Event-Type", event.EventType)
	req.Header.Set("X-ESSP-Delivery-ID", delivery.ID.String())

	// Add signature if secret exists
	if secretRef != "" {
		signature := e.sign(payload, secretRef)
		req.Header.Set("X-ESSP-Signature", signature)
	}

	// Send request
	resp, err := e.client.Do(req)
	if err != nil {
		delivery.Status = "failed"
		delivery.Error = err.Error()
		if saveErr := e.saveDelivery(ctx, delivery, existing); saveErr != nil {
			e.log.Error("failed to persist delivery", "delivery_id", delivery.ID, "error", saveErr.Error())
		}
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	// Record response. Capture the body (bounded) so operators can debug
	// failing endpoints; response_body is a JSONB column, so store it as a
	// JSON string value to keep arbitrary bodies valid. Both steps are
	// best-effort diagnostics: a read or marshal failure loses the captured
	// body but must not change the delivery outcome.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		e.log.Warn("read webhook response body", "delivery_id", delivery.ID, "error", err.Error())
	}
	delivery.StatusCode = resp.StatusCode
	now := time.Now()
	delivery.DeliveredAt = &now
	if len(body) > 0 {
		if json.Valid(body) {
			delivery.ResponseBody = string(body)
		} else if encoded, err := json.Marshal(string(body)); err == nil {
			delivery.ResponseBody = string(encoded)
		} else {
			e.log.Warn("encode webhook response body", "delivery_id", delivery.ID, "error", err.Error())
		}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		delivery.Status = "delivered"
	} else {
		delivery.Status = "failed"
		delivery.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}

	// Save delivery record
	if saveErr := e.saveDelivery(ctx, delivery, existing); saveErr != nil {
		e.log.Error("failed to persist delivery", "delivery_id", delivery.ID, "error", saveErr.Error())
	}

	e.log.Info("webhook delivered",
		"endpoint_id", endpointID,
		"event_id", event.ID,
		"status", delivery.Status,
		"status_code", resp.StatusCode)

	return nil
}

// sign creates HMAC signature for webhook payload
func (e *Engine) sign(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// saveDelivery persists delivery record. When existing is true the record is
// updated in place (retry), otherwise it is inserted. response_body is JSONB,
// so an empty body is stored as NULL rather than an empty (invalid) JSON value.
func (e *Engine) saveDelivery(ctx context.Context, d *Delivery, existing bool) error {
	var responseBody *string
	if d.ResponseBody != "" {
		responseBody = &d.ResponseBody
	}
	if existing {
		_, err := e.db.Exec(ctx, `
			UPDATE webhook_deliveries
			SET attempt_number = $1, status = $2, response_status = $3, response_body = $4,
			    error_message = $5, delivered_at = $6
			WHERE id = $7
		`, d.Attempt, d.Status, d.StatusCode, responseBody, d.Error, d.DeliveredAt, d.ID)
		return err
	}
	_, err := e.db.Exec(ctx, `
		INSERT INTO webhook_deliveries (id, tenant_id, environment_id, endpoint_id, event_id, attempt_number, status, response_status, response_body, error_message, delivered_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, d.ID, d.TenantID, d.EnvironmentID, d.EndpointID, d.EventID, d.Attempt, d.Status, d.StatusCode, responseBody, d.Error, d.DeliveredAt, d.CreatedAt)
	return err
}

// RetryFailed retries failed webhook deliveries.
// There is no separate webhook_events table; the event payload is recovered from
// the matching, already-processed outbox event (outbox_events.id = delivery.event_id).
func (e *Engine) RetryFailed(ctx context.Context, maxAttempts int) error {
	rows, err := e.db.Query(ctx, `
		SELECT wd.id, wd.tenant_id, wd.environment_id, wd.endpoint_id, wd.event_id, wd.attempt_number,
		       oe.event_type, oe.payload, oe.created_at
		FROM webhook_deliveries wd
		JOIN outbox_events oe ON oe.id = wd.event_id
		WHERE wd.status = 'failed'
		  AND wd.attempt_number < $1
		  AND wd.created_at > NOW() - INTERVAL '24 hours'
		ORDER BY wd.created_at ASC
		LIMIT 100
	`, maxAttempts)
	if err != nil {
		return fmt.Errorf("query failed deliveries: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var deliveryID, tenantID, environmentID, endpointID, eventID uuid.UUID
		var attempt int
		var eventType string
		var payload []byte
		var occurredAt time.Time

		if err := rows.Scan(&deliveryID, &tenantID, &environmentID, &endpointID, &eventID, &attempt,
			&eventType, &payload, &occurredAt); err != nil {
			e.log.Error("scan failed delivery", "error", err.Error())
			continue
		}

		event := Event{
			ID:            eventID,
			TenantID:      tenantID,
			EnvironmentID: environmentID,
			EventType:     eventType,
			OccurredAt:    occurredAt,
		}
		json.Unmarshal(payload, &event.Payload)
		event.ResourceType = getStringField(event.Payload, "resource_type")
		event.ResourceID = parseUUIDOrNil(getStringField(event.Payload, "resource_id"))

		// Retry the existing delivery row in place, bumping the attempt count so
		// the `attempt_number < maxAttempts` filter eventually stops retrying.
		delivery := &Delivery{
			ID:            deliveryID,
			TenantID:      tenantID,
			EnvironmentID: environmentID,
			EndpointID:    endpointID,
			EventID:       eventID,
			Attempt:       attempt + 1,
			Status:        "pending",
			CreatedAt:     occurredAt,
		}

		e.log.Info("retrying webhook", "delivery_id", deliveryID, "attempt", attempt+1)
		if err := e.deliver(ctx, endpointID, &event, delivery, true); err != nil {
			e.log.Error("webhook retry failed", "delivery_id", deliveryID, "error", err.Error())
		}
	}

	return nil
}

// getStringField safely extracts a string value from an event payload map.
func getStringField(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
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

// ponytail: basic webhook delivery. Add retry with backoff, batch delivery, circuit breaker when needed.
