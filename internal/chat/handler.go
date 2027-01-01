package chat

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/dorsone/gogram/internal/platform/httpx"
)

type Handler struct {
	svc *Service
	log *slog.Logger
}

func NewHandler(svc *Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

type createPrivateInput struct {
	UserID int64 `json:"user_id"`
}

func (h *Handler) CreatePrivate(w http.ResponseWriter, r *http.Request) {
	currentUserID, err := strconv.ParseInt(r.Header.Get("X-User-ID"), 10, 64)
	if err != nil || currentUserID <= 0 {
		httpx.WriteError(w, http.StatusUnauthorized, "missing_or_invalid_user_id")
		return
	}

	var in createPrivateInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return
	}

	c, created, err := h.svc.GetOrCreatePrivate(r.Context(), currentUserID, in.UserID)
	switch {
	case err == nil:
		status := http.StatusOK
		if created {
			status = http.StatusCreated
		}
		httpx.WriteJSON(w, status, c)
	case errors.Is(err, ErrInvalidUserID):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid_user_id")
	case errors.Is(err, ErrSelfChat):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "self_chat_not_allowed")
	case errors.Is(err, ErrUserNotFound):
		httpx.WriteError(w, http.StatusNotFound, "user_not_found")
	default:
		h.log.Error("create private chat", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error")
	}
}
