package server

import (
	"encoding/json"
	"net/http"

	"webui/internal/api"
)

// Unlike /api/quit and /api/build, this route is not gated behind a build tag:
// a deployed server is expected to answer it. It is still absent from `just
// static`, which is the point of the page that consumes it.
func init() { extras = append(extras, registerStatus) }

func registerStatus(mux *http.ServeMux, cfg Config) {
	status := api.Status{Mode: cfg.Mode, Version: cfg.Version}

	mux.HandleFunc("GET "+api.StatusPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// The answer changes only when the process does, but a cached copy
		// would outlive a deployment and report the previous build.
		w.Header().Set("Cache-Control", "no-store")

		if err := json.NewEncoder(w).Encode(status); err != nil {
			// The status line is already written, so this can only be logged,
			// and internal/server deliberately has no logger. The client
			// treats a failed read as "unavailable", which is correct here.
			return
		}
	})
}
