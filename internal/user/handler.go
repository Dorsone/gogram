package user

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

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
	query := r.URL.Query().Get("search")

	items, err := h.svc.Search(r.Context(), query)
	if err != nil {
		h.log.Error("search users", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) GetByUsername(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")

	profile, err := h.svc.GetByUsername(r.Context(), username)
	switch {
	case err == nil:
		httpx.WriteJSON(w, http.StatusOK, profile)
	case errors.Is(err, ErrUserNotFound):
		httpx.WriteError(w, http.StatusNotFound, "user_not_found")
	default:
		h.log.Error("get user by username", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error")
	}
}
