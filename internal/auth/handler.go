package auth

import (
	"encoding/json"
	"errors"
	"log/slog"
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
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	err := h.svc.StartEmail(r.Context(), in.Email)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusAccepted)
	case errors.Is(err, user.ErrInvalidEmail):
		writeError(w, http.StatusUnprocessableEntity, "invalid_email")
	case errors.Is(err, otp.ErrTooSoon):
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too_many_requests")
	default:
		h.log.Error("register user", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}

type verifyEmailInput struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type verifyEmailOutput struct {
	Email      string `json:"email"`
	Registered bool   `json:"registered"`
}

func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var in verifyEmailInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		return
	}

	email, registered, err := h.svc.VerifyEmail(r.Context(), in.Email, in.Code)
	if err != nil {
		h.writeOTPError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, verifyEmailOutput{Email: email, Registered: registered})
}

func (h *Handler) writeOTPError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, user.ErrInvalidEmail):
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_EMAIL", "Invalid email address.")
	case errors.Is(err, otp.ErrInvalidCode):
		httpx.WriteError(w, http.StatusUnauthorized, "INVALID_CODE", "Invalid or expired code.")
	case errors.Is(err, otp.ErrTooSoon):
		httpx.WriteError(w, http.StatusTooManyRequests, "OTP_TOO_SOON", "Code requested too often.")
	case errors.Is(err, otp.ErrTooManyAttempts):
		httpx.WriteError(w, http.StatusTooManyRequests, "TOO_MANY_ATTEMPTS", "Too many attempts, request a new code.")
	default:
		h.log.Error("verify email", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
	}
}

func writeError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}
