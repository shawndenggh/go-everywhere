# Repository Learning Guide

## Start every session

- Read `README.md`, `LEARNING.md`, and `git log -5 --oneline` before changing code.
- Shawn decides the next learning stage. Do not add or act on next-stage suggestions unless he explicitly asks for options.
- Communicate with Shawn in Chinese unless he explicitly requests another language.

## Keep the learning incremental

- Keep each Pull Request focused on one coherent, understandable learning theme.
- Explain new Go and Gin concepts with the concrete request path in this repository.
- Do not introduce configuration frameworks, database access, authentication, containers, or extra directory layers before the learning plan reaches them.
- Prefer standard-library tools around Gin and avoid dependencies that are not needed by the current stage.

## Finish a stage

- Add or update focused tests and run the same checks as `.github/workflows/ci.yml`.
- Update `README.md` when commands or public endpoints change.
- Treat one Pull Request as one learning stage; small commits inside that Pull Request are allowed.
- Keep `LEARNING.md` concise: record only the final implementation and verification result.
- Do not add next-stage suggestions to `LEARNING.md`.
- Do not add command diaries, step-by-step troubleshooting, or per-commit progress to `LEARNING.md`.
- Do not describe GitHub CI as passed until the remote Actions check has reached a successful terminal state.
