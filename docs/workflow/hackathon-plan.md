# Hackathon plan

Deadline: **18 Dec 2026, 01:00 UTC = Friday 18 Dec, 02:00 Lagos time**. Treat Thursday 17 Dec, evening, as the real deadline.

| Day (Lagos) | Goal | Done when |
|---|---|---|
| Sat 12 Dec | Scaffold, SDK core, docs | `go test ./...` passes (VERIFIED, see `test/README.md`) |
| Sat 12 – Sun 13 | Install gno toolchain (v1.8.1), create a testnet key, get faucet GNOT, deploy `tavernbank` under your own namespace | Realm visible on gnoweb; tx hash in `docs/operations/README.md` |
| Sun 13 | Point Scribe at the live chain: `scribe abi --rpc ... --pkg ...` on foo20 and tavernbank. Fix any shape differences from the fixtures | Live qfuncs JSON saved to `test/fixtures/live/` and tests pass on it |
| Mon 14 | `cd adapters/gnoclient && go mod tidy && go build ./...`. Send one real Order via `CallSafely` | tx hash recorded |
| Tue 15 | Curate `registry/tavernbank.json` (set `verified: true`). Optional: `scribe session` builder | decode output for tavernbank shows intents |
| Wed 16 | Record demo video (3 min): gen → call → preview → sign; risky previews (unlimited approve, `*` session, MsgRun) | video file |
| Thu 17 | Write the DoraHacks BUIDL page, link repo + video + realm. **Submit.** | submission link |
| Fri 18, 02:00 | Deadline | |

## Demo script (3 minutes)

1. Problem (20s): signing a Gno transaction today shows raw JSON; calling a realm from Go means hand-written string args.
2. `scribe gen --src ...` → show the typed client (30s).
3. Build a call in Go, run `scribe decode` → "Send 1,000 FOO to …" (40s).
4. Danger cases: unlimited approve, `*` session, MsgRun → exit 3 (40s).
5. Scoped session preview: the account-abstraction story (30s).
6. Roadmap: on-chain descriptor registry, session builder, simulation (20s).
