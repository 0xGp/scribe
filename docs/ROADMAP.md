# Roadmap

## v0.1: hackathon (by 18 Dec 2026, 01:00 UTC)

- [x] Realm interface from source and from `vm/qfuncs`
- [x] Typed Go client generator (calls + queries, skipped-function report)
- [x] Clear-signing decoder for call, send, addpkg, run, sessions
- [x] Descriptors + starter-descriptor generator; curated foo20 descriptor
- [x] CLI with exit code 3 on danger
- [ ] Checked against the live testnet (`scribe abi --rpc`, deploy demo realm)
- [ ] `adapters/gnoclient` compiled and used for one real transaction
- [ ] TypeScript generator (`scribe gen --lang ts`) + `ts/runtime`, wallet-ready messages for Adena
- [ ] Web demo: generated TS client → preview → Adena signs
- [ ] Stretch: `ts/clearsign` browser preview from the same registry
- [ ] Demo video + DoraHacks BUIDL page

## v0.2: right after submission (retention prizes reward continued shipping)

- **`scribe session`**: build least-privilege session grants from a realm interface (the ERC-7715 idea): `scribe session --realm gno.land/r/x --funcs Order,SettleFor --daily 2GNOT --expires 24h`.
- **Interface descriptors**: one descriptor for the GRC20 shape (`Transfer`, `Approve`, ...) applied to any realm that matches, so every token gets readable previews without its own file.
- **`scribe gen --check`** for CI: fails when a generated client is out of date with the realm.
- **`ts/clearsign`** if it didn't make the deadline, published to npm with `ts/runtime`.
- Talk to the gno-js-client maintainers about sharing one generator core (ADR 004).

## v0.3: wallet integration

- On-chain **descriptor registry realm**: a realm's deployer publishes its descriptor on-chain, so trust follows the deployer address instead of a central list. Curators can co-sign.
- Preview hook for **gnokey** (`--preview` before signing) proposed upstream to gnolang/gno.
- Short display strings for hardware wallets (Ledger screens are small).
- Browser-wallet integration (talk to wallet teams once the format is stable).

## v0.4: deeper safety

- **Simulation previews**: run the transaction with `Simulate` and show effects ("your FOO balance: 5,000 → 4,000").
- **`MsgRun` script analysis**: list which realms a script imports and calls before you sign it.
- Known-bad realm list and look-alike path warnings (`gno.land/r/demo/f0020`).
- Typed event decoding in generated clients.

## Later

- Sign-in with Gno message format (EIP-4361 idea) and its preview.
- More generator targets (Rust, Python).
- Descriptor authoring UI on gnoweb.
