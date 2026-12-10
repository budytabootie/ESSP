package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
	ID           uuid.UUID
	EndpointID   uuid.UUID
	EventID      uuid.UUID
	Attempt      int
	Status       string // pending, success, failed
	StatusCode   int
	ResponseBody string
	Error        string
	DeliveredAt  *time.Time
	CreatedAt    time.Time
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
		if err := e.deliver(ctx, ep.ID, event); err != nil {
			e.log.Error("webhook delivery failed", "endpoint_id", ep.ID, "error", err.Error())
			// Continue to other endpoints even if one fails
		}
	}

	return nil
}

// deliver sends webhook to a single endpoint
func (e *Engine) deliver(ctx context.Context, endpointID uuid.UUID, event *Event) error {
	// Get endpoint details
	var url, secretRef string
	err := e.db.QueryRow(ctx, `
		SELECT url, secret_reference FROM webhook_endpoints WHERE id = $1
	`, endpointID).Scan(&url, &secretRef)
	if err != nil {
		return fmt.Errorf("get endpoint: %w", err)
	}

	// Create delivery record
	delivery := &Delivery{
		ID:         uuid.New(),
		EndpointID: endpointID,
		EventID:    event.ID,
		Attempt:    1,
		Status:     "pending",
		CreatedAt:  time.Now(),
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
		e.saveDelivery(ctx, delivery)
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	// Record response
	delivery.StatusCode = resp.StatusCode
	now := time.Now()
	delivery.DeliveredAt = &now

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		delivery.Status = "success"
	} else {
		delivery.Status = "failed"
		delivery.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}

	// Save delivery record
	e.saveDelivery(ctx, delivery)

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

// saveDelivery persists delivery record
func (e *Engine) saveDelivery(ctx context.Context, d *Delivery) error {
	_, err := e.db.Exec(ctx, `
		INSERT INTO webhook_deliveries (id, endpoint_id, event_id, attempt, status, status_code, response_body, error, delivered_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, d.ID, d.EndpointID, d.EventID, d.Attempt, d.Status, d.StatusCode, d.ResponseBody, d.Error, d.DeliveredAt, d.CreatedAt)
	return err
}

// RetryFailed retries failed webhook deliveries
func (e *Engine) RetryFailed(ctx context.Context, maxAttempts int) error {
	// Find failed deliveries within retry window
	rows, err := e.db.Query(ctx, `
		SELECT wd.id, wd.endpoint_id, wd.event_id, wd.attempt,
		       we.id, we.tenant_id, we.environment_id, we.event_type, we.resource_type, we.resource_id, we.payload, we.occurred_at
		FROM webhook_deliveries wd
		JOIN webhook_events we ON we.id = wd.event_id
		WHERE wd.status = 'failed'
		  AND wd.attempt < $1
		  AND wd.created_at > NOW() - INTERVAL '24 hours'
		ORDER BY wd.created_at ASC
		LIMIT 100
	`, maxAttempts)
	if err != nil {
		return fmt.Errorf("query failed deliveries: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var deliveryID, endpointID, eventID uuid.UUID
		var attempt int
		var event Event
		var payload []byte

		if err := rows.Scan(&deliveryID, &endpointID, &eventID, &attempt,
			&event.ID, &event.TenantID, &event.EnvironmentID, &event.EventType,
			&event.ResourceType, &event.ResourceID, &payload, &event.OccurredAt); err != nil {
			e.log.Error("scan failed delivery", "error", err.Error())
			continue
		}

		json.Unmarshal(payload, &event.Payload)

		// Retry delivery
		e.log.Info("retrying webhook", "delivery_id", deliveryID, "attempt", attempt+1)
		e.deliver(ctx, endpointID, &event)
	}

	return nil
}

// ponytail: basic webhook delivery. Add retry with backoff, batch delivery, circuit breaker when needed.
