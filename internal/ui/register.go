package ui

import (
	"go-webui/internal/routes"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// Register binds every entry of the route table to its shell-wrapped component.
//
// Both sides need this: the WASM client to navigate, and the server to know
// which paths are real pages — go-app answers 404 for any path that was never
// registered — and to pre-render them for SEO and deep links.
func Register() {
	for _, r := range routes.Table {
		app.Route(r.Path, func() app.Composer { return NewPage(r) })
	}
}
