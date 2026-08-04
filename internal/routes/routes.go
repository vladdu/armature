// Package routes holds the application's route table.
//
// The table is the single source of truth: client-side routing, the server's
// list of known pages and the navigation bar are all derived from it.
package routes

import (
	"webui/internal/ui/pages"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// Route describes one page of the application.
type Route struct {
	// Path is the URL path the page is served at.
	Path string

	// Title is shown in the navigation bar and the document title.
	Title string

	// Nav reports whether the route appears in the navigation bar.
	Nav bool

	// New builds a fresh instance of the page's content component.
	New func() app.Composer
}

// Table lists every page of the application. Add a page here.
var Table = []Route{
	{
		Path:  "/",
		Title: "Home",
		Nav:   true,
		New:   func() app.Composer { return &pages.Home{} },
	},
	{
		Path:  "/counter",
		Title: "Counter",
		Nav:   true,
		New:   func() app.Composer { return &pages.Counter{} },
	},
	{
		Path:  "/status",
		Title: "Status",
		Nav:   true,
		New:   func() app.Composer { return &pages.Status{} },
	},
	{
		Path:  "/about",
		Title: "About",
		Nav:   true,
		New:   func() app.Composer { return &pages.About{} },
	},
}

// Find returns the route registered at path.
func Find(path string) (Route, bool) {
	for _, r := range Table {
		if r.Path == path {
			return r, true
		}
	}
	return Route{}, false
}

// Paths returns every route path, in table order.
func Paths() []string {
	paths := make([]string, 0, len(Table))
	for _, r := range Table {
		paths = append(paths, r.Path)
	}
	return paths
}
