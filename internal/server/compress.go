package server

import (
	"compress/gzip"
	"net/http"
	"strconv"
	"strings"
)

// uncompressedLengthHeader carries the real size of a compressed body.
//
// go-app's loader draws its progress bar from the WASM response's length. Once
// the body is gzipped, Content-Length describes the compressed stream instead,
// and the bar would run to several hundred percent. app.Handler reads the size
// from this header instead; that is what WasmContentLengthHeader is for.
const uncompressedLengthHeader = "X-Uncompressed-Content-Length"

// compress gzips responses for clients that accept it.
//
// It exists for app.wasm: 11.9 MiB uncompressed, 3.6 MiB at the compression
// level below, and it is fetched before the app can start. That difference
// decides how a phone on a slow connection experiences the first load.
func compress(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		// BestSpeed, not BestCompression: this runs per request, and on a 12 MiB
		// binary the extra ratio is not worth the latency it costs.
		gz, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		cw := &compressingWriter{ResponseWriter: w, gzip: gz}

		// Close only when something actually went through gz. Closing an unused
		// gzip.Writer writes a header and footer straight to w, which appends
		// stray bytes to every response that was passed through untouched.
		defer func() {
			if cw.compressing() {
				// The body is already on the wire by now, so a failed flush
				// cannot be reported to the client.
				_ = gz.Close()
			}
		}()

		w.Header().Set("Vary", "Accept-Encoding")
		next.ServeHTTP(cw, r)
	})
}

// compressingWriter gzips the body unless the content is already compressed.
// The decision can only be made once the handler has set its headers, so it
// happens on the first write.
type compressingWriter struct {
	http.ResponseWriter

	gzip    *gzip.Writer
	decided bool
	passing bool
}

// compressing reports whether the response is being gzipped, and so whether the
// writer has to be closed to terminate the stream. False when the handler wrote
// nothing at all, which is why it is not simply !passing.
func (w *compressingWriter) compressing() bool {
	return w.decided && !w.passing
}

func (w *compressingWriter) WriteHeader(status int) {
	w.decide()
	w.ResponseWriter.WriteHeader(status)
}

func (w *compressingWriter) Write(b []byte) (int, error) {
	w.decide()
	if w.passing {
		return w.ResponseWriter.Write(b)
	}
	return w.gzip.Write(b)
}

func (w *compressingWriter) decide() {
	if w.decided {
		return
	}
	w.decided = true

	header := w.Header()
	w.passing = !compressible(header.Get("Content-Type")) ||
		header.Get("Content-Encoding") != ""
	if w.passing {
		return
	}

	// Content-Length now describes the uncompressed body, so move it somewhere
	// the loader can still find it and drop the header that no longer holds.
	if length := header.Get("Content-Length"); length != "" {
		if _, err := strconv.Atoi(length); err == nil {
			header.Set(uncompressedLengthHeader, length)
		}
	}
	header.Del("Content-Length")
	header.Set("Content-Encoding", "gzip")
}

// compressible reports whether a content type is worth gzipping. Images and
// fonts are already compressed; running them through gzip costs CPU and can
// make them bigger.
func compressible(contentType string) bool {
	mediaType, _, _ := strings.Cut(contentType, ";")
	mediaType = strings.TrimSpace(mediaType)

	switch {
	case mediaType == "":
		return false
	case strings.HasPrefix(mediaType, "image/"):
		return mediaType == "image/svg+xml"
	case strings.HasPrefix(mediaType, "font/"),
		strings.HasPrefix(mediaType, "video/"),
		strings.HasPrefix(mediaType, "audio/"):
		return false
	default:
		return true
	}
}
