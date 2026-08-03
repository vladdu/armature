package routes

import "testing"

func TestTableEntriesAreWellFormed(t *testing.T) {
	seen := make(map[string]bool, len(Table))

	for _, r := range Table {
		switch {
		case r.Path == "":
			t.Error("a route has an empty path")
		case r.Path[0] != '/':
			t.Errorf("route %q does not start with a slash", r.Path)
		case r.Title == "":
			t.Errorf("route %q has no title", r.Path)
		case r.New == nil:
			t.Errorf("route %q has no component constructor", r.Path)
		case seen[r.Path]:
			t.Errorf("route %q is registered twice", r.Path)
		}
		seen[r.Path] = true
	}
}

func TestTableServesRoot(t *testing.T) {
	if _, ok := Find("/"); !ok {
		t.Error(`no route serves "/"; the app would 404 on its own start URL`)
	}
}

func TestNewReturnsAFreshComponent(t *testing.T) {
	for _, r := range Table {
		if first, second := r.New(), r.New(); first == second {
			t.Errorf("route %q reuses one component instance; "+
				"state would leak between visits", r.Path)
		}
	}
}

func TestFindReportsUnknownPaths(t *testing.T) {
	if _, ok := Find("/nope"); ok {
		t.Error(`Find("/nope") reported a match`)
	}
}

func TestPathsCoversTheTable(t *testing.T) {
	paths := Paths()

	if len(paths) != len(Table) {
		t.Fatalf("Paths() returned %d entries, want %d", len(paths), len(Table))
	}
	for i, path := range paths {
		if path != Table[i].Path {
			t.Errorf("Paths()[%d] = %q, want %q", i, path, Table[i].Path)
		}
	}
}
