# Changelog

All notable changes to this module are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the module adheres
to [Semantic Versioning](https://semver.org/).

## [Unreleased]
## [0.4.0] - 2026-11-21
### Added
- `paths`: fails a repository that imports a retired or unknown `go.ralva.dev/` module path. `Check`
  scans `*.go` imports and `go.mod` requires, skips `testdata`, `vendor` and build output, and
  returns `ErrViolations` with a sorted report. The `cmd/paths` tool exposes it as
  `go tool paths [-root] [-allow]`.

## [0.3.0] - 2026-11-07

### Changed
- **Breaking:** the module path is `go.ralva.dev/repokit` (was `go.ralvarez.dev/repokit`); every import changes. The old host keeps serving the earlier tags. Minor bump.

- The backlog is one file per item now: `docs/backlog/project.md` plus one file per item under `pending/`, `active/`, `done/` and `archive/`, with the item id in the filename. `docs-architect` 1.1.0 documents both layouts (this one and the list). Documentation only: no runtime change.

### Added
- `diagrams`: keeps Mermaid sources in `docs/diagrams/*.mmd` and the markdown blocks that show them
  in sync. `Sync` writes every block from its source, `Check` reports stale blocks and sources no
  block references without writing, and both ignore a marker inside a fenced code block. The
  `cmd/diagrams` tool exposes them as `go tool diagrams [-check] [-sources] [-roots]`.

## [0.2.0] - 2026-10-31

### Changed
- **Breaking:** the module path is `go.ralvarez.dev/repokit` (was `github.com/ralvarezdev/repokit`); every import changes. Minor bump.

