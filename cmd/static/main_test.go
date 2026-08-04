package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"webui/internal/routes"
)

// fixtureWeb builds a stand-in for the repo's web/ directory, so the export can
// be exercised without a Tailwind run and a 12 MiB wasm build behind it. Each
// file holds its own name, which is enough to tell a mixed-up copy apart from a
// correct one.
func fixtureWeb(t *testing.T) string {
	t.Helper()

	web := t.TempDir()
	for _, name := range assets {
		if err := os.WriteFile(filepath.Join(web, name), []byte("contents of "+name), 0o644); err != nil {
			t.Fatalf("writing the %s fixture: %v", name, err)
		}
	}
	return web
}

func export(t *testing.T) string {
	t.Helper()

	out := t.TempDir()
	if err := generate(out, fixtureWeb(t), "v1"); err != nil {
		t.Fatalf("generate: %v", err)
	}
	return out
}

// pageFile is how app.GenerateStaticWebsite names a route's HTML: "/" becomes
// index.html and "/counter" becomes counter.html. The mapping is the reason
// deep links into the export need an SPA fallback, which design.md records as a
// known limit, so it is worth failing here if it ever changes.
func pageFile(path string) string {
	if path == "/" {
		return "index.html"
	}
	return strings.TrimPrefix(path, "/") + ".html"
}

// The export is what a Capacitor bundle loads, so a route missing from it is a
// page that exists on the web and not on a phone. Nothing else runs this
// command, which is why it is tested rather than merely compiled.
//
// Existence is not enough to check. A path go-app does not recognise still
// produces a file, holding its not-found component instead of the page, and
// that file is neither empty nor obviously wrong. The shell is the tell: it
// wraps every real page in <main> and is absent from the not-found output.
func TestGenerateWritesEveryRoute(t *testing.T) {
	out := export(t)

	for _, path := range routes.Paths() {
		page, err := os.ReadFile(filepath.Join(out, pageFile(path)))
		if err != nil {
			t.Errorf("route %q produced no %s: %v", path, pageFile(path), err)
			continue
		}
		if !strings.Contains(string(page), "<main") {
			t.Errorf("route %q exported %s without the app shell; it is the not-found page",
				path, pageFile(path))
		}
	}
}

// Without app.wasm the bundle is a directory of HTML that never boots, and the
// failure only shows up on a device.
func TestGenerateCopiesEveryAsset(t *testing.T) {
	out := export(t)

	for _, name := range assets {
		got, err := os.ReadFile(filepath.Join(out, "web", name))
		if err != nil {
			t.Errorf("asset %s is missing from the export: %v", name, err)
			continue
		}
		if want := "contents of " + name; string(got) != want {
			t.Errorf("asset %s holds %q, want %q", name, got, want)
		}
	}
}

// The service worker and the manifest are what make the export installable, and
// go-app writes them rather than the route table, so they are easy to lose
// without any page looking wrong.
func TestGenerateWritesTheAppShellFiles(t *testing.T) {
	out := export(t)

	for _, name := range []string{"manifest.webmanifest", "app.js", "app-worker.js", "wasm_exec.js"} {
		if info, err := os.Stat(filepath.Join(out, name)); err != nil || info.Size() == 0 {
			t.Errorf("the export has no usable %s (%v)", name, err)
		}
	}
}

func TestGenerateReportsAMissingAsset(t *testing.T) {
	web := fixtureWeb(t)
	if err := os.Remove(filepath.Join(web, "app.wasm")); err != nil {
		t.Fatalf("removing the fixture: %v", err)
	}

	err := generate(t.TempDir(), web, "v1")
	if err == nil {
		t.Fatal("generate succeeded with app.wasm missing; the export would never boot")
	}
	if !strings.Contains(err.Error(), "app.wasm") {
		t.Errorf("error %q does not name the missing file", err)
	}
}
