// These tests cover the demo pages, so they belong to the app rather than to
// the template: an app deletes this file along with the pages it describes.
// Anything that has to keep holding for whatever pages replace them is tested
// generically in internal/server and internal/ui instead.
//
// The package is pages_test rather than pages so it can reach internal/server,
// which imports pages through ui and routes. An external test package is not
// part of that cycle.
package pages_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"webui/internal/server"
)

func render(t *testing.T, path string) string {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler := server.New(server.Config{Mode: server.ModeWeb})
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", path, recorder.Code)
	}
	return recorder.Body.String()
}

// The counter page exists to show both kinds of state side by side. Losing
// either row would quietly remove the only example of the pattern.
func TestCounterPageShowsBothKindsOfState(t *testing.T) {
	body := render(t, "/counter")

	for _, want := range []string{"In memory", "Persisted"} {
		if !strings.Contains(body, want) {
			t.Errorf("the counter page no longer shows the %q counter", want)
		}
	}
}

// docs/design.md claims page rendering does not depend on a server endpoint,
// which is what lets `just static` produce something a mobile wrapper can load.
// The status page is the one page that talks to the server, so it is where that
// claim is most likely to stop being true.
func TestStatusPageRendersWithoutCallingTheEndpoint(t *testing.T) {
	body := render(t, "/status")

	if !strings.Contains(body, "Status") {
		t.Error("the status page did not pre-render its heading")
	}
	// Pre-rendering never runs OnMount, so the server-rendered page is the
	// pending state. A page that could only render an answer would be blank.
	if !strings.Contains(body, "checking") {
		t.Error("the pre-rendered page has no pending state; it is waiting on the endpoint")
	}
}
