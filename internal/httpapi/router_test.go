package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicEndpoints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		path     string
		wantBody map[string]string
	}{
		{
			name:     "live health",
			path:     "/health/live",
			wantBody: map[string]string{"status": "ok"},
		},
		{
			name:     "ready health",
			path:     "/health/ready",
			wantBody: map[string]string{"status": "ok"},
		},
		{
			name:     "ping",
			path:     "/api/v1/ping",
			wantBody: map[string]string{"message": "pong"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			NewHandler(discardLogger()).ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
				t.Errorf("Content-Type = %q, want application/json; charset=utf-8", contentType)
			}
			if requestID := recorder.Header().Get(requestIDHeader); requestID == "" {
				t.Error("X-Request-ID is empty")
			}

			var body map[string]string
			if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(body) != len(tt.wantBody) {
				t.Fatalf("body = %#v, want %#v", body, tt.wantBody)
			}
			for key, want := range tt.wantBody {
				if body[key] != want {
					t.Errorf("body[%q] = %q, want %q", key, body[key], want)
				}
			}
		})
	}
}

func TestRequestIDPropagationAndValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		requestID string
		wantSame  bool
	}{
		{name: "valid ID", requestID: "client-request_123", wantSame: true},
		{name: "invalid ID", requestID: "contains spaces", wantSame: false},
		{name: "missing ID", requestID: "", wantSame: false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
			if tt.requestID != "" {
				request.Header.Set(requestIDHeader, tt.requestID)
			}

			NewHandler(discardLogger()).ServeHTTP(recorder, request)

			responseID := recorder.Header().Get(requestIDHeader)
			if responseID == "" {
				t.Fatal("response X-Request-ID is empty")
			}
			if tt.wantSame && responseID != tt.requestID {
				t.Errorf("response X-Request-ID = %q, want %q", responseID, tt.requestID)
			}
			if !tt.wantSame && responseID == tt.requestID {
				t.Errorf("response X-Request-ID = invalid input %q, want generated ID", responseID)
			}
		})
	}
}

func TestJSONErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantCode   string
		wantAllow  string
	}{
		{
			name:       "not found",
			method:     http.MethodGet,
			path:       "/missing",
			wantStatus: http.StatusNotFound,
			wantCode:   "not_found",
		},
		{
			name:       "method not allowed",
			method:     http.MethodPost,
			path:       "/api/v1/ping",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "method_not_allowed",
			wantAllow:  http.MethodGet,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, tt.path, nil)
			NewHandler(discardLogger()).ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if allow := recorder.Header().Get("Allow"); allow != tt.wantAllow {
				t.Errorf("Allow = %q, want %q", allow, tt.wantAllow)
			}

			var body errorEnvelope
			if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Error.Code != tt.wantCode {
				t.Errorf("error code = %q, want %q", body.Error.Code, tt.wantCode)
			}
			if body.RequestID == "" {
				t.Error("request_id is empty")
			}
		})
	}
}

func TestPanicRecoveryAndAccessLog(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	handler := withRequestID(
		withAccessLog(
			logger,
			withPanicRecovery(logger, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				panic("boom")
			})),
		),
	)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/panic", nil)
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}

	var body errorEnvelope
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.Code != "internal_error" {
		t.Errorf("error code = %q, want internal_error", body.Error.Code)
	}
	if body.RequestID == "" {
		t.Fatal("request_id is empty")
	}

	logOutput := logs.String()
	for _, want := range []string{
		`"msg":"request panic recovered"`,
		`"panic":"boom"`,
		`"stack":`,
		`"msg":"request completed"`,
		`"method":"GET"`,
		`"path":"/panic"`,
		`"status":500`,
		`"request_id":"` + body.RequestID + `"`,
	} {
		if !strings.Contains(logOutput, want) {
			t.Errorf("logs do not contain %q:\n%s", want, logOutput)
		}
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
}
