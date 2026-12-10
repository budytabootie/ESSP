package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/essp/essp/internal/core/webhook"
	"github.com/essp/essp/internal/infrastructure/config"
	"github.com/essp/essp/internal/infrastructure/database"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/essp/essp/internal/platform/async"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Load configuration
	cfg, err := config.Load("configs")
	if err != nil {
		panic("failed to load config: " + err.Error())
	}

	// Initialize logger
	log := logger.New(&cfg.Logging)
	log.Info("starting ESSP worker", "environment", cfg.App.Environment, "version", "dev")

	// Initialize database
	ctx := context.Background()
	db, err := database.NewPool(ctx, &cfg.Database, log)
	if err != nil {
		log.Error("failed to connect to database", "error", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	// Initialize Redis (optional, used for distributed locking and job queue)
	var redisClient *redis.Client
	if cfg.Redis.Host != "" {
		redisClient = redis.NewClient(&redis.Options{
			Addr:     cfg.Redis.Addr(),
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
			PoolSize: cfg.Redis.PoolSize,
		})
		if err := redisClient.Ping(ctx).Err(); err != nil {
			log.Warn("redis connection failed, continuing without distributed coordination", "error", err.Error())
			redisClient = nil
		} else {
			log.Info("redis connected", "host", cfg.Redis.Host, "port", cfg.Redis.Port)
			defer redisClient.Close()
		}
	}

	// Initialize async processor
	processor := async.NewProcessor(db, log, redisClient, async.ProcessorConfig{
		PollInterval:     cfg.Async.PollInterval,
		BatchSize:        cfg.Async.BatchSize,
		MaxRetries:       cfg.Async.MaxRetries,
		RetryBackoffBase: cfg.Async.RetryBackoffBase,
		RetryBackoffMax:  cfg.Async.RetryBackoffMax,
		LockTTL:          cfg.Async.LockTTL,
		EnableOutbox:     cfg.Async.EnableOutbox,
		EnableWebhooks:   cfg.Async.EnableWebhooks,
		EnableScheduled:  cfg.Async.EnableScheduled,
	})

	// Wire the webhook engine so dispatched outbox events reach tenant endpoints
	if cfg.Async.EnableWebhooks {
		processor.SetWebhookEngine(webhook.NewEngine(db, log))
	}

	// Start processor
	if err := processor.Start(ctx); err != nil {
		log.Error("failed to start processor", "error", err.Error())
		os.Exit(1)
	}

	log.Info("worker started")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down worker...")

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := processor.Stop(shutdownCtx); err != nil {
		log.Error("worker forced to shutdown", "error", err.Error())
		os.Exit(1)
	}

	log.Info("worker exited")
}
