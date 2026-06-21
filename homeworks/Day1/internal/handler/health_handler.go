package handler

import (
	"mini-asm/internal/service"
	"net/http"
	"time"
)

// HealthHandler handles health check requests.
type HealthHandler struct {
	startTime time.Time
	service   *service.AssetService
}

// NewHealthHandler creates a new health check handler.
func NewHealthHandler(service *service.AssetService) *HealthHandler {
	return &HealthHandler{
		startTime: time.Now(),
		service:   service,
	}
}

// StorageHealth represents in-memory storage health information.
type StorageHealth struct {
	Type       string `json:"type"`
	AssetCount int    `json:"asset_count"`
}

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status        string        `json:"status"`
	Storage       StorageHealth `json:"storage"`
	UptimeSeconds int64         `json:"uptime_seconds"`
	Timestamp     time.Time     `json:"timestamp"`
}

// Check handles GET /health.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	count, err := h.service.CountAssets("", "")
	if err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := HealthResponse{
		Status: "ok",
		Storage: StorageHealth{
			Type:       "in-memory",
			AssetCount: count,
		},
		UptimeSeconds: int64(time.Since(h.startTime).Seconds()),
		Timestamp:     time.Now(),
	}

	RespondJSON(w, http.StatusOK, response)
}
