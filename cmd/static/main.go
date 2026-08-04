// Command static exports the app as a directory of files that need no server.
//
// This is what a Capacitor bundle loads from capacitor://localhost, and it is
// also a plain static site for GitHub Pages or any CDN. Keeping it working is
// what makes a native mobile wrapper a packaging step rather than a rewrite.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"webui/internal/routes"
	"webui/internal/server"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// webDir is where the assets below are read from. It is the repo's web/
// directory; the tests point it at a fixture instead, so they do not need a
// wasm build to run.
const webDir = "web"

// assets are copied into the export next to the generated HTML. app.wasm and
// app.css are build outputs; the icons are committed.
//
// Adding an icon means adding it here as well. That is the one place an app
// edits a template-owned file, and TEMPLATE.md says so.
var assets = []string{
	"app.wasm",
	"app.css",
	"icon.png",
	"icon.svg",
	"icon-512.png",
	"icon-maskable.png",
}

func main() {
	out := flag.String("out", "dist/static", "directory to write the static site to")
	version := flag.String("version", "", "build version reported to the service worker")
	flag.Parse()

	if err := generate(*out, webDir, *version); err != nil {
		log.Fatalf("static export: %v", err)
	}
	fmt.Printf("exported %d pages to %s\n", len(routes.Paths()), *out)
}

func generate(out, web, version string) error {
	if err := os.MkdirAll(filepath.Join(out, "web"), 0o755); err != nil {
		return err
	}

	handler := server.AppHandler(server.Config{
		Mode:    server.ModeWeb,
		Version: version,
	})
	if err := app.GenerateStaticWebsite(out, handler, routes.Paths()...); err != nil {
		return err
	}

	for _, name := range assets {
		src := filepath.Join(web, name)
		if err := copyFile(src, filepath.Join(out, "web", name)); err != nil {
			return fmt.Errorf("copying %s: %w", src, err)
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	outFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, in); err != nil {
		return err
	}
	return outFile.Close()
}
