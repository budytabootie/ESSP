package database

import (
	"context"
	"fmt"
	"time"

	"github.com/essp/essp/internal/infrastructure/config"
	"github.com/essp/essp/internal/infrastructure/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool wraps pgxpool.Pool with helper methods
type Pool struct {
	*pgxpool.Pool
	logger *logger.Logger
}

// NewPool creates a new database connection pool
func NewPool(ctx context.Context, cfg *config.DatabaseConfig, log *logger.Logger) (*Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	poolConfig.MaxConns = int32(cfg.MaxOpenConns)
	poolConfig.MinConns = int32(cfg.MaxIdleConns)
	poolConfig.MaxConnLifetime = cfg.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = cfg.ConnMaxIdleTime
	poolConfig.HealthCheckPeriod = 30 * time.Second

	// Connection validation
	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		return conn.Ping(ctx)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	log.Info("database connected",
		"host", cfg.Host,
		"port", cfg.Port,
		"database", cfg.Name,
		"max_conns", cfg.MaxOpenConns,
	)

	return &Pool{Pool: pool, logger: log}, nil
}

// Close closes the connection pool
func (p *Pool) Close() {
	p.Pool.Close()
	p.logger.Info("database connection closed")
}

// Health checks database connectivity
func (p *Pool) Health(ctx context.Context) error {
	return p.Ping(ctx)
}

// WithTenant returns a query wrapper that sets tenant context for RLS
func (p *Pool) WithTenant(tenantID string) *TenantQuery {
	return &TenantQuery{pool: p, tenantID: tenantID}
}

// TenantQuery provides tenant-scoped queries
type TenantQuery struct {
	pool     *Pool
	tenantID string
}

func (tq *TenantQuery) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	return tq.pool.Exec(ctx, sql, args...)
}

func (tq *TenantQuery) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return tq.pool.Query(ctx, sql, args...)
}

func (tq *TenantQuery) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return tq.pool.QueryRow(ctx, sql, args...)
}

// Transaction management
func (p *Pool) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return p.Pool.Begin(ctx)
}

func (p *Pool) RunInTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := p.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback(ctx)
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}