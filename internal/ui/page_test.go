package ui

import (
	"reflect"
	"testing"

	"go-webui/internal/routes"
	"go-webui/internal/ui/pages"
)

func TestNewPageBuildsRouteContent(t *testing.T) {
	page := newPageFor(t, "/counter")

	if _, ok := page.content.(*pages.Counter); !ok {
		t.Fatalf("content = %T, want *pages.Counter", page.content)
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
	mounted := newPageFor(t, "/counter")
	next := newPageFor(t, "/about")

	if !copyExportedFields(mounted, next) {
		t.Fatal("navigating between two routes copied no field onto the mounted page; " +
			"go-app would keep rendering the previous route")
	}
	mounted.rebuild()

	if _, ok := mounted.content.(*pages.About); !ok {
		t.Fatalf("content after reuse = %T, want *pages.About", mounted.content)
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
