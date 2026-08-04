package server

import "runtime/debug"

// buildVersion reports the commit the binary was built from, for use as the
// service worker's version when the host did not supply one.
//
// The Go toolchain stamps vcs.revision into anything built with `go build`,
// including the cross-compiled and -trimpath builds `just build-all` produces,
// so a release identifies itself with no ldflags and no build-time plumbing.
// `go run` stamps nothing, which is what keeps `just dev` on a fresh version
// per process.
//
// It is a var so tests can give it a value: `go test` stamps nothing either, so
// with a plain function the fallback would be unobservable from a test.
var buildVersion = func() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	return versionFrom(info.Settings)
}

// versionFrom is the pure half of buildVersion, so the mapping can be tested
// without depending on how the test binary itself was built.
func versionFrom(settings []debug.BuildSetting) string {
	var revision, modified string
	for _, s := range settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}

	if revision == "" {
		return ""
	}
	// A dirty tree means the commit no longer describes the binary. Two dirty
	// builds still collide, but the suffix at least stops a released version
	// from claiming to be a commit it is not.
	if modified == "true" {
		return revision + "-dirty"
	}
	return revision
}
