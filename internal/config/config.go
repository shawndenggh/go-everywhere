package config

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAppEnv                = "development"
	defaultHTTPAddr              = ":8080"
	defaultHTTPReadHeaderTimeout = 5 * time.Second
	defaultHTTPReadTimeout       = 10 * time.Second
	defaultHTTPWriteTimeout      = 30 * time.Second
	defaultHTTPIdleTimeout       = 120 * time.Second
	defaultHTTPShutdownTimeout   = 10 * time.Second
	defaultLogLevel              = slog.LevelInfo
)

// Config contains all application configuration resolved at startup.
type Config struct {
	AppEnv   string
	HTTP     HTTPConfig
	LogLevel slog.Level
}

// HTTPConfig contains the HTTP server address and timeout configuration.
type HTTPConfig struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

// LookupEnv resolves an environment variable and reports whether it exists.
type LookupEnv func(string) (string, bool)

// Load resolves configuration from the process environment.
func Load() (Config, error) {
	return LoadFrom(os.LookupEnv)
}

// LoadFrom resolves and validates configuration with the supplied environment lookup.
func LoadFrom(lookup LookupEnv) (Config, error) {
	cfg := Config{
		AppEnv: envString(lookup, "APP_ENV", defaultAppEnv),
		HTTP: HTTPConfig{
			Addr:              envString(lookup, "HTTP_ADDR", defaultHTTPAddr),
			ReadHeaderTimeout: defaultHTTPReadHeaderTimeout,
			ReadTimeout:       defaultHTTPReadTimeout,
			WriteTimeout:      defaultHTTPWriteTimeout,
			IdleTimeout:       defaultHTTPIdleTimeout,
			ShutdownTimeout:   defaultHTTPShutdownTimeout,
		},
		LogLevel: defaultLogLevel,
	}

	var err error
	cfg.HTTP.ReadHeaderTimeout, err = envDuration(
		lookup,
		"HTTP_READ_HEADER_TIMEOUT",
		defaultHTTPReadHeaderTimeout,
	)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.ReadTimeout, err = envDuration(lookup, "HTTP_READ_TIMEOUT", defaultHTTPReadTimeout)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.WriteTimeout, err = envDuration(lookup, "HTTP_WRITE_TIMEOUT", defaultHTTPWriteTimeout)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.IdleTimeout, err = envDuration(lookup, "HTTP_IDLE_TIMEOUT", defaultHTTPIdleTimeout)
	if err != nil {
		return Config{}, err
	}
	cfg.HTTP.ShutdownTimeout, err = envDuration(
		lookup,
		"HTTP_SHUTDOWN_TIMEOUT",
		defaultHTTPShutdownTimeout,
	)
	if err != nil {
		return Config{}, err
	}

	cfg.LogLevel, err = envLogLevel(lookup)
	if err != nil {
		return Config{}, err
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (cfg Config) validate() error {
	if strings.TrimSpace(cfg.AppEnv) == "" {
		return fmt.Errorf("APP_ENV must not be empty")
	}

	if err := validateAddress(cfg.HTTP.Addr); err != nil {
		return fmt.Errorf("HTTP_ADDR: %w", err)
	}

	timeouts := map[string]time.Duration{
		"HTTP_READ_HEADER_TIMEOUT": cfg.HTTP.ReadHeaderTimeout,
		"HTTP_READ_TIMEOUT":        cfg.HTTP.ReadTimeout,
		"HTTP_WRITE_TIMEOUT":       cfg.HTTP.WriteTimeout,
		"HTTP_IDLE_TIMEOUT":        cfg.HTTP.IdleTimeout,
		"HTTP_SHUTDOWN_TIMEOUT":    cfg.HTTP.ShutdownTimeout,
	}
	for name, timeout := range timeouts {
		if timeout <= 0 {
			return fmt.Errorf("%s must be greater than zero", name)
		}
	}

	return nil
}

func validateAddress(address string) error {
	if strings.TrimSpace(address) == "" {
		return fmt.Errorf("must not be empty")
	}

	_, port, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("must be in host:port form: %w", err)
	}

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return fmt.Errorf("port must be a number between 1 and 65535")
	}

	return nil
}

func envString(lookup LookupEnv, name, defaultValue string) string {
	if value, ok := lookup(name); ok {
		return value
	}
	return defaultValue
}

func envDuration(lookup LookupEnv, name string, defaultValue time.Duration) (time.Duration, error) {
	value, ok := lookup(name)
	if !ok {
		return defaultValue, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", name, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", name)
	}

	return duration, nil
}

func envLogLevel(lookup LookupEnv) (slog.Level, error) {
	value, ok := lookup("LOG_LEVEL")
	if !ok {
		return defaultLogLevel, nil
	}

	switch strings.ToLower(value) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, or error")
	}
}
