package httpadapter

import "net/http"

func NewRouter(handler *PositionHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", HealthCheck)
	mux.HandleFunc("GET /api/iss/position", handler.GetPosition)
	return mux
}
