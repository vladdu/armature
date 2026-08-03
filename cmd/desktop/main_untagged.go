//go:build !desktop

// This stub keeps `go build ./...` and `go vet ./...` working without the
// desktop tag, which would otherwise fail with "build constraints exclude all
// Go files".
package main

import "log"

func main() {
	log.Fatal("built without the desktop tag: use `just desktop` or " +
		"`go build -tags desktop ./cmd/desktop`")
}
