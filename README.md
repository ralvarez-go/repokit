# repokit

Developer tooling shared by the `ralvarezdev` Go repositories. It is not part of the product: a
consumer pins it as a tool and runs it from a task.

Today it ships two packages:

- **`diagrams`** — keeps Mermaid sources and the markdown blocks that show them in sync, so a
  diagram lives once and the README and the guides cannot drift from it.
- **`paths`** — fails a repository that imports a retired or unknown `go.ralva.dev/` module path
  (see [paths](#paths)).

## diagrams

A source lives in `docs/diagrams/<name>.mmd`. A markdown file shows it between two comments; the
opening one names the source path, so a reader knows where the diagram lives:

````markdown
<!-- diagram: docs/diagrams/<name>.mmd -->
```mermaid
...
```
<!-- /diagram -->
````

`Sync` writes the source into every block and reports the files it wrote. `Check` reports the blocks
that differ and the sources no block references, without writing. A marker inside a fenced code
block (like the example above) is an example, not a block, and is left alone.

### As a tool

```bash
go get -tool go.ralva.dev/repokit/cmd/diagrams@latest
go tool diagrams                     # write (alias: sync)
go tool diagrams check               # fail on a stale block or an orphan source
go tool diagrams bake a.svg b.svg    # bake white background + xml:space="preserve"
```

Persistent flags: `--sources` (default `docs/diagrams`), `--roots` (default `README.md,docs`). The roots and the sources directory must exist: a repository without `docs/` passes `--roots README.md`, and one without diagrams should not add the task.

A consumer's `Taskfile.yml`:

```yaml
  diagrams:
    desc: Write the diagram sources into the markdown blocks that reference them
    cmds: [go tool diagrams]

  diagrams:check:
    desc: Fail when a block is out of date or a source is not referenced
    cmds: [go tool diagrams -check]
```

Add `diagrams:check` to the consumer's `task check`, so a diagram cannot drift. Rendering the
sources is a separate, local concern: a consumer can run `mermaid-cli` over `docs/diagrams/*.mmd`
without this module depending on Node.

### As a library

```go
result, err := diagrams.Sync(diagrams.Config{}) // README.md and docs, docs/diagrams
result, err = diagrams.Check(diagrams.Config{
    Sources: "docs/figures",
    Roots:   []string{"README.md"},
})
switch {
case errors.Is(err, diagrams.ErrStale):
case errors.Is(err, diagrams.ErrOrphan):
case errors.Is(err, diagrams.ErrMalformedBlock):
case errors.Is(err, diagrams.ErrMissingSource):
}
```

`ErrStale` and `ErrOrphan` can arrive joined: a document can have both a stale block and a source
nobody references.

## paths
Fails a repository that imports a retired or unknown `go.ralva.dev/` module path. A retired path
resolves from the module cache, so the build succeeds while two copies of the same code link at once
and `errors.As` stops matching across the boundary.

```go
result, err := paths.Check(paths.Config{Root: "."})
switch {
case errors.Is(err, paths.ErrViolations):
	for _, v := range result.Violations {
		fmt.Println(v) // path:line: import
	}
case err != nil:
	return err
}
```

`DefaultAllowed` is the set that stays outside the `lib` workspace: `lib`, `identity`, `finance`,
`contracts`, `notifier`, `ralvapass`, `ralvasend`, `ralvadocket`, `ports`, `repokit` and `stylekit`.
A path matches an entry exactly or with a `/` continuation, so `go.ralva.dev/lib` allows
`go.ralva.dev/lib/errkind` but `go.ralva.dev/library` does not. `testdata`, `vendor`, `dist`,
`node_modules`, `.git` and `.codegraph` are skipped; a fixture may hold a retired path on purpose.

### As a tool
```bash
go get -tool go.ralva.dev/repokit/cmd/paths@latest
go tool paths -root .
go tool paths -allow go.ralva.dev/experimental
```
Exit 1 and the violations on stderr; nothing on success.

## Development

- `task test`, `task lint`, `task check`.
- `task check` is the gate: fmt, align, lint, test and the Trivy scans.

## License

MIT — see [LICENSE](LICENSE).
