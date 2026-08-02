package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestLoadApplicationConfig(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://localhost/example")
		t.Setenv("CORS_ALLOWED_ORIGINS", "")
		t.Setenv("COOKIE_SECURE", "")

		config, err := loadApplicationConfig()
		if err != nil {
			t.Fatalf("loadApplicationConfig() error = %v", err)
		}
		if len(config.allowedOrigin) != 1 || config.allowedOrigin[0] != defaultAllowedOrigin {
			t.Errorf("allowed origins = %#v", config.allowedOrigin)
		}
		if config.cookieSecure {
			t.Error("cookieSecure = true, want false")
		}
	})

	t.Run("multiple exact origins", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://localhost/example")
		t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.example.com, http://localhost:3000")
		t.Setenv("COOKIE_SECURE", "true")

		config, err := loadApplicationConfig()
		if err != nil {
			t.Fatalf("loadApplicationConfig() error = %v", err)
		}
		if len(config.allowedOrigin) != 2 || !config.cookieSecure {
			t.Errorf("config = %#v", config)
		}
	})

	for _, tt := range []struct {
		name       string
		database   string
		origins    string
		secure     string
		wantErrMsg string
	}{
		{name: "database required", origins: defaultAllowedOrigin, wantErrMsg: "DATABASE_URL is required"},
		{name: "wildcard rejected", database: "postgres://localhost/example", origins: "*", wantErrMsg: "cannot use *"},
		{name: "origin path rejected", database: "postgres://localhost/example", origins: "https://app.example.com/path", wantErrMsg: "invalid CORS origin"},
		{name: "non HTTP origin rejected", database: "postgres://localhost/example", origins: "ftp://app.example.com", wantErrMsg: "invalid CORS origin"},
		{name: "invalid cookie flag", database: "postgres://localhost/example", origins: defaultAllowedOrigin, secure: "sometimes", wantErrMsg: "COOKIE_SECURE"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", tt.database)
			t.Setenv("CORS_ALLOWED_ORIGINS", tt.origins)
			t.Setenv("COOKIE_SECURE", tt.secure)

			_, err := loadApplicationConfig()
			if err == nil || !strings.Contains(err.Error(), tt.wantErrMsg) {
				t.Fatalf("error = %v, want message containing %q", err, tt.wantErrMsg)
			}
		})
	}
}

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := setupRouter(nil)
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
			router := setupRouter(nil)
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
