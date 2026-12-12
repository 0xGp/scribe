# examples/

Generated clients. Regenerate after changing `lib/codegen`:

```bash
go run ./app/scribe gen --src test/fixtures/foo20 --package foo20client --out examples/foo20client/client.go
go run ./app/scribe gen --src blockchain/realms/tavernbank --package tavernbankclient --out examples/tavernbankclient/client.go
```
