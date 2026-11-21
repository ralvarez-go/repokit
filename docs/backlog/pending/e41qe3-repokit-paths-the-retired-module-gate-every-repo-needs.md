---
title: 'repokit paths: the retired-module gate every repo needs'
priority: p2
section: repokit
---
`lib/Taskfile.yml` has `paths:check`: it fails on a `go.ralva.dev/` import that is neither `go.ralva.dev/lib/...` nor one of the modules that legitimately stay out (`identity`, `finance`, `contracts`, `ralvapass/client`, `ralvasend/client`, `notifier`, `ports`, `repokit`, `stylekit`). Every consumer needs the same check and only `ralvafi` copied it.

Ship `repokit paths -root .` (library plus `cmd/paths`), with the allow-list in code and not in each repo. Report only; no rewriting.

Exit: `lib` calls the tool instead of its inline script; a reintroduced `go.ralva.dev/restkit` fails in every consumer.
