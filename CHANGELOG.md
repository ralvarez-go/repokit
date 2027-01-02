# Changelog

All notable changes to this module are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the module adheres
to [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.8.0] - 2027-01-02

### Added
- `diagrams`: `BakeSVG` (`diagrams/bake.go`) with unit tests and Cobra subcommands in `cmd/diagrams` (`sync`, `check`, `bake`).
- `archgate`: `Scope.String` (`any`, `prod`, `test`, or `Scope(n)`).
- Unit tests for CLI commands and `archgate`, plus repository diagrams under `docs/diagrams/`.

### Changed
- `diagrams`: atomic writes via `go.ralva.dev/lib/fileio@v0.2.0` in `diagrams/{diagrams,bake}.go`.
- `cmd/paths`: migrated CLI onto `github.com/spf13/cobra@v1.10.2`.
- Replaced `sort.Slice` with `slices.SortFunc` and enabled full `gosec` lint gate.

### Fixed
- `archgate`: closed test import and sort gaps.
- `paths`: read `go.mod` files via `os.OpenRoot`.
- Tightened separator comment regex.

## [0.7.0] - 2026-12-24
### Added
- `paths`: allow the `go.ralva.dev/fx`, `go.ralva.dev/ralvarates`, `go.ralva.dev/ralvamedia`,
  and `go.ralva.dev/ralvacommerce` module trees so consumers importing `ralvarates/client` and
  upcoming platform triad clients pass `paths:check`.

## [0.4.1] - 2026-12-17
### Added
- `paths`: allow the `go.ralva.dev/ralvaledger` module tree. The ledger service publishes its
  consumer surface as the nested `client/` module, so consumers import it the same way they import
  `go.ralva.dev/finance` or `go.ralva.dev/identity`.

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

