---
title: Consolidate copied repo scripts and canonical config templates into repokit
priority: p2
section: repokit
topics:
    - reuse
    - scripts
    - templates
---
Cross-repo audit 2027-01-01 across 41 personal code repos found heavy copy/drift in shared tooling:

- `scripts/bake-diagram-bg.py`: 28 copies (26 identical, 2 drifted in `ralvaskills`, `ralvacommerce`) — `repokit/cmd/diagrams` already exists
- `scripts/check-no-oneline-functions.sh` & `check-no-separator-comments.sh`: duplicated & drifted across `identity`, `repokit`, `uns-platform`
- `scripts/check-no-anonymous-interfaces.sh`: copied in `identity` and `repokit`
- `scripts/docs_lint.py`: 3 copies, 3 distinct variants (`ralvabacklog`, `ralvadocket`, `uns-platform`)
- `.golangci.yml`: 24 distinct variants across 24 Go repos
- `.editorconfig`: 14 distinct variants across 35 repos
- `renovate.json`: 13 distinct variants across 25 repos

Done when each copied script has one canonical home (`repokit` or `stylekit`) and config drift is checked against canonical templates.

## Audit Findings (2027-01-01)
- **`scripts/bake-diagram-bg.py`:** the 2 "drifted" copies (`ralvaskills`, `ralvacommerce`, byte-identical) are actually the **newer fixed version** with `xml:space="preserve"` (fixes Mermaid `<tspan>` collapsing in `librsvg`, e.g. `"Buyorder"`). The other **26 copies are outdated** and should be updated from `ralvaskills/scripts/bake-diagram-bg.py` (or folded into `repokit/cmd/diagrams`).
- **`check-no-oneline-functions.sh` & `check-no-separator-comments.sh`:** `repokit` vs `uns-platform` differ only in 3-4 header comment lines; functionally identical.
- **`scripts/docs_lint.py`:** canonical 472L version lives in `ralvaskills/skills/workflows/docs-architect/scripts/docs_lint.py`; the 3 repo copies (`ralvabacklog` 332L, `ralvadocket` 337L, `uns-platform` 334L) are stale snapshots (~140L behind).

## Progress (2027-01-01)
- **Shipped (`5365091`):** Added stdlib `diagrams.BakeSVG` (`diagrams/bake.go`) + tests and moved `cmd/diagrams` onto `github.com/spf13/cobra@v1.10.2` (`sync`, `check`, `bake <file.svg>...`).
- **Shipped (`291fe5c`):** Wired `go.ralva.dev/lib/fileio@v0.2.0` for atomic writes in `diagrams/{diagrams,bake}.go` and moved `cmd/paths` onto Cobra.
- **Synced locally (uncommitted):** Updated all 26 outdated personal `scripts/bake-diagram-bg.py` copies to the `xml:space="preserve"` version (`43` `ralvarez-studio` + `3` `repuestos-edge` copies still untouched).
- **Remaining:** Tag `repokit` release and switch consumers from `scripts/bake-diagram-bg.py` to `go tool diagrams bake`; resolve `docs_lint.py` (3 stale copies; `ralvadocket` has 6 pre-existing doc errors); decide whether to merge `stylekit` into `repokit/style` and retire the bash style scripts; consolidate canonical `.golangci.yml` / `.editorconfig` / `renovate.json` templates.

## Progress (2027-01-02)
- Tagged `repokit` **`v0.8.0`** (includes `diagrams.BakeSVG`, `lib/fileio@v0.2.0` atomic writes, Cobra in `cmd/diagrams` & `cmd/paths`, `archgate` fixes, unit tests, diagrams).
- Committed the synced `scripts/bake-diagram-bg.py` in all 12 otherwise-clean personal repos (`antigravity`, `rtk`, `ralvabacklog`, `ralvarates`, `cdg`, `m2p`, `ports`, `ralvarez.dev`, `skills`, `zed`, `uns-thesis`, `go-vanity`); 14 repos remain uncommitted due to unrelated WIP.
- Refreshed `scripts/docs_lint.py` in `ralvabacklog` (clean) and `uns-platform` (4 pre-existing frontmatter errors); left `ralvadocket` on its copy pending cleanup of 17 lint errors.
