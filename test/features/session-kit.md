# Test spec: session kit

| # | Given | When | Then | Test |
|---|---|---|---|---|
| 1 | real address from foo20 | bech32 decode/encode | round trip equal; one changed character rejected | `lib/session` `TestBech32RoundTripOnRealAddress` |
| 2 | policy: one realm, 2 GNOT/day, 12h | `BuildGrant` | `expires_at` = now+12h, `spend_period` 86400; preview not danger, says "up to 2 GNOT every 1 day" and fees count | `TestGrantIsScopedAndPreviewSafe` |
| 3 | bad policies (none, `p/` path, bad limit, too long, 9 realms, bad creator) | `BuildGrant` | error each time | `TestPolicyRefusals` |
| 4 | a sign doc | `SignBytes` | exact expected bytes incl. sorted keys, HTML escaping, omitted empty args. **Live check: compare with `gnokey` sign bytes for the same doc (Sun 13 Dec).** | `TestSignBytesAndSignature` + manual |
| 5 | grant for tavernbank | `Guard` on tavernbank, its sub-realm, `tavernbankevil`, bank send, auth msg, addpkg | allow, allow, refuse, refuse, refuse, refuse | `TestGuard`, TS `guard refuses…` |
| 6 | Go test vector | TS kit with same seed | same address, grant, sign bytes and signature | `ts/session-kit/test/vector.test.mjs` |
| 7 | session account JSON | `ParseAccount` | account number, sequence, allow_paths | `TestParseAccount`; live shape NOT VERIFIED |
| 8 | testnet: grant signed by gnokey/Adena | session signs `Order` | tx succeeds; master's tab updated; fee counted against limit | manual, log tx hash |
| 9 | testnet: same session | session signs a call to another realm (guard bypassed) | chain refuses ("not permitted by session AllowPaths") | manual |
| 10 | testnet | revoke, then sign again | chain refuses ("unknown session") | manual |
