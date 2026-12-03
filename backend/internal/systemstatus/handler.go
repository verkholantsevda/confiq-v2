package systemstatus

import (
	"log/slog"
	"net/http"

	"confiq/internal/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Status(w http.ResponseWriter, _ *http.Request) {
	status, err := h.service.Get()
	if err != nil {
		slog.Error("failed to get system status", "error", err)
		httpx.InternalServerError(w, err)
		return
	}

	httpx.OK(w, status)
}
