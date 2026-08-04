# AGENTS.md

Repo-specific guidance for AI agents. General engineering discipline is assumed;
what follows is only what this repository does differently and what is expensive
to get wrong here.

`CLAUDE.md` is a one-line import of this file, so Claude Code reads it too. Add
guidance here rather than there, so there is one copy for every agent.

## This repo is a template

Apps are cloned from it and keep merging from it afterwards. Every line changed
here eventually lands in each of those apps, and every line an app changes in a
template-owned file becomes a merge conflict forever.

**Before editing any file, know which side owns it.** `TEMPLATE.md` has the map.
The short version: `internal/meta/`, `internal/ui/pages/`, the body of `Table`,
`web/input.css`, the icons and `README.md` belong to the app. Everything else
belongs to the template: `cmd/`, `internal/server/`, the layout in
`internal/ui/`, the `Justfile`, `.github/` and `docs/design.md`.

If you are working in a derived app and need a change in a template-owned file,
that is a signal to make the change in the template and merge it down, not to
edit it locally.

The module path is `webui` in every app and is never renamed. Renaming it
conflicts the import block of every file that uses it, permanently.

## Adding a page

One file in `internal/ui/pages/` and one entry in `Table` in
`internal/routes/routes.go`. Client routing, server routing, offline precaching
and the nav bar all read from that table. Do not register a route anywhere
else.

Pages render content only. The header, nav, `<main>` and footer come from
`ui.Shell`, applied once at route registration.

`pages` is a single package, so a helper private to one page is prefixed with
that page's name: `homeCard`, `aboutRow`. A bare `card` collides with the next
page that wants one. When a second page needs the same helper, promote it to
`internal/ui` as an exported function rather than copying it.

## Build tags

There are three: none, `desktop` and `dev`. What each one switches on is the
table in `docs/design.md` section 4, and it lives only there. It used to be
copied here as well, and the two copies drifted, which is the whole argument
against keeping a second one.

Tag-gated routes append themselves to `internal/server`'s `extras` slice in
`init()`. Add a new gated route that way rather than adding a stub file for
every tag combination.

Because the tags are pairwise exclusive, an editor can only resolve one view at
a time; see `.vscode/settings.json`.

## Invariants that are easy to break silently

- **`Page.Path` must stay exported.** go-app reuses the mounted component across
  navigations and copies only exported fields onto it. Unexport it and the URL
  changes while the page does not. `TestPageRebuildsContentWhenReused` is the
  only thing that catches this.
- **Page rendering must not depend on a server endpoint.** `just static` exports
  an app that runs with no Go process, which is what a mobile wrapper would
  bundle. `/api/quit` and `/api/build` are tag-gated, and `/api/status` is not,
  but none of them is involved in rendering: the status page draws itself
  whether or not the endpoint answers. Keep it that way.
- **Releases need a non-empty service worker version.** It falls back to the
  commit via `debug.ReadBuildInfo`; a version that changes per process makes
  every client re-download a 12 MiB `app.wasm` on every restart.
- **The Content-Security-Policy must stay same-origin.** Adding a script, font
  or image from another host means relaxing it, and an app that is meant to run
  offline should not be fetching from the network to draw itself. The dev build
  alone adds `'unsafe-eval'`, for the reload's `eval`; a release carrying it is
  a defect no running app would look different for.

## Verifying work

`just check` covers formatting, golangci-lint, `go vet`, the test suite under
all three build-tag combinations, the Tailwind bundle, and every build target.
It is the contract a template merge is judged against, and CI runs exactly it.
Do not report work as done without it.

`just test` alone runs the suite three times, because tag-gated code only exists
in its own build. A test that passes untagged may not compile under `-tags
desktop`.

New tests must be checked against a deliberately broken version of the code they
cover. The design notes claim this of the whole suite, and two tests written
recently passed against broken code until that check caught them. A test that
cannot fail is worse than none, because it is credited as coverage.

## Recording decisions

`docs/design.md` holds numbered decisions and the reasoning behind them. The
code can be re-derived; the reasons cannot. When you make a real choice,
especially one where the obvious approach was wrong, add it there, including
what was measured and what was not verified.

Claims about verification in that file are meant to be literally true. Do not
add one you have not run.

## Fetching from the server

Copy the shape in `internal/ui/pages/status.go`. `Render` draws a complete page
from state the component already has; the request happens in `OnMount` through
`ctx.Async` and lands back via `ctx.Dispatch`; a failure is an ordinary state,
because in the static export the endpoint is simply not there.

Types on the wire go in `internal/api`, which exists to be a leaf. A page cannot
import `internal/server` without closing a cycle.

## Writing style

No em dashes and no emoji, anywhere: code comments, docs, commit messages. Use a
comma, colon, semicolon, parentheses or a second sentence instead. The repo
contains none, so the rule is checkable rather than a matter of taste, and
`just fmt-check` does check it across every tracked file. Emoji are not
enforced, only reviewed.

Prose wraps at 80 columns in Markdown, and `just fmt-check` checks that too.
When you edit a sentence, rewrap the paragraph rather than letting one line run
long. Fenced code blocks, table rows and lines carrying a URL are exempt,
because none of the three can be wrapped without breaking it.

## Do not

- Add features nobody asked for. This is a skeleton; a template that gains one
  feature per app becomes a framework nobody chose.
- Add auth, a database layer, i18n or a component kit. Those differ per app and
  are permanent conflict surface.
- Delete the demo pages in the template itself. They are documentation. Apps
  delete them on day one; see `TEMPLATE.md`.

## Agent skills

Configuration the engineering skills read before acting. These files describe
where work is tracked and where decisions are recorded. They change nothing
about the app.

### Issue tracker

GitHub issues in this repo, through the `gh` CLI. External pull requests are
not a triage surface. See `docs/agents/issue-tracker.md`.

### Triage labels

The five canonical roles keep their canonical names, so no mapping is needed.
See `docs/agents/triage-labels.md`.

### Domain docs

Single-context, and decisions live in `docs/design.md` rather than in a
`docs/adr/` directory. See `docs/agents/domain.md`.

## App-specific

Apps derived from this template should add their own guidance below this
heading, so template merges keep conflicting only at the end of the file.
