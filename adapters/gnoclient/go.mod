module github.com/0xGp/scribe/adapters/gnoclient

// Kept as its own module so the core SDK stays free of the gno dependency
// tree. Run `go mod tidy` here (needs Go 1.25.9+, as gno does) to resolve
// github.com/gnolang/gno.
go 1.25.9

require github.com/0xGp/scribe v0.0.0

replace github.com/0xGp/scribe => ../..
