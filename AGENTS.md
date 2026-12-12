# AGENTS.md

Read this before any work. Then read [docs/SCOPE.md](docs/SCOPE.md).

Replace `PROJECT` with the product name.

## Read first

1. [docs/SCOPE.md](docs/SCOPE.md): end goal, in scope, out of scope, definition of done.
2. [docs/architecture.md](docs/architecture.md): how the parts fit.
3. [docs/decisions/](docs/decisions/README.md): decisions already made.
4. [docs/workflow/](docs/workflow/README.md): reframe, plan, build, verify, pull request, learning.
5. The agent folder in [agents/](agents/README.md): ROLE.md, TASKS.md, VERIFICATION.md.

## Rules

1. Build only what [docs/SCOPE.md](docs/SCOPE.md) lists as in scope. Anything else goes to [docs/questions/open-questions.md](docs/questions/open-questions.md).
2. Ask the owner before a major change: a new dependency, a new service, a schema change, or a change to money rules.
3. Prefer the smallest change that meets the definition of done.
4. Never log secrets. No private keys, API keys, seed phrases, or `.env` contents in logs, docs, commits, or screenshots.
5. Every change updates the docs and adds a test or a test spec.
6. Say VERIFIED only with an artifact: test output, a transaction hash, or a link. Otherwise say NOT VERIFIED.
7. Keep [docs/reference/file-tracking.md](docs/reference/file-tracking.md) current when files are added or moved.
8. One failing part must not break the whole app. Catch errors at the domain boundary.
9. Ship through `dev`. Commit on a work branch, never on `main`. Interface work uses `ui/<short-slug>`. Other work uses `feat/`, `fix/`, `docs/`, `chore/`, or `test/`. Push the branch, then merge it into `dev`. Merge `dev` into `main` only when the owner asks to release.

## Working agreement

- One task at a time, from that agent's TASKS.md.
- Before starting: restate the task, the end goal it serves, and how it will be verified.
- After finishing: run the tests, update the docs, push the work branch, merge it into `dev`.
- When blocked: [docs/workflow/README.md](docs/workflow/README.md).
