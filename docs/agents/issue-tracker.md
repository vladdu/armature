# Issue tracker: GitHub

Issues and PRDs for this repo live as GitHub issues. Use the `gh` CLI for every
operation; it infers the repo from `git remote -v` when run inside a clone, so
no path is hardcoded here and an app derived from this template needs no edit.

## Conventions

- **Create**: `gh issue create --title "..." --body "..."`. Use a heredoc for
  multi-line bodies.
- **Read**: `gh issue view <number> --comments`.
- **Comment**: `gh issue comment <number> --body "..."`.
- **Label**: `gh issue edit <number> --add-label "..."`, or `--remove-label`.
- **Close**: `gh issue close <number> --comment "..."`.

List open issues with their labels and comments in one call:

```sh
gh issue list --state open \
  --json number,title,body,labels,comments \
  --jq '[.[] | {number, title, body,
                labels: [.labels[].name],
                comments: [.comments[].body]}]'
```

## Pull requests as a triage surface

**PRs as a request surface: no.** `/triage` reads this flag, and while it is
`no` the queue is issues only. Set it to `yes` if the repo starts receiving
feature requests as pull requests. PRs then run through the same labels and
states as issues, using the `gh pr` equivalents:

- **Read**: `gh pr view <number> --comments`, and `gh pr diff <number>` for the
  diff.
- **List external PRs**: `gh pr list --state open --json` with
  `number,title,body,labels,author,authorAssociation,comments`, then keep only
  an `authorAssociation` of `CONTRIBUTOR`, `FIRST_TIME_CONTRIBUTOR` or `NONE`,
  dropping `OWNER`, `MEMBER` and `COLLABORATOR`.
- **Comment, label, close**: `gh pr comment`, `gh pr edit --add-label` or
  `--remove-label`, and `gh pr close`.

GitHub shares one number space across issues and pull requests, so a bare `#42`
may be either. Resolve it with `gh pr view 42` and fall back to
`gh issue view 42`.

## When a skill says "publish to the issue tracker"

Create a GitHub issue.

## When a skill says "fetch the relevant ticket"

Run `gh issue view <number> --comments`.

## Wayfinding operations

Used by `/wayfinder`. The map is a single issue and the tickets are its child
issues.

- **Map**: one issue labeled `wayfinder:map`, holding the Notes,
  Decisions-so-far and Fog body. Create it with
  `gh issue create --label wayfinder:map`.
- **Child ticket**: an issue linked to the map as a GitHub sub-issue, through
  `gh api` on the sub-issues endpoint. Where sub-issues are not enabled, add
  the child to a task list in the map body and put `Part of #<map>` at the top
  of the child body. Labels are `wayfinder:<type>`, one of `research`,
  `prototype`, `grilling` or `task`. Once claimed, the ticket is assigned to
  the developer driving it.
- **Blocking**: GitHub's native issue dependencies, which is the canonical,
  UI-visible representation. The command is below.
- **Frontier query**: list the map's open children with `gh issue list --state
  open`, scoped to the map's sub-issues or task list, then drop any with an
  open blocker or an assignee. First in map order wins.
- **Claim**: `gh issue edit <n> --add-assignee @me`, the session's first write.
- **Resolve**: `gh issue comment <n> --body "<answer>"`, then
  `gh issue close <n>`, then append a context pointer (a gist and a link) to
  the map's Decisions-so-far.

Adding a blocking edge:

```sh
gh api --method POST \
  repos/<owner>/<repo>/issues/<child>/dependencies/blocked_by \
  -F issue_id=<blocker-db-id>
```

`<blocker-db-id>` is the blocker's numeric database id, from
`gh api repos/<owner>/<repo>/issues/<n> --jq .id`. It is not the `#number` and
not the `node_id`. GitHub reports `issue_dependencies_summary.blocked_by`,
counting open blockers only, which is the live gate for the frontier query.
Where dependencies are not available, fall back to a `Blocked by: #<n>, #<n>`
line at the top of the child body. A ticket is unblocked when every blocker is
closed.
