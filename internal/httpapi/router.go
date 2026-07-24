package httpapi

import (
	"log/slog"
	"net/http"
)

// NewHandler builds the complete HTTP handler, including routes and middleware.
func NewHandler(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/health/live", getOnly(http.HandlerFunc(handleHealth)))
	mux.Handle("/health/ready", getOnly(http.HandlerFunc(handleHealth)))
	mux.Handle("/api/v1/ping", getOnly(http.HandlerFunc(handlePing)))
	mux.HandleFunc("/", handleNotFound)

	return withRequestID(
		withAccessLog(
			logger,
			withPanicRecovery(logger, mux),
		),
	)
}

func getOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeError(
				w,
				r,
				http.StatusMethodNotAllowed,
				"method_not_allowed",
				"method not allowed",
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, struct {
		Status string `json:"status"`
	}{
		Status: "ok",
	})
}

func handlePing(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{
		Message: "pong",
	})
}

func handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, http.StatusNotFound, "not_found", "resource not found")
}
