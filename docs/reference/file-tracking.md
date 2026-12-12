# File tracking

Update this table when a file is added or moved.

| File | What it is |
|---|---|
| [AGENTS.md](../../AGENTS.md) | Entry point for agents |
| [README.md](../../README.md) | Project overview, install, use |
| [go.mod](../../go.mod) | Core module, standard library only |
| [docs/SCOPE.md](../SCOPE.md) | Scope lock |
| [docs/architecture.md](../architecture.md) | Parts, data flow, Gno facts |
| [docs/diagrams/architecture.md](../diagrams/architecture.md) | Architecture diagram |
| [docs/research/eip-mapping.md](../research/eip-mapping.md) | Ethereum standards → Gno → Scribe |
| [docs/ROADMAP.md](../ROADMAP.md) | Versions after the hackathon |
| [docs/workflow/hackathon-plan.md](../workflow/hackathon-plan.md) | Day-by-day plan and demo script |
| [docs/features/typed-clients.md](../features/typed-clients.md) | Feature: generator |
| [docs/features/clear-signing.md](../features/clear-signing.md) | Feature: decoder |
| [docs/features/session-kit.md](../features/session-kit.md) | Feature: dApp session kit |
| [docs/features/multicall.md](../features/multicall.md) | Feature: multicall |
| [docs/decisions/004-typescript-output.md](../decisions/004-typescript-output.md) | ADR 004 (rejected) |
| [docs/decisions/005-session-kit.md](../decisions/005-session-kit.md) | ADR 005 (proposed) |
| `test/features/session-kit.md` | Test spec: session kit |
| [docs/operations/README.md](../operations/README.md) | Operations log: VERIFIED / NOT VERIFIED evidence |
| [docs/operations/test-report.md](../operations/test-report.md) | Test report, offline and live |
| [docs/operations/bugs.md](../operations/bugs.md) | Bug log |
| [docs/operations/live-output.md](../operations/live-output.md) | Real output from the Onyx testnet |
| [docs/operations/transactions.md](../operations/transactions.md) | Live transaction log |
| `test/fixtures/qfuncs_wugnot_onyx.json` | Real `vm/qfuncs` answer from Onyx (realm type as sealed interface) |
| `lib/session/key.go`, `bech32.go`, `grant.go`, `sign.go`, `account.go` | Session kit (Go) |
| `lib/session/fee.go` | Network fee from gas price (chain minimum + margin) |
| `ts/session-kit/src/fee.ts` | Same fee rule for the TS kit (`feeFor`) |
| `ts/session-kit/src/clearsign.ts` | Clear-signing decoder in TypeScript (port of `lib/clearsign`): `decode`, `previewText`, `maxLevel`, `registryOf`, coin formatting |
| `ts/session-kit/test/clearsign.test.mjs` | Replays `clearsign_vector.json`: TS output must equal Go's |
| `scripts/clearsignvector/main.go` | Writes `test/fixtures/clearsign_vector.json` from the Go decoder (fixtures + edge cases) |
| `test/fixtures/clearsign_vector.json` | Go previews, texts and levels the TS decoder must reproduce |
| `ts/session-kit/src/read.ts` | Browser/Node `read` (batched qeval) and `inspect` (qfuncs), plain fetch, network names |
| `ts/session-kit/test/read.test.mjs` | read/inspect tests against a fake node (live wugnot qfuncs answer) |
| `lib/rpc/batch.go` | Multicall, session account and gas price queries |
| `lib/rpc/retry_test.go` | Retry, gateway-error and short-error tests |
| `app/scribe/main_test.go` | CLI tests: flag parsing, targets, networks, scribe.json, gen --check, inspect, built-in registry |
| `docs/guides/local-chain.md` | How to run the whole flow on a local gno v1.8.1 chain |
| `app/scribe/dx.go` | CLI: network names (`--net`), positional realm targets, `scribe.json`, `init`, `gen` for all realms and `--check`, `inspect` text |
| `app/scribe/session.go` | CLI: session grant/sign/revoke, read/multicall |
| `adapters/gnoclient/session.go` | Session tx building (compiles; live tx NOT VERIFIED) |
| `ts/session-kit/` | Session kit (TS): `src/*.ts`; `src/chain.ts` = `SessionClient` (entry `scribe-session-kit/chain`); tests `test/vector.test.mjs`, `test/chain.test.mjs` |
| `docs/guides/*.md` | Developer guides: getting started, typed clients, clear signing, session keys, multicall, CLI |
| `lib/*/example_test.go` | Runnable Go usage examples (shown on pkg.go.dev) |
| `scripts/sessionvector/main.go` | Writes `test/fixtures/session_vector.json` |
| `test/fixtures/session_vector.json` | Go→TS cross-language vector |
| [docs/decisions/001-stdlib-only-core.md](../decisions/001-stdlib-only-core.md) | ADR 001 |
| [docs/decisions/002-calls-vs-queries.md](../decisions/002-calls-vs-queries.md) | ADR 002 |
| [docs/decisions/003-descriptor-format.md](../decisions/003-descriptor-format.md) | ADR 003 |
| [docs/operations/README.md](../operations/README.md) | Verification log: test runs, tx hashes |
| `app/scribe/main.go` | CLI |
| `lib/abi/abi.go`, `source.go`, `types.go` | Realm interface model, source parser, type mapping |
| `lib/rpc/rpc.go` | Node client |
| `lib/codegen/codegen.go` | Client generator |
| `lib/runtime/runtime.go` | Runtime for generated clients |
| `lib/clearsign/decode.go`, `descriptor.go`, `coins.go`, `render.go` | Clear signing |
| `adapters/gnoclient/adapter.go`, `go.mod`, `go.sum` | Bridge to gnoclient (compiles against gno v1.8.1) |
| `examples/foo20client/client.go`, `example_test.go` | Generated foo20 client and end-to-end test |
| `examples/tavernbankclient/client.go` | Generated tavernbank client |
| `blockchain/realms/tavernbank/tavernbank.gno`, `gnomod.toml` | Demo realm |
| `registry/foo20.json` | Curated descriptor (verified) |
| `registry/tavernbank.json` | Generated descriptor (not yet reviewed) |
| `registry/embed.go` | Embeds `registry/*.json` in the scribe binary, so `decode` needs no `--registry` |
| `lib/clearsign/registry_test.go` | Built-in registry and merge tests |
| `test/fixtures/foo20/` | Real foo20 source copied from gnolang/gno |
| `test/fixtures/*.json` | Sample transactions and qfuncs JSON |
| `test/features/*.md` | Test specs |
| `scripts/check.sh` | gofmt, vet, tests |
| `scripts/build-demo.sh` | Builds the web demo into `_site/` |
| `app/site/index.html`, `site.css`, `site.js` | Landing page (GitHub Pages root); the terminal transcripts in `site.js` are recorded real output |
| `DESIGN.md` | Colours, type, spacing and components of the landing page |
| `app/web-demo/index.html`, `app.js` | Session-keys demo page (GitHub Pages `/demo/`) |
| `.github/workflows/ci.yml` | Tests on push; deploys the demo to Pages from `dev` |
