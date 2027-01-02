# Documentation

Index and conventions for this folder. One doc type per folder; the folder and the
frontmatter `status` tell you the state.

| Folder | Holds |
|---|---|
| adr/ | Architecture decisions, numbered, immutable once accepted |
| backlog/ | inbox.md, one file per project, done/ per month |
| ideas/ plans/ designs/ | The path from thought to build |
| reviews/ changes/ | Dated records; never rewritten |
| guides/ methodology/ | Living procedures and working rules |
| templates/ archive/ | Doc templates; finished or obsolete docs |

Rules: frontmatter on every doc; relative links; drafts older than 2 months are promoted
or deleted; moving a file changes its state.
Routine: capture daily, triage weekly, prune monthly.
Check: `python3 -I .claude/skills/docs-architect/scripts/docs_lint.py docs`

## Index

No decisions, plans or changes yet. The package is described in the root
[README](../README.md) and in [AGENTS.md](../AGENTS.md).

## Diagrams

Diagram sources live under `docs/diagrams/` as `.mmd` files alongside their committed `.svg`
renders. Edit the `.mmd` source, never the `.svg`, and never gitignore the `.svg`. Render
committed SVGs with `task docs:diagrams` (`mmdc` optional; skipped when absent because GitHub
renders `.mmd` file views natively). See [`docs/diagrams/README.md`](diagrams/README.md) for
the index of committed diagrams.
