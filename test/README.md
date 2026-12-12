# test/

Specs first. `test/features/` for product behaviour. `test/migrations/` for schema changes (none in this project).

`test/fixtures/` holds test inputs:

- `foo20/`: the real `gno.land/r/demo/defi/foo20` source, copied from gnolang/gno at commit a9d308e.
- `tx_*.json`, `signdoc_*.json`: transactions in amino JSON, written to match the message structs in gno.
- `qfuncs_tavernbank.json`: `vm/qfuncs` answer written from `vm/types.go` (not captured live; see open question 5).

Run everything with `./scripts/check.sh`.
