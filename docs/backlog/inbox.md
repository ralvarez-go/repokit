# inbox

Loose ideas and pending work. Triage weekly: drop it, move it to `repokit.md`, or grow it in
`docs/ideas/`.

- [ ] `repokit/archgate`: the layer gate that repos keep copying (`internal/archtest` in finance
  483 LOC, ralvagym 373, repuestos 301, plus identity's own). It walks `go/build` imports and
  enforces a rank per package with shrink-only exceptions; one package with a declarative rank table
  would remove the copies. Identity's version is the most evolved, read it first. Origin: reuse
  audit 2026-11-01  #repokit  P2
- [ ] `repokit/adoption`: the script behind the 2026-11-01 reuse audit (module matrix from every
  `go.mod`, Jaccard per directory, stale-host report) as a command, so the drift is measured in CI
  instead of by hand twice a year  #repokit  P3

