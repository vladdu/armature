//go:build !desktop

package server

import (
	"net/http"
	"testing"
)

// The quit endpoint must not exist outside desktop builds: a website that can
// shut its own server down is a denial of service waiting to happen.
func TestQuitIsAbsentWithoutTheDesktopTag(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	if code := status(t, handler, http.MethodPost, "/api/quit"); code != http.StatusNotFound {
		t.Errorf("POST /api/quit = %d, want 404", code)
	}
}
