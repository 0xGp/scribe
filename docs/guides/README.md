# Developer guides

How to use each part of Scribe in your own project.

| Guide | You want to… |
|---|---|
| [Getting started](getting-started.md) | install the CLI, the Go module or the npm package |
| [Typed realm clients](typed-clients.md) | call a realm from Go with typed methods instead of string args |
| [Clear signing](clear-signing.md) | show users what a transaction does before they sign (wallets, backends, CI) |
| [Session keys for dApps](session-keys.md) | let users approve once, then act without a wallet popup each time |
| [Multicall](multicall.md) | load many realm values in one request |
| [CLI reference](cli.md) | every `scribe` command and flag |
| [Test on a local chain](local-chain.md) | run deploy, calls and session keys on your machine, no testnet needed |

Every Go snippet here also exists as a runnable example (`lib/*/example_test.go`), so it's tested on every push.
