package rest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/example/marketplace-integration-service/internal/domain"
	"github.com/example/marketplace-integration-service/internal/observability/middleware"
	"github.com/example/marketplace-integration-service/internal/service"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *service.IntegrationService
}

func New(service *service.IntegrationService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes(logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestLog(logger))
	r.Get("/healthz", h.health)
	r.Route("/admin/v1", func(r chi.Router) {
		r.Post("/order-links", h.linkExternalOrder)
		r.Post("/sync-failures", h.markSyncFailed)
		r.Get("/sync-states/{marketplace}/{externalOrderID}", h.getSyncState)
	})
	return r
}

type linkOrderRequest struct {
	IdempotencyKey  string `json:"idempotency_key"`
	Marketplace     string `json:"marketplace"`
	ExternalOrderID string `json:"external_order_id"`
	CRMOrderID      string `json:"crm_order_id"`
	Actor           string `json:"actor"`
}

type markFailedRequest struct {
	IdempotencyKey  string `json:"idempotency_key"`
	Marketplace     string `json:"marketplace"`
	ExternalOrderID string `json:"external_order_id"`
	RawError        string `json:"raw_error"`
	Actor           string `json:"actor"`
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) linkExternalOrder(w http.ResponseWriter, r *http.Request) {
	var req linkOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "invalid json body")
		return
	}
	link, replayed, err := h.service.LinkExternalOrder(r.Context(), service.LinkOrderCommand(req))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": link, "replayed": replayed})
}

func (h *Handler) markSyncFailed(w http.ResponseWriter, r *http.Request) {
	var req markFailedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "invalid json body")
		return
	}
	state, replayed, err := h.service.MarkSyncFailed(r.Context(), service.MarkFailedCommand(req))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"data": state, "replayed": replayed})
}

func (h *Handler) getSyncState(w http.ResponseWriter, r *http.Request) {
	state, err := h.service.GetSyncState(r.Context(), chi.URLParam(r, "marketplace"), chi.URLParam(r, "externalOrderID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": state})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrValidation), errors.Is(err, domain.ErrInvalidMarketplace):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
