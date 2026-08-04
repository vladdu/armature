// Package server builds the HTTP handler shared by every host.
//
// The web server, the desktop window and the PWA all serve this one handler;
// the only difference between them is the Config they pass in and the build
// tags they are compiled with.
package server

import (
	"net/http"

	"webui/internal/meta"
	"webui/internal/routes"
	"webui/internal/ui"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// Modes reported to the client through app.Handler.Env["MODE"].
const (
	ModeWeb     = "web"
	ModeDesktop = "desktop"
)

// Config describes the host the handler is being built for.
type Config struct {
	// Mode is ModeWeb or ModeDesktop. The WASM app reads it back with
	// app.Getenv("MODE") to decide whether to show the exit button. go-app
	// ships Env to the client and mirrors it into the process environment, so
	// the server-side render sees the same value.
	Mode string

	// Quit stops the host. Set by the desktop host, nil elsewhere.
	Quit func()

	// Version identifies the build to the service worker. When empty it falls
	// back to the commit the binary was built from; see buildVersion. Only when
	// that is empty too (under `go run`, so in development) does go-app
	// generate one per process, which forces an update on every restart.
	//
	// Getting this wrong is expensive rather than merely untidy: a version that
	// changes on every restart re-downloads app.wasm, which is around 12 MiB.
	Version string
}

// extras holds the route registrars contributed by build-tag gated files. Each
// one appends itself in init(), which keeps tag combinations from multiplying
// into a matrix of stub files.
var extras []func(*http.ServeMux, Config)

// New returns the application handler.
func New(cfg Config) http.Handler {
	if cfg.Mode == "" {
		cfg.Mode = ModeWeb
	}
	// Resolved here as well as in AppHandler, so the routes registered below
	// report the same build the service worker is versioned against.
	if cfg.Version == "" {
		cfg.Version = buildVersion()
	}

	// The server renders pages too, so it needs the same route registrations
	// as the client.
	ui.Register()

	mux := http.NewServeMux()
	for _, register := range extras {
		register(mux, cfg)
	}
	mux.Handle("/", AppHandler(cfg))
	return secure(compress(mux))
}

// AppHandler returns the go-app handler on its own, without the routes the
// hosts add around it. Static export needs the bare handler.
func AppHandler(cfg Config) *app.Handler {
	if cfg.Mode == "" {
		cfg.Mode = ModeWeb
	}
	if cfg.Version == "" {
		cfg.Version = buildVersion()
	}
	ui.Register()

	return &app.Handler{
		Name:        meta.Name,
		ShortName:   meta.ShortName,
		Title:       meta.Title,
		Description: meta.Description,
		Author:      meta.Author,
		Lang:        meta.Lang,

		Icon: app.Icon{
			Default:  "/web/icon.png",
			Large:    "/web/icon-512.png",
			Maskable: "/web/icon-maskable.png",
			// Without this go-app points the favicon and a manifest entry at
			// its own SVG on raw.githubusercontent.com, so an app built to run
			// offline fetches its tab icon from GitHub.
			SVG: "/web/icon.svg",
		},
		BackgroundColor: meta.BackgroundColor,
		ThemeColor:      meta.ThemeColor,
		LoadingLabel:    "Loading {progress}%",

		Styles: []string{"/web/app.css"},

		// Precaching the page paths keeps deep links working offline. Every
		// path serves the same shell, so this is cheap.
		CacheableResources: routes.Paths(),

		Env:     map[string]string{"MODE": cfg.Mode},
		Version: cfg.Version,

		// app.wasm is the one asset worth compressing, and compressing it hides
		// the real size from the loader's progress bar. compress publishes the
		// uncompressed length here instead.
		WasmContentLengthHeader: uncompressedLengthHeader,
	}
}
