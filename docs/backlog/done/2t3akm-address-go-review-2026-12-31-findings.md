---
title: Address Go review 2026-12-31 findings
priority: p2
section: repokit
topics:
    - go-review-2026-12-31
---
## Context
Portfolio Go review 2026-12-31: 2262 non-generated Go LOC across 1 module(s). Use go.ralva.dev/* personal libraries. Keep go-architect conventions; keep this task scoped.

## Findings
- [ ] Add `String()` to `Scope`; replace 4 `sort.Slice` calls with `slices.SortFunc`.
- [ ] Add `String()` to exported iota enum type(s): `Scope`.
- [ ] Replace `sort.Slice*` (4 calls) with `slices.SortFunc`/`SortStableFunc`.
- [ ] Replace 2 old 3-clause index loop(s) with Go 1.22+ `for i := range n` where semantics fit.
