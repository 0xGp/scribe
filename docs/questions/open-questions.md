# Open questions

Suggestions that are not in scope. Do not build these until the owner accepts them.

| # | Question | Status |
|---|---|---|
| 1 | Final project name. "Scribe" is a placeholder; the rules forbid names starting with "Gno". | open |
| 2 | Testnet chain ID: third-party entries say `onyx-1`. Confirm on the official docs before deploying. | open |
| 3 | Can a realm be deployed under `gno.land/r/scribe/...` on the testnet, or must it be under the deployer's address or username? Change `gnomod.toml` accordingly. | open |
| 4 | Build session tooling before the deadline? | decided 12 Dec: yes, as the session kit; TS generator dropped |
| 6 | ADR 005: accept the session kit design (ed25519 keys, realm-only policies, 24h default, client guard)? | open |
| 7 | npm package name for the session kit | decided 12 Dec: `scribe-session-kit` (free on npm). Publishing before the deadline: open |
| 10 | License for the public repo (none chosen yet; no LICENSE file). | open |
| 8 | Does Adena sign `MsgCreateSession` (and revoke)? If not, the grant is signed with gnokey in the demo. | open |
| 9 | Does tm2-js-client carry `session_addr`? | answered 12 Dec: yes since 4.0.0; its Wallet still signs only with the main key, so the kit signs as the session |
| 5 | Exact `vm/qfuncs` JSON on the live chain: the fixture was written from `vm/types.go`, not captured live. | open |
