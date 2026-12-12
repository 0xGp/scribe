# Test spec: clear signing

| # | Input fixture | Expect | Test |
|---|---|---|---|
| 1 | `tx_transfer.json` + registry | "Send 1,000 FOO to g1us…", fee "1 GNOT", memo, no warnings | `TestTransferWithDescriptor` |
| 2 | `tx_approve_unlimited.json` | "unlimited FOO", danger, CLI exit 3 | `TestUnlimitedApproval` |
| 3 | `tx_unknown_realm.json` | raw args, warn "No description", warn "You send 5 GNOT" | `TestUnknownRealmIsRawAndWarns` |
| 4 | `signdoc_send.json` (sign-doc fee form) | chain onyx-1, "Send 2.5 GNOT to …" | `TestSignDocSend` |
| 5 | `tx_session_wildcard.json` | danger | `TestSessions` |
| 6 | `tx_session_scoped.json` | not danger; scoped path, "2 GNOT every 1 day", expiry date | `TestSessions` |
| 7 | `tx_run.json` | danger, "up to 50 GNOT" | `TestRunIsDanger` |
| 8 | invalid inputs | error, no panic | `TestBadInput` |
