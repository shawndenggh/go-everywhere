package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestLoadFromDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := LoadFrom(environment(nil))
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}

	if cfg.AppEnv != "development" {
		t.Errorf("AppEnv = %q, want development", cfg.AppEnv)
	}
	if cfg.HTTP.Addr != ":8080" {
		t.Errorf("HTTP.Addr = %q, want :8080", cfg.HTTP.Addr)
	}
	if cfg.HTTP.ReadHeaderTimeout != 5*time.Second {
		t.Errorf("HTTP.ReadHeaderTimeout = %s, want 5s", cfg.HTTP.ReadHeaderTimeout)
	}
	if cfg.HTTP.ReadTimeout != 10*time.Second {
		t.Errorf("HTTP.ReadTimeout = %s, want 10s", cfg.HTTP.ReadTimeout)
	}
	if cfg.HTTP.WriteTimeout != 30*time.Second {
		t.Errorf("HTTP.WriteTimeout = %s, want 30s", cfg.HTTP.WriteTimeout)
	}
	if cfg.HTTP.IdleTimeout != 120*time.Second {
		t.Errorf("HTTP.IdleTimeout = %s, want 120s", cfg.HTTP.IdleTimeout)
	}
	if cfg.HTTP.ShutdownTimeout != 10*time.Second {
		t.Errorf("HTTP.ShutdownTimeout = %s, want 10s", cfg.HTTP.ShutdownTimeout)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %s, want info", cfg.LogLevel)
	}
}

func TestLoadFromOverrides(t *testing.T) {
	t.Parallel()

	cfg, err := LoadFrom(environment(map[string]string{
		"APP_ENV":                  "production",
		"HTTP_ADDR":                "127.0.0.1:9090",
		"HTTP_READ_HEADER_TIMEOUT": "1s",
		"HTTP_READ_TIMEOUT":        "2s",
		"HTTP_WRITE_TIMEOUT":       "3s",
		"HTTP_IDLE_TIMEOUT":        "4s",
		"HTTP_SHUTDOWN_TIMEOUT":    "5s",
		"LOG_LEVEL":                "DEBUG",
	}))
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}

	if cfg.AppEnv != "production" || cfg.HTTP.Addr != "127.0.0.1:9090" {
		t.Fatalf("LoadFrom() = %#v, want environment overrides", cfg)
	}
	if cfg.HTTP.ReadHeaderTimeout != time.Second ||
		cfg.HTTP.ReadTimeout != 2*time.Second ||
		cfg.HTTP.WriteTimeout != 3*time.Second ||
		cfg.HTTP.IdleTimeout != 4*time.Second ||
		cfg.HTTP.ShutdownTimeout != 5*time.Second {
		t.Errorf("HTTP timeouts = %#v, want supplied values", cfg.HTTP)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Errorf("LogLevel = %s, want debug", cfg.LogLevel)
	}
}

func TestLoadFromRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		environment map[string]string
		wantError   string
	}{
		{
			name:        "empty app environment",
			environment: map[string]string{"APP_ENV": ""},
			wantError:   "APP_ENV",
		},
		{
			name:        "empty address",
			environment: map[string]string{"HTTP_ADDR": ""},
			wantError:   "HTTP_ADDR",
		},
		{
			name:        "address without port",
			environment: map[string]string{"HTTP_ADDR": "localhost"},
			wantError:   "HTTP_ADDR",
		},
		{
			name:        "invalid port",
			environment: map[string]string{"HTTP_ADDR": "localhost:not-a-port"},
			wantError:   "port",
		},
		{
			name:        "port out of range",
			environment: map[string]string{"HTTP_ADDR": "localhost:65536"},
			wantError:   "port",
		},
		{
			name:        "malformed duration",
			environment: map[string]string{"HTTP_READ_TIMEOUT": "soon"},
			wantError:   "HTTP_READ_TIMEOUT",
		},
		{
			name:        "zero duration",
			environment: map[string]string{"HTTP_WRITE_TIMEOUT": "0s"},
			wantError:   "HTTP_WRITE_TIMEOUT",
		},
		{
			name:        "negative duration",
			environment: map[string]string{"HTTP_IDLE_TIMEOUT": "-1s"},
			wantError:   "HTTP_IDLE_TIMEOUT",
		},
		{
			name:        "invalid log level",
			environment: map[string]string{"LOG_LEVEL": "verbose"},
			wantError:   "LOG_LEVEL",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := LoadFrom(environment(tt.environment))
			if err == nil {
				t.Fatal("LoadFrom() error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.wantError) {
				t.Errorf("LoadFrom() error = %q, want it to contain %q", err, tt.wantError)
			}
		})
	}
}

func environment(values map[string]string) LookupEnv {
	return func(name string) (string, bool) {
		value, ok := values[name]
		return value, ok
	}
}
