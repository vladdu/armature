# go-webui

A cross-platform application skeleton in Go. One codebase and one WebAssembly
UI, three ways to run it:

| Target  | Command            | What it is                                            |
| ------- | ------------------ | ----------------------------------------------------- |
| Web     | `just run`         | A plain `net/http` server on `:8000`                   |
| Desktop | `just run-desktop` | A native OS WebView window                             |
| PWA     | `just run`         | The same server; installable, with offline support     |

Built with [go-app v11](https://github.com/maxence-charriere/go-app),
[glaze](https://github.com/crgimenes/glaze), Tailwind CSS v4 and `just`.

## Getting started

```sh
just setup   # downloads the Tailwind CLI and watchexec into ./bin
just run     # http://localhost:8000
```

Requirements: Go 1.24+, `just`, and a system WebView for the desktop target
(WebView2 on Windows, WKWebView on macOS, WebKitGTK on Linux — on Debian and
Ubuntu, `apt install libwebkit2gtk-4.1-0`).

## Commands

```sh
just dev            # rebuild and reload the browser on every source change
just run            # web + PWA
just run-desktop    # native window
just test           # the suite, once per build tag combination
just check          # vet, test and build every target
just build-all      # cross-compile web and desktop for every platform
```

## Adding a page

1. Add a component to `internal/ui/pages/`. It renders content only — the
   header, nav and footer are added for it.
2. Add one line to `Table` in `internal/routes/routes.go`.

That is the whole change: client routing, server routing, offline precaching and
the nav bar all read from that table.

Markup helpers private to one page are prefixed with that page's name
(`homeCard`, `aboutRow`), because `pages` is a single package and a bare `card`
or `row` would collide with the next page that wants one. When a second page
genuinely needs a helper, promote it to `internal/ui` as an exported function
instead of copying it.

## Layout

```
cmd/
  web/       web server host    (no build tag)
  desktop/   native window host (-tags desktop)
  wasm/      the browser entry point
internal/
  routes/    the route table
  ui/        layout shell and the page wrapper
  ui/pages/  page components
  server/    the http.Handler shared by both hosts
web/         Tailwind input, generated CSS, wasm output, icons
docs/        design notes
```

The design and the reasoning behind it are in [docs/design.md](docs/design.md).
