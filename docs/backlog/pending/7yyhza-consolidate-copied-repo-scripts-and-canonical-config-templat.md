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
