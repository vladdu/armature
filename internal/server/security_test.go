package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func headers(t *testing.T, path string) http.Header {
	t.Helper()

	recorder := httptest.NewRecorder()
	New(Config{Mode: ModeWeb}).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder.Header()
}

func TestSecurityHeadersAreServed(t *testing.T) {
	got := headers(t, "/")

	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}
	for name, value := range want {
		if got.Get(name) != value {
			t.Errorf("%s = %q, want %q", name, got.Get(name), value)
		}
	}
	if got.Get("Content-Security-Policy") == "" {
		t.Error("no Content-Security-Policy header")
	}
}

// Instantiating the WebAssembly module counts as evaluation. Without this
// source the app does not boot at all, and the page is blank with only a
// console error to say why.
func TestPolicyAllowsWasmInstantiation(t *testing.T) {
	csp := headers(t, "/").Get("Content-Security-Policy")

	if !strings.Contains(csp, "'wasm-unsafe-eval'") {
		t.Errorf("script-src has no 'wasm-unsafe-eval'; the app cannot start.\nCSP: %s", csp)
	}
}

// Everything the page loads is same-origin, so a policy that has to name a host
// means something started reaching off-origin. web/icon.svg exists so that the
// favicon does not.
func TestPolicyNamesNoExternalHost(t *testing.T) {
	csp := headers(t, "/").Get("Content-Security-Policy")

	for _, directive := range strings.Split(csp, ";") {
		if strings.Contains(directive, "http") {
			t.Errorf("policy allows an external host: %q", strings.TrimSpace(directive))
		}
	}
}

func TestPageDoesNotReferenceAnExternalHost(t *testing.T) {
	page := get(t, New(Config{Mode: ModeWeb}), "/")

	if strings.Contains(page, "raw.githubusercontent.com") {
		t.Error("the page still points at go-app's hosted icon; Icon.SVG is not set")
	}
}

func TestHeadersSurviveCompression(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")

	recorder := httptest.NewRecorder()
	New(Config{Mode: ModeWeb}).ServeHTTP(recorder, request)

	if recorder.Header().Get("Content-Security-Policy") == "" {
		t.Error("the policy is missing once the response is gzipped")
	}
}
