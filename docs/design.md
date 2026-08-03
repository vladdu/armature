# go-webui — design

A cross-platform application skeleton in Go. One codebase, one WebAssembly UI,
three ways to run it:

| Target  | Command            | How it runs                                                |
| ------- | ------------------ | ---------------------------------------------------------- |
| Web     | `just run`         | Plain `net/http` server on `:8000`                          |
| Desktop | `just run-desktop` | Native OS WebView (glaze) over a loopback HTTP server       |
| PWA     | `just run`         | Same server; go-app emits the manifest and a service worker |

Stack: [go-app v11](https://github.com/maxence-charriere/go-app) for the
WebAssembly UI, [glaze](https://github.com/crgimenes/glaze) for the CGo-free
desktop WebView, Tailwind CSS v4 (standalone CLI) for styling, `just` for builds.

## Layout

```
cmd/
  web/      web server host   (no build tag)
  desktop/  native window host (-tags desktop)
  wasm/     the browser/WASM entry point
internal/
  routes/   the route table
  ui/       layout shell + the page wrapper
  ui/pages/ page components (pure content, no chrome)
  server/   the shared http.Handler, plus tag-gated extras
web/        Tailwind input, generated CSS, wasm artifacts, icons
```

## Decisions

### 1. Route table as the source of truth

`internal/routes.Table` is a `[]Route{Path, Title, Nav, New}` slice. Three
consumers read it:

- `cmd/wasm` registers `app.Route(r.Path, ...)` for each entry — client routing.
- `internal/server` hands go-app the paths so deep links and offline precaching
  cover every page.
- `internal/ui.Shell` renders the nav bar from the entries with `Nav: true`.

Adding a page is one line in the table plus one file in `ui/pages`.

Import direction avoids a cycle by keeping pages ignorant of the layout:

```
pages  -> app
routes -> app, pages
ui     -> app, routes
cmd/*  -> routes, ui, server
```

### 2. Layout helper

Pages render only their own content. `ui.NewPage(route)` wraps a page component
in `ui.Shell`, which draws the header, nav, `<main>` and footer, marks the active
link, and sets the document title. The wrapper is applied once at route
registration, not repeated in every page.

One constraint this imposes: because every route resolves to the same `*ui.Page`
type, go-app reuses the mounted instance across navigations rather than
replacing it, and its `updateComponent` copies only **exported** fields from the
new instance to the old one. `Page.Path` is therefore exported, and `OnUpdate`
rebuilds the content component for the new path. With an unexported field the
URL changes and the page does not.

### 3. Conditional exit button

The host sets `app.Handler.Env["MODE"]` to `"web"` or `"desktop"`. The WASM build
reads it with `app.Getenv("MODE")` and renders the exit button only in desktop
mode. Clicking it POSTs to `/api/quit`, a route that is compiled into the binary
only under the `desktop` build tag, and which calls the WebView's `Terminate`.

go-app ships `Env` to the client and also mirrors it into the process
environment, so `app.Getenv` returns the same value during the server-side
render as it does in the browser and the pre-rendered HTML matches what the
client produces on hydration.

One WASM artifact serves all three targets. On the web build the route does not
exist and the button is never rendered.

### 4. Build-tag switching

| Tag       | Effect                                                            |
| --------- | ----------------------------------------------------------------- |
| _(none)_  | `cmd/web`: `http.ListenAndServe`                                   |
| `desktop` | `cmd/desktop`: real main; `internal/server` registers `/api/quit`  |
| `dev`     | `internal/server` registers `/api/build`; WASM polls it and reloads |

`internal/server` keeps a `var extras []func(*http.ServeMux, Config)`. Each
tag-gated file appends its registrar in `init()`, so tag combinations do not
multiply into a matrix of stub files.

`cmd/desktop` also carries a `!desktop` stub that prints a build hint instead of
failing `go build ./...`.

### 5. Desktop window

`glaze.AppWindow` wraps an `http.Handler` in a window in a single call, but it
exposes no handle to the WebView, so nothing can call `Terminate` for the exit
button. `cmd/desktop` therefore does the same three steps by hand — listen on
`127.0.0.1:0`, `glaze.New`, `Navigate` — which is about ten extra lines and
yields both a clean shutdown and a working exit button. The handler passed to the
window is byte-for-byte the one the web server uses.

### 6. PWA

`app.Handler` generates `manifest.webmanifest`, `app-worker.js` and the offline
precache list from its own configuration. Icons are committed as PNGs under
`web/` (192, 512, and a maskable 512) so the app works fully offline.

### 7. Dev hot-reload

`just dev` runs `watchexec` over `*.go` and `*.css`. On change it rebuilds the
Tailwind bundle and the WASM binary, then restarts the server with `-tags dev`.

The dev server exposes `GET /api/build`, which returns a build ID generated at
process start. The dev WASM build polls it once a second and reloads the page
when the ID changes; failed requests are ignored, since that is what a restart
looks like from the client.

Polling rather than SSE, deliberately: an `EventSource` whose reconnect is
refused goes to `CLOSED` in Chrome and never recovers, and a refused reconnect
is precisely what a server restart produces. Measured, not assumed.

The reload first unregisters the service worker and clears its caches.
go-app registers a worker that precaches `app.wasm`, so without this step the
page comes back running the previous build.

`just setup` downloads both the Tailwind CLI and `watchexec` into `./bin`, so a
clone needs nothing beyond Go and `just`.

## Tests

`just test` runs the suite three times — untagged, `-tags desktop`, `-tags dev` —
because the tag-gated routes only exist in their own build.

What is covered: the route table's invariants, that every table entry is served
and unknown paths are not, that pages are pre-rendered with a nav bar, that the
exit button follows `Mode`, that `/api/quit` exists only in desktop builds and
calls `Config.Quit`, and that `/api/build` exists only in dev builds.

`TestPageRebuildsContentWhenReused` deserves a note: it reproduces go-app's
component-reuse step — copying exported settable fields onto the mounted
instance — and fails if `Page.Path` stops being exported. That is the bug in
section 2, which is invisible to every other test because it only appears during
client-side navigation.

Each test was checked against a deliberately broken version of the code it
covers, so a passing suite means something.

## Verification

All of the following were run against this code, not assumed:

- `just check`: vet, the three test suites, and builds for the web, desktop and
  wasm targets.
- Web: `/`, `/counter` and `/about` return 200, an unknown path returns 404,
  `/web/app.wasm` and `/web/app.css` return 200, `/manifest.webmanifest` returns
  valid JSON, and `POST /api/quit` returns 404.
- Browser: the WASM app boots with no console errors, the counter holds state,
  and client-side navigation updates content, document title and the active nav
  link together.
- Desktop: the window opens on WebKitGTK, the served page carries `MODE=desktop`
  and the exit button, and `POST /api/quit` terminates the process and releases
  the port.
- Dev: editing a Go source file rebuilds the CSS and the WASM binary and the
  browser reloads itself onto the new build, staying on the current route.
