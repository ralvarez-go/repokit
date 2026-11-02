---
title: '`repokit/archgate`: the layer gate that repos keep copying (`internal/archtest` in finance 483 LOC, ralvagym 373, repuestos 301, plus identity''s own). It walks `go/build` imports and enforces a rank per package with shrink-only exceptions; one package with a declarative rank table would remove the copies. Identity''s version is the most evolved, read it first. Origin: reuse audit 2026-11-01'
priority: p2
section: repokit
topics:
    - repokit
---
