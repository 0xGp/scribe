# Roadmap

## v0.1: hackathon (by 18 Dec 2026, 01:00 UTC)

- [x] Realm interface from source and from `vm/qfuncs`
- [x] Typed Go client generator (calls + queries, skipped-function report)
- [x] Clear-signing decoder for call, send, addpkg, run, sessions
- [x] The same decoder in TypeScript for web dApps (`decode` in the session kit), same output as Go
- [x] Descriptors + starter-descriptor generator; curated foo20 descriptor
- [x] CLI with exit code 3 on danger
- [x] Checked against the live testnet: `scribe abi --rpc`, `scribe gen --rpc`, `scribe multicall` (Onyx)
- [x] Deploy the demo realm (tavernbank) to the testnet (tx on chain; waiting for Onyx's package checker to enable it)
- [x] `adapters/gnoclient` compiles (gno v1.8.1)
- [ ] `adapters/gnoclient` used for one real transaction
- [x] Session kit core, Go + TS, byte-identical (keys, grant, guard, sign bytes)
- [x] Multicall (JSON-RPC batch reads)
- [ ] Session sign bytes checked against gnokey; one live session-signed tx
- [ ] TS kit broadcast + web demo (grant once, popup-free actions)
- [ ] Demo video + DoraHacks BUIDL page

## v0.2: right after submission (retention prizes reward continued shipping)

- Session kit: publish to npm; React hooks (`useSession`, `useSessionCall`); auto-renew before expiry; budget helper that sizes the spend limit from gas estimates.
- **Sign-In with Gno** (EIP-4361 idea): message format + Go server verifier.
- **Dry run before signing** (`eth_call`/`estimateGas` idea) over gnoclient's `Simulate`/`EstimateGas`.
- **Interface descriptors**: one descriptor for the GRC20 shape (`Transfer`, `Approve`, ...) applied to any realm that matches, so every token gets readable previews without its own file.
- [x] **`scribe gen --check`** for CI: fails when a generated client is out of date with the realm (done early, with `scribe.json`).
- Browser clear-signing preview (`ts/clearsign`) from the same registry.
- Offer wallet-agnostic messages to gno-js-client's generator (ADR 004).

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
