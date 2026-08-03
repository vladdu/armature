package pages

import "github.com/maxence-charriere/go-app/v11/pkg/app"

// About is a static content page.
type About struct {
	app.Compo
}

func (a *About) Render() app.UI {
	return app.Div().Body(
		app.H2().
			Class("text-3xl font-semibold tracking-tight text-slate-900 dark:text-slate-50").
			Text("About"),

		app.Dl().
			Class("mt-8 max-w-2xl divide-y divide-slate-200 dark:divide-slate-800").
			Body(
				aboutRow("UI", "go-app v11 — declarative components compiled to WebAssembly"),
				aboutRow("Desktop", "glaze — pure-Go WebView bindings, no CGo"),
				aboutRow("Styling", "Tailwind CSS v4 via the standalone CLI"),
				aboutRow("Builds", "just"),
			),
	)
}

func aboutRow(term, description string) app.UI {
	return app.Div().
		Class("flex gap-4 py-3").
		Body(
			app.Dt().
				Class("w-24 shrink-0 text-sm font-medium text-slate-900 dark:text-slate-100").
				Text(term),
			app.Dd().
				Class("text-sm text-slate-600 dark:text-slate-400").
				Text(description),
		)
}
