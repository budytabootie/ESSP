package config

import (
	"os"
	"path/filepath"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds all application configuration
type Config struct {
	App       AppConfig       `yaml:"app"`
	Database  DatabaseConfig  `yaml:"database"`
	Redis     RedisConfig     `yaml:"redis"`
	Auth      AuthConfig      `yaml:"auth"`
	Admin     AdminConfig     `yaml:"admin"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
	Logging   LoggingConfig   `yaml:"logging"`
	Scenario  ScenarioConfig  `yaml:"scenario"`
	Webhook   WebhookConfig   `yaml:"webhook"`
	Idempotency IdempotencyConfig `yaml:"idempotency"`
	Async     AsyncConfig     `yaml:"async"`
}

type AppConfig struct {
	Name         string        `yaml:"name"`
	Environment  string        `yaml:"environment"`
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
}

type DatabaseConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	User            string        `yaml:"user"`
	Password        string        `yaml:"password"`
	Name            string        `yaml:"name"`
	SSLMode         string        `yaml:"ssl_mode"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time"`
}

func (d *DatabaseConfig) DSN() string {
	return "postgres://" + d.User + ":" + d.Password + "@" + d.Host + ":" + strconv.Itoa(d.Port) + "/" + d.Name + "?sslmode=" + d.SSLMode
}

type RedisConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	Password     string        `yaml:"password"`
	DB           int           `yaml:"db"`
	PoolSize     int           `yaml:"pool_size"`
	MinIdleConns int           `yaml:"min_idle_conns"`
	DialTimeout  time.Duration `yaml:"dial_timeout"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

func (r *RedisConfig) Addr() string {
	return r.Host + ":" + strconv.Itoa(r.Port)
}

type AuthConfig struct {
	APIKeyHashCost     int      `yaml:"api_key_hash_cost"`
	APIKeyPrefixLength int      `yaml:"api_key_prefix_length"`
	DefaultScopes      []string `yaml:"default_scopes"`
}

type AdminConfig struct {
	Token string `yaml:"token"`
}

type RateLimitConfig struct {
	Enabled            bool `yaml:"enabled"`
	RequestsPerMinute  int  `yaml:"requests_per_minute"`
	Burst              int  `yaml:"burst"`
}

type LoggingConfig struct {
	Level     string `yaml:"level"`
	Format    string `yaml:"format"`
	AddSource bool   `yaml:"add_source"`
}

type ScenarioConfig struct {
	DefaultModuleScenarios map[string]string `yaml:"default_module_scenarios"`
}

type WebhookConfig struct {
	MaxRetries      int           `yaml:"max_retries"`
	BaseBackoff     time.Duration `yaml:"base_backoff"`
	MaxBackoff      time.Duration `yaml:"max_backoff"`
	Timeout         time.Duration `yaml:"timeout"`
	SignatureHeader string        `yaml:"signature_header"`
	TimestampHeader string        `yaml:"timestamp_header"`
	Tolerance       time.Duration `yaml:"tolerance"`
}

type IdempotencyConfig struct {
	TTL             time.Duration `yaml:"ttl"`
	CleanupInterval time.Duration `yaml:"cleanup_interval"`
}

type AsyncConfig struct {
	PollInterval      time.Duration `yaml:"poll_interval"`
	BatchSize         int           `yaml:"batch_size"`
	MaxRetries        int           `yaml:"max_retries"`
	RetryBackoffBase  time.Duration `yaml:"retry_backoff_base"`
	RetryBackoffMax   time.Duration `yaml:"retry_backoff_max"`
	LockTTL           time.Duration `yaml:"lock_ttl"`
	EnableOutbox      bool          `yaml:"enable_outbox"`
	EnableWebhooks    bool          `yaml:"enable_webhooks"`
	EnableScheduled   bool          `yaml:"enable_scheduled"`
}

// Load reads configuration from YAML files
func Load(configDir string) (*Config, error) {
	cfg := &Config{}

	// Load base config
	basePath := filepath.Join(configDir, "config.yaml")
	if err := loadYAML(basePath, cfg); err != nil {
		return nil, err
	}

	// Load environment-specific override
	env := os.Getenv("ESSP_ENV")
	if env == "" {
		env = cfg.App.Environment
	}
	envPath := filepath.Join(configDir, env+".yaml")
	if _, err := os.Stat(envPath); err == nil {
		if err := loadYAML(envPath, cfg); err != nil {
			return nil, err
		}
	}

	// Override from environment variables
	applyEnvOverrides(cfg)

	return cfg, nil
}

func loadYAML(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, cfg)
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("ESSP_ENV"); v != "" {
		cfg.App.Environment = v
	}
	if v := os.Getenv("ESSP_DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("ESSP_DB_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Database.Port = n
		}
	}
	if v := os.Getenv("ESSP_DB_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("ESSP_DB_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("ESSP_DB_NAME"); v != "" {
		cfg.Database.Name = v
	}
	if v := os.Getenv("ESSP_DB_SSL_MODE"); v != "" {
		cfg.Database.SSLMode = v
	}
	if v := os.Getenv("ESSP_REDIS_HOST"); v != "" {
		cfg.Redis.Host = v
	}
	if v := os.Getenv("ESSP_REDIS_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Redis.Port = n
		}
	}
	if v := os.Getenv("ESSP_REDIS_PASSWORD"); v != "" {
		cfg.Redis.Password = v
	}
	if v := os.Getenv("ESSP_LOG_LEVEL"); v != "" {
		cfg.Logging.Level = v
	}
	if v := os.Getenv("ESSP_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.App.Port = n
		}
	}
	if v := os.Getenv("ESSP_ADMIN_TOKEN"); v != "" {
		cfg.Admin.Token = v
	}
}