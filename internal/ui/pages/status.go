package pages

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"webui/internal/api"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// Status asks the server what build it is running.
//
// It is the worked example of calling an endpoint from the client, and the
// shape matters more than the data. The invariant in docs/design.md is that
// page rendering must not depend on a server endpoint, because `just static`
// exports an app that runs with no Go process behind it and a mobile wrapper
// loads exactly that. So:
//
//   - Render never waits. It draws a complete page from whatever state is
//     already in the component, starting with "checking".
//   - The request happens in OnMount, off the render path, through ctx.Async.
//   - A failure is an ordinary state rather than an error. In the static export
//     the endpoint does not exist, and "unavailable" is the correct, expected
//     answer rather than something going wrong.
//
// Copy this shape for real data. The moment a page cannot draw itself without a
// response, the static export and the mobile wrapper are broken and no test
// here will say so.
type Status struct {
	app.Compo

	state  statusState
	status api.Status
}

type statusState int

const (
	statusChecking statusState = iota
	statusLoaded
	statusUnavailable
)

func (s *Status) OnMount(ctx app.Context) {
	ctx.Async(func() {
		status, err := fetchStatus()

		// Dispatch, not a bare assignment: this runs on its own goroutine, and
		// the update has to land on the UI goroutine to be seen.
		ctx.Dispatch(func(app.Context) {
			if err != nil {
				s.state = statusUnavailable
				return
			}
			s.status = status
			s.state = statusLoaded
		})
	})
}

func fetchStatus() (api.Status, error) {
	client := http.Client{Timeout: 5 * time.Second}

	resp, err := client.Get(api.StatusPath)
	if err != nil {
		return api.Status{}, err
	}
	defer resp.Body.Close()

	// A static export answers 404 here, which is not an error at the transport
	// level. Without this the decode fails on the 404 body and reaches the same
	// outcome by accident.
	if resp.StatusCode != http.StatusOK {
		return api.Status{}, fmt.Errorf("%s: %s", api.StatusPath, resp.Status)
	}

	var status api.Status
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return api.Status{}, err
	}
	return status, nil
}

func (s *Status) Render() app.UI {
	return app.Div().Body(
		app.H2().
			Class("text-3xl font-semibold tracking-tight text-slate-900 dark:text-slate-50").
			Text("Status"),

		app.P().
			Class("mt-3 max-w-2xl text-slate-600 dark:text-slate-400").
			Text("What the server says about itself. The page draws before the "+
				"answer arrives, and stays useful when there is no server at "+
				"all, which is how the static export runs."),

		app.Dl().
			Class("mt-8 max-w-2xl divide-y divide-slate-200 dark:divide-slate-800").
			Body(
				statusRow("Endpoint", api.StatusPath),
				statusRow("Result", s.summary()),
				statusRow("Mode", s.valueOr(s.status.Mode)),
				statusRow("Version", s.valueOr(s.version())),
			),
	)
}

func (s *Status) summary() string {
	switch s.state {
	case statusLoaded:
		return "answered"
	case statusUnavailable:
		return "unavailable, so this is a build with no server behind it"
	default:
		return "checking"
	}
}

// version reports the build, standing in for the empty string a `go run`
// build leaves behind, which would otherwise render as a blank row.
func (s *Status) version() string {
	if s.state == statusLoaded && s.status.Version == "" {
		return "unstamped, which is what go run produces"
	}
	return s.status.Version
}

func (s *Status) valueOr(value string) string {
	if s.state != statusLoaded {
		return "-"
	}
	return value
}

func statusRow(term, description string) app.UI {
	return app.Div().
		Class("flex gap-4 py-3").
		Body(
			app.Dt().
				Class("w-24 shrink-0 text-sm font-medium text-slate-900 dark:text-slate-100").
				Text(term),
			app.Dd().
				Class("text-sm text-slate-600 dark:text-slate-400").
				Text(description),
		)
}
