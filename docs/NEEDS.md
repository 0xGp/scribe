# NEEDS

What the owner must set up. Names only. Never paste secret values.

| # | Need | Why |
|---|---|---|
| 1 | Go 1.25.9+ and the gno toolchain v1.8.1 (`gno`, `gnokey`) | Build the adapter module; test and deploy the demo realm |
| 2 | A gnokey key on the testnet, funded from the faucet | Deploy `tavernbank`, send demo transactions |
| 3 | `SCRIBE_RPC_URL` in `.env` (testnet RPC) | `scribe abi --rpc` and the adapter |
| 4 | `GNOKEY_NAME` in `.env` (key name, not the key) | Scripts that sign |
| 5 | DoraHacks account registered for Gnome Tavern | Submission |
| 6 | GitHub repo for the project | Submission link |
| 7 | Node.js 20+ with npm, and TypeScript (`npm i -D typescript`) | TS runtime tests and `tsc --strict` on generated modules |
| 8 | Adena browser extension with a testnet account | Web demo |
