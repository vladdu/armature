// Package api holds the types exchanged between the server and the WASM client.
//
// It exists to be a leaf. The client lives in internal/ui/pages, and the import
// direction runs server -> ui -> routes -> pages, so a page cannot import
// internal/server to reuse a type without closing a cycle. Both sides depend on
// this package instead, and the wire format has one definition.
package api

// StatusPath is where Status is served. Shared so the handler and the client
// cannot drift apart over a string literal.
const StatusPath = "/api/status"

// Status is what the server reports about the build it is running.
type Status struct {
	// Mode is "web" or "desktop", the same value the client reads from the
	// MODE environment variable.
	Mode string `json:"mode"`

	// Version identifies the build. Empty when nothing was stamped, which is
	// what a `go run` development build looks like.
	Version string `json:"version"`
}
