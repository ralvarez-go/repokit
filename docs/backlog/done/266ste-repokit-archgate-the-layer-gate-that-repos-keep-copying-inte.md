---
title: '`repokit/archgate`: the layer gate that repos keep copying (`internal/archtest` in finance 483 LOC, ralvagym'
priority: p2
section: repokit
topics:
    - repokit
---

373, repuestos 301, plus identity's own). It walks `go/build` imports and enforces a rank per package with shrink-only exceptions; one package with a declarative rank table would remove the copies. Identity's version is the most evolved, read it first. Origin: reuse audit 2026-11-01

**2026-12-17: the engine is in.** `repokit/archgate` now carries `Rule{Name, From, To, Reason}`, `Config{ModulePath, Root, Rules, Exceptions, IncludeTests}`, `Check` and `Match`: it walks the module with `go/build` (no resolution), skips nested modules and build trees, matches exact paths, `/**` prefixes and per-segment globs, and treats the baseline as shrink-only (a stale exception is a finding). Tests cover forbidden edges, the baseline, prefixes, test imports and nested modules; golangci-lint is green. Next: translate each repo's rule table (identity 441, finance 569, ralvafi 651, ralvagym 463) and delete the copies.

**2026-12-17: adoption notes, read before migrating one repo.** `LayerRules` now expands a rank table into the ordered-pair rules, and `Match` treats `a/**` as the prefix plus its children.

- ralvagym (463): the rank table maps directly to `LayerRules`; core/service purity is a deny rule per framework prefix. Two tests are not the engine's job yet: package name vs directory, and unreached packages. Its archtest is also dirty in another session's checkout - do not touch it.
- identity (441): slices must be expanded into layer pairs (auth -> user, ...), the crypto gate becomes deny rules plus a baseline, and the "only tests import identitytest" rule needs a test-only scope the engine lacks.
- finance (569): context rules with framework prefixes; it also builds synthetic fixture trees to test its own rules, which stay the consumer's tests.
- ralvafi (651): not read yet.
- Engine gaps before a full adoption: test-only scope, unreached-package check, package-name check.

**2026-12-17: the three adoption gaps are closed.** `Rule.Scope` (`ScopeAny`/`ScopeProd`/`ScopeTest`) makes a production-only or test-only rule possible, with `Config.IncludeTests` deciding whether any-scope rules also read test imports. `Unreached(cfg)` reports packages nothing imports (root and main are entries) with a shrink-only exception map, and `PackageNames(cfg)` reports a declared name that differs from its directory (main and gen skipped) with the same baseline. `Edge` now carries `Test`, and `LayerRules` covers rank tables. Tests and golangci-lint are green.

**2026-12-17: `Rank` added.** `Config.Rank func(pkg string) (rank int, ok bool)` is the code form of a rank table: an import from a lower rank to a higher one is a finding, and an unranked package (an external import, a package outside the architecture) is not read. identity and ralvagym both classify packages this way (slice root vs adapter, context core vs impl), which edge globs cannot express. The engine now covers all four shapes: edge rules, rank tables, scopes and the two structural checks.

**2026-12-17: the last two shapes found while reading identity's gate.** `Match("**", p)` now matches every path, so a rule such as "no production package imports identitytest" is one line; and `Rank` reads production imports only unless `IncludeTests`, so a rank table does not flag a test that imports a higher layer (the test-only scope still does). Tests and lint are green.

**2026-12-17: adoption is blocked on a release.** No consumer can import `archgate` yet: identity already requires `go.ralva.dev/repokit v0.3.0` (indirect, and as a tool for `cmd/diagrams`), and the package is newer than that tag. Without a new repokit tag the migration would need a `replace`, which the house does not use. Publish repokit (and while there, stylekit, lib, finance and identity), then migrate identity's `internal/archtest` first.

**2026-12-17: identity's gate migrated and green under a local go.work.** `deps_test.go` (277 lines) is replaced by a ~150-line `archgate_test.go`: a `Rank` table (tokenhash and migrations 0, slice roots 1, root package 2, adapters 3, identitytest 5), generated cross-slice and adapter-to-adapter rules, driver-prefix rules on each slice root, a core-migrations rule and an outbox rule, with a three-edge baseline (`migrate->migrations`, `outboxevents->lib/outbox`, `identitytest->lib/outbox/memory`). `crypto_test.go` stays as it is. `go test ./internal/archtest` and golangci-lint are green with a temporary `go.work` that adds `../repokit`; it cannot be committed until repokit is tagged and pushed, because identity requires v0.3.0. The temporary go.work and the migration are uncommitted.

**2026-12-17: released and the first consumer migrated.** `v0.5.0` is tagged and pushed (the full `task check` gate is green, after dropping seven stale `nolint:paralleltest` directives in `diagrams`). identity now requires `go.ralva.dev/repokit v0.5.0` and its `internal/archtest` runs archgate: 146 lines against the 277 deleted, the crypto gate kept (`fab563b`). Next: finance, ralvafi and ralvagym.

**2026-12-17: finance migrated, layout half.** finance `dd6abc8` replaces `layout_test.go`'s two rank walks with an archgate rank table (pkg 0, vocabulary and contexts 2, implementation packages 3) and one pkg-sibling rule; `contexts_test.go` keeps the AST port rule and the inward checks, and now skips nested modules so `finance/protoconv` is not read as a context. The remaining finance piece is the framework deny that applies only to inward packages - a rank-scoped external rule archgate does not express yet. Next: ralvafi and ralvagym.

**2026-12-17: ralvafi migrated, transport half (`0bb51be`).** The three go/build walks (inbound-to-inbound, inbound-to-client, MCP-to-wire-client and wire-client-to-transport-SDK) are one archgate rule table using `*/mcp/**`-style patterns, with no baseline. `inward_test.go` (rank engine) and `ports_test.go` (AST symbol rule) stay. Remaining copy: ralvagym, whose archtest is dirty in another checkout.

**2026-12-17: the last two engine gaps are closed.** `Rule.Ranks` scopes a rule to importing packages of given ranks, so finance's framework deny applies to the inward packages only while an adapter of the same context may still use the framework. `CheckSymbols(cfg, []SymbolRule)` parses interface and function type declarations and reports a selector whose import the rule forbids - the AST port rule ralvafi and finance keep. 13 tests, golangci-lint green.

**2026-12-17: v0.6.0 released; the port rules are migrated.** repokit v0.6.0 is tagged and pushed with `Rule.Ranks` and `CheckSymbols`. ralvafi `3d16e18` turns `ports_test.go` (134 lines) into a 44-line rule; finance `cfab5d6` replaces `portViolations` plus `importNames` with one rule (net -47 lines). Both now require repokit v0.6.0, and both archtest packages are green. Remaining: the inward rank engines - ralvafi `inward_test.go` (351 lines) and finance's `inwardViolations`.

**2026-12-17: finance and ralvafi fully migrated; only ralvagym remains.** ralvafi `dae68aa` turns `inward_test.go` into a rank table plus rules (cross-context denied by default, framework scoped to inward packages, the driving-layer Postgres rule explicit; no baseline needed), after `0bb51be` (transports) and `3d16e18` (ports). finance `088ff7a` does the same for its inward walk, after `dd6abc8` (layout) and `cfab5d6` (ports); the allowed-context map filters the findings and the fixture messages are unchanged. ralvagym's copy waits for its checkout.

**2027-01-02 done:** Closed remaining `archgate` gaps (`XTestImports`, self-import skip in `Unreached`, deterministic `Test` tie-break, nested `go.mod` skip) with 3 new tests. `fmt:check`, `align:check`, `golangci-lint`, `go test -race`, `task scan`, and `task check:style` pass.
