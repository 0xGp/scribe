# ADR 003: Descriptors follow ERC-7730's shape, simplified for Gno

**Status:** Accepted

## Context

Wallets need per-realm display metadata. ERC-7730 solved this on Ethereum with JSON files keyed by contract. Gno calls are positional string args with no ABI, so a descriptor must also carry the parameter order.

## Decision

One JSON file per realm: `pkg_path`, `name`, `verified`, known `addresses`, and per function an `intent` template, an optional `risk` tag, and an ordered `params` list with `label` and `format`. Generated descriptors start with `verified: false`.

## Consequences

- Simple to write and review by hand.
- Trust is "whoever ships the registry" for now. The on-chain registry on the roadmap moves trust to the realm's deployer.
- Changing a realm's parameter order breaks its descriptor. `scribe descriptor` can regenerate a starter to diff against.
