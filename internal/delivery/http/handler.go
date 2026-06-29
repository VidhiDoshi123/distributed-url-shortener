package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
	"github.com/vidhidoshi/distributed-url-shortener/internal/usecase"
)

// Handler processes incoming HTTP requests.
type Handler struct {
	shortener *usecase.ShortenerUseCase
	analytics *usecase.AnalyticsUseCase
	baseURL   string
}

// NewHandler returns a new REST API Handler.
func NewHandler(shortener *usecase.ShortenerUseCase, analytics *usecase.AnalyticsUseCase, baseURL string) *Handler {
	return &Handler{
		shortener: shortener,
		analytics: analytics,
		baseURL:   baseURL,
	}
}

type shortenReq struct {
	LongURL     string     `json:"long_url"`
	CustomAlias string     `json:"custom_alias"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

type shortenResp struct {
	ShortURL  string     `json:"short_url"`
	ShortKey  string     `json:"short_key"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// Shorten creates a shortened key for the requested long URL.
func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req shortenReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	urlObj, err := h.shortener.Shorten(r.Context(), req.LongURL, req.CustomAlias, req.ExpiresAt)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidURL) {
			h.respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, domain.ErrAliasConflict) {
			h.respondError(w, http.StatusConflict, err.Error())
			return
		}
		h.respondError(w, http.StatusInternalServerError, "failed to shorten URL")
		return
	}

	resp := shortenResp{
		ShortURL:  h.baseURL + urlObj.ShortKey,
		ShortKey:  urlObj.ShortKey,
		ExpiresAt: urlObj.ExpiresAt,
	}

	h.respondJSON(w, http.StatusCreated, resp)
}

// Redirect resolves a key and redirects the client to the destination.
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	shortKey := vars["shortKey"]
	if shortKey == "" {
		h.respondError(w, http.StatusBadRequest, "missing short key")
		return
	}

	urlObj, err := h.shortener.Resolve(r.Context(), shortKey)
	if err != nil {
		if errors.Is(err, domain.ErrURLNotFound) {
			h.respondError(w, http.StatusNotFound, "URL not found")
			return
		}
		if errors.Is(err, domain.ErrURLExpired) {
			h.respondError(w, http.StatusGone, "URL has expired")
			return
		}
		h.respondError(w, http.StatusInternalServerError, "failed to resolve URL")
		return
	}

	// Capture client metadata and queue analytics asynchronously
	ip := r.RemoteAddr
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		ip = forwarded
	}
	userAgent := r.Header.Get("User-Agent")
	referer := r.Header.Get("Referer")

	h.analytics.TrackClick(r.Context(), urlObj.ShortKey, ip, userAgent, referer)

	http.Redirect(w, r, urlObj.LongURL, http.StatusFound)
}

type clickResp struct {
	ClickedAt time.Time `json:"clicked_at"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	Referer   string    `json:"referer"`
}

type statsResp struct {
	ShortKey   string      `json:"short_key"`
	ClickCount int64       `json:"click_count"`
	Clicks     []clickResp `json:"clicks"`
}

// Stats returns click logs and counters for a short URL.
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	shortKey := vars["shortKey"]
	if shortKey == "" {
		h.respondError(w, http.StatusBadRequest, "missing short key")
		return
	}

	count, clicks, err := h.analytics.GetStats(r.Context(), shortKey)
	if err != nil {
		if errors.Is(err, domain.ErrURLNotFound) {
			h.respondError(w, http.StatusNotFound, "URL not found")
			return
		}
		h.respondError(w, http.StatusInternalServerError, "failed to retrieve statistics")
		return
	}

	clickList := make([]clickResp, len(clicks))
	for i, c := range clicks {
		clickList[i] = clickResp{
			ClickedAt: c.ClickedAt,
			IP:        c.IP,
			UserAgent: c.UserAgent,
			Referer:   c.Referer,
		}
	}

	h.respondJSON(w, http.StatusOK, statsResp{
		ShortKey:   shortKey,
		ClickCount: count,
		Clicks:     clickList,
	})
}

// Health outputs a basic server operational heartbeat.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, http.StatusOK, map[string]string{"status": "UP"})
}

func (h *Handler) respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *Handler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, map[string]string{"error": message})
}
