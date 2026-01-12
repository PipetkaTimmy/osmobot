package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"osmobot/internal/domain"
)

type Sender interface {
	SendMessage(ctx context.Context, chatID string, threadID *int, text string) error
}

type ContactHandlerConfig struct {
	Sender       Sender
	ChatID       string
	ThreadID     *int
	CORSOrigin   string
	SendTimeout  time.Duration
}

type ContactHandler struct {
	cfg       ContactHandlerConfig
	validator *domain.Validator
}

func NewContactHandler(cfg ContactHandlerConfig) (*ContactHandler, error) {
	validator, err := domain.NewValidator()
	if err != nil {
		return nil, err
	}
	return &ContactHandler{cfg: cfg, validator: validator}, nil
}

func (h *ContactHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.applyCORS(w, r)

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, response{OK: false, Error: "method not allowed"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req domain.ContactRequest
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "invalid json"})
		return
	}
	if dec.More() {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: "invalid json"})
		return
	}

	if err := h.validator.Validate(req); err != nil {
		writeJSON(w, http.StatusBadRequest, response{OK: false, Error: err.Error()})
		return
	}

	msg := domain.FormatTelegramMessage(req)
	ctx, cancel := context.WithTimeout(r.Context(), h.cfg.SendTimeout)
	defer cancel()

	if err := h.cfg.Sender.SendMessage(ctx, h.cfg.ChatID, h.cfg.ThreadID, msg); err != nil {
		writeJSON(w, http.StatusBadGateway, response{OK: false, Error: "telegram unavailable"})
		return
	}

	writeJSON(w, http.StatusOK, response{OK: true})
}

func (h *ContactHandler) applyCORS(w http.ResponseWriter, r *http.Request) {
	origin := strings.TrimSpace(h.cfg.CORSOrigin)
	if origin == "" {
		return
	}
	w.Header().Set("Vary", "Origin")
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

type response struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
