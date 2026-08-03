package pages

import (
	"strconv"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// Counter demonstrates component state and event handling.
type Counter struct {
	app.Compo

	count int
}

func (c *Counter) Render() app.UI {
	return app.Div().Body(
		app.H2().
			Class("text-3xl font-semibold tracking-tight text-slate-900 dark:text-slate-50").
			Text("Counter"),

		app.P().
			Class("mt-3 max-w-2xl text-slate-600 dark:text-slate-400").
			Text("State lives in a Go struct. Clicking a button mutates a field and "+
				"go-app diffs the tree."),

		app.Div().
			Class("mt-8 flex items-center gap-4").
			Body(
				counterButton("-", func(ctx app.Context, e app.Event) { c.count-- }),
				app.Span().
					Class("min-w-16 text-center font-mono text-4xl tabular-nums text-slate-900 dark:text-slate-50").
					Text(strconv.Itoa(c.count)),
				counterButton("+", func(ctx app.Context, e app.Event) { c.count++ }),
				app.Button().
					Class("ml-2 rounded-md px-3 py-2 text-sm text-slate-500 hover:text-slate-900 dark:hover:text-slate-100").
					Text("Reset").
					OnClick(func(ctx app.Context, e app.Event) { c.count = 0 }),
			),
	)
}

func counterButton(label string, onClick app.EventHandler) app.UI {
	return app.Button().
		Class("h-11 w-11 rounded-md bg-indigo-600 text-xl font-medium text-white " +
			"transition hover:bg-indigo-500 focus:outline-none focus:ring-2 " +
			"focus:ring-indigo-500 focus:ring-offset-2 dark:focus:ring-offset-slate-950").
		Text(label).
		OnClick(onClick)
}
