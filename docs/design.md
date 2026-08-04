# armature: design

A cross-platform application skeleton in Go. One codebase, one WebAssembly UI,
four ways to run it:

| Target  | Command            | How it runs                                                |
| ------- | ------------------ | ---------------------------------------------------------- |
| Web     | `just run`         | Plain `net/http` server on `:8000`                          |
| Desktop | `just run-desktop` | Native OS WebView (glaze) over a loopback HTTP server       |
| PWA     | `just run`         | Same server; go-app emits the manifest and a service worker |
| Mobile  | `just run`         | That PWA, installed to an Android or iOS home screen        |

Stack: [go-app v11](https://github.com/maxence-charriere/go-app) for the
WebAssembly UI, [glaze](https://github.com/crgimenes/glaze) for the CGo-free
desktop WebView, Tailwind CSS v4 (standalone CLI) for styling, `just` for
builds.

## Layout

```
cmd/
  web/      web server host    (no build tag)
  desktop/  native window host (-tags desktop)
  static/   static-site export (no server needed)
  wasm/     the browser/WASM entry point
internal/
  api/      types shared by the server and the WASM client
  meta/     the app's name, description and colours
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

- `cmd/wasm` registers `app.Route(r.Path, ...)` for each entry, which is client
  routing.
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
in `ui.Shell`, which draws the header, nav, `<main>` and footer, marks the
active link, and sets the document title. The wrapper is applied once at route
registration, not repeated in every page.

One constraint this imposes: because every route resolves to the same `*ui.Page`
type, go-app reuses the mounted instance across navigations rather than
replacing it, and its `updateComponent` copies only **exported** fields from the
new instance to the old one. `Page.Path` is therefore exported, and `OnUpdate`
rebuilds the content component for the new path. With an unexported field the
URL changes and the page does not.

### 3. Conditional exit button

The host sets `app.Handler.Env["MODE"]` to `"web"` or `"desktop"`. The WASM
build reads it with `app.Getenv("MODE")` and renders the exit button only in
desktop mode. Clicking it POSTs to `/api/quit`, a route compiled into the
binary only under the `desktop` build tag, which calls the WebView's
`Terminate`.

go-app ships `Env` to the client and also mirrors it into the process
environment, so `app.Getenv` returns the same value during the server-side
render as it does in the browser and the pre-rendered HTML matches what the
client produces on hydration.

One WASM artifact serves all three targets. On the web build the route does not
exist and the button is never rendered.

### 4. Build-tag switching

| Tag       | Effect                                                            |
| --------- | ----------------------------------------------------------------- |
| _(none)_  | `cmd/web`: plain HTTP server                                       |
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
button. `cmd/desktop` therefore does the same three steps by hand (listen on
`127.0.0.1:0`, `glaze.New`, `Navigate`), which is about ten extra lines and
yields both a clean shutdown and a working exit button. The handler passed to
the window is byte-for-byte the one the web server uses.

The initial size is `meta.WindowWidth` and `meta.WindowHeight` rather than a
literal in `cmd/desktop`, because the size an app wants its window to open at
is part of that app rather than part of the skeleton, and `internal/meta` is
the file an app is already expected to rewrite. `cmd/desktop` stays
template-owned and reads them.

There is deliberately no `meta.WindowMaximized` to go with them. glaze v0.0.47
exposes `SetSize` and a resize hint and nothing else: the `WebView` interface
has no maximize, and `AppOptions` has no field for it. Honouring a maximized
flag would mean driving the handle from `Window()` per platform, and it could
not use cgo, because `just build-all` sets `CGO_ENABLED=0` and glaze is pure
Go through purego for that reason. That is `gtk_window_maximize` through
`dlopen` on Linux, `zoom:` on the NSWindow on macOS and `ShowWindow` with
`SW_MAXIMIZE` on Windows: three platform-gated files of FFI in a template,
where `just check` compiles one of the three on any given machine and CI's
cross-compile job proves only that the other two build. The right layer for it
is glaze. Not verified: whether upstream would take the feature.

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

`just setup` downloads the Tailwind CLI, `watchexec`, `cloudflared` and
golangci-lint into `./bin`, so a clone needs nothing beyond Go, `just`, `bash`
and `curl`. Two recipes reach past that set: `serve-static` runs `python3` and
`release` needs `zip` and a `git` history for `git describe`.

Every one of those four tools is pinned to a version. Two of them were not:
Tailwind and `cloudflared` fetched `releases/latest`, so two clones a month
apart got different toolchains, and the CI cache is keyed on a hash of the
`Justfile`, which never changes when upstream publishes. That combination is
the bad one: the version can move without anything in the repo recording it,
and it can also fail to move when it should. Dependabot covers `go.mod` and the
actions; the `Justfile` strings are bumped by hand, and `just check` is what
says whether the new one works.

`just setup` knows the download URLs for Linux and macOS only, and every recipe
is bash, so Windows development goes through WSL. That is a deliberate asymmetry
rather than an oversight: Windows is a first-class *build* target,
cross-compiled by `just build-all` and by CI on every push, and adding four sets
of Windows download and unzip paths that nobody here can run would be untested
code merged into every derived app forever. The unsupported-platform message
names WSL rather than leaving the reader to guess.

### 8. Page state

The counter page carries two counters because a page has two places to keep a
number and the choice between them is not obvious.

A field on the component is the default. It dies when the component does, and
since every route builds a fresh component through `Route.New`, navigating away
resets it. That is go-app's own behaviour, and matching it keeps the wrapper in
section 2 from being a surprise.

`ctx.SetState(key, v).Persist()` is the other option. The value goes to go-app's
state store, which writes through to local storage, so it survives navigation, a
reload, and restarting the app. `ctx.ObserveState` in `OnMount` reads the value
back, falling back to local storage when the store is cold, which is exactly
the state a reload leaves it in, and keeps the field current afterwards. The
handlers write through the store rather than assigning to the field, so anything
else observing the same key stays in step.

This matters more here than on a website: the app also ships as a desktop binary
and an installed PWA, where forgetting everything on relaunch reads as a bug.
`.PersistWithEncryption()`, `.ExpiresIn()` and `.Broadcast()` are the other
options on that call, the last one syncing across open tabs.

Verified in a browser: the in-memory counter resets on a navigation round trip
while the persisted one holds, and the persisted one also survives a full page
reload with `counter/saved` present in local storage.

### 9. Mobile

Mobile ships as the PWA. There is no native wrapper in the repo, and the point
of this section is that adding one later should be packaging work, not a
rewrite. `cmd/static` has its own tests, because nothing else in the repo runs
it and a build that only compiles proves nothing about what it writes.

**Why Capacitor, when the time comes.** Of the four ways to wrap a web app,
Capacitor gives by far the best access to the device: camera, filesystem, push,
biometrics, share sheet, background tasks, with a mature plugin ecosystem, and
custom plugins are a Swift or Kotlin class plus a JS bridge, reachable from Go
through `app.Window().Get("Capacitor")`. `gomobile bind` gives deeper Go↔native
calls but no ecosystem, so every capability is hand-written. A bare PWA is the
weakest, especially on iOS: no biometrics, no background work, notifications
only once installed to the home screen.

The fourth is a **Trusted Web Activity**, and it is the cheap answer to the
narrow question "how do I get this onto Google Play". A TWA is an Android
project, generated by [Bubblewrap](https://github.com/GoogleChromeLabs/bubblewrap)
or PWABuilder, that opens the PWA full-screen in Chrome. It is less machinery
than Capacitor, and it needs none of the static export. What it costs instead:

- It loads a **live HTTPS URL**, so it needs hosting and a domain. Capacitor
  bundles the files and needs neither.
- That origin must serve `/.well-known/assetlinks.json` naming the app's package
  and signing fingerprint, or the app opens with a browser address bar showing
  instead of full-screen.
- It is Android only. The App Store has no equivalent, so wanting iOS later
  means building the Capacitor wrapper anyway.
- Device access is whatever the web platform gives you, which is the bare-PWA
  row above.

So: TWA if the goal is a Play listing for something that is already a hosted
website. Capacitor if the app needs the device, or needs to work with no server,
or is ever going to iOS. That is the same conclusion as before, but the question
it answers is narrower than "which wrapper", and it is worth knowing that the
Play listing alone does not require Capacitor.

The trap to know about before it costs a day, and the usual reason a TWA opens
with its address bar showing: Play App Signing re-signs the upload with a key
Google holds, so the fingerprint in `assetlinks.json` must be the one from Play
Console's **App signing** page, not the one from the local keystore Bubblewrap
generated. It only matters for TWA, since Capacitor has no asset-links step,
but it is invisible until the app is installed from Play rather than sideloaded.

Note that glaze does not extend here. It binds WKWebView, WebKitGTK and
WebView2, which is desktop only. A mobile wrapper is new work whichever route
is taken.

**What Google Play requires, whichever wrapper.** Play accepts an Android App
Bundle, so a PWA cannot be uploaded on its own; producing that `.aab` is the
entire reason a wrapper exists here. Beyond it, two rules bite harder than the
packaging does, and neither is about this codebase:

- **Closed testing, for personal accounts.** An account created after 13
  November 2023 has Production disabled until it has run a closed test with at
  least 12 testers opted in continuously for 14 days, after which production
  access is applied for. Organisation accounts are exempt. Only the closed
  track counts, internal and open testing do not, and the clock starts when
  the twelfth tester opts in, so dropping below twelve restarts it. Budget
  weeks, not an afternoon. The threshold was 20 testers until December 2024, so
  older write-ups disagree with the current one.
- **Target API level, which moves every year.** As of August 2026 new apps and
  updates must target Android 16 (API 36) from 31 August 2026, and existing apps
  must target at least API 35 to stay visible to new users. Whatever wrapper is
  chosen, its Gradle config has to keep up, and it will need bumping annually
  regardless of whether the Go or the UI code changed.

Both numbers are dated on purpose: check
[the target API page](https://support.google.com/googleplay/android-developer/answer/11926878)
and [the testing requirements page](https://support.google.com/googleplay/android-developer/answer/14151465)
before planning around them rather than trusting this paragraph.

**What makes the wrapper cheap.** A Capacitor bundle loads static files from
`capacitor://localhost`, with no Go process on the device. So the app has to be
able to run with no server at all, and `cmd/static` proves it does: `just
static` runs `app.GenerateStaticWebsite` over the route table and copies the
build outputs beside it. That directory has been loaded from a plain file
server, with the app booting, navigating and holding state and no Go running.
Keep that recipe working and the wrapper stays a packaging step.

The invariant it protects: **page rendering must not depend on a server
endpoint.** The endpoints are `/api/quit` and `/api/build`, both build-tag
gated, and `/api/status`, which is not. None of them is involved in rendering;
section 13 covers the page that calls the last one and still draws without it.

Two things about `GenerateStaticWebsite` that only reading its source or
breaking it reveals. It takes the pages to export as a variadic argument, but it
also walks go-app's global route registry, which `ui.Register` has already
filled by the time `AppHandler` returns. Either source alone produces the whole
site, so truncating one of them changes nothing: the belt and the braces really
are both there. And a path it does not recognise still produces a file, holding
the not-found component rather than the page. That file is neither empty nor
visibly wrong, which is why the export test looks for the `<main>` element
`ui.Shell` emits rather than for a non-zero size.

**Known limit of the export.** Its entry point is `/`. The generated
`counter.html` and `about.html` pre-render correctly for crawlers, but opening
one directly leaves the client router looking at `/counter.html`, which is not
in the table, so it renders the not-found component. Capacitor always enters at
`/`, so this does not affect the wrapper. Static *web* hosting needs the usual
SPA fallback: rewrite unknown paths to `index.html`.

**Payload.** `app.wasm` is 11.9 MiB, which is the whole first-load cost on a
phone. `internal/server/compress.go` gzips it down to about 3.6 MiB in flight.
That interacts with go-app: its loader sizes the progress bar from the
response's length, and gzip makes `Content-Length` describe the compressed
stream, so the bar would run past 100%. The middleware republishes the real size
in `X-Uncompressed-Content-Length` and the handler's `WasmContentLengthHeader`
points at it. Inside a Capacitor bundle none of this matters, because the
assets are local files.

**Installed-app layout.** go-app emits `viewport-fit=cover`, so a home-screen
install runs under the status bar, the notch and the home indicator. `ui.Shell`
pads itself out of all three with `env(safe-area-inset-*)`; those values are
zero on desktop.

**Icons.** go-app wires `apple-touch-icon` to `Icon.Maskable` unconditionally,
so that one file serves both Android's adaptive mask and the iOS home screen.
iOS applies no crop, so padding for Android's safe zone shrinks the icon on iOS.
`web/icon-maskable.png` is generated at the tightest inset that still survives
the mask: Android crops to a circle of 80% diameter, and the largest centred
square inside it has side `0.8/√2`, giving an inset of `(1 - 0.566) / 2 ≈
0.217`.

**Testing it on a phone.** `just phone` builds the web binary and puts a
Cloudflare quick tunnel in front of it, printing a public
`https://….trycloudflare.com` URL to open on the device. The tunnel is not
convenience; it is the only part of this that makes the test real.

Browsers register a service worker only on a secure origin. Over
`http://<lan-ip>:8000` there is no worker, so no install prompt and nothing
cached: you would be exercising the website and learning nothing about the PWA.
`localhost` counts as secure, but that is the development machine, not the
phone. So the choice is a tunnel, a trusted certificate installed on the device,
or Chrome's `unsafely-treat-insecure-origin-as-secure` flag, which Safari has no
equivalent of. The tunnel is the only one of the three that is a single command
and works on both platforms, and it also reaches a phone that a LAN address
cannot, which is the normal case behind NAT, WSL2 included.

Two things the recipe has to get right. It depends on `web`, not on the dev
build, because the dev reload unregisters the service worker and clears its
caches, precisely the state under test. And it checks the server survived its
first second before opening the tunnel: a busy port kills the server, and
without the check the tunnel comes up regardless and serves whatever else is
listening there. That failure is quiet and costs an hour.

Confirmed against a live tunnel: `/` and `/app-worker.js` return 200, the
manifest carries the `internal/meta` values, and `app.wasm` arrives gzipped with
`X-Uncompressed-Content-Length` intact, so the loader's progress bar still sizes
itself correctly through Cloudflare. Ctrl-C takes the tunnel and the server down
together, leaving the port free.

The URL is on the public internet for as long as the tunnel runs.

**Not verified here.** This machine is Linux with no Android SDK, NDK or Xcode.
Everything above was checked in a desktop browser at a phone viewport, and the
tunnel was verified with `curl` rather than an actual handset. Neither a real
Android device nor anything iOS has been exercised.

### 10. Template instantiation

This skeleton is meant to be cloned into apps that keep merging from it, so the
cost that matters is the conflict surface between an app and a later template
update. Two decisions shrink it, and [TEMPLATE.md](../TEMPLATE.md) has the
procedure that depends on them.

The module path is `webui` and stays that way in every app. It is never
published and never imported from outside its own repo, so a rename buys nothing
and permanently conflicts the import block of every file that uses it.

`internal/meta` holds the app's identity: name, short name, title, description,
author, background and theme colour. Before it existed those values were spread
across `server.AppHandler`, `ui.AppName`, the desktop window title and a log
line, so naming an app meant editing four template-owned files. Now it means
editing one file the template will never touch again, plus the `name` variable
in the Justfile.

Icon *paths* deliberately stayed in `server.AppHandler`: an app replaces the PNG
files, not their names.

### 11. Running it as a server

Two things the web host needs that the desktop host already had.

**The service worker's version comes from the commit.** `Config.Version` is what
go-app hashes into the worker's cache name. Left empty, go-app mints a fresh one
per process, so every restart invalidates the cache and every returning client
re-downloads `app.wasm`, about 12 MiB. Nothing set it, so every binary
`just build-all` produced had that behaviour.

It needs no ldflags. The Go toolchain already stamps `vcs.revision` into
anything built with `go build`, `-trimpath` and cross-compilation included, so
`buildVersion` reads it back through `debug.ReadBuildInfo` and `AppHandler` uses
it whenever the host passed nothing. A dirty tree gets a `-dirty` suffix: two
dirty builds still collide, but a release then cannot claim to be a commit it
is not.

`go run` stamps nothing, and that is the part that makes this safe rather than
merely convenient. `just dev` keeps its per-process version and its
rebuild-and-reload loop, without a special case. `go test` stamps nothing
either, which is why `buildVersion` is a var: with a plain function the fallback
would be untestable, and the first version of the test passed against code with
the fallback deleted.

**SIGTERM finishes the request it is holding.** `cmd/web` called
`http.ListenAndServe` and died on the first signal, mid-response, while
`cmd/desktop` had done a bounded `Shutdown` from the start. The web host now
takes a listener the way the desktop host does, watches `os.Interrupt` and
`syscall.SIGTERM` through `signal.NotifyContext`, and gives in-flight requests
ten seconds to finish. Taking the listener rather than an address is also what
makes it testable: the test binds port 0 and drives the shutdown directly.

The shutdown deliberately uses a fresh context rather than the cancelled one it
woke up on, which would make `Shutdown` return immediately and wait for nothing.

### 12. Response headers

`internal/server/security.go` sets Content-Security-Policy,
X-Content-Type-Options and Referrer-Policy on everything the web and desktop
hosts serve.

The policy can be strict because of what go-app actually emits, which was read
off a served page rather than assumed: two external script tags, two stylesheet
links, no inline `<script>`, no `<style>` element, no style attributes, and a
generated `app.js` with no `eval` and no `Function` constructor. So no
`'unsafe-inline'` is needed anywhere.

`'wasm-unsafe-eval'` is required. Instantiating a WebAssembly module counts as
evaluation, and that source exists precisely so wasm does not have to ask for
`'unsafe-eval'`. Without it the page loads and the app never starts.

One thing had to be fixed to keep the policy same-origin. go-app points the
favicon and a manifest icon at its own SVG on `raw.githubusercontent.com`
whenever `Icon.SVG` is unset, so an app built to work offline was fetching its
tab icon from GitHub. `web/icon.svg` exists so it does not, and a test fails if
the policy ever has to name a host.

The dev build appends `'unsafe-eval'`, from a tag-gated `init` in the same shape
as the `extras` registrars. `cmd/wasm/reload_dev.go` calls `eval` to drop the
service worker before reloading, and under the release policy that fails
silently: the build ID changes, the page never comes back on the new build, and
nothing explains why. A `!dev` test asserts a release build does not carry the
relaxation, because nothing about a running app would look different if it did.

Deliberately absent: Strict-Transport-Security, which belongs at whatever
terminates TLS and does nothing on the plain HTTP this serves, and
Permissions-Policy, which depends on what an app actually uses.

These are response headers, so they do not reach `just static`. A static export
is a directory of files whose headers belong to whoever serves it, and a
Capacitor bundle sets its own policy.

### 13. Calling the server from the client

`internal/ui/pages/status.go` is the worked example, and its shape is the point
rather than its data. The invariant in section 9 is that page rendering must not
depend on a server endpoint, and the first thing a real app adds is a call to
one, so the template shows how to do it without breaking the static export.

`Render` never waits. It draws a complete page from state already in the
component, starting at "checking". The request happens in `OnMount` through
`ctx.Async`, off the render path, and lands back on the UI goroutine through
`ctx.Dispatch`. Failure is an ordinary state: in the static export the endpoint
returns 404, and "unavailable" is the correct answer rather than an error.

The endpoint itself, `GET /api/status`, is not tag-gated the way `/api/quit` and
`/api/build` are, because a deployed server is expected to answer it. It reports
the mode and the build version, which is why `New` now resolves the version
fallback too: otherwise the endpoint would report an empty version while the
service worker was keyed to the commit.

`internal/api` exists to be a leaf package. The import direction runs
`server -> ui -> routes -> pages`, so a page cannot import `internal/server` to
reuse a type without closing a cycle. Both sides depend on `internal/api`
instead, and the wire format has one definition.

### 14. Linting

`just lint` runs golangci-lint once per build tag combination, for the same
reason the tests do, and `just check` includes it.

It earned its place immediately by pointing at
`internal/server/compress.go`, where `defer gz.Close()` ran on every request
that reached the middleware, including the ones that decided not to compress.
Closing a `gzip.Writer` that was never written to emits a header and footer to
the underlying writer, so every PNG, font and video served to a client that
accepts gzip came back with about 23 stray bytes appended. Browsers ignore
trailing bytes after a PNG's end marker, which is why nothing ever looked wrong.
`TestSkipsAlreadyCompressedContent` did not catch it because it only checked the
Content-Encoding header and never the body.

Worth being precise about the credit: errcheck flags an unchecked error, and the
defect was a side effect rather than a dropped error. The linter did not
diagnose it. It made someone read the line.

The config turns on the `std-error-handling` exclusion preset, which suppresses
unchecked `Close` and `Flush`. Without it eight idiomatic `defer
resp.Body.Close()` lines have to be wrapped in closures, and they drown out
everything else. The cost is real and is written down in `.golangci.yml`: that
preset would have hidden the line above.

### 15. Release artifacts

`just release` cross-compiles, then packages each binary with the LICENSE and
README into a `.tar.gz`, or a `.zip` for Windows, and writes `SHA256SUMS`. The
archive name carries `git describe --tags --always --dirty`, which is what
identifies a build once the file has left the release page and is sitting in a
downloads folder.

`sha256sum` is GNU coreutils and does not exist on macOS, so the recipe falls
back to `shasum -a 256`. The checksum file names its inputs explicitly rather
than globbing, so it cannot end up listing itself.

LICENSE and README are copied only if they are there. TEMPLATE.md tells an app
to replace `LICENSE` with its own terms or delete it, and the recipe used to
name both unconditionally, so it failed in precisely the app that had followed
that advice.

**Publishing them.** `.github/workflows/release.yml` runs on a `v*` tag and
attaches whatever `just release` produced to a GitHub release, with
`workflow_dispatch` for rebuilding a tag that already exists. Without it the
twelve archives only ever existed on a maintainer's laptop, which makes them a
build rather than a release, and it also means the binaries people download are
built from a checkout nobody can inspect.

Two things the workflow has to get right, both of which fail quietly. It checks
out with `fetch-depth: 0`, because `git describe --tags` sees nothing in the
shallow clone `actions/checkout` makes by default, and every archive would be
named after a commit instead of the tag. And it runs `sha256sum -c SHA256SUMS`
before uploading: verifying the checksums against the files standing next to
them costs a second and is the only step that would notice a truncated archive.

Like the check workflow, it contains no build knowledge of its own. It runs the
same one recipe a maintainer runs locally, for the same reason: a release CI
assembles differently from a release a human assembles is two releases.

## Tests

`just test` runs the suite three times (untagged, `-tags desktop`, `-tags dev`)
because the tag-gated routes only exist in their own build.

What is covered: the route table's invariants, that every table entry is served
and unknown paths are not, that pages are pre-rendered with a nav bar, that the
exit button follows `Mode`, that `/api/quit` exists only in desktop builds and
calls `Config.Quit`, that `/api/build` exists in dev builds and nowhere
else, that the
handler prefers a host-supplied version over the build's and falls back to the
build's otherwise, that `serve` completes a request that was already in flight
when the signal arrived, that the security headers are served and survive
compression, that the policy allows wasm instantiation and names no external
host, that a release build does not carry the dev build's `'unsafe-eval'`, that
`/api/status` reports the same version the service worker is keyed to, that
`just static` exports every route with its shell around it and every asset
beside it, and that the status page pre-renders without the endpoint answering.

Which of those belong to the template and which to the app follows the ownership
split in TEMPLATE.md. Template-owned tests read `routes.Table` and name no page,
so they keep working after an app deletes the demo pages; the two that describe
the demo pages themselves live in `internal/ui/pages/pages_test.go` and are
deleted along with them.

`TestServeLetsInFlightRequestsFinishAfterCancel` waits for the listener to stop
accepting before it releases the handler. Releasing earlier lets the response
win a race, and the test then passes even against `Close`, which drops in-flight
requests, which is exactly what the first version of it did.

`TestPageRebuildsContentWhenReused` deserves a note: it reproduces go-app's
component-reuse step, copying exported settable fields onto the mounted
instance, and fails if `Page.Path` stops being exported. That is the bug in
section 2, which is invisible to every other test because it only appears during
client-side navigation.

Each test was checked against a deliberately broken version of the code it
covers, so a passing suite means something.

## Verification

All of the following were run against this code, not assumed:

- `just check`: formatting, golangci-lint and vet across the three tag
  combinations, the three test suites, the Tailwind bundle, and builds for the
  web, desktop and wasm targets. `just build-all` cross-compiles all twelve
  release binaries. Both are what CI runs; see TEMPLATE.md.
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
- Version: a `just web` binary serves `app-worker.js` with
  `cacheName = "app-" + "<commit>-dirty"`, matching `git rev-parse HEAD` against
  a dirty tree, and `go version -m` shows where that came from.
- Shutdown: SIGTERM sent to that binary partway through a rate-limited
  download of `app.wasm` let all 12,440,988 bytes arrive, exited 0, and
  released the port.
- Headers, in a browser rather than only in tests: under the release policy the
  app boots, routes client-side, and the persisted counter increments, with zero
  console errors and no CSP violations.
- The server-call pattern, both ways: served by `cmd/web` the status page
  reports `answered` with the commit; served from `just static` by a plain
  Python file server with no Go process, the same page reports `unavailable` and
  the only console entry is the expected 404 for the endpoint.
- Release: `just release` produced twelve archives and a SHA256SUMS that
  `sha256sum -c` verifies, the archives contain the binary plus LICENSE and
  README, and a binary extracted from one answers `/api/status`.
