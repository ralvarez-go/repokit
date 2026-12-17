---
title: Create the NotebookLM source corpus and video overview
priority: p3
section: repokit
topics:
    - docs
    - video
    - notebooklm
---
Build a grounded source corpus for Gemini Notebook (NotebookLM) with `notebook-source-writer`, then generate the video overview.

Planned corpus under `docs/learning/repokit/`:
- `00-overview.md`: shared developer tooling and the ideas worth a video.
- `01-repokit-tasks.md`: how consumers pin it as a tool and run it from a task.
- `PROMPTS.md`: upload order, video/audio prompts, study questions and verification checks.

Video ideas:
- "Developer tooling shared across Go repos: repokit"

Acceptance: `scripts/check_corpus.py docs/learning/repokit --repo .` passes, `PROMPTS.md` has video and audio prompts, and the generated video overview is reviewed for citations, grounded numbers and code references.