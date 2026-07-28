# Repository Learning Guide

## Start every session

- Read `README.md`, `LEARNING.md`, and `git log -5 --oneline` before changing code.
- Use the “下一阶段建议” in `LEARNING.md` as the default goal for the session.
- Communicate with Shawn in Chinese unless he explicitly requests another language.

## Keep the learning incremental

- Implement one small, understandable capability per learning stage.
- Explain new Go and Gin concepts with the concrete request path in this repository.
- Do not introduce configuration frameworks, database access, authentication, containers, or extra directory layers before the learning plan reaches them.
- Prefer standard-library tools around Gin and avoid dependencies that are not needed by the current stage.

## Finish a stage

- Add or update focused tests and run the same checks as `.github/workflows/ci.yml`.
- Update `README.md` when commands or public endpoints change.
- Append the goal, concepts, commands, problems, test results, and next step to `LEARNING.md`.
- Keep each completed stage in its own Git commit so the project history remains a readable learning timeline.
- Do not describe GitHub CI as passed until the remote Actions check has reached a successful terminal state.
