# Architecture diagram

```mermaid
flowchart LR
  subgraph Inputs
    SRC[".gno source"]
    QF["vm/qfuncs (node RPC)"]
    TX["transaction JSON\n(std.Tx / sign doc)"]
  end

  SRC --> ABI["lib/abi\nrealm interface"]
  QF --> RPC["lib/rpc"] --> ABI

  ABI --> GEN["lib/codegen"] --> CLIENT["generated client.go"]
  ABI --> DESC["starter descriptor"] --> REG["registry/*.json\n(reviewed → verified)"]

  CLIENT --> RT["lib/runtime\nCall / Query"]
  RT -->|"Call.Msg()"| TX
  TX --> CS["lib/clearsign"]
  REG --> CS
  CS --> PREVIEW["plain-language preview\n+ warnings"]

  RT --> AD["adapters/gnoclient"]
  PREVIEW -->|confirm| AD
  AD -->|sign + broadcast| CHAIN[("Gno.land testnet")]
```
