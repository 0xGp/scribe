# Workflow

Every task follows this path.

**reframe → plan → build → verify → pull request into `dev` → continual learning**

1. **Reframe.** Name the problem and check it against [SCOPE](../SCOPE.md).
2. **Plan.** Write the definition of done and the test before the code.
3. **Build.** Smallest change. Update the docs in the same change.
4. **Verify.** Run the test. VERIFIED needs evidence. Otherwise NOT VERIFIED.
5. **Pull request.** Open it into `dev` from a work branch.
6. **Learn.** If a rule was missing, add it to [AGENTS.md](../../AGENTS.md).

```mermaid
flowchart LR
  R[1 Reframe] --> P[2 Plan]
  P --> B[3 Build]
  B --> V[4 Verify]
  V -->|NOT VERIFIED| B
  V -->|VERIFIED| PR[5 Pull request]
  PR --> L[6 Learn]
```
