# Changelog

All notable changes to this module are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the module adheres
to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- `diagrams`: keeps Mermaid sources in `docs/diagrams/*.mmd` and the markdown blocks that show them
  in sync. `Sync` writes every block from its source, `Check` reports stale blocks and sources no
  block references without writing, and both ignore a marker inside a fenced code block. The
  `cmd/diagrams` tool exposes them as `go tool diagrams [-check] [-sources] [-roots]`.
