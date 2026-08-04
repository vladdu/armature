// Package ui provides the application shell that wraps every page.
package ui

import (
	"webui/internal/meta"
	"webui/internal/routes"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// Page wraps a route's content component in the application shell. Routes are
// registered through NewPage so the layout is applied in one place rather than
// repeated in every page component.
type Page struct {
	app.Compo

	// Path identifies the route being displayed. It must be exported: when the
	// user navigates between two routes, go-app sees the same *Page type on
	// both sides and reuses the mounted instance, copying only exported fields
	// across. An unexported field here would leave the old page on screen.
	Path string

	content app.Composer
}

// NewPage builds the shell-wrapped component for a route.
func NewPage(r routes.Route) app.Composer {
	return &Page{Path: r.Path, content: r.New()}
}

func (p *Page) OnMount(ctx app.Context) {
	p.setTitle(ctx)
}

// OnUpdate runs when Path was overwritten by a navigation that reused this
// instance. The content component belongs to the previous route, so rebuild it.
func (p *Page) OnUpdate(ctx app.Context) {
	p.rebuild()
	p.setTitle(ctx)
}

// rebuild replaces the content component with the one Path now points at.
func (p *Page) rebuild() {
	if r, ok := routes.Find(p.Path); ok {
		p.content = r.New()
	}
}

func (p *Page) Render() app.UI {
	if p.content == nil {
		return Shell(p.Path, app.Text(""))
	}
	return Shell(p.Path, p.content)
}

func (p *Page) setTitle(ctx app.Context) {
	if r, ok := routes.Find(p.Path); ok {
		ctx.Page().SetTitle(r.Title + " · " + meta.Name)
	}
}
