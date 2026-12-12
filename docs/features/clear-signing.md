# Feature: clear signing

**What the user can do:** pass any Gno transaction (unsigned `std.Tx`, sign document, single message, list of messages, or Adena-style `{type, value}` messages) to `scribe decode`, `clearsign.Decode` (Go) or `decode` (TypeScript, browser) and get a plain-language preview with warnings.

```bash
scribe decode tx.json                               # text (built-in + ./registry descriptors)
scribe decode tx.json --json                        # for wallets and UIs
gnokey maketx call ... -broadcast=false | scribe decode -            # stdin
```

Exit status: `0` OK, `1` error, `3` the preview carries a danger warning.

**What each message becomes:**

| Message | Title example | Warnings |
|---|---|---|
| `/vm.m_call` with descriptor | "Send 1,000 FOO to g1…" | approval / admin / irreversible risk tags; unlimited approval = danger; generated (unreviewed) descriptor = info |
| `/vm.m_call` without descriptor | "Call Claim on gno.land/r/someone/airdrop" | raw arguments = warn |
| any call that sends coins | field "Coins sent with the call" | warn |
| `/bank.MsgSend` | "Send 2.5 GNOT to g1…" | none |
| `/vm.m_addpkg` | "Deploy realm gno.land/r/…" | info: permanent and public |
| `/vm.m_run` | "Run a custom script as you" | danger; shows `max_send` cap |
| `/auth.m_create_session` | "Give a session key permission to act for you" | `*` or `vm/run` = danger; `vm/exec` (any realm) = warn; never expires = warn |
| `/auth.m_revoke_*` | "Revoke …" | none |
| unknown type | "Unknown message …" | danger |

**Descriptors** (`registry/*.json`): see `lib/clearsign/descriptor.go` for the format. `scribe descriptor <realm>` writes a starter with `verified: false`. A person reviews the intent text, sets amount formats (decimals, symbol) and flips `verified` to true.

**Code:** `lib/clearsign` (Go), `ts/session-kit/src/clearsign.ts` (TypeScript port). Tests: `lib/clearsign/decode_test.go`; `ts/session-kit/test/clearsign.test.mjs` replays `test/fixtures/clearsign_vector.json` (25 transactions and edge cases written by the Go code: same preview, same text, same warning level). `scripts/check.sh` fails when the vector is stale.
