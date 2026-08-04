set shell := ["bash", "-euo", "pipefail", "-c"]

# Binary name prefix. Change this and internal/meta/meta.go when starting a new
# app from this template; nothing else carries the app's name.
name := "go-webui"

tailwind := justfile_directory() / "bin" / "tailwindcss"
watchexec := justfile_directory() / "bin" / "watchexec"
watchexec_version := "2.5.1"
dist := justfile_directory() / "dist"

_default:
    @just --list --unsorted

# ---------------------------------------------------------------- setup ------

# Install build dependencies into ./bin.
setup: _tailwind _watchexec
    @go mod download

_tailwind:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -x "{{ tailwind }}" ]; then exit 0; fi
    case "$(uname -s)-$(uname -m)" in
      Linux-x86_64)   asset=tailwindcss-linux-x64   ;;
      Linux-aarch64)  asset=tailwindcss-linux-arm64 ;;
      Darwin-x86_64)  asset=tailwindcss-macos-x64   ;;
      Darwin-arm64)   asset=tailwindcss-macos-arm64 ;;
      *) echo "unsupported platform: $(uname -s)-$(uname -m)" >&2; exit 1 ;;
    esac
    mkdir -p "$(dirname "{{ tailwind }}")"
    echo "downloading ${asset}"
    curl -fsSL -o "{{ tailwind }}" \
      "https://github.com/tailwindlabs/tailwindcss/releases/latest/download/${asset}"
    chmod +x "{{ tailwind }}"

_watchexec:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -x "{{ watchexec }}" ]; then exit 0; fi
    if command -v watchexec >/dev/null 2>&1; then
      ln -sf "$(command -v watchexec)" "{{ watchexec }}"; exit 0
    fi
    case "$(uname -s)-$(uname -m)" in
      Linux-x86_64)   target=x86_64-unknown-linux-musl  ;;
      Linux-aarch64)  target=aarch64-unknown-linux-musl ;;
      Darwin-x86_64)  target=x86_64-apple-darwin        ;;
      Darwin-arm64)   target=aarch64-apple-darwin       ;;
      *) echo "unsupported platform: $(uname -s)-$(uname -m)" >&2; exit 1 ;;
    esac
    name="watchexec-{{ watchexec_version }}-${target}"
    mkdir -p "$(dirname "{{ watchexec }}")"
    echo "downloading ${name}"
    tmp="$(mktemp -d)"
    curl -fsSL -o "${tmp}/w.tar.xz" \
      "https://github.com/watchexec/watchexec/releases/download/v{{ watchexec_version }}/${name}.tar.xz"
    tar -xJf "${tmp}/w.tar.xz" -C "${tmp}"
    mv "${tmp}/${name}/watchexec" "{{ watchexec }}"
    chmod +x "{{ watchexec }}"
    rm -rf "${tmp}"

# ---------------------------------------------------------------- build ------

# Compile the Tailwind bundle.
css: _tailwind
    "{{ tailwind }}" -i web/input.css -o web/app.css --minify

# Compile the WebAssembly client. Pass extra build tags as an argument.
wasm tags="":
    GOOS=js GOARCH=wasm go build -tags "{{ tags }}" -trimpath -ldflags "-s -w" -o web/app.wasm ./cmd/wasm

# Build the web server binary.
web: css (wasm "")
    go build -trimpath -o "{{ dist }}/{{ name }}-web" ./cmd/web

# Build the desktop binary.
desktop: css (wasm "")
    CGO_ENABLED=0 go build -tags desktop -trimpath -o "{{ dist }}/{{ name }}-desktop" ./cmd/desktop

# Export the app as static files that need no server. This is the payload a
# Capacitor mobile wrapper would bundle, and a plain static site for any CDN.
static out="dist/static": css (wasm "")
    go run ./cmd/static -out "{{ out }}"

# Serve the static export, to check it really runs without a Go server.
serve-static port="8010": (static "dist/static")
    @echo "serving dist/static on http://localhost:{{ port }} (entry point is /)"
    cd dist/static && python3 -m http.server {{ port }} --bind 127.0.0.1

# Cross-compile the web and desktop binaries for every supported platform.
build-all: css (wasm "")
    #!/usr/bin/env bash
    set -euo pipefail
    export CGO_ENABLED=0
    for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
      os="${target%/*}"; arch="${target#*/}"
      ext=""; [ "$os" = windows ] && ext=".exe"
      echo "building $target"
      GOOS="$os" GOARCH="$arch" go build -trimpath \
        -o "{{ dist }}/{{ name }}-web-${os}-${arch}${ext}" ./cmd/web
      GOOS="$os" GOARCH="$arch" go build -trimpath -tags desktop \
        -o "{{ dist }}/{{ name }}-desktop-${os}-${arch}${ext}" ./cmd/desktop
    done

# ------------------------------------------------------------------ run ------

# Serve the web app and the PWA on :8000.
run port="8000": css (wasm "")
    go run ./cmd/web -addr ":{{ port }}"

# Open the app in a native window.
run-desktop: css (wasm "")
    go run -tags desktop ./cmd/desktop

# Same, with the WebView developer tools enabled.
run-desktop-debug: css (wasm "")
    go run -tags desktop ./cmd/desktop -debug

# ------------------------------------------------------------------ dev ------

# Rebuild and reload the browser on every change to Go or CSS source.
dev port="8000": _watchexec
    "{{ watchexec }}" --restart --watch cmd --watch internal --watch web/input.css \
      --exts go,css -- just _dev-serve {{ port }}

_dev-serve port: css (wasm "dev")
    go run -tags dev ./cmd/web -addr ":{{ port }}"

# ---------------------------------------------------------------- checks -----

test:
    go test ./...
    go test -tags desktop ./...
    go test -tags dev ./...

vet:
    go vet ./...
    GOOS=js GOARCH=wasm go vet ./cmd/wasm
    go vet -tags desktop ./cmd/desktop ./internal/...
    go vet -tags dev ./cmd/wasm ./internal/...

fmt:
    gofmt -l -w cmd internal

# Build every target without running anything.
check: vet test
    go build ./...
    go build -o /dev/null ./cmd/static
    go build -tags desktop -o /dev/null ./cmd/desktop
    GOOS=js GOARCH=wasm go build -o /dev/null ./cmd/wasm

clean:
    rm -rf "{{ dist }}" web/app.wasm web/app.css
