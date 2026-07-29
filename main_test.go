package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestServerAddress(t *testing.T) {
	tests := []struct {
		name        string
		port        string
		wantAddress string
	}{
		{
			name:        "default port",
			port:        "",
			wantAddress: ":8080",
		},
		{
			name:        "port from environment",
			port:        "9090",
			wantAddress: ":9090",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.port)

			if address := serverAddress(); address != tt.wantAddress {
				t.Errorf("serverAddress() = %q, want %q", address, tt.wantAddress)
			}
		})
	}
}

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := setupRouter()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/health", nil)

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", recorder.Code, http.StatusOK)
	}

	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want %q", contentType, "application/json; charset=utf-8")
	}

	var body map[string]string
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}

	if body["status"] != "ok" {
		t.Errorf("status = %q, want %q", body["status"], "ok")
	}
}

func TestGreet(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		target     string
		wantStatus int
		wantBody   map[string]string
	}{
		{
			name:       "name provided",
			target:     "/greet?name=Shawn",
			wantStatus: http.StatusOK,
			wantBody: map[string]string{
				"message": "Hello, Shawn!",
			},
		},
		{
			name:       "name missing",
			target:     "/greet",
			wantStatus: http.StatusBadRequest,
			wantBody: map[string]string{
				"error": "name is required",
			},
		},
		{
			name:       "name blank",
			target:     "/greet?name=%20%20%20",
			wantStatus: http.StatusBadRequest,
			wantBody: map[string]string{
				"error": "name is required",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := setupRouter()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, tt.target, nil)

			router.ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status code = %d, want %d", recorder.Code, tt.wantStatus)
			}

			if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
				t.Errorf("Content-Type = %q, want %q", contentType, "application/json; charset=utf-8")
			}

			var body map[string]string
			if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
				t.Fatalf("decode response body: %v", err)
			}

			if len(body) != len(tt.wantBody) {
				t.Fatalf("response body = %#v, want %#v", body, tt.wantBody)
			}
			for key, wantValue := range tt.wantBody {
				if body[key] != wantValue {
					t.Errorf("%s = %q, want %q", key, body[key], wantValue)
				}
			}
		})
	}
}
