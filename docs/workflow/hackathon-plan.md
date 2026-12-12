# Hackathon plan

Deadline: **18 Dec 2026, 01:00 UTC = Friday 18 Dec, 02:00 Lagos time**. Treat Thursday 17 Dec, evening, as the real deadline.

Changes on 12 Dec: the TypeScript client generator was dropped (gno-js-client 2.0.2 already ships one; see ADR 004). The **dApp session kit** (ERC-7715 idea) and **multicall** took its place.

| Day (Lagos) | Goal | Done when |
|---|---|---|
| Sat 12 Dec | Go SDK core, docs. Session kit core in Go + TS (keys, grant, guard, sign bytes) with a cross-language vector. Multicall | `./scripts/check.sh` passes (VERIFIED) |
| Sat 12 – Sun 13 | Install gno toolchain (v1.8.1), testnet key, faucet GNOT, deploy `tavernbank` under your namespace | realm on gnoweb; tx hash logged |
| Sun 13 | Live checks: `scribe abi --rpc`; `scribe multicall`; **compare `SignBytes` with gnokey's for the same doc** (session spec row 4); capture a real session-account answer for `ParseAccount` | fixtures in `test/fixtures/live/`, tests pass on them |
| Mon 14 (morning) | `adapters/gnoclient`: `go mod tidy && go build`; one normal `CallSafely` tx; then **one session-signed Order** via `SessionTx` (session spec rows 8–10) | tx hashes logged |
| Mon 14 (afternoon) | TS kit: `fetchSessionAccount` + `broadcastSessionTx` with `@gnolang/tm2-js-client`; check whether Adena signs `MsgCreateSession` | session tx from Node logged |
| Tue 15 | **Web demo** `app/web-demo/`: connect Adena → preview the grant → user signs once → "Order an ale" ×5 with no popups → revoke. Curate `registry/tavernbank.json` | browser tx hashes logged |
| Wed 16 | Polish, README, record demo video | video file |
| Thu 17 | DoraHacks BUIDL page: repo, video, realm, demo page. **Submit.** | submission link |
| Fri 18, 02:00 | Deadline | |

## If Adena won't sign MsgCreateSession

The user signs the grant with gnokey (`scribe session grant` → `gnokey sign` → broadcast); the web page then loads the session key and does everything else without popups. Say this plainly in the video.

## Cut order if time runs short

1. Web demo: replace with a Node script showing 5 popup-free orders.
2. TS broadcast: show the Go path (`SessionTx`) instead.
3. Keep: Go generator, decoder, session kit core (Go + TS, identical bytes), one live session-signed transaction, multicall.

## Demo script (3 minutes)

1. Problem (20s): every dApp action is a wallet popup with raw JSON; Gno has session keys in the protocol but no dApp tooling.
2. Grant preview (30s): "calls to tavernbank only · up to 5 GNOT per day · expires in 12h". The user signs once.
3. Five orders, no popups (40s); an out-of-scope call refused by the guard before it costs gas.
4. Clear signing for risky cases: `*` session, unlimited approve, MsgRun → exit 3 (30s).
5. Typed Go client + multicall loading a page in one request (30s).
6. Roadmap (20s).
