package server

import (
	"net/http"
	"strings"
)

// scriptSrc is the script-src directive of the policy below.
//
// 'wasm-unsafe-eval' is not optional: instantiating a WebAssembly module counts
// as evaluation, and without it the app never boots. It is the narrow
// permission that exists precisely so wasm does not need 'unsafe-eval'.
//
// The dev build appends to this; see security_dev.go.
var scriptSrc = []string{"'self'", "'wasm-unsafe-eval'"}

// policy assembles the Content-Security-Policy header.
//
// It can afford to be strict because of what go-app emits: two external script
// tags, two stylesheet links, no inline <script>, no <style> element and no
// style attributes, and a generated app.js with no eval or Function
// constructor. All of that was read off a served page rather than assumed.
//
// Everything is same-origin. The one exception used to be the favicon, which
// go-app points at its own SVG on raw.githubusercontent.com when Icon.SVG is
// unset. web/icon.svg exists so that an app which is meant to work offline does
// not reach out to GitHub to draw its tab.
func policy() string {
	return strings.Join([]string{
		"default-src 'self'",
		"script-src " + strings.Join(scriptSrc, " "),
		"style-src 'self'",
		"img-src 'self' data:",
		"connect-src 'self'",
		"manifest-src 'self'",
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'none'",
		"frame-ancestors 'none'",
	}, "; ")
}

// secure adds the response headers that do not depend on how the app is
// deployed.
//
// Deliberately absent: Strict-Transport-Security, which belongs at whatever
// terminates TLS and is meaningless on the plain HTTP this serves, and
// Permissions-Policy, which depends on what an app actually uses.
//
// These are response headers, so they cover the web and desktop hosts but not
// `just static`. A static export is a directory of files, and its headers
// belong to whatever serves it. A Capacitor bundle sets its own policy.
func secure(next http.Handler) http.Handler {
	// Built once here rather than per request, and not at package scope: the
	// dev build appends to scriptSrc from an init function, which would still
	// be pending while package-level variables are being assigned.
	csp := policy()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Security-Policy", csp)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}
