package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"sync/atomic"
	"time"
)

const requestIDHeader = "X-Request-ID"

var (
	validRequestID    = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	fallbackIDCounter atomic.Uint64
)

type requestIDContextKey struct{}

// RequestIDFromContext returns the request ID stored by the HTTP middleware.
func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDContextKey{}).(string)
	return requestID
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get(requestIDHeader)
		if !validRequestID.MatchString(requestID) {
			requestID = newRequestID()
		}

		w.Header().Set(requestIDHeader, requestID)
		ctx := context.WithValue(r.Context(), requestIDContextKey{}, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func withAccessLog(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		recorder := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(recorder, r)

		logger.Info(
			"request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.Status(),
			"duration", time.Since(startedAt),
			"request_id", RequestIDFromContext(r.Context()),
		)
	})
}

func withPanicRecovery(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error(
					"request panic recovered",
					"panic", recovered,
					"stack", string(debug.Stack()),
					"request_id", RequestIDFromContext(r.Context()),
				)

				if !responseStarted(w) {
					writeError(
						w,
						r,
						http.StatusInternalServerError,
						"internal_error",
						"internal server error",
					)
				}
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func newRequestID() string {
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err == nil {
		return hex.EncodeToString(randomBytes)
	}

	return fmt.Sprintf(
		"%d-%d",
		time.Now().UnixNano(),
		fallbackIDCounter.Add(1),
	)
}

func responseStarted(w http.ResponseWriter) bool {
	type startedResponse interface {
		Started() bool
	}

	recorder, ok := w.(startedResponse)
	return ok && recorder.Started()
}

type statusRecorder struct {
	http.ResponseWriter
	status  int
	started bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.started {
		return
	}

	r.status = status
	r.started = true
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(body []byte) (int, error) {
	if !r.started {
		r.WriteHeader(http.StatusOK)
	}
	return r.ResponseWriter.Write(body)
}

func (r *statusRecorder) Status() int {
	if r.status == 0 {
		return http.StatusOK
	}
	return r.status
}

func (r *statusRecorder) Started() bool {
	return r.started
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
