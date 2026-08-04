// Command web serves the application over plain HTTP, as a website and as an
// installable PWA.
package main

import (
	"flag"
	"log"
	"net/http"

	"webui/internal/meta"
	"webui/internal/server"
)

func main() {
	addr := flag.String("addr", ":8000", "listen address")
	version := flag.String("version", "", "build version reported to the service worker")
	flag.Parse()

	handler := server.New(server.Config{
		Mode:    server.ModeWeb,
		Version: *version,
	})

	log.Printf("%s listening on http://localhost%s", meta.Name, *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
