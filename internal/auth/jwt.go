package auth

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/dorsone/gogram/internal/platform/httpx"
	"github.com/golang-jwt/jwt/v5"
)

func readBearerToken(w http.ResponseWriter, r *http.Request) (string, bool) {
	authorization := r.Header.Get("Authorization")
	parts := strings.Fields(authorization)

	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}
	return parts[1], true
}

func verifyAccessToken(rawToken string, secret []byte) (int64, error) {
	var claims jwt.RegisteredClaims

	token, err := jwt.ParseWithClaims(
		rawToken,
		&claims,
		func(_ *jwt.Token) (any, error) {
			return secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		return 0, err
	}

	if !token.Valid {
		return 0, errors.New("invalid access token")
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return 0, errors.New("invalid user ID")
	}
	return userID, nil
}

type userIDContextKey struct {
}

func RequireJWT(secret []byte, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if len(secret) < 32 {
			httpx.WriteError(w, http.StatusServiceUnavailable, "auth_unavailable")
			return
		}

		rawToken, ok := readBearerToken(w, r)
		if !ok {
			return
		}

		userID, err := verifyAccessToken(rawToken, secret)

		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		ctx := context.WithValue(r.Context(), userIDContextKey{}, userID)
		next(w, r.WithContext(ctx))
	}
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDContextKey{}).(int64)
	return userID, ok
}
