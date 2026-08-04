// Package meta holds the application's identity: the name, description,
// colours and window size that distinguish one app from another.
//
// It is the file a new app rewrites first, and the file the template never
// touches again, so rewriting it costs nothing at the next template merge.
// See TEMPLATE.md.
package meta

const (
	// Name is the full application name: the PWA manifest name, and the
	// fallback the browser shows for an install prompt.
	Name = "Armature"

	// ShortName is what fits under a home screen icon.
	ShortName = "Armature"

	// Title is the default document title, shown before a page overrides it.
	Title = "Armature"

	// Description goes into the manifest and the meta description tag.
	Description = "A cross-platform application skeleton built with Go, go-app and glaze."

	// Author is the manifest's author field.
	Author = "Armature"

	// Lang is the document language.
	Lang = "en"

	// BackgroundColor paints the PWA splash screen before the app boots.
	BackgroundColor = "#f8fafc"

	// ThemeColor tints the browser and OS chrome around the app.
	ThemeColor = "#4f46e5"

	// WindowWidth and WindowHeight are the desktop window's initial size, in
	// the units the platform's WebView uses (logical pixels everywhere the
	// backends run). Only the desktop host reads them: the web, static and
	// wasm builds are sized by whatever is showing them.
	//
	// The window stays resizable, so these are a starting point rather than a
	// constraint. An app wanting a fixed-size window changes the resize hint
	// in cmd/desktop, which is template-owned.
	WindowWidth  = 1280
	WindowHeight = 800
)
