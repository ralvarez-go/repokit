---
title: Add the diagram pipeline and promote key architecture diagrams
priority: p3
section: diagrams
topics:
    - diagrams
---
Audit 2026-12-27 (`~/Dev/active` diagram coverage): this repo has 1 inline Mermaid block in the docs. There is no dedicated diagram tree — the whole-system view is
missing even where individual pieces are drawn inline.

Work:
- promote the key architecture diagrams in `docs/diagrams/`: 1-3 key architecture diagrams (context/component view) promoted from the existing docs; `.d2` for complex layouts, `.mmd`
  otherwise; commit each `.svg` and add `docs/diagrams/README.md`;
- keep inline Mermaid in doc pages inline (GitHub renders it natively) — this item is
  the missing whole-system view, not a move-everything job.
- add the `docs:diagrams` task (render `docs/diagrams/` sources to committed SVGs);
- add the `## Diagrams` rule to `docs/README.md` when the docs tree exists;
Done means: promote the key architecture diagrams exists in `docs/diagrams/` with committed renders, and the
README lists every diagram.

**2027-01-02 done:** Added `docs/diagrams/{architecture,diagrams-pipeline}.{mmd,svg}` and updated `docs/diagrams/README.md`. `task docs:diagrams` exits 0 and `docs_lint.py` reports 22 docs, 0 errors, 0 warnings.
