package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-webui/internal/routes"
)

func TestServesEveryRouteInTheTable(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	for _, path := range routes.Paths() {
		if code := status(t, handler, http.MethodGet, path); code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", path, code)
		}
	}
}

func TestUnknownPathIsNotFound(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	if code := status(t, handler, http.MethodGet, "/no-such-page"); code != http.StatusNotFound {
		t.Errorf("GET /no-such-page = %d, want 404", code)
	}
}

func TestPagesAreRenderedServerSide(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	body := get(t, handler, "/about")
	if !strings.Contains(body, "About") {
		t.Error("the pre-rendered /about page does not contain its own content")
	}
	for _, r := range routes.Table {
		if r.Nav && !strings.Contains(body, `href="`+r.Path+`"`) {
			t.Errorf("the navigation bar is missing a link to %q", r.Path)
		}
	}
}

// The counter page exists to show both kinds of state side by side. Losing
// either row would quietly remove the only example of the pattern.
func TestCounterPageShowsBothKindsOfState(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	body := get(t, handler, "/counter")
	for _, want := range []string{"In memory", "Persisted"} {
		if !strings.Contains(body, want) {
			t.Errorf("the counter page no longer shows the %q counter", want)
		}
	}
}

func TestServesTheManifest(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	body := get(t, handler, "/manifest.webmanifest")
	if !strings.Contains(body, `"start_url"`) {
		t.Errorf("manifest is missing start_url: %s", body)
	}
}

// The exit button is rendered from MODE, which reaches the client through
// app.Handler.Env and the server-side render through the process environment.
func TestExitButtonFollowsMode(t *testing.T) {
	tests := []struct {
		mode string
		want bool
	}{
		{ModeWeb, false},
		{ModeDesktop, true},
	}

	for _, test := range tests {
		t.Run(test.mode, func(t *testing.T) {
			handler := New(Config{Mode: test.mode})

			if got := strings.Contains(get(t, handler, "/"), ">Exit<"); got != test.want {
				t.Errorf("exit button rendered = %t, want %t", got, test.want)
			}
			if script := get(t, handler, "/app.js"); !strings.Contains(script, `"MODE":"`+test.mode+`"`) {
				t.Errorf("app.js does not report MODE as %q", test.mode)
			}
		})
	}
}

func TestModeDefaultsToWeb(t *testing.T) {
	handler := New(Config{})

	if script := get(t, handler, "/app.js"); !strings.Contains(script, `"MODE":"`+ModeWeb+`"`) {
		t.Error("an empty Config did not default to web mode")
	}
}

func get(t *testing.T, handler http.Handler, path string) string {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", path, recorder.Code)
	}
	return recorder.Body.String()
}

func status(t *testing.T, handler http.Handler, method, path string) int {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
	return recorder.Code
}
