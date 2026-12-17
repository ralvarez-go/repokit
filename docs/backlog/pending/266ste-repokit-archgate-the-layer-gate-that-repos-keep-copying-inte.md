---
title: '`repokit/archgate`: the layer gate that repos keep copying (`internal/archtest` in finance 483 LOC, ralvagym'
priority: p2
section: repokit
topics:
    - repokit
---

373, repuestos 301, plus identity's own). It walks `go/build` imports and enforces a rank per package with shrink-only exceptions; one package with a declarative rank table would remove the copies. Identity's version is the most evolved, read it first. Origin: reuse audit 2026-11-01

**2026-12-17: the engine is in.** `repokit/archgate` now carries `Rule{Name, From, To, Reason}`, `Config{ModulePath, Root, Rules, Exceptions, IncludeTests}`, `Check` and `Match`: it walks the module with `go/build` (no resolution), skips nested modules and build trees, matches exact paths, `/**` prefixes and per-segment globs, and treats the baseline as shrink-only (a stale exception is a finding). Tests cover forbidden edges, the baseline, prefixes, test imports and nested modules; golangci-lint is green. Next: translate each repo's rule table (identity 441, finance 569, ralvafi 651, ralvagym 463, busbar 914) and delete the copies.
