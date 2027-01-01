package chat

import (
	"net/http"

	"github.com/dorsone/gogram/internal/auth"
	"github.com/dorsone/gogram/internal/platform/httpx"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

type openPrivateInput struct {
	UserID int64 `json:"user_id"`
}

func (o *Handler) OpenPrivate(w http.ResponseWriter, r *http.Request) {
	var in openPrivateInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return
	}

	if in.UserID <= 0 {
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid_user_id")
		return
	}

	currentUserID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	chatID, created, err := o.repo.openPrivate(r.Context(), currentUserID, in.UserID)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}

	httpx.WriteJSON(w, status, map[string]int64{"chat_id": chatID})
}
