// Command web serves the application over plain HTTP, as a website and as an
// installable PWA.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"webui/internal/meta"
	"webui/internal/server"
)

// shutdownTimeout bounds how long in-flight requests have to finish once a
// signal has arrived.
const shutdownTimeout = 10 * time.Second

func main() {
	addr := flag.String("addr", ":8000", "listen address")
	version := flag.String("version", "", "build version reported to the service worker")
	flag.Parse()

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	handler := server.New(server.Config{
		Mode:    server.ModeWeb,
		Version: *version,
	})

	// SIGTERM is what a container runtime or systemd sends first; without this
	// the process dies mid-response and the client sees a reset connection.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("%s listening on http://localhost%s", meta.Name, *addr)
	if err := serve(ctx, listener, handler); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

// serve runs the server until ctx is cancelled, then gives in-flight requests
// up to shutdownTimeout to finish before returning.
func serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	httpServer := &http.Server{Handler: handler}

	errs := make(chan error, 1)
	go func() {
		errs <- httpServer.Serve(listener)
	}()

	select {
	case err := <-errs:
		// Serve failed on its own, before any signal arrived.
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	// Not ctx: it is already cancelled, and Shutdown would return immediately
	// without waiting for anything.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return httpServer.Shutdown(shutdownCtx)
}
