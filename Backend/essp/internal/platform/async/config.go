package async

import (
	"context"
	"time"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/redis/go-redis/v9"
)

// ProcessorConfig holds configuration for the async processor
type ProcessorConfig struct {
	// PollInterval is how often to check for new jobs/events
	PollInterval time.Duration `yaml:"poll_interval"`

	// BatchSize is the maximum number of items to process in one batch
	BatchSize int `yaml:"batch_size"`

	// MaxRetries is the maximum number of retry attempts for failed jobs
	MaxRetries int `yaml:"max_retries"`

	// RetryBackoffBase is the base duration for exponential backoff
	RetryBackoffBase time.Duration `yaml:"retry_backoff_base"`

	// RetryBackoffMax is the maximum backoff duration
	RetryBackoffMax time.Duration `yaml:"retry_backoff_max"`

	// LockTTL is the TTL for distributed locks
	LockTTL time.Duration `yaml:"lock_ttl"`

	// EnableOutbox enables the outbox event processor
	EnableOutbox bool `yaml:"enable_outbox"`

	// EnableWebhooks enables the webhook delivery processor
	EnableWebhooks bool `yaml:"enable_webhooks"`

	// EnableScheduled enables the scheduled job processor
	EnableScheduled bool `yaml:"enable_scheduled"`
}

// DefaultProcessorConfig returns default configuration
func DefaultProcessorConfig() ProcessorConfig {
	return ProcessorConfig{
		PollInterval:      5 * time.Second,
		BatchSize:         100,
		MaxRetries:        5,
		RetryBackoffBase:  1 * time.Second,
		RetryBackoffMax:   5 * time.Minute,
		LockTTL:           30 * time.Second,
		EnableOutbox:      true,
		EnableWebhooks:    true,
		EnableScheduled:   true,
	}
}

// Job represents a unit of work to be processed asynchronously
type Job struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Payload     map[string]interface{} `json:"payload"`
	Priority    int                    `json:"priority"` // Higher = more urgent
	Retries     int                    `json:"retries"`
	MaxRetries  int                    `json:"max_retries"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty"` // For delayed execution
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// JobHandler processes a specific job type
type JobHandler interface {
	// Handle processes the job
	Handle(ctx context.Context, job *Job) error

	// JobType returns the job type this handler processes
	JobType() string
}

// JobQueue manages job enqueueing and dequeueing
type JobQueue interface {
	// Enqueue adds a job to the queue
	Enqueue(ctx context.Context, job *Job) error

	// Dequeue claims jobs for processing
	Dequeue(ctx context.Context, workerID string, batchSize int) ([]*Job, error)

	// Complete marks a job as successfully completed
	Complete(ctx context.Context, jobID string) error

	// Fail marks a job as failed, schedules retry if applicable
	Fail(ctx context.Context, jobID string, err error) error

	// GetJob retrieves a job by ID
	GetJob(ctx context.Context, jobID string) (*Job, error)
}

// OutboxProcessor processes outbox events for reliable event delivery
type OutboxProcessor interface {
	// ProcessOutboxEvents processes pending outbox events
	ProcessOutboxEvents(ctx context.Context) error
}

// EventPublisher publishes events to the outbox
type EventPublisher interface {
	// PublishEvent publishes an event to the outbox (to be processed by outbox processor)
	PublishEvent(ctx context.Context, tenantID string, eventType string, payload map[string]interface{}) error
}

// Processor manages all async processing
type Processor struct {
	config       ProcessorConfig
	db           *database.Pool
	log          *logger.Logger
	redis        *redis.Client
	jobQueue     JobQueue
	outboxProc   OutboxProcessor
	handlers     map[string]JobHandler
	workerID     string
	stopCh       chan struct{}
	processingCh chan struct{}
}