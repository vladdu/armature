package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestCompressesTextForClientsThatAcceptIt(t *testing.T) {
	body := strings.Repeat("compress me ", 500)
	response := roundTrip(t, serve("text/html", body), "gzip")

	if got := response.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", got)
	}
	if response.Body.Len() >= len(body) {
		t.Errorf("compressed body is %d bytes, no smaller than the %d it started at",
			response.Body.Len(), len(body))
	}
	if got := gunzip(t, response.Body.Bytes()); got != body {
		t.Error("the body did not survive the round trip")
	}
}

func TestLeavesBodyAloneWithoutAcceptEncoding(t *testing.T) {
	body := strings.Repeat("compress me ", 500)
	response := roundTrip(t, serve("text/html", body), "")

	if got := response.Header().Get("Content-Encoding"); got != "" {
		t.Errorf("Content-Encoding = %q, want none", got)
	}
	if response.Body.String() != body {
		t.Error("the body was altered for a client that did not ask for gzip")
	}
}

// Images are already compressed. Gzipping them burns CPU and can grow them.
func TestSkipsAlreadyCompressedContent(t *testing.T) {
	response := roundTrip(t, serve("image/png", "\x89PNG not really"), "gzip")

	if got := response.Header().Get("Content-Encoding"); got != "" {
		t.Errorf("Content-Encoding = %q for a PNG, want none", got)
	}
}

// The gzip writer wraps the ResponseWriter, so closing one that was never
// written to still emits a gzip header and footer into the response. A PNG
// would arrive with those bytes stuck on the end of it, and checking only
// Content-Encoding does not notice.
func TestPassedThroughBodyIsByteForByte(t *testing.T) {
	body := "\x89PNG not really"
	response := roundTrip(t, serve("image/png", body), "gzip")

	if got := response.Body.String(); got != body {
		t.Errorf("body is %d bytes, want the original %d unchanged: %q",
			response.Body.Len(), len(body), got)
	}
}

// go-app's loader sizes its progress bar from the WASM response. Content-Length
// describes the compressed stream once gzip is on, so the real size has to move
// to the header the handler is configured to read.
func TestPublishesTheUncompressedLength(t *testing.T) {
	body := strings.Repeat("wasm", 1000)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/wasm")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = io.WriteString(w, body)
	})

	response := roundTrip(t, handler, "gzip")

	if got := response.Header().Get(uncompressedLengthHeader); got != strconv.Itoa(len(body)) {
		t.Errorf("%s = %q, want %d", uncompressedLengthHeader, got, len(body))
	}
	if got := response.Header().Get("Content-Length"); got != "" {
		t.Errorf("Content-Length = %q, want it removed once the body is gzipped", got)
	}
}

func TestHandlerReadsTheLengthHeaderItPublishes(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	script := get(t, handler, "/app.js")
	if !strings.Contains(script, `goappWasmContentLengthHeader = "`+uncompressedLengthHeader+`"`) {
		t.Errorf("the loader is not pointed at %s; its progress bar would run past 100%%",
			uncompressedLengthHeader)
	}
}

func TestCompressibleClassification(t *testing.T) {
	tests := map[string]bool{
		"text/html; charset=utf-8": true,
		"application/wasm":         true,
		"application/javascript":   true,
		"image/svg+xml":            true,
		"image/png":                false,
		"font/woff2":               false,
		"video/mp4":                false,
		"":                         false,
	}

	for contentType, want := range tests {
		if got := compressible(contentType); got != want {
			t.Errorf("compressible(%q) = %t, want %t", contentType, got, want)
		}
	}
}

func serve(contentType, body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = io.WriteString(w, body)
	})
}

func roundTrip(t *testing.T, handler http.Handler, acceptEncoding string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if acceptEncoding != "" {
		request.Header.Set("Accept-Encoding", acceptEncoding)
	}

	recorder := httptest.NewRecorder()
	compress(handler).ServeHTTP(recorder, request)
	return recorder
}

func gunzip(t *testing.T, b []byte) string {
	t.Helper()

	reader, err := gzip.NewReader(strings.NewReader(string(b)))
	if err != nil {
		t.Fatalf("reading gzip stream: %v", err)
	}
	defer reader.Close()

	out, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("decompressing: %v", err)
	}
	return string(out)
}
