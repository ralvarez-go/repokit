---
title: Add tests where the suite is too thin to trust
priority: p3
section: repokit
topics:
    - coverage
    - test
---
Baseline audit found 3 test files for 5 sources. Cover the logic that changes most (by git log) first; do not add tests for generated or trivial code. Acceptance: the changed-most files have a logic test.

Moved from ralvaskills#q8vbf8.

**2027-01-02 progress:** Added tests for `cmd/diagrams` (`cmd/diagrams/main_test.go`), `cmd/paths` (`cmd/paths/main_test.go`), and `archgate` `Edge.String`, `CheckSymbols` (`FuncType`, `skipDir`, invalid glob, missing config) (`archgate/archgate_test.go`). `task check` passes (fmt, align, lint, `-race` tests, trivy fs/secrets).
