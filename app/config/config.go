package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server      ServerConfig
	Database    DatabaseConfig
	GCS         GCSConfig
	KMS         KMSConfig
	ServiceName string
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	Enabled  bool
	Host     string
	Port     string
	User     string
	Password string
	Database string
	SSLMode  string
	PoolSize int
}

type GCSConfig struct {
	Enabled         bool
	BucketName      string
	CredentialsFile string
	ProjectID       string
	SnapshotPath    string
}

type KMSConfig struct {
	Enabled   bool
	ProjectID string
	Location  string
	KeyRing   string
	CryptoKey string
}

func Load() *Config {
	cfg := &Config{
		Server: ServerConfig{
			Port: getEnvDefault("PORT", "8080"),
		},
		Database: DatabaseConfig{
			Enabled:  getEnvBool("DB_ENABLED", false),
			Host:     getEnvDefault("DB_HOST", "127.0.0.1"),
			Port:     getEnvDefault("DB_PORT", "5432"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Database: os.Getenv("DB_NAME"),
			SSLMode:  getEnvDefault("DB_SSLMODE", "disable"),
			PoolSize: getEnvIntDefault("DB_POOL_SIZE", 0),
		},
		GCS: GCSConfig{
			Enabled:         getEnvBool("GCS_ENABLED", false),
			BucketName:      os.Getenv("GCS_BUCKET_NAME"),
			CredentialsFile: os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
			ProjectID:       getEnvDefault("GCS_PROJECT_ID", ""),
			SnapshotPath:    getEnvDefault("GCS_SNAPSHOT_PATH", "feature-flag-snapshots"),
		},
		KMS: KMSConfig{
			Enabled:   getEnvBool("KMS_ENABLED", false),
			ProjectID: getEnvDefault("KMS_PROJECT_ID", ""),
			Location:  getEnvDefault("KMS_LOCATION", "us-central1"),
			KeyRing:   os.Getenv("KMS_KEYRING_NAME"),
			CryptoKey: os.Getenv("KMS_CRYPTO_KEY_NAME"),
		},
		ServiceName: os.Getenv("SERVICE_NAME"),
	}

	if cfg.ServiceName == "" {
		panic("SERVICE_NAME environment variable is mandatory and must be provided")
	}

	return cfg
}

func getEnvDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	b, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}
	return b
}

func getEnvIntDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}
