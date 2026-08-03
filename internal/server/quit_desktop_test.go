//go:build desktop

package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestQuitStopsTheHost(t *testing.T) {
	quit := make(chan struct{})
	handler := New(Config{
		Mode: ModeDesktop,
		Quit: func() { close(quit) },
	})

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/quit", nil))

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("POST /api/quit = %d, want 202", recorder.Code)
	}
	select {
	case <-quit:
	case <-time.After(time.Second):
		t.Fatal("the quit handler never called Config.Quit")
	}
}

// The handler answers before stopping the host, so the browser is not left
// waiting on a connection that is about to disappear.
func TestQuitAnswersEvenWithoutAHost(t *testing.T) {
	handler := New(Config{Mode: ModeDesktop})

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/quit", nil))

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("POST /api/quit with a nil Quit = %d, want 202", recorder.Code)
	}
}

func TestQuitRejectsGet(t *testing.T) {
	handler := New(Config{Mode: ModeDesktop, Quit: func() {}})

	if code := status(t, handler, http.MethodGet, "/api/quit"); code == http.StatusAccepted {
		t.Error("GET /api/quit was accepted; the endpoint should be POST only")
	}
}
