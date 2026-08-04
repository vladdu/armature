package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"webui/internal/api"
)

func getStatus(t *testing.T, cfg Config) api.Status {
	t.Helper()

	recorder := httptest.NewRecorder()
	New(cfg).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, api.StatusPath, nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", api.StatusPath, recorder.Code)
	}

	var status api.Status
	if err := json.Unmarshal(recorder.Body.Bytes(), &status); err != nil {
		t.Fatalf("decoding %q: %v", recorder.Body.String(), err)
	}
	return status
}

func TestStatusReportsTheModeAndVersion(t *testing.T) {
	got := getStatus(t, Config{Mode: ModeDesktop, Version: "v9"})

	if got.Mode != ModeDesktop {
		t.Errorf("mode = %q, want %q", got.Mode, ModeDesktop)
	}
	if got.Version != "v9" {
		t.Errorf("version = %q, want v9", got.Version)
	}
}

// The endpoint and the service worker have to name the same build, or a
// deployment reports one version while clients are pinned to another.
func TestStatusVersionMatchesTheHandlerVersion(t *testing.T) {
	stubBuildVersion(t, "from-the-build")

	if got := getStatus(t, Config{}).Version; got != AppHandler(Config{}).Version {
		t.Errorf("status reports %q, the worker is versioned %q", got, AppHandler(Config{}).Version)
	}
}

// docs/design.md claims page rendering does not depend on a server endpoint,
// which is what lets `just static` produce something a mobile wrapper can load.
// The status page is the one page that talks to the server, so it is where that
// claim is most likely to stop being true.
func TestStatusPageRendersWithoutCallingTheEndpoint(t *testing.T) {
	page := get(t, New(Config{Mode: ModeWeb}), "/status")

	if !strings.Contains(page, "Status") {
		t.Error("the status page did not pre-render its heading")
	}
	// Pre-rendering never runs OnMount, so the server-rendered page is the
	// pending state. A page that could only render an answer would be blank.
	if !strings.Contains(page, "checking") {
		t.Error("the pre-rendered page has no pending state; it is waiting on the endpoint")
	}
}
