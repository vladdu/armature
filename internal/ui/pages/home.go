// Package pages holds the application's page components.
//
// Pages render content only. The surrounding chrome — header, navigation,
// footer — is added by internal/ui, which keeps pages free of any dependency on
// the layout or the route table.
package pages

import "github.com/maxence-charriere/go-app/v11/pkg/app"

// Home is the landing page.
type Home struct {
	app.Compo
}

func (h *Home) Render() app.UI {
	return app.Div().Body(
		app.H2().
			Class("text-3xl font-semibold tracking-tight text-slate-900 dark:text-slate-50").
			Text("One codebase, three targets"),

		app.P().
			Class("mt-3 max-w-2xl text-slate-600 dark:text-slate-400").
			Text("This page is a Go component compiled to WebAssembly. The same binary "+
				"is served by a plain HTTP server, installed as a PWA, and hosted in a "+
				"native OS WebView."),

		app.Div().
			Class("mt-8 grid gap-4 sm:grid-cols-3").
			Body(
				homeCard("Web", "go build ./cmd/web", "net/http on :8000. Nothing exotic."),
				homeCard("Desktop", "go build -tags desktop ./cmd/desktop", "glaze drives the system WebView. No CGo, no bundled engine."),
				homeCard("PWA", "same server", "go-app emits the manifest and a service worker for offline use."),
			),
	)
}

func homeCard(title, code, body string) app.UI {
	return app.Div().
		Class("rounded-lg border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900").
		Body(
			app.H3().
				Class("font-medium text-slate-900 dark:text-slate-100").
				Text(title),
			app.Code().
				Class("mt-2 block truncate text-xs text-indigo-600 dark:text-indigo-400").
				Text(code),
			app.P().
				Class("mt-3 text-sm text-slate-600 dark:text-slate-400").
				Text(body),
		)
}
