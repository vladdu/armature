//go:build dev

package main

import (
	"io"
	"net/http"
	"time"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// pollInterval is how often the dev client checks whether the server came back
// with a new build.
const pollInterval = time.Second

// devReload watches the dev server's build ID and reloads the page when it
// changes. Failed requests are ignored: they are what a restart looks like.
func devReload() {
	if !app.IsClient {
		return
	}

	go func() {
		var seen string

		for {
			time.Sleep(pollInterval)

			id, err := buildID()
			switch {
			case err != nil:
				continue
			case seen == "":
				seen = id
			case id != seen:
				reload()
				return
			}
		}
	}()
}

func buildID() (string, error) {
	resp, err := http.Get("/api/build")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	id, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(id), nil
}

// reload drops the service worker and its caches before reloading. Without
// this the worker keeps serving the previous app.wasm and the page comes back
// one build behind.
func reload() {
	app.Window().Call("eval", `(async () => {
		if ("serviceWorker" in navigator) {
			const registrations = await navigator.serviceWorker.getRegistrations();
			await Promise.all(registrations.map((r) => r.unregister()));
		}
		if ("caches" in window) {
			const keys = await caches.keys();
			await Promise.all(keys.map((k) => caches.delete(k)));
		}
		location.reload();
	})()`)
}
