---
title: Architecture and Flow Diagrams
status: active
date: 2027-01-02
project: repokit
---

# Diagrams

Mermaid sources (`.mmd`) and their committed `.svg` renders for `repokit`. Edit the `.mmd`
sources — never hand-edit the committed `.svg` files.

- Render committed `.svg` files alongside each source: `task docs:diagrams` (`mmdc` optional; skipped when absent).
- Inline Mermaid blocks in markdown pages stay inline (GitHub renders them natively).

| Diagram | Source | Rendered SVG | Referenced in | What it shows |
|---|---|---|---|---|
| Whole-system architecture | [`architecture.mmd`](architecture.mmd) | [`architecture.svg`](architecture.svg) | [`README.md`](../../README.md), [`AGENTS.md`](../../AGENTS.md) | `repokit` packages (`diagrams`, `paths`, `archgate`), cobra CLIs, shell style checks, direct deps (`cobra`, `lib/fileio`, stdlib), and consumer entrypoints |
| Diagrams sync, check & bake pipeline | [`diagrams-pipeline.mmd`](diagrams-pipeline.mmd) | [`diagrams-pipeline.svg`](diagrams-pipeline.svg) | [`README.md`](../../README.md), [`diagrams/`](../../diagrams) | Source-of-truth `.mmd` flow through `Sync`, `Check` sentinel errors, local `mmdc` render, and `BakeSVG` post-processing |
