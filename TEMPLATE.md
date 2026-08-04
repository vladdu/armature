# Using this repo as a template

This repo is meant to be cloned into new applications, and to keep sending them
improvements after they are cloned. That second half is the hard part, and it is
what the rules below exist to protect.

The mechanism is plain git: an app keeps this repo as a second remote and merges
from it. That only stays cheap if the app and the template do not both edit the
same lines, so the layout is arranged to give the app files of its own.

## Starting a new app

Clone, rather than using GitHub's "Use this template" button. That button
deliberately starts a repo with no shared history, and without shared history
every later merge from the template is an `--allow-unrelated-histories` merge
that conflicts on every file.

```sh
git clone <this repo> myapp
cd myapp
git remote rename origin template
git remote add origin <the new repo>
git push -u origin main
```

Then:

1. Edit `internal/meta/meta.go`: name, description, colours.
2. Edit `name :=` at the top of the `Justfile`: the binary name prefix.
3. Replace `web/icon.png`, `web/icon-512.png`, `web/icon-maskable.png`.
   Keep the filenames; the paths are wired into `server.AppHandler`.
   See the icon note in `docs/design.md` for why the maskable one is padded the
   way it is.
4. Delete the demo pages: `internal/ui/pages/{home,counter,status,about}.go`,
   `internal/ui/pages/pages_test.go`, and their entries in `routes.Table`. They
   are documentation, not a starting point.

   `pages_test.go` is the only test that names a demo page, which is why it
   lives in the app's own directory and goes out with them. Every other test
   reads `routes.Table` and keeps working against whatever pages replace them.
   `doc.go` stays: it holds the package comment, so the package still compiles
   between deleting the last demo page and writing the first real one.

   `status.go` is worth reading before deleting it. It is the worked example of
   calling an endpoint without breaking the static export, and the first real
   page that fetches something should copy its shape.
   `internal/server/status.go` and `internal/api` go with it if you drop the
   endpoint too.
5. Rewrite `README.md` for the app. Leave `docs/design.md` and this file alone;
   they describe the template, and the template will keep updating them.
6. Replace `LICENSE` with the app's own terms, or delete it. The template's
   MIT-0 asks nothing of you; see below.
7. Add the app's own conventions under the **App-specific** heading at the end
   of `AGENTS.md`, and leave the rest of that file to the template.

The module path stays `webui` in every app. It is never published and never
imported by anything outside its own repo, so renaming it buys nothing and costs
a conflict in every file that imports it, forever. There are sixteen of those
today, but the count is not the point and stating it only dates this paragraph.

## Who owns what

**Template-owned.** Do not edit these in an app. If an app needs a change here,
make it in the template and merge it down; see below.

```
cmd/                     all four hosts, except the asset list noted below
internal/server/         the shared handler, compression, tag-gated routes
internal/ui/shell.go     the chrome
internal/ui/page.go      the route wrapper
internal/ui/register.go
internal/ui/page_test.go the tests for the two files above
internal/api/api.go      the wire types; apps add their own files beside it
Justfile                 except the name variable
.golangci.yml            lint configuration
.github/workflows/       CI and the release path
.github/dependabot.yml   dependency updates
.gitignore               build outputs and ./bin
.vscode/settings.json    gopls build tags
docs/design.md
docs/agents/             the issue tracker, labels and docs the skills read
TEMPLATE.md
AGENTS.md                except its App-specific section
CLAUDE.md                a one-line import of AGENTS.md
```

Template-owned tests are part of this. They read `routes.Table` and name no
page, so they keep testing the skeleton's invariants after you have replaced
every page in the app. If one of them starts failing because it mentions
something specific to this template, that is a template bug: report it up
rather than editing the test locally.

**App-owned.** The template ships these once and then never touches them again,
so an app can rewrite them freely.

```
internal/meta/meta.go            the app's identity
internal/ui/pages/               the app's pages
internal/ui/pages/pages_test.go  and their tests, deleted with them
web/input.css                    theme tokens
web/icon.svg, icon*.png
README.md
LICENSE                          optional; see below
```

**Shared, and the places conflicts are expected.**

```
internal/routes/routes.go   Route, Find and Paths are the template's;
                            the body of Table is the app's
go.mod                      the template's dependencies plus the app's
go.sum                      generated; resolve by rerunning `go mod tidy`
cmd/static/main.go          template-owned, but the `assets` list names the
                            app's icons; add a line there for a new one
```

`go.sum` is the easy one to get wrong. It is generated, so a conflict in it is
never resolved by hand: take either side, run `go mod tidy`, and commit what
comes out.

`cmd/static/main.go` is the one exception to "do not edit template-owned files
in an app". Its `assets` list names the files copied into the static export,
and the icons in that list belong to the app. Adding an icon means adding a
line there. Keep the edit to that one slice and a merge stays trivial.

Conflicts in `Table` are small and obvious to resolve, which is the most that
can be asked of a file both sides legitimately write to.

`LICENSE` being optional is handled rather than merely allowed: `just release`
copies it into each archive only when it is there, so deleting it does not
break the release path two months later. The licence section below says why
deleting it costs you nothing.

## Merging template updates into an app

```sh
git fetch template
git merge template/main
just check
```

`just check` is the contract. It checks formatting, runs golangci-lint and
`go vet` and the test suite under all three build-tag combinations, compiles the
Tailwind bundle, and builds all four targets, and the tests cover the template's
own invariants: that every route in the table is served and pre-rendered, that
the exit button follows `MODE`, that `/api/quit` and `/api/build` exist only in
the builds that should have them, that `Page.Path` stays exported, that a
release build does not carry the dev build's `'unsafe-eval'`, and that `just
static` exports every route with its shell and its assets.

None of those name a page, so they keep meaning something after you have
deleted the demo pages and written your own. A merge that passes has not broken
the skeleton. A merge that fails tells you exactly which invariant the app
drifted away from.

Do this often. Merging six months of template changes at once is a different
job from merging one.

## Licence

The template is [MIT-0](LICENSE), MIT with the attribution clause removed.

That is the whole point of the choice. Under plain MIT every app built from this
skeleton would have to carry the template's copyright notice forever, which is a
strange obligation to impose on code whose purpose is to be taken and made
someone else's. MIT-0 removes it: **a derived app owes nothing.** No notice to
preserve, no `LICENSE` file it is required to keep.

So an app should simply replace `LICENSE` with whatever terms it wants, or
delete it if the app is private. Nothing here constrains that choice, and no
attribution to this repo is needed in either case.

The reverse direction is worth stating too: code merged *back up* into the
template becomes MIT-0, so do not push anything up that cannot be given away on
those terms.

## CI

`.github/workflows/check.yml` runs the same `just check` on every push to `main`
and every pull request, plus a second job that cross-compiles all twelve release
binaries. That job exists because host-only builds miss exactly the breakage a
syscall or a signal introduces, and the repo advertises six platforms.

`.github/workflows/release.yml` runs on a `v*` tag: `just release`, then
`sha256sum -c`, then a GitHub release with the twelve archives and the checksum
file attached. An app that never ships binaries can delete it; an app that does
gets its release path for the cost of pushing a tag.

The workflow deliberately contains no build knowledge of its own. It installs
Go and `just` and then runs one recipe. Anything CI knows that the Justfile does
not is a way for the two to drift, and a green run that does not mean a clean
merge is worse than no CI.

An app derived from this template inherits the workflow and should keep it: it
is what tells you a template merge landed cleanly. Two things worth doing per
app once the repo exists:

- Point the status badge in `README.md` at the app's own repo. The one there
  now names this template's, because a badge cannot be written without a slug.
- Decide about branch protection. This repo has none on purpose: required
  status checks only gate pull requests, and in a repo where you commit to
  `main` directly they never fire, while blocking direct pushes means opening a
  pull request against yourself for a one-line fix. CI still reports on every
  push, which is the part that catches things. Turn it on when more than one
  person is committing.

The actions are pinned to major tags, which is the usual trade of convenience
against reproducibility. Pin them to commit SHAs instead if you want the
stricter supply-chain posture.

`.github/dependabot.yml` raises weekly pull requests for `go.mod` and for the
actions, grouped so one bump is one pull request and one `just check`. The four
tool versions in the `Justfile` are pinned as well but are shell strings
Dependabot cannot read, so those are bumped by hand.

## Sending a discovery back up

When something is learned in an app that belongs in the skeleton:

1. Make the change in the template, not in the app.
2. Add or extend a test for it. The design notes claim every test here was
   checked against a deliberately broken version of the code it covers; keep
   that true, or `just check` stops meaning anything.
3. Record the reasoning in `docs/design.md`. The numbered decisions there are
   the point of the template: the code can be re-derived, the reasons cannot.
4. `just check`, commit, tag.
5. Merge into each app.

If the discovery is app-shaped rather than skeleton-shaped, leave it in the app.
A template that accumulates one feature per app becomes a framework nobody
wanted.

## Later

- **Extracting a library.** If `internal/server` and `internal/ui` start
  changing often enough that merging them is a chore, publish them as a real Go
  module and let apps take versions of them with `go get`. Do not do this
  pre-emptively:
  most of what this template is worth (the Justfile, the build tags, the dev
  reload loop, the Tailwind pipeline, the icon geometry) cannot live in a Go
  module, so the merge path is needed either way.
