// Package httpadapter is the driving (inbound) HTTP adapter: it translates
// REST requests into calls on the in.GetPositionUseCase port and knows
// nothing about where positions actually come from.
package httpadapter

import (
	"encoding/json"
	"net/http"

	"iss-tracker-server/internal/core/port/in"
)

type Handler struct {
	useCase in.GetPositionUseCase
}

func NewHandler(useCase in.GetPositionUseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) GetPosition(w http.ResponseWriter, r *http.Request) {
	pos, err := h.useCase.GetPosition(r.Context())
	if err != nil {
		http.Error(w, "failed to retrieve ISS position", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(pos)
}

func (h *Handler) HealthCheck(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
