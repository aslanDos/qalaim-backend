package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Mode identifies the executable loading the configuration so validation can
// enforce only the environment variables required by that process.
type Mode string

const (
	ModeAPI     Mode = "api"
	ModeWorker  Mode = "worker"
	ModeMigrate Mode = "migrate"
)

// Config holds typed application configuration loaded from environment variables.
type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Database DatabaseConfig
	Logger   LoggerConfig
	Worker   WorkerConfig
	Auth     AuthConfig
	S3       S3Config
}

// S3Config holds S3-compatible object storage configuration (e.g., AWS S3 or MinIO).
type S3Config struct {
	Endpoint      string
	Region        string
	Bucket        string
	AccessKey     string
	SecretKey     string
	PublicBaseURL string
	UsePathStyle  bool
	MaxImageBytes int64
}

// Enabled reports whether object storage is configured.
func (s S3Config) Enabled() bool {
	return strings.TrimSpace(s.Bucket) != ""
}

// AuthConfig holds JWT and password hashing configuration.
type AuthConfig struct {
	JWTSecret       string
	JWTIssuer       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	BcryptCost      int
}

// AppConfig holds general application metadata and lifecycle settings.
type AppConfig struct {
	Name            string
	Environment     string
	ShutdownTimeout time.Duration
}

// IsDevelopment reports whether the application runs in development mode.
func (a AppConfig) IsDevelopment() bool {
	return a.Environment == "development"
}

// IsProduction reports whether the application runs in production mode.
func (a AppConfig) IsProduction() bool {
	return a.Environment == "production"
}

// HTTPConfig holds HTTP server, middleware, and documentation settings.
type HTTPConfig struct {
	Host               string
	Port               int
	ReadTimeout        time.Duration
	ReadHeaderTimeout  time.Duration
	WriteTimeout       time.Duration
	IdleTimeout        time.Duration
	MaxBodyBytes       int64
	CORSAllowedOrigins []string
	SwaggerEnabled     bool
}

// Address returns the TCP listen address in host:port form.
func (h HTTPConfig) Address() string {
	return fmt.Sprintf("%s:%d", h.Host, h.Port)
}

// DatabaseConfig holds PostgreSQL connection and pool settings.
type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	HealthTimeout   time.Duration
}

// LoggerConfig holds structured logging settings.
type LoggerConfig struct {
	Level  string
	Format string
}

// WorkerConfig holds background job worker settings.
type WorkerConfig struct {
	Enabled         bool
	MaxJobs         int
	ShutdownTimeout time.Duration
}

// Load reads configuration from environment variables and validates it for the given mode.
func Load(mode Mode) (Config, error) {
	return loadFromLookup(mode, os.LookupEnv)
}

type lookupEnvFunc func(string) (string, bool)

func loadFromLookup(mode Mode, lookup lookupEnvFunc) (Config, error) {
	var errs []error

	appEnv := getString(lookup, "APP_ENV", "development")
	defaultLogLevel := "info"
	defaultLogFormat := "json"
	if appEnv == "development" {
		defaultLogLevel = "debug"
		defaultLogFormat = "text"
	}

	cfg := Config{
		App: AppConfig{
			Name:            getString(lookup, "APP_NAME", "qalaim-backend"),
			Environment:     appEnv,
			ShutdownTimeout: getDuration(lookup, "SHUTDOWN_TIMEOUT", 15*time.Second, &errs),
		},
		HTTP: HTTPConfig{
			Host:               getString(lookup, "HTTP_HOST", "0.0.0.0"),
			Port:               getInt(lookup, "HTTP_PORT", 8080, &errs),
			ReadTimeout:        getDuration(lookup, "HTTP_READ_TIMEOUT", 15*time.Second, &errs),
			ReadHeaderTimeout:  getDuration(lookup, "HTTP_READ_HEADER_TIMEOUT", 5*time.Second, &errs),
			WriteTimeout:       getDuration(lookup, "HTTP_WRITE_TIMEOUT", 15*time.Second, &errs),
			IdleTimeout:        getDuration(lookup, "HTTP_IDLE_TIMEOUT", 60*time.Second, &errs),
			MaxBodyBytes:       getInt64(lookup, "HTTP_MAX_BODY_BYTES", 1<<20, &errs),
			CORSAllowedOrigins: getCSV(lookup, "HTTP_CORS_ALLOWED_ORIGINS", defaultCORSOrigins(appEnv)),
			SwaggerEnabled:     getBool(lookup, "HTTP_SWAGGER_ENABLED", appEnv == "development", &errs),
		},
		Database: DatabaseConfig{
			URL:             getString(lookup, "DATABASE_URL", ""),
			MaxConns:        getInt32(lookup, "DB_MAX_CONNS", 20, &errs),
			MinConns:        getInt32(lookup, "DB_MIN_CONNS", 2, &errs),
			MaxConnLifetime: getDuration(lookup, "DB_MAX_CONN_LIFETIME", time.Hour, &errs),
			MaxConnIdleTime: getDuration(lookup, "DB_MAX_CONN_IDLE_TIME", 30*time.Minute, &errs),
			HealthTimeout:   getDuration(lookup, "DB_HEALTH_TIMEOUT", 3*time.Second, &errs),
		},
		Logger: LoggerConfig{
			Level:  strings.ToLower(getString(lookup, "LOG_LEVEL", defaultLogLevel)),
			Format: strings.ToLower(getString(lookup, "LOG_FORMAT", defaultLogFormat)),
		},
		Worker: WorkerConfig{
			Enabled:         getBool(lookup, "WORKER_ENABLED", true, &errs),
			MaxJobs:         getInt(lookup, "WORKER_MAX_JOBS", 10, &errs),
			ShutdownTimeout: getDuration(lookup, "WORKER_SHUTDOWN_TIMEOUT", 15*time.Second, &errs),
		},
		Auth: AuthConfig{
			JWTSecret:       getString(lookup, "AUTH_JWT_SECRET", ""),
			JWTIssuer:       getString(lookup, "AUTH_JWT_ISSUER", "qalaim-backend"),
			AccessTokenTTL:  getDuration(lookup, "AUTH_ACCESS_TOKEN_TTL", 15*time.Minute, &errs),
			RefreshTokenTTL: getDuration(lookup, "AUTH_REFRESH_TOKEN_TTL", 720*time.Hour, &errs),
			BcryptCost:      getInt(lookup, "AUTH_BCRYPT_COST", 12, &errs),
		},
		S3: loadS3Config(lookup, &errs),
	}

	if err := validate(mode, cfg); err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}

	return cfg, nil
}

func validate(mode Mode, cfg Config) error {
	var errs []error

	if strings.TrimSpace(cfg.App.Name) == "" {
		errs = append(errs, errors.New("APP_NAME must not be empty"))
	}

	switch cfg.App.Environment {
	case "development", "staging", "production", "test":
	default:
		errs = append(errs, fmt.Errorf("APP_ENV must be one of development, staging, production, test (got %q)", cfg.App.Environment))
	}

	if cfg.App.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("SHUTDOWN_TIMEOUT must be greater than 0"))
	}

	switch cfg.Logger.Level {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error (got %q)", cfg.Logger.Level))
	}

	switch cfg.Logger.Format {
	case "text", "json":
	default:
		errs = append(errs, fmt.Errorf("LOG_FORMAT must be one of text, json (got %q)", cfg.Logger.Format))
	}

	if err := validateDatabase(cfg.Database); err != nil {
		errs = append(errs, err)
	}

	if mode == ModeAPI {
		if err := validateHTTP(cfg.HTTP); err != nil {
			errs = append(errs, err)
		}
		if err := validateAuth(cfg.Auth, cfg.App.IsProduction()); err != nil {
			errs = append(errs, err)
		}
		if err := validateS3(cfg.S3); err != nil {
			errs = append(errs, err)
		}
	}

	if mode == ModeWorker {
		if cfg.Worker.MaxJobs < 1 {
			errs = append(errs, errors.New("WORKER_MAX_JOBS must be at least 1"))
		}
		if cfg.Worker.ShutdownTimeout <= 0 {
			errs = append(errs, errors.New("WORKER_SHUTDOWN_TIMEOUT must be greater than 0"))
		}
	}

	return errors.Join(errs...)
}

func validateDatabase(db DatabaseConfig) error {
	var errs []error

	if strings.TrimSpace(db.URL) == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	} else {
		parsed, err := url.Parse(db.URL)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			errs = append(errs, errors.New("DATABASE_URL must be a valid PostgreSQL connection URL"))
		}
	}

	if db.MaxConns < 1 {
		errs = append(errs, errors.New("DB_MAX_CONNS must be at least 1"))
	}
	if db.MinConns < 0 {
		errs = append(errs, errors.New("DB_MIN_CONNS must not be negative"))
	}
	if db.MinConns > db.MaxConns {
		errs = append(errs, errors.New("DB_MIN_CONNS must not exceed DB_MAX_CONNS"))
	}
	if db.MaxConnLifetime <= 0 {
		errs = append(errs, errors.New("DB_MAX_CONN_LIFETIME must be greater than 0"))
	}
	if db.MaxConnIdleTime <= 0 {
		errs = append(errs, errors.New("DB_MAX_CONN_IDLE_TIME must be greater than 0"))
	}
	if db.HealthTimeout <= 0 {
		errs = append(errs, errors.New("DB_HEALTH_TIMEOUT must be greater than 0"))
	}

	return errors.Join(errs...)
}

func validateHTTP(httpCfg HTTPConfig) error {
	var errs []error

	if strings.TrimSpace(httpCfg.Host) == "" {
		errs = append(errs, errors.New("HTTP_HOST must not be empty"))
	}
	if httpCfg.Port < 1 || httpCfg.Port > 65535 {
		errs = append(errs, errors.New("HTTP_PORT must be between 1 and 65535"))
	}
	if httpCfg.ReadTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_READ_TIMEOUT must be greater than 0"))
	}
	if httpCfg.ReadHeaderTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_READ_HEADER_TIMEOUT must be greater than 0"))
	}
	if httpCfg.WriteTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_WRITE_TIMEOUT must be greater than 0"))
	}
	if httpCfg.IdleTimeout <= 0 {
		errs = append(errs, errors.New("HTTP_IDLE_TIMEOUT must be greater than 0"))
	}
	if httpCfg.MaxBodyBytes < 1 {
		errs = append(errs, errors.New("HTTP_MAX_BODY_BYTES must be greater than 0"))
	}

	return errors.Join(errs...)
}

func validateAuth(authCfg AuthConfig, isProduction bool) error {
	var errs []error

	if strings.TrimSpace(authCfg.JWTSecret) == "" {
		errs = append(errs, errors.New("AUTH_JWT_SECRET is required"))
	} else if isProduction && len(authCfg.JWTSecret) < 32 {
		errs = append(errs, errors.New("AUTH_JWT_SECRET must be at least 32 characters in production"))
	}

	if strings.TrimSpace(authCfg.JWTIssuer) == "" {
		errs = append(errs, errors.New("AUTH_JWT_ISSUER must not be empty"))
	}
	if authCfg.AccessTokenTTL <= 0 {
		errs = append(errs, errors.New("AUTH_ACCESS_TOKEN_TTL must be greater than 0"))
	}
	if authCfg.RefreshTokenTTL <= 0 {
		errs = append(errs, errors.New("AUTH_REFRESH_TOKEN_TTL must be greater than 0"))
	}
	if authCfg.BcryptCost < 4 || authCfg.BcryptCost > 31 {
		errs = append(errs, errors.New("AUTH_BCRYPT_COST must be between 4 and 31"))
	}

	return errors.Join(errs...)
}

func loadS3Config(lookup lookupEnvFunc, errs *[]error) S3Config {
	endpoint := getString(lookup, "S3_ENDPOINT", "")
	return S3Config{
		Endpoint:      endpoint,
		Region:        getString(lookup, "S3_REGION", "us-east-1"),
		Bucket:        getString(lookup, "S3_BUCKET", ""),
		AccessKey:     getString(lookup, "S3_ACCESS_KEY", ""),
		SecretKey:     getString(lookup, "S3_SECRET_KEY", ""),
		PublicBaseURL: getString(lookup, "S3_PUBLIC_BASE_URL", ""),
		UsePathStyle:  getBool(lookup, "S3_USE_PATH_STYLE", endpoint != "", errs),
		MaxImageBytes: getInt64(lookup, "S3_MAX_IMAGE_BYTES", 5<<20, errs),
	}
}

func validateS3(s3Cfg S3Config) error {
	if !s3Cfg.Enabled() {
		return nil
	}

	var errs []error
	if strings.TrimSpace(s3Cfg.Region) == "" {
		errs = append(errs, errors.New("S3_REGION is required when S3_BUCKET is set"))
	}
	if strings.TrimSpace(s3Cfg.AccessKey) == "" {
		errs = append(errs, errors.New("S3_ACCESS_KEY is required when S3_BUCKET is set"))
	}
	if strings.TrimSpace(s3Cfg.SecretKey) == "" {
		errs = append(errs, errors.New("S3_SECRET_KEY is required when S3_BUCKET is set"))
	}
	if s3Cfg.Endpoint != "" {
		if parsed, err := url.Parse(s3Cfg.Endpoint); err != nil || parsed.Scheme == "" || parsed.Host == "" {
			errs = append(errs, errors.New("S3_ENDPOINT must be a valid URL"))
		}
	}
	if s3Cfg.PublicBaseURL != "" {
		if parsed, err := url.Parse(s3Cfg.PublicBaseURL); err != nil || parsed.Scheme == "" || parsed.Host == "" {
			errs = append(errs, errors.New("S3_PUBLIC_BASE_URL must be a valid URL"))
		}
	}
	if s3Cfg.MaxImageBytes < 1 {
		errs = append(errs, errors.New("S3_MAX_IMAGE_BYTES must be greater than 0"))
	}
	return errors.Join(errs...)
}

func defaultCORSOrigins(appEnv string) []string {
	if appEnv == "development" {
		return []string{"http://localhost:3000", "http://localhost:5173", "http://localhost:8080"}
	}
	return nil
}

func getString(lookup lookupEnvFunc, key, fallback string) string {
	val, ok := lookup(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	return strings.TrimSpace(val)
}

func getInt(lookup lookupEnvFunc, key string, fallback int, errs *[]error) int {
	val, ok := lookup(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s must be a valid integer: %w", key, err))
		return fallback
	}
	return parsed
}

func getInt32(lookup lookupEnvFunc, key string, fallback int32, errs *[]error) int32 {
	val, ok := lookup(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(strings.TrimSpace(val), 10, 32)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s must be a valid 32-bit integer: %w", key, err))
		return fallback
	}
	return int32(parsed)
}

func getInt64(lookup lookupEnvFunc, key string, fallback int64, errs *[]error) int64 {
	val, ok := lookup(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s must be a valid 64-bit integer: %w", key, err))
		return fallback
	}
	return parsed
}

func getDuration(lookup lookupEnvFunc, key string, fallback time.Duration, errs *[]error) time.Duration {
	val, ok := lookup(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(val))
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s must be a valid duration: %w", key, err))
		return fallback
	}
	return parsed
}

func getBool(lookup lookupEnvFunc, key string, fallback bool, errs *[]error) bool {
	val, ok := lookup(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(val))
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s must be a valid boolean: %w", key, err))
		return fallback
	}
	return parsed
}

func getCSV(lookup lookupEnvFunc, key string, fallback []string) []string {
	val, ok := lookup(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	parts := strings.Split(val, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
