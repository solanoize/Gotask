package middleware

import (
	"log"
	"net/http"
	"runtime"
)

func RecoveryMiddleware(logger *log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					// log panic ke logger app
					logger.Printf("PANIC: %v\n", rec)

					// optional: log stacktrace
					buf := make([]byte, 1<<16)
					runtime.Stack(buf, true)
					logger.Printf("%s\n", buf)

					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte("Internal Server Error"))
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
