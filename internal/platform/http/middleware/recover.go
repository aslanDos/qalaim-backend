package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"qalaim-backend/internal/platform/http/problem"
)

// Recover catches panics in downstream handlers, logs the error internally,
// and writes an RFC 9457 Internal Server Error response without exposing internals.
func Recover(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					if rec == http.ErrAbortHandler {
						panic(rec)
					}

					log.ErrorContext(r.Context(), "panic recovered",
						slog.String("request_id", RequestIDFromContext(r.Context())),
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
						slog.String("error", fmt.Sprint(rec)),
						slog.String("stack", string(debug.Stack())),
					)

					problem.Write(w, r, problem.InternalError())
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
