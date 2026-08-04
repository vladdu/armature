// Package meta holds the application's identity — the name, description and
// colours that distinguish one app from another.
//
// It is the file a new app rewrites first, and the file the template never
// touches again, so rewriting it costs nothing at the next template merge.
// See TEMPLATE.md.
package meta

const (
	// Name is the full application name: the PWA manifest name, and the
	// fallback the browser shows for an install prompt.
	Name = "Go WebUI"

	// ShortName is what fits under a home screen icon.
	ShortName = "GoWebUI"

	// Title is the default document title, shown before a page overrides it.
	Title = "Go WebUI"

	// Description goes into the manifest and the meta description tag.
	Description = "A cross-platform application skeleton built with Go, go-app and glaze."

	// Author is the manifest's author field.
	Author = "Go WebUI"

	// Lang is the document language.
	Lang = "en"

	// BackgroundColor paints the PWA splash screen before the app boots.
	BackgroundColor = "#f8fafc"

	// ThemeColor tints the browser and OS chrome around the app.
	ThemeColor = "#4f46e5"
)
