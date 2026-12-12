# adapters/gnoclient

Bridge from Scribe to gno's official Go client. Separate module so the core stays dependency-free.

Status: compiles and vets against `github.com/gnolang/gno v1.8.1` (checked 2026-12-12, Go 1.27.5; CI job `adapter`). A real transaction through it is **NOT VERIFIED**.

```bash
cd adapters/gnoclient
go mod download    # needs Go 1.25.9+
go build ./...
```

```go
res, err := gnoclient.CallSafely(client, cfg, reg, func(p clearsign.Preview) bool {
    fmt.Print(p.Text())
    return p.MaxLevel() != clearsign.Danger
}, tavern.New().Order("ale", 450))
```
