package auth

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"

	"github.com/dorsone/gogram/internal/otp"
	"github.com/dorsone/gogram/internal/platform/httpx"
	"github.com/dorsone/gogram/internal/user"
)

type Handler struct {
	svc *Service
	log *slog.Logger
}

func NewHandler(svc *Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

type startEmailInput struct {
	Email string `json:"email"`
}

func (h *Handler) StartEmail(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10) // 1kb

	var in startEmailInput
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	err := h.svc.StartEmail(r.Context(), in.Email, getCurrentIp(r))
	if err != nil {
		h.writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

type verifyEmailInput struct {
	Email string `json:"email"`
	Code string `json:"code"`
}

func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var in verifyEmailInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return
	}


	res, err := h.svc.VerifyEmail(r.Context(), in.Email, in.Code, getCurrentIp(r))
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, user.ErrInvalidEmail):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid_email")
	case errors.Is(err, otp.ErrInvalidCode):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid_code")
	case errors.Is(err, otp.ErrTooSoon):
		w.Header().Set("Retry-After", "60")
		httpx.WriteError(w, http.StatusTooManyRequests, "too_many_requests")
	case errors.Is(err, otp.ErrTooManyAttempts):
		httpx.WriteError(w, http.StatusTooManyRequests, "too_many_attempts")
	default:
		h.log.Error("auth", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error")
	}
}

func getCurrentIp(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}

	return ip
}
