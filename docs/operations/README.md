# Operations log

Evidence for VERIFIED claims: test runs, transaction hashes, links.

| Date | What | Result | Evidence |
|---|---|---|---|
| 2026-12-12 | `./scripts/check.sh` (gofmt, vet, tests: abi, codegen, clearsign, rpc, runtime, examples) | VERIFIED offline | test output in commit message of `feat/sdk-v0` |
| 2026-12-12 | Generator on the real foo20 source; generated client compiles and its call decodes to "Send 1,000 FOO to …" | VERIFIED offline | `examples/foo20client/example_test.go` |
| — | `scribe abi --rpc` against the live testnet | NOT VERIFIED | testnet RPC unreachable from the build environment |
| — | `adapters/gnoclient` build and one real transaction | NOT VERIFIED | needs Go 1.25.9 + module download |
| — | `tavernbank` `gno test` + deploy | NOT VERIFIED | needs gno toolchain |
