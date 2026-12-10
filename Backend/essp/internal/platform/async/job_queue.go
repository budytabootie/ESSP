package async

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/redis/go-redis/v9"
)

// DatabaseJobQueue implements JobQueue using PostgreSQL
type DatabaseJobQueue struct {
	db     *database.Pool
	log    *logger.Logger
	config ProcessorConfig
}

// NewDatabaseJobQueue creates a new database-backed job queue
func NewDatabaseJobQueue(db *database.Pool, log *logger.Logger, config ProcessorConfig) *DatabaseJobQueue {
	return &DatabaseJobQueue{db: db, log: log, config: config}
}

// Enqueue adds a job to the database queue
func (q *DatabaseJobQueue) Enqueue(ctx context.Context, job *Job) error {
	payloadBytes, err := json.Marshal(job.Payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	scheduledAt := job.ScheduledAt
	if scheduledAt == nil {
		now := time.Now()
		scheduledAt = &now
	}

	_, err = q.db.Exec(ctx, `
		INSERT INTO async_jobs (id, type, payload, priority, retries, max_retries, scheduled_at, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending', $8, $9)
		ON CONFLICT (id) DO UPDATE SET
			payload = EXCLUDED.payload,
			priority = EXCLUDED.priority,
			retries = EXCLUDED.retries,
			max_retries = EXCLUDED.max_retries,
			scheduled_at = EXCLUDED.scheduled_at,
			status = EXCLUDED.status,
			updated_at = EXCLUDED.updated_at
	`, job.ID, job.Type, payloadBytes, job.Priority, job.Retries, job.MaxRetries, scheduledAt, job.CreatedAt, job.UpdatedAt)

	return err
}

// Dequeue claims jobs for processing using FOR UPDATE SKIP LOCKED
func (q *DatabaseJobQueue) Dequeue(ctx context.Context, workerID string, batchSize int) ([]*Job, error) {
	now := time.Now()

	// First, claim jobs by updating their status and worker_id
	_, err := q.db.Exec(ctx, `
		UPDATE async_jobs
		SET status = 'processing', worker_id = $1, updated_at = $2
		WHERE id IN (
			SELECT id FROM async_jobs
			WHERE status = 'pending'
			  AND (scheduled_at IS NULL OR scheduled_at <= $2)
			ORDER BY priority DESC, scheduled_at ASC NULLS FIRST, created_at ASC
			LIMIT $3
			FOR UPDATE SKIP LOCKED
		)
	`, workerID, now, batchSize)
	if err != nil {
		return nil, fmt.Errorf("claim jobs: %w", err)
	}

	// Then retrieve the claimed jobs
	rows, err := q.db.Query(ctx, `
		SELECT id, type, payload, priority, retries, max_retries, scheduled_at, created_at, updated_at
		FROM async_jobs
		WHERE worker_id = $1 AND status = 'processing' AND updated_at = $2
		ORDER BY priority DESC, scheduled_at ASC NULLS FIRST, created_at ASC
	`, workerID, now)
	if err != nil {
		return nil, fmt.Errorf("query claimed jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*Job
	for rows.Next() {
		var job Job
		var payloadBytes []byte
		var scheduledAt sql.NullTime

		if err := rows.Scan(&job.ID, &job.Type, &payloadBytes, &job.Priority, &job.Retries, &job.MaxRetries, &scheduledAt, &job.CreatedAt, &job.UpdatedAt); err != nil {
			q.log.Error("failed to scan job", "error", err.Error())
			continue
		}

		if scheduledAt.Valid {
			job.ScheduledAt = &scheduledAt.Time
		}

		if err := json.Unmarshal(payloadBytes, &job.Payload); err != nil {
			q.log.Error("failed to unmarshal job payload", "error", err.Error())
			continue
		}

		jobs = append(jobs, &job)
	}

	return jobs, rows.Err()
}

// Complete marks a job as successfully completed
func (q *DatabaseJobQueue) Complete(ctx context.Context, jobID string) error {
	_, err := q.db.Exec(ctx, `
		UPDATE async_jobs
		SET status = 'completed', completed_at = $1, updated_at = $1
		WHERE id = $2
	`, time.Now(), jobID)
	return err
}

// Fail marks a job as failed, schedules retry if applicable
func (q *DatabaseJobQueue) Fail(ctx context.Context, jobID string, err error) error {
	errorMsg := err.Error()
	now := time.Now()

	// Get current retry count
	var retries, maxRetries int
	err = q.db.QueryRow(ctx, `SELECT retries, max_retries FROM async_jobs WHERE id = $1`, jobID).Scan(&retries, &maxRetries)
	if err != nil {
		return fmt.Errorf("get job retry info: %w", err)
	}

	if retries >= maxRetries {
		// Max retries exceeded, mark as permanently failed
		_, err = q.db.Exec(ctx, `
			UPDATE async_jobs
			SET status = 'failed', error = $1, completed_at = $2, updated_at = $2
			WHERE id = $3
		`, errorMsg, now, jobID)
	} else {
		// Persist the incremented retry count and schedule with exponential backoff
		// so retries actually advance (previously the in-memory increment was lost).
		nextRetries := retries + 1
		backoff := time.Duration(1<<uint(nextRetries-1)) * time.Second
		if backoff > 5*time.Minute {
			backoff = 5 * time.Minute
		}
		_, err = q.db.Exec(ctx, `
			UPDATE async_jobs
			SET status = 'pending', error = $1, retries = $2, scheduled_at = $3, updated_at = $4
			WHERE id = $5
		`, errorMsg, nextRetries, now.Add(backoff), now, jobID)
	}
	return err
}

// GetJob retrieves a job by ID
func (q *DatabaseJobQueue) GetJob(ctx context.Context, jobID string) (*Job, error) {
	var job Job
	var payloadBytes []byte
	var scheduledAt, completedAt sql.NullTime
	var workerID, errorMsg sql.NullString
	var status string

	err := q.db.QueryRow(ctx, `
		SELECT id, type, payload, priority, retries, max_retries, scheduled_at, status, worker_id, error, created_at, updated_at, completed_at
		FROM async_jobs WHERE id = $1
	`, jobID).Scan(&job.ID, &job.Type, &payloadBytes, &job.Priority, &job.Retries, &job.MaxRetries, &scheduledAt, &status, &workerID, &errorMsg, &job.CreatedAt, &job.UpdatedAt, &completedAt)

	if err != nil {
		return nil, err
	}

	if scheduledAt.Valid {
		job.ScheduledAt = &scheduledAt.Time
	}
	if completedAt.Valid {
		// completedAt not in Job struct, but could be added
	}

	if err := json.Unmarshal(payloadBytes, &job.Payload); err != nil {
		return nil, fmt.Errorf("unmarshal payload: %w", err)
	}

	return &job, nil
}

// RedisJobQueue implements JobQueue using Redis for distributed processing
type RedisJobQueue struct {
	client *redis.Client
	log    *logger.Logger
	config ProcessorConfig
}

// NewRedisJobQueue creates a new Redis-backed job queue
func NewRedisJobQueue(client *redis.Client, log *logger.Logger, config ProcessorConfig) *RedisJobQueue {
	return &RedisJobQueue{client: client, log: log, config: config}
}

// Enqueue adds a job to the Redis queue
func (q *RedisJobQueue) Enqueue(ctx context.Context, job *Job) error {
	payloadBytes, err := json.Marshal(job.Payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	jobData := map[string]interface{}{
		"id":           job.ID,
		"type":         job.Type,
		"payload":      string(payloadBytes),
		"priority":     job.Priority,
		"retries":      job.Retries,
		"max_retries":  job.MaxRetries,
		"scheduled_at": "",
		"status":       "pending",
		"created_at":   job.CreatedAt.Format(time.RFC3339),
		"updated_at":   job.UpdatedAt.Format(time.RFC3339),
	}

	if job.ScheduledAt != nil {
		jobData["scheduled_at"] = job.ScheduledAt.Format(time.RFC3339)
	}

	// Use sorted set for priority queue (score = -priority for descending, timestamp for FIFO)
	score := float64(-job.Priority)*1e12 + float64(job.CreatedAt.UnixNano())/1e9
	if job.ScheduledAt != nil {
		score = float64(job.ScheduledAt.UnixNano()) / 1e9
	}

	pipe := q.client.Pipeline()
	pipe.ZAdd(ctx, "async_jobs:queue", redis.Z{Score: score, Member: job.ID})
	pipe.HSet(ctx, "async_jobs:data:"+job.ID, jobData)
	_, err = pipe.Exec(ctx)

	return err
}

// Dequeue claims jobs for processing
func (q *RedisJobQueue) Dequeue(ctx context.Context, workerID string, batchSize int) ([]*Job, error) {
	now := float64(time.Now().UnixNano()) / 1e9

	// Use Lua script for atomic claim
	script := redis.NewScript(`
		local jobs = redis.call('ZRANGEBYSCORE', KEYS[1], '-inf', ARGV[1], 'LIMIT', 0, ARGV[2])
		if #jobs > 0 then
			redis.call('ZREM', KEYS[1], unpack(jobs))
			for _, jobId in ipairs(jobs) do
				redis.call('HSET', 'async_jobs:data:' .. jobId, 'status', 'processing', 'worker_id', ARGV[3], 'updated_at', ARGV[4])
			end
		end
		return jobs
	`)

	jobIDs, err := script.Run(ctx, q.client, []string{"async_jobs:queue"}, now, batchSize, workerID, now).Slice()
	if err != nil {
		return nil, fmt.Errorf("claim jobs: %w", err)
	}

	var jobs []*Job
	for _, jobID := range jobIDs {
		jobIDStr := jobID.(string)
		data, err := q.client.HGetAll(ctx, "async_jobs:data:"+jobIDStr).Result()
		if err != nil {
			q.log.Error("failed to get job data", "job_id", jobIDStr, "error", err.Error())
			continue
		}

		if len(data) == 0 {
			continue
		}

		job := &Job{
			ID:       jobIDStr,
			Type:     data["type"],
			Priority: 0,
			Retries:  0,
		}

		if p, ok := data["priority"]; ok {
			fmt.Sscanf(p, "%d", &job.Priority)
		}
		if r, ok := data["retries"]; ok {
			fmt.Sscanf(r, "%d", &job.Retries)
		}
		if mr, ok := data["max_retries"]; ok {
			fmt.Sscanf(mr, "%d", &job.MaxRetries)
		}
		if sa, ok := data["scheduled_at"]; ok && sa != "" {
			if t, err := time.Parse(time.RFC3339, sa); err == nil {
				job.ScheduledAt = &t
			}
		}
		if ca, ok := data["created_at"]; ok {
			if t, err := time.Parse(time.RFC3339, ca); err == nil {
				job.CreatedAt = t
			}
		}
		if ua, ok := data["updated_at"]; ok {
			if t, err := time.Parse(time.RFC3339, ua); err == nil {
				job.UpdatedAt = t
			}
		}

		if payload, ok := data["payload"]; ok {
			json.Unmarshal([]byte(payload), &job.Payload)
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}

// Complete marks a job as successfully completed
func (q *RedisJobQueue) Complete(ctx context.Context, jobID string) error {
	pipe := q.client.Pipeline()
	pipe.Del(ctx, "async_jobs:data:"+jobID)
	pipe.ZRem(ctx, "async_jobs:processing", jobID)
	_, err := pipe.Exec(ctx)
	return err
}

// Fail marks a job as failed, schedules retry if applicable
func (q *RedisJobQueue) Fail(ctx context.Context, jobID string, err error) error {
	data, err := q.client.HGetAll(ctx, "async_jobs:data:"+jobID).Result()
	if err != nil {
		return fmt.Errorf("get job data: %w", err)
	}

	if len(data) == 0 {
		return fmt.Errorf("job not found")
	}

	retries := 0
	maxRetries := 5
	if r, ok := data["retries"]; ok {
		fmt.Sscanf(r, "%d", &retries)
	}
	if mr, ok := data["max_retries"]; ok {
		fmt.Sscanf(mr, "%d", &maxRetries)
	}

	retries++
	now := time.Now()

	if retries >= maxRetries {
		// Max retries exceeded
		pipe := q.client.Pipeline()
		pipe.HSet(ctx, "async_jobs:data:"+jobID, "status", "failed", "error", err.Error(), "updated_at", now.Format(time.RFC3339), "retries", retries)
		pipe.ZRem(ctx, "async_jobs:queue", jobID)
		_, err = pipe.Exec(ctx)
	} else {
		// Schedule for retry with backoff
		backoff := time.Duration(1<<uint(retries-1)) * time.Second
		if backoff > 5*time.Minute {
			backoff = 5 * time.Minute
		}
		scheduledAt := now.Add(backoff)

		pipe := q.client.Pipeline()
		pipe.HSet(ctx, "async_jobs:data:"+jobID, "status", "pending", "error", err.Error(), "updated_at", now.Format(time.RFC3339), "retries", retries, "scheduled_at", scheduledAt.Format(time.RFC3339))
		pipe.ZAdd(ctx, "async_jobs:queue", redis.Z{Score: float64(scheduledAt.UnixNano()) / 1e9, Member: jobID})
		_, err = pipe.Exec(ctx)
	}

	return err
}

// GetJob retrieves a job by ID
func (q *RedisJobQueue) GetJob(ctx context.Context, jobID string) (*Job, error) {
	data, err := q.client.HGetAll(ctx, "async_jobs:data:"+jobID).Result()
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("job not found")
	}

	job := &Job{
		ID:       jobID,
		Type:     data["type"],
		Priority: 0,
		Retries:  0,
	}

	if p, ok := data["priority"]; ok {
		fmt.Sscanf(p, "%d", &job.Priority)
	}
	if r, ok := data["retries"]; ok {
		fmt.Sscanf(r, "%d", &job.Retries)
	}
	if mr, ok := data["max_retries"]; ok {
		fmt.Sscanf(mr, "%d", &job.MaxRetries)
	}
	if sa, ok := data["scheduled_at"]; ok && sa != "" {
		if t, err := time.Parse(time.RFC3339, sa); err == nil {
			job.ScheduledAt = &t
		}
	}
	if ca, ok := data["created_at"]; ok {
		if t, err := time.Parse(time.RFC3339, ca); err == nil {
			job.CreatedAt = t
		}
	}
	if ua, ok := data["updated_at"]; ok {
		if t, err := time.Parse(time.RFC3339, ua); err == nil {
			job.UpdatedAt = t
		}
	}

	if payload, ok := data["payload"]; ok {
		json.Unmarshal([]byte(payload), &job.Payload)
	}

	return job, nil
}
