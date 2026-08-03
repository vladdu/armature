package pages

import (
	"strconv"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// savedCountKey names the persisted counter's state. State keys live in one
// app-wide namespace, so they read best prefixed with their owner.
const savedCountKey = "counter/saved"

// Counter demonstrates the two kinds of state a page can hold.
type Counter struct {
	app.Compo

	// count lives in this struct and dies with it: navigating away destroys
	// the component, and coming back builds a fresh one.
	count int

	// saved lives in go-app's state store, which is backed by local storage.
	// The field is only a view of it, refreshed by the observer set up below.
	saved int
}

func (c *Counter) OnMount(ctx app.Context) {
	// ObserveState reads the current value into saved — falling back to local
	// storage when the store is cold, which is what happens after a reload —
	// and keeps it current if anything else changes it.
	ctx.ObserveState(savedCountKey, &c.saved)
}

func (c *Counter) Render() app.UI {
	return app.Div().Body(
		app.H2().
			Class("text-3xl font-semibold tracking-tight text-slate-900 dark:text-slate-50").
			Text("Counter"),

		app.P().
			Class("mt-3 max-w-2xl text-slate-600 dark:text-slate-400").
			Text("Both counters are Go, and neither one writes any JavaScript. "+
				"They differ in where the number lives."),

		app.Div().
			Class("mt-8 flex flex-col gap-8").
			Body(
				counterRow(
					"In memory",
					"A field on the component. Navigate away and it is gone.",
					c.count, c.decrement, c.increment, c.reset,
				),
				counterRow(
					"Persisted",
					"go-app's state store, backed by local storage. Survives navigation, "+
						"reload, and restarting the app.",
					c.saved, c.decrementSaved, c.incrementSaved, c.resetSaved,
				),
			),
	)
}

func (c *Counter) increment(ctx app.Context, e app.Event) { c.count++ }
func (c *Counter) decrement(ctx app.Context, e app.Event) { c.count-- }
func (c *Counter) reset(ctx app.Context, e app.Event)     { c.count = 0 }

func (c *Counter) incrementSaved(ctx app.Context, e app.Event) { c.setSaved(ctx, c.saved+1) }
func (c *Counter) decrementSaved(ctx app.Context, e app.Event) { c.setSaved(ctx, c.saved-1) }
func (c *Counter) resetSaved(ctx app.Context, e app.Event)     { c.setSaved(ctx, 0) }

// setSaved writes through the state store rather than assigning to c.saved.
// The observer set up in OnMount is what puts the new value back on the field,
// so every reader of this state stays in step.
func (c *Counter) setSaved(ctx app.Context, v int) {
	ctx.SetState(savedCountKey, v).Persist()
}

func counterRow(title, description string, value int, dec, inc, reset app.EventHandler) app.UI {
	return app.Div().Body(
		app.H3().
			Class("font-medium text-slate-900 dark:text-slate-100").
			Text(title),
		app.P().
			Class("mt-1 max-w-md text-sm text-slate-500 dark:text-slate-400").
			Text(description),

		app.Div().
			Class("mt-4 flex items-center gap-4").
			Body(
				counterButton("-", dec),
				app.Span().
					Class("min-w-16 text-center font-mono text-4xl tabular-nums text-slate-900 dark:text-slate-50").
					Text(strconv.Itoa(value)),
				counterButton("+", inc),
				app.Button().
					Class("ml-2 rounded-md px-3 py-2 text-sm text-slate-500 hover:text-slate-900 dark:hover:text-slate-100").
					Text("Reset").
					OnClick(reset),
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
