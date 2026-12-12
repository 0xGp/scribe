# Clear signing

Before a user signs, show what the transaction does, in words, with warnings. The Gno take on Ethereum's EIP-712 and ERC-7730.

```text
Send 1,000 FOO to g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj  [described]
   Realm      Foo token (gno.land/r/demo/defi/foo20)
   Recipient  g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj
   Amount     1,000 FOO
Max fee   1 GNOT (gas limit 2000000)
```

## From the command line

```bash
scribe decode tx.json                                 # text
scribe decode tx.json --json                          # for a UI
# descriptors: built into scribe, plus ./registry if present, plus --registry DIR
gnokey maketx call … | scribe decode -
```

Exit code `3` means the preview carries a **danger** warning. Use it to stop automated signing:

```bash
scribe decode tx.json || { echo "refusing to sign"; exit 1; }
```

Accepted input: an unsigned `std.Tx` (`{"msg": [...]}`), a sign document (`{"chain_id", "msgs": [...]}`), one message, or a list of messages.

## From Go (wallets, backends, bots)

```go
reg, _ := clearsign.LoadRegistry("registry")
p, err := clearsign.Decode(txJSON, reg)
if err != nil { … }

fmt.Print(p.Text())                      // terminal / hardware-wallet style
for _, a := range p.Actions {            // or render your own UI
    fmt.Println(a.Title)
    for _, f := range a.Fields { fmt.Println(f.Label, f.Value) }
    for _, w := range a.Warnings { fmt.Println(w.Level, w.Text) }
}
if p.MaxLevel() == clearsign.Danger { /* ask twice, or refuse */ }
```

## What gets flagged

| Situation | Level |
|---|---|
| Call to a realm with no description (raw arguments shown) | warn |
| Coins sent with a call | warn |
| Approval (`risk: approval`), admin action, irreversible action | warn |
| Unlimited approval (amount ≥ 2^62) | **danger** |
| `MsgRun`: arbitrary script runs as you | **danger** |
| Session grant for `*` or `vm/run` | **danger** |
| Session grant for any realm (`vm/exec`), or with no expiry | warn |
| Unknown message type | **danger** |

## Describe your realm (descriptors)

A descriptor turns `Call Transfer on gno.land/r/… Argument 1: g1… Argument 2: 10000000` into `Send 1,000 FOO to g1…`. One JSON file per realm, in `registry/`.

1. Generate a starter from the source:

   ```bash
   scribe descriptor ./realms/tavernbank -o registry/tavernbank.json
   ```

2. Edit it: write each `intent` as a sentence with `{param}` placeholders, set `format` (`address`, `amount` with `decimals` and `symbol`, `bool`, `timestamp`), add `risk` where it fits (`approval`, `admin`, `irreversible`), and label known addresses.

   ```json
   "Transfer": {
     "intent": "Send {amount} to {to}",
     "params": [
       { "name": "to", "label": "Recipient", "format": "address" },
       { "name": "amount", "label": "Amount", "format": "amount", "decimals": 4, "symbol": "FOO" }
     ]
   }
   ```

3. Set `"verified": true` once reviewed. Unreviewed descriptors still work but show "This description was generated, not reviewed."

Parameter order must match the realm's: arguments are positional on Gno. `registry/foo20.json` is a complete example.
