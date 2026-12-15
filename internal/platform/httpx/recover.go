package httpx

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

// Recover - middleware handlerda kelgan panikani ushlab klientga javob qaytaradi StatusInternalServerError = 500
// va log ga yozib qoyadi va JSON korinishida yoziladi {"error":"internal_error"}
func Recover(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					if rec == http.ErrAbortHandler {
						panic(rec)
					}
					log.Error("panic recovered", "method", r.Method, "path", r.URL.Path, "panic", rec, "stack", string(debug.Stack()))
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"error":"internal_error"}`))
				}
			}()
			next.ServeHTTP(w, r)
		})

	}
}
