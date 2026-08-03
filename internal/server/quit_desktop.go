//go:build desktop

package server

import "net/http"

func init() { extras = append(extras, registerQuit) }

// registerQuit exposes the endpoint behind the exit button. It exists only in
// desktop builds; on the web the route is absent and the button is never
// rendered.
func registerQuit(mux *http.ServeMux, cfg Config) {
	mux.HandleFunc("POST /api/quit", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)

		if cfg.Quit != nil {
			// Off the request goroutine so the response is flushed first.
			go cfg.Quit()
		}
	})
}
