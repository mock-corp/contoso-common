package service

import (
	"context"
	"fmt"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"

	"contoso-common/config"
	"contoso-common/logging"
)

// GCSService handles Google Cloud Storage operations
type GCSService struct {
	client *storage.Client
	config *config.GCSConfig
}

// NewGCSService creates a new GCS service
func NewGCSService(ctx context.Context, cfg *config.GCSConfig) (*GCSService, error) {
	var client *storage.Client
	var err error

	if cfg.CredentialsFile != "" {
		client, err = storage.NewClient(ctx, option.WithCredentialsFile(cfg.CredentialsFile))
	} else {
		client, err = storage.NewClient(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create GCS client: %w", err)
	}

	return &GCSService{client: client, config: cfg}, nil
}

// TestConnection tests the GCS connection
func (s *GCSService) TestConnection(ctx context.Context) error {
	_, err := s.client.Bucket(s.config.BucketName).Attrs(ctx)
	if err != nil {
		return fmt.Errorf("GCS connection test failed: %w", err)
	}
	logging.Info("gcs", "GCS connection test successful", map[string]any{"bucket": s.config.BucketName})
	return nil
}

// Close closes the GCS client
func (s *GCSService) Close() error {
	if s.client != nil {
		return s.client.Close()
	}
	return nil
}
