//go:build dev

package server

// The dev reload calls eval to unregister the service worker and clear its
// caches before reloading, in cmd/wasm/reload_dev.go. A page under the release
// policy blocks that, and the reload fails silently: the build ID changes, the
// page never comes back on the new build, and nothing says why.
//
// The relaxation is confined to the dev build, which is the same reason
// /api/build only exists there.
func init() { scriptSrc = append(scriptSrc, "'unsafe-eval'") }
