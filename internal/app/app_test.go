package app

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRunServerWaitsForInFlightRequest(t *testing.T) {
	t.Parallel()

	listener := localListener(t)
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(requestStarted)
			<-releaseRequest
			w.WriteHeader(http.StatusNoContent)
		}),
	}

	ctx, cancel := context.WithCancel(context.Background())
	serverResult := make(chan error, 1)
	go func() {
		serverResult <- runServer(ctx, server, listener, time.Second, "test", testLogger())
	}()

	requestResult := make(chan error, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String()) //nolint:gosec
		if err == nil {
			err = response.Body.Close()
		}
		requestResult <- err
	}()

	awaitSignal(t, requestStarted, "request to start")
	cancel()

	select {
	case err := <-serverResult:
		t.Fatalf("runServer() returned before request completed: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	close(releaseRequest)
	if err := awaitResult(t, requestResult, "request to complete"); err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if err := awaitResult(t, serverResult, "server to stop"); err != nil {
		t.Fatalf("runServer() error = %v", err)
	}
}

func TestRunServerForcesCloseAfterShutdownTimeout(t *testing.T) {
	t.Parallel()

	listener := localListener(t)
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	server := &http.Server{
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			close(requestStarted)
			<-releaseRequest
		}),
	}

	ctx, cancel := context.WithCancel(context.Background())
	serverResult := make(chan error, 1)
	go func() {
		serverResult <- runServer(ctx, server, listener, 25*time.Millisecond, "test", testLogger())
	}()

	requestResult := make(chan error, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String()) //nolint:gosec
		if err == nil {
			err = response.Body.Close()
		}
		requestResult <- err
	}()

	awaitSignal(t, requestStarted, "request to start")
	cancel()

	err := awaitResult(t, serverResult, "server shutdown timeout")
	if err == nil || !strings.Contains(err.Error(), "graceful shutdown") {
		t.Fatalf("runServer() error = %v, want graceful shutdown error", err)
	}

	close(releaseRequest)
	_ = awaitResult(t, requestResult, "request to unblock")
}

func localListener(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	t.Cleanup(func() {
		_ = listener.Close()
	})
	return listener
}

func awaitSignal(t *testing.T, signal <-chan struct{}, description string) {
	t.Helper()

	select {
	case <-signal:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", description)
	}
}

func awaitResult[T any](t *testing.T, result <-chan T, description string) T {
	t.Helper()

	select {
	case value := <-result:
		return value
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", description)
		var zero T
		return zero
	}
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
