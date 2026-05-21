package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"

	"contoso-common/config"
	"contoso-common/handler"
	"contoso-common/logging"
	"contoso-common/service"
)

func main() {
	logging.Info("startup", "Starting contoso-common Service", nil)

	cfg := config.Load()
	logging.Init(cfg.ServiceName)

	logging.Info("config", "Configuration loaded", map[string]any{
		"server_port": cfg.Server.Port,
		"db_enabled":  cfg.Database.Enabled,
		"gcs_enabled": cfg.GCS.Enabled,
		"kms_enabled": cfg.KMS.Enabled,
	})

	db := initDatabase(cfg)
	if db != nil {
		defer func() {
			logging.Info("database", "Closing database connection", nil)
			_ = db.Close()
		}()
	}

	gcsService := initGCS(cfg)
	if gcsService != nil {
		defer func() { _ = gcsService.Close() }()
	}

	kmsService := initKMS(cfg)
	if kmsService != nil {
		defer func() { _ = kmsService.Close() }()
	}

	// Initialize service and handler
	svc := service.NewFeatureFlagService()
	featureFlagHandler := handler.NewFeatureFlagHandler(svc)

	// Setup router
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(60 * time.Second))

	version := os.Getenv("APP_VERSION")
	if version == "" {
		version = "unknown"
	}

	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		logging.InfoWithAddr("health", "Health check", r.RemoteAddr, nil)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok","service":"feature-flag-service","version":"%s"}`, version)
	})

	router.Post("/feature-flags", featureFlagHandler.CreateFeatureFlag)
	router.Get("/feature-flags", featureFlagHandler.ListFeatureFlags)
	router.Get("/feature-flags/{name}", featureFlagHandler.GetFeatureFlag)
	router.Put("/feature-flags/{name}", featureFlagHandler.UpdateFeatureFlag)

	addr := ":" + cfg.Server.Port
	logging.Info("server", "Feature Flag Service ready", map[string]any{
		"address": addr,
		"endpoints": []string{
			"POST /feature-flags         - Create feature flag",
			"GET  /feature-flags         - List feature flags",
			"GET  /feature-flags/{name}  - Get feature flag",
			"PUT  /feature-flags/{name}  - Update feature flag",
			"GET  /healthz               - Health check",
		},
	})

	if err := http.ListenAndServe(addr, router); err != nil {
		logging.FatalWithDetails("server", "Feature Flag Service failed to start", err.Error(), map[string]any{
			"address": addr,
		})
	}
}

func initDatabase(cfg *config.Config) *sql.DB {
	if !cfg.Database.Enabled {
		logging.Info("database", "Database disabled (DB_ENABLED=false), skipping initialization", nil)
		return nil
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Database,
		cfg.Database.SSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logging.FatalWithDetails("database", "Failed to open database connection", err.Error(), nil)
	}

	if cfg.Database.PoolSize > 0 {
		db.SetMaxOpenConns(cfg.Database.PoolSize)
		logging.Info("database", "Connection pool configured", map[string]any{"pool_size": cfg.Database.PoolSize})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		logging.FatalWithDetails("database", "Failed to connect to database", err.Error(), nil)
	}

	logging.Info("database", "Database connection established", nil)
	return db
}

func initGCS(cfg *config.Config) *service.GCSService {
	if !cfg.GCS.Enabled {
		logging.Info("gcs", "GCS disabled (GCS_ENABLED=false), skipping initialization", nil)
		return nil
	}

	logging.Info("gcs", "Initializing GCS service", map[string]any{"bucket": cfg.GCS.BucketName})

	svc, err := service.NewGCSService(context.Background(), &cfg.GCS)
	if err != nil {
		logging.ErrorWithDetails("gcs", "Failed to initialize GCS service", err.Error(), nil)
		return nil
	}

	if err := svc.TestConnection(context.Background()); err != nil {
		logging.ErrorWithDetails("gcs", "GCS connection test failed", err.Error(), nil)
		return nil
	}

	logging.Info("gcs", "GCS service initialized successfully", nil)
	return svc
}

func initKMS(cfg *config.Config) *service.KMSService {
	if !cfg.KMS.Enabled {
		logging.Info("kms", "KMS disabled (KMS_ENABLED=false), skipping initialization", nil)
		return nil
	}

	logging.Info("kms", "Initializing KMS service", map[string]any{
		"keyring":    cfg.KMS.KeyRing,
		"crypto_key": cfg.KMS.CryptoKey,
	})

	svc, err := service.NewKMSService(context.Background(), &cfg.KMS)
	if err != nil {
		logging.ErrorWithDetails("kms", "Failed to initialize KMS service", err.Error(), nil)
		return nil
	}

	if err := svc.TestConnection(context.Background()); err != nil {
		logging.ErrorWithDetails("kms", "KMS connection test failed", err.Error(), nil)
		return nil
	}

	logging.Info("kms", "KMS service initialized successfully", nil)
	return svc
}
