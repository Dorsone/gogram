package user

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/dorsone/gogram/internal/platform/httpx"
)

type Handler struct {
	svc *Service
	log *slog.Logger
}

func NewHandler(svc *Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1mb

	var in RegisterInput
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	u, err := h.svc.Register(r.Context(), in)
	switch {
	case err == nil:
		httpx.WriteJSON(w, http.StatusCreated, u)
	case errors.Is(err, ErrEmailTaken):
		httpx.WriteError(w, http.StatusConflict, "email_taken")
	case errors.Is(err, ErrInvalidEmail):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid_email")
	case errors.Is(err, ErrInvalidName):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid_name")
	case errors.Is(err, ErrInvalidPassword):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid_password")
	default:
		h.log.Error("register user", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error")
	}
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	search = strings.TrimSpace(search)
	if search == "" {
		httpx.WriteError(w, http.StatusBadRequest, "empty_search")
		return
	}
	users, err := h.svc.Search(r.Context(), search)
	if err != nil {
		h.log.Error("search user", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, users)
}
