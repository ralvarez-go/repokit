# repokit — agent guide

Developer tooling shared by the `ralvarezdev` Go repositories. It is not part of any product: a
consumer pins it as a tool (`go get -tool .../cmd/diagrams`) and runs it from a task.

## Commands

- `task check` (fmt, align, lint, test, scan); `task test`, `task lint`, `task fmt`, `task scan`
- `task tag VERSION=x.y.z`

## Layout

- `diagrams/` — the library: `Config`, `Result`, `Sync`, `Check` and the sentinel errors
- `cmd/diagrams/` — the CLI over it (`-check`, `-sources`, `-roots`)

## House rules

- The module has no third-party dependencies; keep it that way.
- The marker contract (`<!-- diagram: <path> -->` … `<!-- /diagram -->`) is public: change it only
  with a major version and a migration note.
- Additive changes only; run `git diff <prev-tag>` before tagging.
