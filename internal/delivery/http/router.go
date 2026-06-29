package http

import (
	"github.com/gorilla/mux"
)

// NewRouter sets up routes and registers handlers.
func NewRouter(h *Handler) *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/health", h.Health).Methods("GET")
	r.HandleFunc("/api/v1/shorten", h.Shorten).Methods("POST")
	r.HandleFunc("/api/v1/stats/{shortKey}", h.Stats).Methods("GET")
	r.HandleFunc("/analytics/{shortKey}", h.Stats).Methods("GET")
	r.HandleFunc("/{shortKey}", h.Redirect).Methods("GET")

	return r
}
