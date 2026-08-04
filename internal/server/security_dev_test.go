//go:build dev

package server

import (
	"strings"
	"testing"
)

// cmd/wasm/reload_dev.go calls eval to drop the service worker before
// reloading. Without this the dev loop breaks in a way that looks like the
// reload simply not firing.
func TestDevPolicyAllowsTheReloadEval(t *testing.T) {
	csp := headers(t, "/").Get("Content-Security-Policy")

	if !strings.Contains(strings.ReplaceAll(csp, "'wasm-unsafe-eval'", ""), "'unsafe-eval'") {
		t.Errorf("the dev policy blocks the reload's eval.\nCSP: %s", csp)
	}
}
