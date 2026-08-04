//go:build !dev

package server

import (
	"net/http"
	"testing"
)

// The build endpoint is the dev loop's reload signal and has no business in a
// shipped binary: it hands an anonymous client a value that changes on every
// restart, and it exists only to be polled once a second.
//
// /api/quit has had this test since it was written (quit_web_test.go). This one
// was missing, so the "only in dev builds" half of the claim was never checked,
// and a registrar that lost its build tag would have gone out unnoticed.
func TestBuildIsAbsentWithoutTheDevTag(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	if code := status(t, handler, http.MethodGet, "/api/build"); code != http.StatusNotFound {
		t.Errorf("GET /api/build = %d, want 404", code)
	}
}
