package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

// listen returns a listener on a free loopback port.
func listen(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	return listener
}

// waitUntilRefused blocks until addr stops accepting connections.
func waitUntilRefused(t *testing.T, addr string) {
	t.Helper()

	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err != nil {
			return
		}
		conn.Close()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the listener never stopped accepting connections")
}

func TestServeLetsInFlightRequestsFinishAfterCancel(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		_, _ = io.WriteString(w, "finished")
	})

	listener := listen(t)
	url := "http://" + listener.Addr().String() + "/"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	served := make(chan error, 1)
	go func() { served <- serve(ctx, listener, handler) }()

	body := make(chan string, 1)
	go func() {
		resp, err := http.Get(url)
		if err != nil {
			body <- "request failed: " + err.Error()
			return
		}
		defer resp.Body.Close()

		b, err := io.ReadAll(resp.Body)
		if err != nil {
			body <- "read failed: " + err.Error()
			return
		}
		body <- string(b)
	}()

	<-started // the request is being handled
	cancel()  // the signal arrives mid-request

	// Only release the handler once the listener has stopped accepting, which
	// proves the shutdown path is underway while the request is still open.
	// Releasing earlier lets the response win the race, and the test then
	// passes even against a server that drops in-flight requests.
	waitUntilRefused(t, listener.Addr().String())

	close(release)

	select {
	case got := <-body:
		if got != "finished" {
			t.Errorf("response body = %q, want the handler to have completed", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the in-flight request never completed")
	}

	select {
	case err := <-served:
		if err != nil {
			t.Errorf("serve returned %v, want a clean shutdown", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not return after its context was cancelled")
	}
}

func TestServeStopsAcceptingOnceItHasReturned(t *testing.T) {
	listener := listen(t)
	addr := listener.Addr().String()

	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- serve(ctx, listener, http.NotFoundHandler()) }()

	// Prove the port was live before the shutdown, so the dial failing
	// afterwards means something.
	resp, err := http.Get("http://" + addr + "/")
	if err != nil {
		t.Fatalf("server was not serving before shutdown: %v", err)
	}
	resp.Body.Close()

	cancel()
	if err := <-served; err != nil {
		t.Fatalf("serve: %v", err)
	}

	if _, err := net.DialTimeout("tcp", addr, time.Second); err == nil {
		t.Error("the port still accepts connections after shutdown")
	}
}

func TestServeReportsAListenerThatIsAlreadyClosed(t *testing.T) {
	listener := listen(t)
	listener.Close()

	err := serve(context.Background(), listener, http.NotFoundHandler())
	if err == nil {
		t.Fatal("serve returned nil for a closed listener, want the accept error")
	}
}
