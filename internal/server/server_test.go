package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"webui/internal/routes"
	"webui/internal/ui"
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

// Named routes would tie this file to the demo pages, which every app deletes
// on day one. It reads the table instead, so it keeps testing the template's
// invariant against whatever pages an app puts there.
func TestEveryPageIsRenderedServerSide(t *testing.T) {
	handler := New(Config{Mode: ModeWeb})

	for _, r := range routes.Table {
		if content := mainContent(t, get(t, handler, r.Path)); strings.TrimSpace(content) == "" {
			t.Errorf("%s pre-renders an empty <main>; the shell was rendered but the page was not", r.Path)
		}
	}
}

func TestNavigationBarLinksEveryNavRoute(t *testing.T) {
	if len(routes.Table) == 0 {
		t.Skip("the route table is empty; TestTableServesRoot is the failure to read")
	}
	// The shell is the same on every page, so one of them answers for all.
	body := get(t, New(Config{Mode: ModeWeb}), routes.Table[0].Path)

	for _, r := range routes.Table {
		if r.Nav && !strings.Contains(body, `href="`+r.Path+`"`) {
			t.Errorf("the navigation bar is missing a link to %q", r.Path)
		}
	}
}

// mainContent returns what ui.Shell wrapped in <main>, which is the page's own
// output. Everything else on the page comes from the route table and looks the
// same whether or not the page rendered anything.
func mainContent(t *testing.T, body string) string {
	t.Helper()

	_, afterTag, ok := strings.Cut(body, "<main")
	if !ok {
		t.Fatal("the pre-rendered page has no <main> element")
	}
	// Past the element's attributes to the content itself.
	_, content, ok := strings.Cut(afterTag, ">")
	if !ok {
		t.Fatal("the <main> element is unterminated")
	}
	content, _, ok = strings.Cut(content, "</main>")
	if !ok {
		t.Fatal("the <main> element is never closed")
	}
	return content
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

// ui declares its own ModeDesktop because importing this package would close a
// cycle, and because ui is compiled into the WASM client, which has no business
// carrying the server. Two constants that must be equal and cannot see each
// other are exactly the pair worth pinning down, and this package imports both.
//
// Drifting them is silent: the exit button simply stops rendering in the
// desktop build, and the only endpoint it calls is one a web build does not
// have, so nothing errors.
func TestShellAgreesWithServerOnDesktopMode(t *testing.T) {
	if ui.ModeDesktop != ModeDesktop {
		t.Errorf("ui.ModeDesktop = %q, server.ModeDesktop = %q; the exit button would never render",
			ui.ModeDesktop, ModeDesktop)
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
