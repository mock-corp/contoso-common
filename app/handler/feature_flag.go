package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"contoso-common/common"
	"contoso-common/logging"
	"contoso-common/service"
)

// FeatureFlagHandler handles feature flag HTTP requests
type FeatureFlagHandler struct {
	svc *service.FeatureFlagService
}

// NewFeatureFlagHandler creates a new feature flag handler
func NewFeatureFlagHandler(svc *service.FeatureFlagService) *FeatureFlagHandler {
	return &FeatureFlagHandler{svc: svc}
}

// CreateFeatureFlag handles POST /feature-flags
func (h *FeatureFlagHandler) CreateFeatureFlag(w http.ResponseWriter, r *http.Request) {
	logging.InfoWithAddr("feature_flag", "Create feature flag request", r.RemoteAddr, nil)

	var req common.FeatureFlagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logging.ErrorWithAddr("feature_flag", "Invalid request body", r.RemoteAddr, map[string]any{"error": err.Error()})
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	resp, err := h.svc.CreateFeatureFlag(&req)
	if err != nil {
		logging.ErrorWithAddrAndDetails("feature_flag", "Failed to create feature flag", r.RemoteAddr, err.Error(), map[string]any{
			"name": req.Name,
		})
		h.respondWithDomainError(w, err)
		return
	}

	logging.InfoWithAddr("feature_flag", "Feature flag created", r.RemoteAddr, map[string]any{
		"name": resp.Name,
	})
	h.respondWithJSON(w, http.StatusCreated, resp)
}

// GetFeatureFlag handles GET /feature-flags/{name}
func (h *FeatureFlagHandler) GetFeatureFlag(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	logging.InfoWithAddr("feature_flag", "Get feature flag request", r.RemoteAddr, map[string]any{"name": name})

	flag, err := h.svc.GetFeatureFlag(name)
	if err != nil {
		logging.ErrorWithAddrAndDetails("feature_flag", "Failed to get feature flag", r.RemoteAddr, err.Error(), map[string]any{
			"name": name,
		})
		h.respondWithDomainError(w, err)
		return
	}

	h.respondWithJSON(w, http.StatusOK, flag)
}

// UpdateFeatureFlag handles PUT /feature-flags/{name}
func (h *FeatureFlagHandler) UpdateFeatureFlag(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	logging.InfoWithAddr("feature_flag", "Update feature flag request", r.RemoteAddr, map[string]any{"name": name})

	var req common.FeatureFlagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	resp, err := h.svc.UpdateFeatureFlag(name, &req)
	if err != nil {
		logging.ErrorWithAddrAndDetails("feature_flag", "Failed to update feature flag", r.RemoteAddr, err.Error(), map[string]any{
			"name": name,
		})
		h.respondWithDomainError(w, err)
		return
	}

	logging.InfoWithAddr("feature_flag", "Feature flag updated", r.RemoteAddr, map[string]any{
		"name":    resp.Name,
		"enabled": resp.Enabled,
	})
	h.respondWithJSON(w, http.StatusOK, resp)
}

// ListFeatureFlags handles GET /feature-flags
func (h *FeatureFlagHandler) ListFeatureFlags(w http.ResponseWriter, r *http.Request) {
	logging.InfoWithAddr("feature_flag", "List feature flags request", r.RemoteAddr, nil)

	flags := h.svc.ListFeatureFlags()

	h.respondWithJSON(w, http.StatusOK, map[string]any{
		"feature_flags": flags,
		"count":         len(flags),
	})
}

func (h *FeatureFlagHandler) respondWithJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *FeatureFlagHandler) respondWithError(w http.ResponseWriter, statusCode int, message, details string) {
	h.respondWithJSON(w, statusCode, map[string]any{
		"error": map[string]any{
			"message": message,
			"details": details,
		},
	})
}

func (h *FeatureFlagHandler) respondWithDomainError(w http.ResponseWriter, err error) {
	var domainErr *common.Error
	if errors.As(err, &domainErr) {
		h.respondWithJSON(w, h.httpStatus(domainErr), map[string]any{"error": domainErr})
		return
	}
	h.respondWithError(w, http.StatusInternalServerError, "Internal server error", err.Error())
}

func (h *FeatureFlagHandler) httpStatus(err *common.Error) int {
	switch err.Type {
	case common.ErrorTypeValidation:
		return http.StatusBadRequest
	case common.ErrorTypeNotFound:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}
