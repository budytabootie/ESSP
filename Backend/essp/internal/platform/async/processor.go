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
	"github.com/redis/go-redis/v9"
)

// NewProcessor creates a new async processor
func NewProcessor(db *database.Pool, log *logger.Logger, redisClient *redis.Client, config ProcessorConfig) *Processor {
	if config.PollInterval == 0 {
		config = DefaultProcessorConfig()
	}

	p := &Processor{
		config:       config,
		db:           db,
		log:          log,
		redis:        redisClient,
		handlers:     make(map[string]JobHandler),
		workerID:     "worker-" + uuid.New().String()[:8],
		stopCh:       make(chan struct{}),
		processingCh: make(chan struct{}),
	}

	// Initialize job queue
	if redisClient != nil {
		p.jobQueue = NewRedisJobQueue(redisClient, log, config)
	} else {
		p.jobQueue = NewDatabaseJobQueue(db, log, config)
	}

	// Initialize outbox processor
	p.outboxProc = NewDatabaseOutboxProcessor(db, log, config)

	return p
}

// RegisterHandler registers a job handler for a specific job type
func (p *Processor) RegisterHandler(handler JobHandler) {
	p.handlers[handler.JobType()] = handler
	p.log.Info("registered job handler", "type", handler.JobType())
}

// Start starts the async processor
func (p *Processor) Start(ctx context.Context) error {
	p.log.Info("starting async processor", "worker_id", p.workerID)

	// Start outbox processor if enabled
	if p.config.EnableOutbox {
		go p.runOutboxProcessor(ctx)
	}

	// Start job processor
	go p.runJobProcessor(ctx)

	// Start scheduled job processor if enabled
	if p.config.EnableScheduled {
		go p.runScheduledProcessor(ctx)
	}

	return nil
}

// Stop stops the async processor gracefully
func (p *Processor) Stop(ctx context.Context) error {
	p.log.Info("stopping async processor", "worker_id", p.workerID)

	close(p.stopCh)

	// Wait for processing to complete with timeout
	select {
	case <-p.processingCh:
		p.log.Info("async processor stopped gracefully")
	case <-ctx.Done():
		p.log.Warn("async processor shutdown timeout")
		return ctx.Err()
	}

	return nil
}

// EnqueueJob adds a job to the queue
func (p *Processor) EnqueueJob(ctx context.Context, jobType string, payload map[string]interface{}, options ...JobOption) error {
	job := &Job{
		ID:         uuid.New().String(),
		Type:       jobType,
		Payload:    payload,
		Priority:   0,
		Retries:    0,
		MaxRetries: p.config.MaxRetries,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// Apply options
	for _, opt := range options {
		opt(job)
	}

	return p.jobQueue.Enqueue(ctx, job)
}

// JobOption configures a job
type JobOption func(*Job)

// WithPriority sets job priority
func WithPriority(priority int) JobOption {
	return func(j *Job) {
		j.Priority = priority
	}
}

// WithMaxRetries sets max retries
func WithMaxRetries(maxRetries int) JobOption {
	return func(j *Job) {
		j.MaxRetries = maxRetries
	}
}

// WithScheduledAt schedules job for future execution
func WithScheduledAt(t time.Time) JobOption {
	return func(j *Job) {
		j.ScheduledAt = &t
	}
}

// runOutboxProcessor processes outbox events
func (p *Processor) runOutboxProcessor(ctx context.Context) {
	ticker := time.NewTicker(p.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopCh:
			return
		case <-ticker.C:
			if err := p.outboxProc.ProcessOutboxEvents(ctx); err != nil {
				p.log.Error("outbox processor error", "error", err.Error())
			}
		}
	}
}

// runJobProcessor processes jobs from the queue
func (p *Processor) runJobProcessor(ctx context.Context) {
	ticker := time.NewTicker(p.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopCh:
			close(p.processingCh)
			return
		case <-ticker.C:
			p.processJobs(ctx)
		}
	}
}

// processJobs dequeues and processes jobs
func (p *Processor) processJobs(ctx context.Context) {
	jobs, err := p.jobQueue.Dequeue(ctx, p.workerID, p.config.BatchSize)
	if err != nil {
		p.log.Error("failed to dequeue jobs", "error", err.Error())
		return
	}

	for _, job := range jobs {
		p.processJob(ctx, job)
	}
}

// processJob processes a single job
func (p *Processor) processJob(ctx context.Context, job *Job) {
	handler, ok := p.handlers[job.Type]
	if !ok {
		p.log.Error("no handler for job type", "job_id", job.ID, "type", job.Type)
		if err := p.jobQueue.Fail(ctx, job.ID, fmt.Errorf("no handler for job type: %s", job.Type)); err != nil {
			p.log.Error("failed to mark job as failed", "error", err.Error())
		}
		return
	}

	p.log.Info("processing job", "job_id", job.ID, "type", job.Type, "retries", job.Retries)

	if err := handler.Handle(ctx, job); err != nil {
		p.log.Error("job processing failed", "job_id", job.ID, "type", job.Type, "error", err.Error())

		if job.Retries >= job.MaxRetries {
			p.log.Error("job max retries exceeded, marking as failed permanently", "job_id", job.ID)
			if err := p.jobQueue.Fail(ctx, job.ID, err); err != nil {
				p.log.Error("failed to mark job as failed", "error", err.Error())
			}
		} else {
			// Increment retry count and re-queue with backoff
			job.Retries++
			job.UpdatedAt = time.Now()
			backoff := p.calculateBackoff(job.Retries)
			scheduledAt := time.Now().Add(backoff)
			job.ScheduledAt = &scheduledAt

			if err := p.jobQueue.Fail(ctx, job.ID, err); err != nil {
				p.log.Error("failed to mark job as failed for retry", "error", err.Error())
			}
		}
		return
	}

	// Job completed successfully
	if err := p.jobQueue.Complete(ctx, job.ID); err != nil {
		p.log.Error("failed to mark job as complete", "job_id", job.ID, "error", err.Error())
	}

	p.log.Info("job completed successfully", "job_id", job.ID, "type", job.Type)
}

// calculateBackoff calculates exponential backoff with jitter
func (p *Processor) calculateBackoff(retries int) time.Duration {
	backoff := p.config.RetryBackoffBase * time.Duration(1<<uint(retries-1))
	if backoff > p.config.RetryBackoffMax {
		backoff = p.config.RetryBackoffMax
	}
	// Add jitter (±25%)
	jitter := time.Duration(float64(backoff) * 0.25 * (2*randFloat64() - 1))
	return backoff + jitter
}

// runScheduledProcessor processes scheduled/delayed jobs
func (p *Processor) runScheduledProcessor(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopCh:
			return
		case <-ticker.C:
			// In a full implementation, this would check for jobs that are scheduled for now
			// and move them from scheduled queue to ready queue
			// For now, the job queue handles this during dequeue
		}
	}
}

// PublishEvent publishes an event to the outbox for reliable delivery.
// The environment is taken from the payload's "environment_id" when present so
// the dispatcher can match the correct tenant/environment subscriptions.
func (p *Processor) PublishEvent(ctx context.Context, tenantID, eventType string, payload map[string]interface{}) error {
	eventID := uuid.New().String()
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
	`, eventID, tenantID, environmentID, eventType, payloadBytes, time.Now())

	return err
}

// SetWebhookEngine wires the webhook engine into the outbox processor so
// dispatched events are delivered to tenant webhook endpoints.
func (p *Processor) SetWebhookEngine(engine *webhook.Engine) {
	if proc, ok := p.outboxProc.(*DatabaseOutboxProcessor); ok {
		proc.SetWebhookEngine(engine)
	}
}

// randFloat64 returns a random float64 between 0 and 1
func randFloat64() float64 {
	// In production, use crypto/rand or math/rand with proper seeding
	return float64(time.Now().UnixNano()%1000) / 1000.0
}
