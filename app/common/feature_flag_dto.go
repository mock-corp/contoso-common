package common

// FeatureFlagRequest represents a create/update request
type FeatureFlagRequest struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

// FeatureFlagResponse represents a response payload
type FeatureFlagResponse struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	Message string `json:"message,omitempty"`
}

// IsValid validates the feature flag request
func (r *FeatureFlagRequest) IsValid() error {
	if r.Name == "" {
		return NewValidationError("name is required")
	}
	if len(r.Name) > 255 {
		return NewValidationError("name must be 255 characters or fewer")
	}
	return nil
}
