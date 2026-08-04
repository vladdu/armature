//go:build desktop

// Command desktop hosts the application in a native OS WebView.
//
// The window is backed by a loopback HTTP server running the same handler as
// the web host, so routes, assets and the service worker behave identically.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"runtime"
	"time"

	"webui/internal/meta"
	"webui/internal/server"

	"github.com/crgimenes/glaze"
)

func main() {
	// glaze pins the goroutine that creates the first window to its OS thread.
	runtime.LockOSThread()

	debug := flag.Bool("debug", false, "enable the WebView developer tools")
	flag.Parse()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	window, err := glaze.New(*debug)
	if err != nil {
		log.Fatalf("webview: %v", err)
	}
	defer window.Destroy()

	// Terminate is documented as safe to call from a background goroutine,
	// which is what the /api/quit handler does.
	httpServer := &http.Server{Handler: server.New(server.Config{
		Mode: server.ModeDesktop,
		Quit: window.Terminate,
	})}

	go func() {
		if err := httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("serve: %v", err)
		}
	}()

	window.SetTitle(meta.Name)
	window.SetSize(meta.WindowWidth, meta.WindowHeight, glaze.HintNone)
	window.Navigate("http://" + listener.Addr().String())
	window.Run()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
