# repokit — agent guide

Developer tooling shared by the `ralvarezdev` Go repositories. It is not part of any product: a
consumer pins it as a tool (`go get -tool .../cmd/diagrams`) and runs it from a task.

## Commands

- `task check` (fmt, align, lint, test, scan); `task test`, `task lint`, `task fmt`, `task scan`
- `task check:style` (no one-line bodies, no separator comments, no anonymous interfaces), `task ci:local` (act)
- `task tag VERSION=x.y.z`
- `task scan:deps` — osv-scanner over every lockfile, all ecosystems (advisory; needs network).

## Layout

- `diagrams/` — the library: `Config`, `Result`, `Sync`, `Check` and the sentinel errors
- `cmd/diagrams/` — the CLI over it (`-check`, `-sources`, `-roots`)

## House rules

- The module has no third-party dependencies; keep it that way.
- The marker contract (`<!-- diagram: <path> -->` … `<!-- /diagram -->`) is public: change it only
  with a major version and a migration note.
- Additive changes only; run `git diff <prev-tag>` before tagging.

## Documentación

- Structure and conventions: `docs/README.md`
- Architecture decisions: `docs/adr/` — read before structural changes; never edit the body of an accepted ADR
- Pending work: `docs/backlog/project.md`; loose ideas go to `docs/backlog/project.md`
- New docs start from `docs/templates/` and carry frontmatter
- On a relevant change: update `CHANGELOG.md`
