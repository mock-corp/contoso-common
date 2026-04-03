package service

import (
	"sync"

	"contoso-common/common"
	"contoso-common/logging"
)

// FeatureFlagService stores feature flags in memory as name → "true"/"false"
type FeatureFlagService struct {
	mu    sync.RWMutex
	store map[string]string
}

// NewFeatureFlagService creates a new in-memory feature flag service
func NewFeatureFlagService() *FeatureFlagService {
	return &FeatureFlagService{
		store: make(map[string]string),
	}
}

// CreateFeatureFlag adds a new feature flag
func (s *FeatureFlagService) CreateFeatureFlag(req *common.FeatureFlagRequest) (*common.FeatureFlagResponse, error) {
	if err := req.IsValid(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.store[req.Name]; exists {
		return nil, common.NewValidationError("feature flag with this name already exists")
	}

	s.store[req.Name] = boolToString(req.Enabled)

	logging.Info("feature_flag", "Feature flag created", map[string]any{
		"name":    req.Name,
		"enabled": req.Enabled,
	})

	return &common.FeatureFlagResponse{
		Name:    req.Name,
		Enabled: req.Enabled,
		Message: "Feature flag created successfully",
	}, nil
}

// GetFeatureFlag retrieves a feature flag by name
func (s *FeatureFlagService) GetFeatureFlag(name string) (*common.FeatureFlagResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	val, exists := s.store[name]
	if !exists {
		return nil, common.NewNotFoundError("feature flag")
	}

	return &common.FeatureFlagResponse{
		Name:    name,
		Enabled: val == "true",
	}, nil
}

// UpdateFeatureFlag updates an existing feature flag
func (s *FeatureFlagService) UpdateFeatureFlag(name string, req *common.FeatureFlagRequest) (*common.FeatureFlagResponse, error) {
	if err := req.IsValid(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.store[name]; !exists {
		return nil, common.NewNotFoundError("feature flag")
	}

	s.store[name] = boolToString(req.Enabled)

	logging.Info("feature_flag", "Feature flag updated", map[string]any{
		"name":    name,
		"enabled": req.Enabled,
	})

	return &common.FeatureFlagResponse{
		Name:    name,
		Enabled: req.Enabled,
		Message: "Feature flag updated successfully",
	}, nil
}

// ListFeatureFlags returns all feature flags
func (s *FeatureFlagService) ListFeatureFlags() []*common.FeatureFlagResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	flags := make([]*common.FeatureFlagResponse, 0, len(s.store))
	for name, val := range s.store {
		flags = append(flags, &common.FeatureFlagResponse{
			Name:    name,
			Enabled: val == "true",
		})
	}
	return flags
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
