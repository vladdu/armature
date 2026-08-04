//go:build dev

package server

import (
	"net/http"
	"strconv"
	"time"
)

// buildID changes on every process start. The dev client polls it and reloads
// the page as soon as it sees a value different from the first one it read.
var buildID = strconv.FormatInt(time.Now().UnixNano(), 36)

func init() { extras = append(extras, registerBuildID) }

// registerBuildID serves the hot-reload signal. Dev builds only.
//
// A poll rather than a stream: the interesting event is the server going away
// and coming back, and browsers do not reliably re-establish an EventSource
// whose reconnect is refused, which is exactly what a restart looks like.
func registerBuildID(mux *http.ServeMux, _ Config) {
	mux.HandleFunc("GET /api/build", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(buildID))
	})
}
