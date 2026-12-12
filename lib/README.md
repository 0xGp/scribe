# lib/

Domain logic, one folder per domain. Each package returns errors instead of panicking, so one failure does not take down a caller. Standard library only (ADR 001). No secrets in logs.

| Package | Job |
|---|---|
| `abi` | Realm interface from source or `vm/qfuncs` |
| `rpc` | Node queries |
| `codegen` | Typed client generator |
| `runtime` | What generated clients import |
| `clearsign` | Plain-language transaction previews |
