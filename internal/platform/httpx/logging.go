package httpx

import (
	"log/slog" // logga yozaishlik uchun
	"net/http" // http serverlar bilan va clientlar bilan api lar sorovlari bilan ishalshlik uchun
	"time"     // qancha vaqt ketganini aniqlashlik uchun
)

// logga yozish tartibini belgilash uchun struct
type responseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

// logga yozish tartibini belgilash uchun method
func (rw *responseWriter) WriteHeader(status int) {
	if rw.wroteHeader {
		return
	}

	rw.status = status
	rw.wroteHeader = true
	rw.ResponseWriter.WriteHeader(status)
}

// logga yozush uchun function
func Logging(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now() // boshlanish vaqti yani log yozislihni boshgalagnada soat enchi edi

			rw := &responseWriter{
				ResponseWriter: w,             // qanday malumot keganini yozish uchun
				status:         http.StatusOK, // qanday status code qaytganini yozush uchun
			}

			next.ServeHTTP(rw, r) // u muxga yani serverga kelagn sorovni yoziush uchun

			duration := time.Since(start).Milliseconds() // buyerda log yozjsh va tugash vaqti yani logning qancah vaqt davom etgani togrirogi sorovni durationi

			log.Info("http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rw.status,
				"duration_ms", duration,
			)
		})
	}
}
