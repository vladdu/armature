package ui

import (
	"reflect"
	"testing"

	"webui/internal/routes"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// The demo pages are deleted by every app built from this template, so these
// tests name no page type. They read the route table and compare against what
// Route.New builds, which keeps them meaningful against any set of pages.
func TestNewPageBuildsRouteContent(t *testing.T) {
	// Every route, not just the first: a wrapper that ignored the route and
	// always built the same component would still satisfy one of them.
	for _, route := range routes.Table {
		page := newPageFor(t, route.Path)

		if got, want := typeOf(page.content), typeOf(route.New()); got != want {
			t.Errorf("content for %q = %v, want %v", route.Path, got, want)
		}
	}
}

// TestPageRebuildsContentWhenReused guards the reason Page.Path is exported.
//
// Every route resolves to the same *Page type, so go-app reuses the mounted
// instance across navigations instead of replacing it. Its update step copies
// only the exported, settable fields from the new instance onto the old one and
// then calls OnUpdate. If Path stops being exported, nothing is copied, the old
// content stays on screen, and only the URL changes.
func TestPageRebuildsContentWhenReused(t *testing.T) {
	from, to, ok := routesWithDifferentComponents()
	if !ok {
		t.Skip("no two routes build different components, so a stale one cannot be seen")
	}

	mounted := newPageFor(t, from.Path)
	next := newPageFor(t, to.Path)

	if !copyExportedFields(mounted, next) {
		t.Fatal("navigating between two routes copied no field onto the mounted page; " +
			"go-app would keep rendering the previous route")
	}
	mounted.rebuild()

	if got, want := typeOf(mounted.content), typeOf(to.New()); got != want {
		t.Fatalf("content after reuse = %v, want %v", got, want)
	}
}

func TestRenderToleratesUnknownPath(t *testing.T) {
	page := &Page{Path: "/does-not-exist"}

	if page.Render() == nil {
		t.Fatal("Render() = nil for an unknown path, want a shell")
	}
}

func newPageFor(t *testing.T, path string) *Page {
	t.Helper()

	route, ok := routes.Find(path)
	if !ok {
		t.Fatalf("route %q is missing from the table", path)
	}

	page, ok := NewPage(route).(*Page)
	if !ok {
		t.Fatalf("NewPage(%q) did not return a *Page", path)
	}
	return page
}

// typeOf names a component's concrete type, which is what the reuse step above
// is really being checked against.
func typeOf(component app.Composer) reflect.Type {
	return reflect.TypeOf(component)
}

// routesWithDifferentComponents returns two table entries whose components are
// of different types. A page left over from the previous route is only visible
// when the two differ, so a table that cannot supply such a pair cannot exhibit
// the bug either.
func routesWithDifferentComponents() (from, to routes.Route, ok bool) {
	for i, first := range routes.Table {
		for _, second := range routes.Table[i+1:] {
			if typeOf(first.New()) != typeOf(second.New()) {
				return first, second, true
			}
		}
	}
	return routes.Route{}, routes.Route{}, false
}

// copyExportedFields mirrors what go-app does when it reuses a component: it
// copies every exported, settable field that differs. It reports whether
// anything was copied.
func copyExportedFields(dst, src *Page) bool {
	dstValue := reflect.ValueOf(dst).Elem()
	srcValue := reflect.ValueOf(src).Elem()

	var copied bool
	for i := range dstValue.NumField() {
		field := dstValue.Field(i)
		if !field.CanSet() || field.Equal(srcValue.Field(i)) {
			continue
		}
		field.Set(srcValue.Field(i))
		copied = true
	}
	return copied
}
