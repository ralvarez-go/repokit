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
