package server

import (
	"runtime/debug"
	"testing"
)

func TestVersionFrom(t *testing.T) {
	const revision = "02f0257bcf74e82ee3e93e7b782bd7e5455eb0ee"

	tests := []struct {
		name     string
		settings []debug.BuildSetting
		want     string
	}{
		{
			// What `go run` produces: no VCS stamps at all, so the handler
			// falls back to go-app's per-process version.
			name:     "no vcs settings",
			settings: []debug.BuildSetting{{Key: "-trimpath", Value: "true"}},
			want:     "",
		},
		{
			name: "clean tree",
			settings: []debug.BuildSetting{
				{Key: "vcs.revision", Value: revision},
				{Key: "vcs.modified", Value: "false"},
			},
			want: revision,
		},
		{
			name: "dirty tree",
			settings: []debug.BuildSetting{
				{Key: "vcs.revision", Value: revision},
				{Key: "vcs.modified", Value: "true"},
			},
			want: revision + "-dirty",
		},
		{
			name:     "revision without a modified flag",
			settings: []debug.BuildSetting{{Key: "vcs.revision", Value: revision}},
			want:     revision,
		},
		{
			name:     "modified flag without a revision",
			settings: []debug.BuildSetting{{Key: "vcs.modified", Value: "true"}},
			want:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionFrom(tt.settings); got != tt.want {
				t.Errorf("versionFrom() = %q, want %q", got, tt.want)
			}
		})
	}
}

// stubBuildVersion makes buildVersion return v for the duration of the test.
// Without it the fallback is unobservable, because `go test` stamps no VCS
// information and the real buildVersion returns "".
func stubBuildVersion(t *testing.T, v string) {
	t.Helper()

	original := buildVersion
	buildVersion = func() string { return v }
	t.Cleanup(func() { buildVersion = original })
}

func TestAppHandlerPrefersTheVersionTheHostSupplied(t *testing.T) {
	stubBuildVersion(t, "from-the-build")

	if got := AppHandler(Config{Version: "v1.2.3"}).Version; got != "v1.2.3" {
		t.Errorf("Version = %q, want the host's v1.2.3", got)
	}
}

func TestAppHandlerFallsBackToTheBuildVersion(t *testing.T) {
	stubBuildVersion(t, "from-the-build")

	if got := AppHandler(Config{}).Version; got != "from-the-build" {
		t.Errorf("Version = %q, want the build version", got)
	}
}

// A release that leaves this empty makes go-app mint a version per process, so
// every restart re-downloads app.wasm. That is the whole point of the fallback.
func TestAppHandlerLeavesVersionEmptyWhenNothingIsStamped(t *testing.T) {
	stubBuildVersion(t, "")

	if got := AppHandler(Config{}).Version; got != "" {
		t.Errorf("Version = %q, want empty so go-app versions per process", got)
	}
}
