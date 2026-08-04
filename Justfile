set shell := ["bash", "-euo", "pipefail", "-c"]

# Binary name prefix. Change this and internal/meta/meta.go when starting a new
# app from this template; nothing else carries the app's name.
name := "armature"

tailwind := justfile_directory() / "bin" / "tailwindcss"
tailwind_version := "4.3.3"
watchexec := justfile_directory() / "bin" / "watchexec"
watchexec_version := "2.5.1"
cloudflared := justfile_directory() / "bin" / "cloudflared"
cloudflared_version := "2026.7.3"
golangci := justfile_directory() / "bin" / "golangci-lint"
golangci_version := "2.12.2"
dist := justfile_directory() / "dist"

_default:
    @just --list --unsorted

# ---------------------------------------------------------------- setup ------

# Install build dependencies into ./bin.
setup: _tailwind _watchexec _cloudflared _golangci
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
      *)
        echo "just setup supports Linux and macOS; on Windows, develop in WSL." >&2
        echo "unrecognised platform: $(uname -s)-$(uname -m)" >&2
        exit 1
        ;;
    esac
    mkdir -p "$(dirname "{{ tailwind }}")"
    echo "downloading ${asset}"
    curl -fsSL -o "{{ tailwind }}" \
      "https://github.com/tailwindlabs/tailwindcss/releases/download/v{{ tailwind_version }}/${asset}"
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
      *)
        echo "just setup supports Linux and macOS; on Windows, develop in WSL." >&2
        echo "unrecognised platform: $(uname -s)-$(uname -m)" >&2
        exit 1
        ;;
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

_cloudflared:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -x "{{ cloudflared }}" ]; then exit 0; fi
    if command -v cloudflared >/dev/null 2>&1; then
      ln -sf "$(command -v cloudflared)" "{{ cloudflared }}"; exit 0
    fi
    case "$(uname -s)-$(uname -m)" in
      Linux-x86_64)   asset=cloudflared-linux-amd64      ;;
      Linux-aarch64)  asset=cloudflared-linux-arm64      ;;
      Darwin-x86_64)  asset=cloudflared-darwin-amd64.tgz ;;
      Darwin-arm64)   asset=cloudflared-darwin-arm64.tgz ;;
      *)
        echo "just setup supports Linux and macOS; on Windows, develop in WSL." >&2
        echo "unrecognised platform: $(uname -s)-$(uname -m)" >&2
        exit 1
        ;;
    esac
    mkdir -p "$(dirname "{{ cloudflared }}")"
    echo "downloading ${asset}"
    url="https://github.com/cloudflare/cloudflared/releases/download/{{ cloudflared_version }}/${asset}"
    # The Linux assets are bare binaries; the macOS ones are a tarball holding
    # a single cloudflared at the root.
    case "${asset}" in
      *.tgz)
        tmp="$(mktemp -d)"
        curl -fsSL -o "${tmp}/cf.tgz" "${url}"
        tar -xzf "${tmp}/cf.tgz" -C "${tmp}"
        mv "${tmp}/cloudflared" "{{ cloudflared }}"
        rm -rf "${tmp}"
        ;;
      *)
        curl -fsSL -o "{{ cloudflared }}" "${url}"
        ;;
    esac
    chmod +x "{{ cloudflared }}"

_golangci:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ -x "{{ golangci }}" ]; then exit 0; fi
    case "$(uname -s)-$(uname -m)" in
      Linux-x86_64)   target=linux-amd64  ;;
      Linux-aarch64)  target=linux-arm64  ;;
      Darwin-x86_64)  target=darwin-amd64 ;;
      Darwin-arm64)   target=darwin-arm64 ;;
      *)
        echo "just setup supports Linux and macOS; on Windows, develop in WSL." >&2
        echo "unrecognised platform: $(uname -s)-$(uname -m)" >&2
        exit 1
        ;;
    esac
    name="golangci-lint-{{ golangci_version }}-${target}"
    mkdir -p "$(dirname "{{ golangci }}")"
    echo "downloading ${name}"
    tmp="$(mktemp -d)"
    curl -fsSL -o "${tmp}/g.tar.gz" \
      "https://github.com/golangci/golangci-lint/releases/download/v{{ golangci_version }}/${name}.tar.gz"
    tar -xzf "${tmp}/g.tar.gz" -C "${tmp}"
    mv "${tmp}/${name}/golangci-lint" "{{ golangci }}"
    chmod +x "{{ golangci }}"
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

# Package the cross-compiled binaries with checksums, ready to attach to a
# release.
release: build-all
    #!/usr/bin/env bash
    set -euo pipefail
    shopt -s nullglob

    # Identifies the build once the file has left the release page and is
    # sitting in somebody's downloads folder. Falls back to the commit when
    # there are no tags yet.
    version="$(git describe --tags --always --dirty)"
    out="{{ dist }}/release"
    rm -rf "${out}"
    mkdir -p "${out}"

    # sha256sum is GNU coreutils and is absent on macOS, which ships shasum.
    if command -v sha256sum >/dev/null 2>&1; then
      sha() { sha256sum "$@"; }
    else
      sha() { shasum -a 256 "$@"; }
    fi

    cd "{{ dist }}"
    for binary in {{ name }}-web-* {{ name }}-desktop-*; do
      [ -f "${binary}" ] || continue
      staging="$(mktemp -d)"
      cp "${binary}" "${staging}/"

      # Both are optional. TEMPLATE.md lets an app replace LICENSE with its own
      # terms or delete it outright, and naming them unconditionally made this
      # recipe fail in exactly the app that had taken that advice.
      for doc in LICENSE README.md; do
        if [ -f "{{ justfile_directory() }}/${doc}" ]; then
          cp "{{ justfile_directory() }}/${doc}" "${staging}/"
        fi
      done

      # tar for unix, zip for windows, because that is what each platform can
      # open without installing anything.
      if [[ "${binary}" == *.exe ]]; then
        (cd "${staging}" && zip -q "${out}/${binary%.exe}-${version}.zip" ./*)
      else
        tar -czf "${out}/${binary}-${version}.tar.gz" -C "${staging}" .
      fi
      rm -rf "${staging}"
    done

    cd "${out}"
    # Named explicitly rather than globbing everything, so the checksum file
    # cannot end up listing itself.
    sha *.tar.gz *.zip > SHA256SUMS
    echo
    echo "release ${version}:"
    ls -1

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

# Serve the app on a temporary public HTTPS URL, to install it on a phone.
phone port="8000": _cloudflared web
    #!/usr/bin/env bash
    set -euo pipefail
    # Depends on `web`, not on the dev build: the dev reload unregisters the
    # service worker and clears its caches, which is what has to survive here.
    # Ctrl-C stops the tunnel, and the trap takes the server down with it.
    "{{ dist }}/{{ name }}-web" -addr ":{{ port }}" &
    server=$!
    # INT and TERM as well as EXIT: bash skips the EXIT trap when a signal kills
    # it outright, which would leave the server holding the port.
    trap 'kill "${server}" 2>/dev/null || true' INT TERM EXIT
    # A busy port kills the server here. Without this check the tunnel would go
    # up anyway and quietly serve whatever else is on that port.
    sleep 1
    if ! kill -0 "${server}" 2>/dev/null; then
      echo "server exited; is port {{ port }} already in use?" >&2
      exit 1
    fi
    "{{ cloudflared }}" tunnel --no-autoupdate --url "http://localhost:{{ port }}"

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

# Lint, once per build tag combination, for the same reason the tests are.
lint: _golangci
    "{{ golangci }}" run
    "{{ golangci }}" run --build-tags desktop
    "{{ golangci }}" run --build-tags dev

vet:
    go vet ./...
    GOOS=js GOARCH=wasm go vet ./cmd/wasm
    go vet -tags desktop ./cmd/desktop ./internal/...
    go vet -tags dev ./cmd/wasm ./internal/...

fmt:
    gofmt -l -w cmd internal

# Fail on unformatted Go or on prose that breaks the house style, rather than
# rewriting either.
fmt-check:
    #!/usr/bin/env bash
    set -euo pipefail
    unformatted="$(gofmt -l cmd internal)"
    if [ -n "${unformatted}" ]; then
      echo "not gofmt'd (run \`just fmt\`):" >&2
      echo "${unformatted}" >&2
      exit 1
    fi

    # No em dashes, per the writing style in AGENTS.md. The repo contains none,
    # which is the only reason this is a check rather than an opinion.
    #
    # Tracked files only, so ./bin and ./dist are never scanned, and -I skips
    # the icons: a PNG can hold the same three bytes by chance.
    #
    # The character is built from its UTF-8 bytes rather than written here,
    # because a literal one would make this recipe fail on itself. Octal
    # escapes rather than \u, which needs bash 4.2 while macOS ships 3.2.
    dash="$(printf '\342\200\224')"
    dashes="$(git ls-files -z | xargs -0 grep -In -- "${dash}" || true)"
    if [ -n "${dashes}" ]; then
      echo "em dashes found; use a comma, colon, or a second sentence:" >&2
      echo "${dashes}" >&2
      exit 1
    fi

    # Prose wraps at 80 columns, also per AGENTS.md. This was a rule nobody
    # checked, and a dozen lines had drifted past it, which is what a rule
    # nobody checks does.
    #
    # Three exemptions, because they cannot be wrapped rather than because
    # nobody felt like it: fenced code blocks, table rows, and lines carrying a
    # URL. A long URL has no break point, so wrapping it would only break the
    # link.
    long="$(git ls-files -z '*.md' | xargs -0 awk '
      /^```/ { fenced = !fenced; next }
      fenced || /^\|/ || /https?:\/\// { next }
      length($0) > 80 { printf "%s:%d: %d columns\n", FILENAME, FNR, length($0) }
    ' || true)"
    if [ -n "${long}" ]; then
      echo "prose past 80 columns; rewrap the paragraph:" >&2
      echo "${long}" >&2
      exit 1
    fi

# Build every target without running anything.
#
# `css` is in here because web/input.css is app-owned and the Go build says
# nothing about it. Without this, a merge that breaks the stylesheet passes the
# contract locally and only fails in the cross-compile job, which is the wrong
# place to learn it.
check: fmt-check lint vet test css
    go build ./...
    go build -o /dev/null ./cmd/static
    go build -tags desktop -o /dev/null ./cmd/desktop
    GOOS=js GOARCH=wasm go build -o /dev/null ./cmd/wasm

clean:
    rm -rf "{{ dist }}" web/app.wasm web/app.css
