---
title: 'repokit/composeparity: the compose and config check the apps copy'
priority: p3
section: repokit
topics:
    - repokit
---
ralvapass `internal/composeparity` (229 lines of test) and ralvafi's (170) check the same thing with drifted code: every service in the compose files has the env and config the app expects, and no compose-only setting is unknown to it. ralvasend merged its copy into `internal/repocheck` beside the style gate.

Add a `composeparity` package next to the planned `archgate`: given the compose glob, the config example and the env prefix, report the differences as one failure. The apps then keep only their local exceptions.

Done when the package is published and ralvapass, ralvafi and ralvasend import it. Origin: layout and reuse review 2026-12-17.