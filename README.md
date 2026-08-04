# armature

[![check](https://github.com/vladdu/armature/actions/workflows/check.yml/badge.svg)](https://github.com/vladdu/armature/actions/workflows/check.yml)

A cross-platform application skeleton in Go. One codebase and one WebAssembly
UI, four ways to run it:

| Target  | Command            | What it is                                            |
| ------- | ------------------ | ----------------------------------------------------- |
| Web     | `just run`         | A plain `net/http` server on `:8000`                   |
| Desktop | `just run-desktop` | A native OS WebView window                             |
| PWA     | `just run`         | The same server; installable, with offline support     |
| Mobile  | `just run`         | The PWA, installed to an Android or iOS home screen    |

Built with [go-app v11](https://github.com/maxence-charriere/go-app),
[glaze](https://github.com/crgimenes/glaze), Tailwind CSS v4 and `just`.

The name is the sculptor's term. An armature is the wire frame a figure is
built around: structural, deliberately minimal, and hidden inside the finished
piece. Apps built from this one rewrite the identity, delete the demo pages and
add their own, and the skeleton stays underneath holding the shape.

## Getting started

```sh
just setup   # downloads the Tailwind CLI, watchexec and cloudflared into ./bin
just run     # http://localhost:8000
```

Requirements: Go 1.26.5+, `just`, `bash` and `curl`. `just setup` fetches
everything else into `./bin`.

Two recipes need one more thing each: `just serve-static` runs `python3`, and
`just release` needs `zip` and a `git` checkout with its history, because the
archive names come from `git describe`.

The desktop target needs a system WebView: WebView2 on Windows, WKWebView on
macOS, WebKitGTK on Linux (on Debian and Ubuntu,
`apt install libwebkit2gtk-4.1-0`).

Development is Linux and macOS. `just setup` knows the download URLs for those
two only, and the recipes are bash, so on Windows develop inside WSL. Windows
is fully supported as a *build target*: `just build-all` cross-compiles both
binaries for it, and CI does that on every push.

## Commands

```sh
just dev            # rebuild and reload the browser on every source change
just run            # web + PWA
just run-desktop    # native window
just phone          # public HTTPS URL, to install the PWA on a phone
just test           # the suite, once per build tag combination
just lint           # golangci-lint, once per build tag combination
just check          # everything above, and every build target; what CI runs
just static         # export to static files that need no server
just serve-static   # serve that export, to prove it runs serverless
just build-all      # cross-compile web and desktop for every platform
just release        # package those binaries with checksums
```

## Adding a page

1. Add a component to `internal/ui/pages/`. It renders content only; the
   header, nav and footer are added for it.
2. Add one line to `Table` in `internal/routes/routes.go`.

That is the whole change: client routing, server routing, offline precaching and
the nav bar all read from that table.

Markup helpers private to one page are prefixed with that page's name
(`homeCard`, `aboutRow`), because `pages` is a single package and a bare `card`
or `row` would collide with the next page that wants one. When a second page
genuinely needs a helper, promote it to `internal/ui` as an exported function
instead of copying it.

## Mobile

Mobile is the PWA: install it to an Android or iOS home screen and it runs
standalone and offline. There is no native wrapper here, but the app is shaped
so that adding one is packaging rather than a rewrite: `just static` exports it
to files that run with no Go process at all, which is exactly what a
[Capacitor](https://capacitorjs.com) bundle loads. See the mobile section of
[docs/design.md](docs/design.md) for why Capacitor, how a Trusted Web Activity
compares when the only goal is a Google Play listing, what Play requires either
way, and what is left to do.

To try it on a real phone, run `just phone`. It serves the app on a temporary
public `https://….trycloudflare.com` URL. Open that on the device and install
it from the browser menu, or from Share → Add to Home Screen on iOS, which never
prompts by itself. HTTPS is what makes the test meaningful: over plain `http://`
the browser registers no service worker, so there is no install and no offline
cache to check. Use this rather than `just dev`, whose reload deliberately wipes
the service worker on every rebuild. The URL is public until you stop the tunnel
with Ctrl-C.

## Layout

```
cmd/
  web/       web server host    (no build tag)
  desktop/   native window host (-tags desktop)
  static/    static-site export (no server needed)
  wasm/      the browser entry point
internal/
  api/       types shared by the server and the WASM client
  meta/      the app's name, description and colours
  routes/    the route table
  ui/        layout shell and the page wrapper
  ui/pages/  page components
  server/    the http.Handler shared by both hosts
web/         Tailwind input, generated CSS, wasm output, icons
docs/        design notes
```

The design and the reasoning behind it are in [docs/design.md](docs/design.md).

## Starting an app from this skeleton

Clone it, rewrite `internal/meta/meta.go` and the `name` variable in the
`Justfile`, and keep this repo as a `template` remote so later improvements can
be merged in. [TEMPLATE.md](TEMPLATE.md) has the full procedure, the map of
which files belong to the template and which to the app, and the workflow for
pushing a discovery back up.

[AGENTS.md](AGENTS.md) states the conventions an AI agent needs to work here
without breaking that arrangement.

## Licence

[MIT-0](LICENSE): MIT without the attribution clause, so an app built from this
skeleton owes nothing. There is no notice to preserve and no licence file it has
to keep. Replace `LICENSE` with the app's own terms, or delete it.
