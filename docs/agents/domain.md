# Domain docs

How the engineering skills should consume this repo's documentation while
exploring the codebase.

## Before exploring, read these

- **`CONTEXT.md`** at the repo root, if it exists. It does not yet.
- **`docs/design.md`**, where this repo records decisions. Read the numbered
  decisions that touch the area you are about to work in.

This repo is single-context: one `CONTEXT.md` at the root, no `CONTEXT-MAP.md`
and no per-context glossaries.

If a file is missing, proceed silently. Do not flag its absence and do not
suggest creating it upfront. The `/domain-modeling` skill, reached through
`/grill-with-docs` and `/improve-codebase-architecture`, creates it lazily when
a term or a decision actually gets resolved.

## Decisions live in `docs/design.md`, not in `docs/adr/`

There is no `docs/adr/` directory and there should not be one. `AGENTS.md`
requires decisions to be recorded in `docs/design.md`, as numbered entries with
the reasoning behind them, so a directory of ADRs alongside it would be a
second log that neither half is complete without.

When a skill says to read the ADRs, read `docs/design.md`. When it says to
write one, add a numbered decision there instead. Two rules from `AGENTS.md`
carry over to anything written there: record what was measured and what was not
verified, and never add a claim about verification you have not run.

## Use the glossary's vocabulary

When your output names a domain concept, in an issue title, a refactor
proposal, a hypothesis or a test name, use the term as defined in `CONTEXT.md`.
Do not drift to synonyms the glossary explicitly avoids.

If the concept you need is not in the glossary yet, that is a signal. Either
you are inventing language the project does not use, which is worth
reconsidering, or there is a real gap to note for `/domain-modeling`.

## Flag conflicts with recorded decisions

If your output contradicts a decision in `docs/design.md`, surface it rather
than silently overriding it:

> Contradicts decision N (its one-line summary), but worth reopening
> because ...
