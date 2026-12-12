# Hackathon plan

Deadline: **18 Dec 2026, 01:00 UTC = Friday 18 Dec, 02:00 Lagos time**. Treat Thursday 17 Dec, evening, as the real deadline.

The TypeScript generator was added on 12 Dec. To make room, the `scribe session` builder moved to v0.2.

| Day (Lagos) | Goal | Done when |
|---|---|---|
| Sat 12 Dec | Scaffold, Go SDK core, docs | `go test ./...` passes (VERIFIED, see `docs/operations/README.md`) |
| Sat 12 – Sun 13 | Install gno toolchain (v1.8.1), create a testnet key, get faucet GNOT, deploy `tavernbank` under your own namespace | Realm visible on gnoweb; tx hash logged |
| Sun 13 | Point Scribe at the live chain: `scribe abi --rpc ...` on foo20 and tavernbank. Fix any shape differences from the fixtures | Live qfuncs JSON in `test/fixtures/live/`, tests pass on it |
| Mon 14 (morning) | `adapters/gnoclient`: `go mod tidy && go build`, one real Order via `CallSafely` | tx hash logged |
| Mon 14 (afternoon) | **TS generator**: `lib/codegen/ts.go` + `scribe gen --lang ts`; `ts/runtime` package (encoders, `Call.msg()`, `Query`) with `node --test` | test spec rows 1, 3, 5, 6 pass |
| Tue 15 (morning) | Generate `examples/ts/` for foo20 + tavernbank; `tsc --strict` in `scripts/check.sh`; cross-language test (TS message → Go decoder) | rows 2 and 4 pass |
| Tue 15 (afternoon) | **Web demo** `app/web-demo/`: connect Adena, Order an ale via the generated TS client, show the preview before `DoContract`. Curate `registry/tavernbank.json` | row 7: tx hash from the browser logged |
| Wed 16 | Stretch: `ts/clearsign` (browser preview from the same registry). Otherwise the demo page shows the preview from `scribe decode --json` run ahead of time. Record demo video | video file |
| Thu 17 | DoraHacks BUIDL page: repo, video, realm, demo page. **Submit.** | submission link |
| Fri 18, 02:00 | Deadline | |

## Cut order if time runs short

1. `ts/clearsign` (stretch): drop first.
2. Web demo page: replace with a Node script that prints the Adena-ready message.
3. Keep: Go generator, decoder, TS generator + runtime, one live transaction. Those are the submission.

## Demo script (3 minutes)

1. Problem (20s): signing a Gno transaction today shows raw JSON; calling a realm means hand-written string args, in Go and in TypeScript.
2. `scribe gen` for Go and `scribe gen --lang ts` from the same realm (30s).
3. Web demo: click "Order an ale" → preview "Order: ale, 450 pennies" → Adena signs (40s).
4. Danger cases in the decoder: unlimited approve, `*` session, MsgRun → exit 3 (40s).
5. Scoped session preview: the account-abstraction story (30s).
6. Roadmap: session builder, on-chain descriptor registry, simulation (20s).
