# adapters/gnoclient

Bridge from Scribe to gno's official Go client. Separate module so the core stays dependency-free.

Status: **NOT VERIFIED**: written against gnoclient's API at gno commit a9d308e, not compiled yet.

```bash
cd adapters/gnoclient
go mod tidy        # needs Go 1.25.9+
go build ./...
```

```go
res, err := gnoclient.CallSafely(client, cfg, reg, func(p clearsign.Preview) bool {
    fmt.Print(p.Text())
    return p.MaxLevel() != clearsign.Danger
}, tavern.New().Order("ale", 450))
```
