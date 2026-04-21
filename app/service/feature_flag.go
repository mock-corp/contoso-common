package service

import (
	"sync"

	"contoso-common/common"
	"contoso-common/logging"
)

// FeatureFlagService stores feature flags in memory as name → value string
type FeatureFlagService struct {
	mu    sync.RWMutex
	store map[string]string
}

// NewFeatureFlagService creates a new in-memory feature flag service
func NewFeatureFlagService() *FeatureFlagService {
	store := make(map[string]string)
	store["WorkerMemoryMiB"] = "50"
	store["WorkerSleepMs"] = "500"
	store["WorkerCPUIterations"] = "30"
	store["WorkerRESTCallsPerIteration"] = "150"
	store["SqlSleepInMs"] = "1500"

	return &FeatureFlagService{
		store: store,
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

	s.store[req.Name] = req.Value

	logging.Info("feature_flag", "Feature flag created", map[string]any{
		"name":  req.Name,
		"value": req.Value,
	})

	return &common.FeatureFlagResponse{
		Name:    req.Name,
		Value:   req.Value,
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
		Name:  name,
		Value: val,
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

	s.store[name] = req.Value

	logging.Info("feature_flag", "Feature flag updated", map[string]any{
		"name":  name,
		"value": req.Value,
	})

	return &common.FeatureFlagResponse{
		Name:    name,
		Value:   req.Value,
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
			Name:  name,
			Value: val,
		})
	}
	return flags
}
