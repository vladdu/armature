package ui

import (
	"net/http"

	"webui/internal/meta"
	"webui/internal/routes"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// ModeDesktop is the value of the MODE environment variable when the app is
// hosted in a native window. The host sets it through app.Handler.Env.
//
// This deliberately duplicates server.ModeDesktop rather than importing it.
// The import direction is server -> ui, so taking the constant from there
// would close a cycle, and ui is also compiled into the WASM client, which has
// no reason to carry the server package at all. The pair is covered by
// TestShellAgreesWithServerOnDesktopMode in internal/server, which is where
// both packages can be seen at once.
const ModeDesktop = "desktop"

// Shell renders the chrome around a page: header, navigation, main content and
// footer. activePath marks the current entry in the navigation bar.
func Shell(activePath string, content app.UI) app.UI {
	// The safe-area insets matter once the app is installed to a phone's home
	// screen: go-app emits viewport-fit=cover, so the page runs under the status
	// bar, the notch and the home indicator unless it pads itself away from
	// them. They are zero everywhere else.
	return app.Div().
		Class("flex min-h-screen flex-col bg-slate-50 text-slate-900 "+
			"pl-[env(safe-area-inset-left)] pr-[env(safe-area-inset-right)] "+
			"dark:bg-slate-950 dark:text-slate-50").
		Body(
			header(activePath),
			app.Main().
				Class("mx-auto w-full max-w-5xl flex-1 px-6 py-10").
				Body(content),
			footer(),
		)
}

func header(activePath string) app.UI {
	return app.Header().
		Class("border-b border-slate-200 bg-white/80 pt-[env(safe-area-inset-top)] " +
			"backdrop-blur dark:border-slate-800 dark:bg-slate-900/80").
		Body(
			app.Div().
				Class("mx-auto flex h-14 w-full max-w-5xl items-center gap-6 px-6").
				Body(
					app.A().
						Class("font-semibold tracking-tight").
						Href("/").
						Text(meta.Name),

					app.Nav().
						Class("flex items-center gap-1").
						Body(
							app.Range(routes.Table).Slice(func(i int) app.UI {
								r := routes.Table[i]
								if !r.Nav {
									return app.Text("")
								}
								return navLink(r, r.Path == activePath)
							}),
						),

					app.Div().Class("flex-1"),

					// Rendered only when the app runs inside a native window.
					app.If(app.Getenv("MODE") == ModeDesktop, exitButton),
				),
		)
}

func navLink(r routes.Route, active bool) app.UI {
	class := "rounded-md px-3 py-1.5 text-sm transition "
	if active {
		class += "bg-indigo-50 font-medium text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300"
	} else {
		class += "text-slate-600 hover:bg-slate-100 hover:text-slate-900 " +
			"dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
	}

	return app.A().
		Class(class).
		Href(r.Path).
		Text(r.Title)
}

func exitButton() app.UI {
	return app.Button().
		Class("rounded-md border border-slate-300 px-3 py-1.5 text-sm text-slate-600 " +
			"transition hover:border-red-300 hover:bg-red-50 hover:text-red-700 " +
			"dark:border-slate-700 dark:text-slate-400 dark:hover:border-red-800 " +
			"dark:hover:bg-red-950 dark:hover:text-red-300").
		Title("Close the application").
		Text("Exit").
		OnClick(func(ctx app.Context, e app.Event) {
			ctx.Async(func() {
				resp, err := http.Post("/api/quit", "application/json", nil)
				if err != nil {
					app.Log("quit request failed:", err)
					return
				}
				resp.Body.Close()
			})
		})
}

func footer() app.UI {
	return app.Footer().
		Class("border-t border-slate-200 pb-[env(safe-area-inset-bottom)] dark:border-slate-800").
		Body(
			app.Div().
				Class("mx-auto flex w-full max-w-5xl items-center justify-between px-6 py-4 text-xs text-slate-500").
				Body(
					app.Span().Text("go-app · glaze · Tailwind"),
					app.Span().Text(modeLabel()),
				),
		)
}

func modeLabel() string {
	if app.Getenv("MODE") == ModeDesktop {
		return "desktop"
	}
	return "web"
}
