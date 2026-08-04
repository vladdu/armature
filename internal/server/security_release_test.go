//go:build !dev

package server

import (
	"strings"
	"testing"
)

// The dev build relaxes script-src so the reload's eval works. A release that
// shipped with it would give up most of what the policy is for, and nothing
// about the running app would look different.
func TestReleasePolicyForbidsEval(t *testing.T) {
	csp := headers(t, "/").Get("Content-Security-Policy")

	if strings.Contains(csp, "'unsafe-eval'") && !strings.Contains(csp, "'wasm-unsafe-eval'") {
		t.Fatalf("unreachable guard tripped: %s", csp)
	}
	if strings.Contains(strings.ReplaceAll(csp, "'wasm-unsafe-eval'", ""), "'unsafe-eval'") {
		t.Errorf("a release build allows 'unsafe-eval'.\nCSP: %s", csp)
	}
}
