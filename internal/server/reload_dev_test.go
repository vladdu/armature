//go:build dev

package server

import "testing"

func TestBuildIDIsServed(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	if got := get(t, handler, "/api/build"); got != buildID {
		t.Errorf("GET /api/build = %q, want %q", got, buildID)
	}
	if buildID == "" {
		t.Error("buildID is empty; the dev client would never detect a restart")
	}
}
