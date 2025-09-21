package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application
type Config struct {
	// Database
	DatabaseURL      string
	PostgresHost     string
	PostgresPort     string
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string

	// Redis
	RedisHost string
	RedisPort string

	// Server
	Port        string
	Environment string

	// JWT
	JWTSecret string

	// File Storage
	UploadPath    string
	MaxFileSize   int64
	UserQuota     int64

	// Rate Limiting
	RateLimitRequests int
	RateLimitWindow   time.Duration

	// Admin User
	AdminEmail    string
	AdminPassword string
	AdminName     string
}

// Load loads configuration from environment variables
func Load() *Config {
	cfg := &Config{
		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnv("POSTGRES_PORT", "5432"),
		PostgresDB:       getEnv("POSTGRES_DB", "filevault"),
		PostgresUser:     getEnv("POSTGRES_USER", "filevault_user"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "filevault_password"),
		RedisHost:        getEnv("REDIS_HOST", "localhost"),
		RedisPort:        getEnv("REDIS_PORT", "6379"),
		Port:            getEnv("PORT", "8080"),
		Environment:     getEnv("ENVIRONMENT", "development"),
		JWTSecret:       getEnv("JWT_SECRET", "your-super-secret-jwt-key"),
		UploadPath:      getEnv("UPLOAD_PATH", "./uploads"),
		AdminEmail:      getEnv("ADMIN_EMAIL", "admin@filevault.com"),
		AdminPassword:   getEnv("ADMIN_PASSWORD", "admin123"),
		AdminName:       getEnv("ADMIN_NAME", "Admin User"),
	}

	// Parse numeric values
	if maxSize := getEnv("MAX_FILE_SIZE", "10485760"); maxSize != "" {
		if size, err := strconv.ParseInt(maxSize, 10, 64); err == nil {
			cfg.MaxFileSize = size
		} else {
			cfg.MaxFileSize = 10485760 // 10MB default
		}
	}

	if userQuota := getEnv("DEFAULT_USER_QUOTA", "10485760"); userQuota != "" {
		if quota, err := strconv.ParseInt(userQuota, 10, 64); err == nil {
			cfg.UserQuota = quota
		} else {
			cfg.UserQuota = 10485760 // 10MB default
		}
	}

	if requests := getEnv("RATE_LIMIT_REQUESTS", "2"); requests != "" {
		if r, err := strconv.Atoi(requests); err == nil {
			cfg.RateLimitRequests = r
		} else {
			cfg.RateLimitRequests = 2
		}
	}

	if window := getEnv("RATE_LIMIT_WINDOW", "1s"); window != "" {
		if w, err := time.ParseDuration(window); err == nil {
			cfg.RateLimitWindow = w
		} else {
			cfg.RateLimitWindow = time.Second
		}
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}