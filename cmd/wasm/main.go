// Command wasm is the client-side entry point, compiled with GOOS=js GOARCH=wasm.
//
// It builds no UI of its own: it registers the route table and hands control to
// go-app. Built for any other platform it is a no-op, which keeps `go build ./...`
// and `go vet ./...` working without build tags.
package main

import (
	"go-webui/internal/ui"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func main() {
	ui.Register()

	devReload()

	app.RunWhenOnBrowser()
}
