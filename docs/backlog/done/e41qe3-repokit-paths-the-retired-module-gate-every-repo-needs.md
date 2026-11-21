---
title: 'repokit paths: the retired-module gate every repo needs'
priority: p2
section: repokit
---
`lib/Taskfile.yml` has `paths:check`: it fails on a `go.ralva.dev/` import that is neither `go.ralva.dev/lib/...` nor one of the modules that legitimately stay out (`identity`, `finance`, `contracts`, `ralvapass/client`, `ralvasend/client`, `notifier`, `ports`, `repokit`, `stylekit`). Every consumer needs the same check and only `ralvafi` copied it.

Ship `repokit paths -root .` (library plus `cmd/paths`), with the allow-list in code and not in each repo. Report only; no rewriting.

Exit: `lib` calls the tool instead of its inline script; a reintroduced `go.ralva.dev/restkit` fails in every consumer.

### Closed 2026-11-21
`paths` v0.4.0 is published: `Check` scans Go imports and `go.mod` requires, always allows the
repository's own modules, and skips `testdata`/`vendor`/build output; `cmd/paths` exposes
`go tool paths [-root] [-allow]`. `lib` calls it instead of its inline grep (b301e77), and the ten
consumers carry `task paths:check` and pass (ralvafi 5f3348c4, ralvagym cdaa56c, ralvapass 6d33f79,
ralvasend a9a2367, autobacklog 8f1c4bc, autoreports dda9f30, ralvadocket 55490ed, ralvaskills
c07dbba, repuestos-edge-insiders 606435d, uns-platform d6e405a). The CI composition is
`lib#jj11dg`.
