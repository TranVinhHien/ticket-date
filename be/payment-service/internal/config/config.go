package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App              AppMetadataConfig      `mapstructure:"app"`
	HttpServer       HttpServerConfig       `mapstructure:"http_server"`
	GRPCClient       GRPCClientConfig       `mapstructure:"grpc_client"`
	Logger           LoggerConfig           `mapstructure:"logger"`
	Kafka            KafkaConfig            `mapstructure:"kafka"`
	CockroachDB      CockroachConfig        `mapstructure:"cockroach_db"`
	Token            TokenConfig            `mapstructure:"token"`
	Redis            RedisConfig            `mapstructure:"redis"`
	ExternalServices ExternalServicesConfig `mapstructure:"external_services"`
	AWS              AWSConfig              `mapstructure:"aws"`
	Cron             CronConfig             `mapstructure:"cron"`
	SePay            SePayConfig            `mapstructure:"sepay"`
}

type AppMetadataConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
}

type HttpServerConfig struct {
	Host         string   `mapstructure:"host"`
	Port         int      `mapstructure:"port"`
	GRPCPort     int      `mapstructure:"grpc_port"`
	AllowOrigins []string `mapstructure:"allow_origins"`
	AllowMethods []string `mapstructure:"allow_methods"`
	AllowHeaders []string `mapstructure:"allow_headers"`
	Mode         string   `mapstructure:"mode"`
	LogLevel     string   `mapstructure:"log_level"`
}

type GRPCClientConfig struct {
	InventoryHost string `mapstructure:"inventory_host"`
	InventoryPort int    `mapstructure:"inventory_port"`
	EventHost     string `mapstructure:"event_host"`
	EventPort     int    `mapstructure:"event_port"`
	OrderHost     string `mapstructure:"order_host"`
	OrderPort     int    `mapstructure:"order_port"`
}

type LoggerConfig struct {
	Level string `mapstructure:"level"`
}

type KafkaConfig struct {
	Brokers            []string      `mapstructure:"brokers"`
	ClientID           string        `mapstructure:"client_id"`
	GroupID            string        `mapstructure:"group_id"`
	MaxRetries         int           `mapstructure:"max_retries"`
	RetryBackoff       time.Duration `mapstructure:"retry_backoff"`
	DLQEnabled         bool          `mapstructure:"dlq_enabled"`
	DLQSuffix          string        `mapstructure:"dlq_suffix"`
	Compression        string        `mapstructure:"compression"`
	BatchMaxBytes      int32         `mapstructure:"batch_max_bytes"`
	LingerMs           int           `mapstructure:"linger_ms"`
	MaxBufferedRecords int           `mapstructure:"max_buffered_records"`
	AllowAutoTopic     bool          `mapstructure:"allow_auto_topic"`
}

type CockroachConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	DBName          string        `mapstructure:"db_name"`
	SSLMode         string        `mapstructure:"ssl_mode"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	LogLevel        string        `mapstructure:"log_level"`
}

type TokenConfig struct {
	Secret                     string `mapstructure:"secret"`
	AccessTokenExpirationTime  int    `mapstructure:"access_token_expiration_time"`
	RefreshTokenExpirationTime int    `mapstructure:"refresh_token_expiration_time"`
}

type RedisConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	PoolSize     int           `mapstructure:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns"`
	DialTimeout  time.Duration `mapstructure:"dial_timeout"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type ExternalServicesConfig struct {
	// Add fields if needed
}

type AWSConfig struct {
	Region          string `mapstructure:"region"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	BucketName      string `mapstructure:"bucket_name"`
}

type CronJobConfig struct {
	Enabled  bool          `mapstructure:"enabled"`
	Interval time.Duration `mapstructure:"interval"`
	Batch    int32         `mapstructure:"batch"`
}

type CronConfig struct {
	Enabled        bool          `mapstructure:"enabled"`
	Reconciliation CronJobConfig `mapstructure:"reconciliation"`
}

type SePayConfig struct {
	Env              string        `mapstructure:"env"`
	APIBaseURL       string        `mapstructure:"api_base_url"`
	APIKey           string        `mapstructure:"api_key"`
	WebhookSecret    string        `mapstructure:"webhook_secret"`
	BankCode         string        `mapstructure:"bank_code"`
	AccountNumber    string        `mapstructure:"account_number"`
	PayCodePrefix    string        `mapstructure:"pay_code_prefix"`
	PayCodeRandomLen int           `mapstructure:"pay_code_random_len"`
	VietQRBaseURL    string        `mapstructure:"vietqr_base_url"`
	VietQRTemplate   string        `mapstructure:"vietqr_template"`
	BankMemoPrefix   string        `mapstructure:"bank_memo_prefix"`
	WebhookMaxSkew   time.Duration `mapstructure:"webhook_max_skew"`
}

var App Config

// ResolveConfigFile finds the order service configuration file path.
func ResolveConfigFile(customPath string) string {
	if customPath != "" {
		return customPath
	}
	if envPath := os.Getenv("CONFIG_FILE"); envPath != "" {
		return envPath
	}
	if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		return envPath
	}
	if envPath := os.Getenv("APP_CONFIG"); envPath != "" {
		return envPath
	}

	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = os.Getenv("ENV")
	}
	if appEnv == "" {
		appEnv = "development"
	}

	candidates := []string{
		fmt.Sprintf("app.%s.yaml", appEnv),
		fmt.Sprintf("./config/app.%s.yaml", appEnv),
		"app.yaml",
		"./config/app.yaml",
		"/etc/payment-service/app.yaml",
		fmt.Sprintf("./payment/app.%s.yaml", appEnv),
		fmt.Sprintf("../payment/app.%s.yaml", appEnv),
		fmt.Sprintf("../app.%s.yaml", appEnv),
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}

	return candidates[0]
}

// LoadConfig loads the order service configuration from file and environment variables.
func LoadConfig(path string) (*Config, error) {
	v := viper.New()
	targetPath := ResolveConfigFile(path)
	v.SetConfigFile(targetPath)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()

	// Default values
	v.SetDefault("app.name", "payment")
	v.SetDefault("app.version", "v1.0.0")
	v.SetDefault("http_server.host", "0.0.0.0")
	v.SetDefault("http_server.port", 8084)
	v.SetDefault("http_server.grpc_port", 50054)
	v.SetDefault("http_server.mode", "debug")
	v.SetDefault("http_server.log_level", "info")
	v.SetDefault("cockroach_db.host", "localhost")
	v.SetDefault("cockroach_db.port", 5432)
	v.SetDefault("cockroach_db.user", "postgres")
	v.SetDefault("cockroach_db.password", "postgres")
	v.SetDefault("cockroach_db.db_name", "ticket")
	v.SetDefault("cockroach_db.ssl_mode", "disable")
	v.SetDefault("cockroach_db.max_open_conns", 25)
	v.SetDefault("cockroach_db.max_idle_conns", 5)
	v.SetDefault("cockroach_db.conn_max_lifetime", time.Hour)
	v.SetDefault("token.secret", "change-me-to-a-long-random-secret")
	v.SetDefault("token.access_token_expiration_time", 3600)
	v.SetDefault("token.refresh_token_expiration_time", 86400)
	v.SetDefault("redis.host", "localhost")
	v.SetDefault("redis.port", 6379)
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("redis.pool_size", 20)
	v.SetDefault("redis.min_idle_conns", 5)
	v.SetDefault("redis.dial_timeout", 5*time.Second)
	v.SetDefault("redis.read_timeout", 3*time.Second)
	v.SetDefault("redis.write_timeout", 3*time.Second)
	v.SetDefault("cron.enabled", false)
	v.SetDefault("kafka.group_id", "payment-service-group")
	v.SetDefault("kafka.max_retries", 3)
	v.SetDefault("kafka.retry_backoff", 500*time.Millisecond)
	v.SetDefault("kafka.dlq_enabled", true)
	v.SetDefault("kafka.dlq_suffix", ".dlq")

	// Bind environment variables for Docker Compose and K8s Secrets
	_ = v.BindEnv("http_server.port", "PORT", "SERVER_PORT", "HTTP_SERVER_PORT")
	_ = v.BindEnv("http_server.host", "HOST", "SERVER_HOST", "HTTP_SERVER_HOST")
	_ = v.BindEnv("http_server.mode", "GIN_MODE", "HTTP_SERVER_MODE")
	_ = v.BindEnv("cockroach_db.host", "DB_HOST", "COCKROACH_DB_HOST", "DATABASE_HOST", "POSTGRES_HOST")
	_ = v.BindEnv("cockroach_db.port", "DB_PORT", "COCKROACH_DB_PORT", "DATABASE_PORT", "POSTGRES_PORT")
	_ = v.BindEnv("cockroach_db.user", "DB_USER", "COCKROACH_DB_USER", "DATABASE_USER", "POSTGRES_USER")
	_ = v.BindEnv("cockroach_db.password", "DB_PASSWORD", "COCKROACH_DB_PASSWORD", "DATABASE_PASSWORD", "POSTGRES_PASSWORD")
	_ = v.BindEnv("cockroach_db.db_name", "DB_NAME", "COCKROACH_DB_NAME", "DATABASE_NAME", "POSTGRES_DB")
	_ = v.BindEnv("cockroach_db.ssl_mode", "DB_SSLMODE", "COCKROACH_DB_SSLMODE")
	_ = v.BindEnv("token.secret", "JWT_SECRET", "TOKEN_SECRET")
	_ = v.BindEnv("token.access_token_expiration_time", "ACCESS_TOKEN_EXPIRATION_TIME")
	_ = v.BindEnv("token.refresh_token_expiration_time", "REFRESH_TOKEN_EXPIRATION_TIME")
	_ = v.BindEnv("redis.host", "REDIS_HOST")
	_ = v.BindEnv("redis.port", "REDIS_PORT")
	_ = v.BindEnv("redis.password", "REDIS_PASSWORD")
	_ = v.BindEnv("redis.db", "REDIS_DB")
	_ = v.BindEnv("grpc_client.inventory_host", "INVENTORY_GRPC_HOST")
	_ = v.BindEnv("grpc_client.inventory_port", "INVENTORY_GRPC_PORT")
	_ = v.BindEnv("grpc_client.event_host", "EVENT_GRPC_HOST")
	_ = v.BindEnv("grpc_client.event_port", "EVENT_GRPC_PORT")
	_ = v.BindEnv("grpc_client.order_host", "ORDER_GRPC_HOST")
	_ = v.BindEnv("grpc_client.order_port", "ORDER_GRPC_PORT")
	_ = v.BindEnv("sepay.env", "SEPAY_ENV")
	_ = v.BindEnv("sepay.api_base_url", "SEPAY_API_BASE_URL")
	_ = v.BindEnv("sepay.api_key", "SEPAY_API_KEY")
	_ = v.BindEnv("sepay.webhook_secret", "SEPAY_WEBHOOK_SECRET")
	_ = v.BindEnv("sepay.bank_code", "SEPAY_BANK_CODE")
	_ = v.BindEnv("sepay.account_number", "SEPAY_ACCOUNT_NUMBER")
	_ = v.BindEnv("sepay.pay_code_prefix", "SEPAY_PAYCODE_PREFIX")
	_ = v.BindEnv("sepay.vietqr_template", "SEPAY_VIETQR_TEMPLATE")
	_ = v.BindEnv("sepay.bank_memo_prefix", "SEPAY_BANK_MEMO_PREFIX")
	_ = v.BindEnv("aws.region", "AWS_REGION")
	_ = v.BindEnv("aws.access_key_id", "AWS_ACCESS_KEY_ID")
	_ = v.BindEnv("aws.secret_access_key", "AWS_SECRET_ACCESS_KEY")
	_ = v.BindEnv("aws.bucket_name", "AWS_BUCKET_NAME", "S3_BUCKET_NAME")
	_ = v.BindEnv("cron.enabled", "CRON_ENABLED")
	_ = v.BindEnv("cron.pending_orders.enabled", "CRON_PENDING_ORDERS_ENABLED")
	_ = v.BindEnv("cron.pending_orders.interval", "CRON_PENDING_ORDERS_INTERVAL")
	_ = v.BindEnv("cron.pending_orders.batch", "CRON_PENDING_ORDERS_BATCH")

	if err := v.ReadInConfig(); err != nil {
		if !os.IsNotExist(err) && !strings.Contains(err.Error(), "no such file") {
			return nil, fmt.Errorf("failed to read order service config file '%s': %w", targetPath, err)
		}
	}

	var conf Config
	if err := v.Unmarshal(&conf); err != nil {
		return nil, fmt.Errorf("failed to unmarshal order service config: %w", err)
	}

	return &conf, nil
}

// Load initializes the global App config using automatic path resolution.
func Load() error {
	conf, err := LoadConfig("")
	if err != nil {
		return err
	}
	App = *conf
	return nil
}
