// Scribe landing page: animated terminal, halftone hero, copy buttons.
//
// Every transcript below is real output, recorded on a local gno v1.8.1
// chain on 2026-12-12 (see docs/operations/transactions.md). Format:
//   "@@ text"  starts a step; the text is the caption shown above the terminal
//   "$ cmd"    a command (typed out)
//   "# text"   a note we added (shown dim, never output)
//   anything else is output, coloured by what it starts with.
"use strict";

const DEMOS = {
  explore: `@@ See what a realm can do, without reading its source
$ scribe inspect gno.land/r/scribe/tavernbank --net local
gno.land/r/scribe/tavernbank

Calls (4) sign a transaction
  AllowPayer(friend string)
  Order(item string, pennies int64)
  SetMenuOpen(open bool)
  SettleFor(patron string)

Queries (2) free reads: scribe read
  Render(path string) string
  TabOf(patron string) int64
@@ Read several values in one request
$ scribe read gno.land/r/scribe/tavernbank 'TabOf("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5")' 'Render("")' --net local
TabOf("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5")
  (2375 int64)
Render("")
  ("# Tavern tabs\\n\\n- g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5: 2375 pennies\\n" string)
# --net picks the chain: onyx (default), mainnet, local, or any RPC URL.`,

  gen: `@@ Step 1: tell Scribe which realms your project uses
$ scribe init gno.land/r/scribe/tavernbank --net local
wrote scribe.json (realms: 1, network: local)

Next:
  scribe gen            # generate every client
  scribe gen --check    # in CI: fail if a client is out of date
@@ generate a typed Go client
$ scribe gen
generated internal/gno/tavernbank/client.go (gno.land/r/scribe/tavernbank)
$ grep '^func (c' internal/gno/tavernbank/client.go
func (c *Client) AllowPayer(friend string, opts ...runtime.CallOpt) runtime.Call {
func (c *Client) Order(item string, pennies int64, opts ...runtime.CallOpt) runtime.Call {
func (c *Client) Render(path string) runtime.Query {
func (c *Client) SetMenuOpen(open bool, opts ...runtime.CallOpt) runtime.Call {
func (c *Client) SettleFor(patron string, opts ...runtime.CallOpt) runtime.Call {
func (c *Client) TabOf(patron string) runtime.Query {
# Now tavernbank.New().Order("ale", 450) type-checks; Order("ale", "lots") does not compile.
@@ in CI, fail when a client no longer matches the realm
$ scribe gen --check
the client is up to date
exit 0
$ echo "// edited" >> internal/gno/tavernbank/client.go && scribe gen --check
scribe: out of date, run \`scribe gen\`:
  internal/gno/tavernbank/client.go
exit 1`,

  decode: `@@ A normal transfer: plain words, exit code 0
$ scribe decode test/fixtures/tx_transfer.json
Send 1,000 FOO to g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj  [described]
   Realm      Foo token (gno.land/r/demo/defi/foo20)
   Function   Transfer
   Recipient  g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj
   Amount     1,000 FOO
   Signer     g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5

Max fee   1 GNOT (gas limit 2000000)
Memo      rent
exit 0
@@ A risky approval: flagged, exit code 3, so a script can refuse to sign
$ scribe decode test/fixtures/tx_approve_unlimited.json
Allow g1u7y667z64x2h7vc6fmpcprgey4ck233jaww9zq to spend unlimited FOO from your wallet  [described]
   Realm      Foo token (gno.land/r/demo/defi/foo20)
   Function   Approve
   Spender    g1u7y667z64x2h7vc6fmpcprgey4ck233jaww9zq
   Allowance  unlimited FOO
   Signer     g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5
   [!!] Unlimited approval: the spender could take all of this token you ever hold.
   [!] This gives another address the right to move your tokens.

Max fee   1 GNOT (gas limit 2000000)
exit 3
@@ Works on what gnokey builds: check before you send
$ gnokey maketx call -pkgpath gno.land/r/scribe/tavernbank -func Order -args ale -args 450 -gas-wanted 3000000 -gas-fee 6000ugnot -broadcast=false test1 > order.json
$ scribe decode order.json
Order: item ale, pennies 450
   Realm     tavernbank (gno.land/r/scribe/tavernbank)
   Function  Order
   Item      ale
   Pennies   450
   Signer    g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5
   [i] This description was generated, not reviewed.

Max fee   0.006 GNOT (gas limit 3000000)`,

  session: `@@ 1. Grant: the user approves one scoped session key (the only wallet signature)
$ scribe session grant --creator g1jg8m…dfvsqf5 --realm gno.land/r/scribe/tavernbank --limit 5000000ugnot --ttl 12h --net local > grant.json
fee: 4000ugnot for 2000000 gas (node gas price 1ugnot per 1000 gas, plus 100%)
Session key g1anwmq73p7jpf776ude67fu7s985jqu5mpx0j7q saved to session.key
The user will see:

Give a session key permission to act for you  [described]
   Account      g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5
   Session key  diLrPnrz…juzzE=
   Expires      2026-12-13 09:48 UTC
   Allowed      calls to gno.land/r/scribe/tavernbank (and realms under it)
   Spending     up to 5 GNOT every 1 day
   [i] Network fees paid by the session count against its spending limit.

Max fee   0.004 GNOT (gas limit 2000000)
$ gnokey sign … grant.json && gnokey broadcast grant.json
OK!
GAS WANTED: 2000000
GAS USED:   1364440
HEIGHT:     423
@@ Act: the dApp signs with the session key. No wallet popup.
$ scribe session sign order.json --key session.key --master g1jg8m…dfvsqf5 --net local > signed.json
# order.json is the Order("ale", 450) call from the clear-signing tab.
$ gnokey broadcast signed.json
OK!
GAS WANTED: 3000000
GAS USED:   1971782
HEIGHT:     424
$ scribe read gno.land/r/scribe/tavernbank 'TabOf("g1jg8m…dfvsqf5")' --net local
TabOf("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5")
  (2375 int64)
@@ Limits: a call outside the grant is refused
$ scribe session sign other.json --key session.key --master g1jg8m…dfvsqf5 --net local
scribe: session: /vm.m_call on gno.land/r/gnoland/wugnot is outside this session's permissions [vm/exec:gno.land/r/scribe/tavernbank]
exit 1
# With Scribe's check bypassed, the chain refuses it too: "not permitted by session AllowPaths".
@@ Revoke: the key stops working at once
$ scribe session revoke --creator g1jg8m…dfvsqf5 --key session.key --net local > revoke.json
fee: 3000ugnot for 1500000 gas (node gas price 1ugnot per 1000 gas, plus 100%)
$ gnokey sign … revoke.json && gnokey broadcast revoke.json
OK!
GAS WANTED: 1500000
GAS USED:   934699
HEIGHT:     425
$ scribe session sign order.json --key session.key --master g1jg8m…dfvsqf5 --net local
scribe: rpc: query auth/accounts/g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5/session/g1anwmq73p7jpf776ude67fu7s985jqu5mpx0j7q failed: session not found
exit 1`,

  web: `@@ The same tools in a web page or Node: read, inspect, decode
$ cat app.mjs
> import { read, inspect, decode, previewText, maxLevel } from "scribe-session-kit";
>
> const pkg = "gno.land/r/scribe/tavernbank", net = "local";
> const info = await inspect(pkg, { net });
> console.log("calls:", info.calls.map(f => f.name).join(", "));
> const [tab] = await read(pkg, ['TabOf("g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5")'], { net });
> console.log("tab:", tab.value);
>
> const p = decode(tx, registry);        // tx: the Order call, before the wallet opens
> console.log(previewText(p));
> console.log("level:", JSON.stringify(maxLevel(p)));
$ node app.mjs
calls: AllowPayer, Order, SetMenuOpen, SettleFor
tab: (2375 int64)
Order: item ale, pennies 450
   Realm     tavernbank (gno.land/r/scribe/tavernbank)
   Function  Order
   Item      ale
   Pennies   450
   Signer    g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5
   [i] This description was generated, not reviewed.

Max fee   0.006 GNOT (gas limit 3000000)

level: "info"
# Only fetch, no other dependencies. Onyx's RPC allows browser requests (CORS *).
@@ Session keys in the browser, in three lines
> const client = await SessionClient.connect({ rpcUrl, master: userAddress, key });
> await client.call("gno.land/r/scribe/tavernbank", "Order", ["cider", "80"]);
> await client.call("gno.land/r/scribe/tavernbank", "Order", ["mead", "120"]);
# Run live on the local chain: both orders accepted, the tab went up by 200,
# and a call to another realm was refused before anything was sent.`,
};

const HINTS = {
  explore: "scribe inspect · scribe read",
  gen: "scribe init · scribe gen · scribe gen --check",
  decode: "scribe decode · exit 0 safe, 3 danger",
  session: "grant 1,364,440 gas · order 1,971,782 · revoke 934,699",
  web: "scribe-session-kit: read · inspect · decode · SessionClient",
};

const reduced = matchMedia("(prefers-reduced-motion: reduce)").matches;
document.documentElement.classList.add("js");

function parse(text) {
  const steps = [];
  for (const raw of text.split("\n")) {
    if (raw.startsWith("@@ ")) { steps.push({ caption: raw.slice(3), lines: [] }); continue; }
    const st = steps[steps.length - 1];
    if (raw.startsWith("$ ")) st.lines.push({ kind: "cmd", text: raw.slice(2) });
    else if (raw.startsWith("# ")) st.lines.push({ kind: "note", text: raw });
    else if (raw.startsWith(">")) st.lines.push({ kind: "code", text: raw.slice(2) });
    else st.lines.push({ kind: classify(raw), text: raw });
  }
  return steps;
}

function classify(s) {
  const t = s.trim();
  if (t.startsWith("[!!]") || t.startsWith("scribe:") || /^exit [1-9]/.test(t)) return "bad";
  if (t.startsWith("[!]")) return "warn";
  if (t.startsWith("[i]")) return "info";
  if (t === "OK!" || t === "exit 0" || t.startsWith("generated ") || t === "the client is up to date") return "ok";
  if (/^GAS (WANTED|USED)|^HEIGHT|^fee:/.test(t)) return "gas";
  return "";
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

class Terminal {
  constructor() {
    this.body = document.getElementById("term-body");
    this.stepEl = document.getElementById("term-step");
    this.hint = document.getElementById("term-hint");
    this.pauseBtn = document.getElementById("term-pause");
    this.tabs = [...document.querySelectorAll('.tabs [role="tab"]')];
    this.run = 0;
    this.paused = false;
    this.tabs.forEach((b, i) => {
      b.addEventListener("click", () => this.show(b.dataset.tab, true));
      b.addEventListener("keydown", (e) => {
        const d = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
        if (e.key === "Home" || e.key === "End" || d) {
          e.preventDefault();
          const n = e.key === "Home" ? 0 : e.key === "End" ? this.tabs.length - 1 : (i + d + this.tabs.length) % this.tabs.length;
          this.tabs[n].focus();
          this.show(this.tabs[n].dataset.tab, true);
        }
      });
    });
    document.getElementById("term-replay").addEventListener("click", () => this.show(this.current, true));
    document.getElementById("term-skip").addEventListener("click", () => this.finish());
    this.pauseBtn.addEventListener("click", () => this.setPaused(!this.paused));
  }

  setPaused(p) {
    this.paused = p;
    this.pauseBtn.textContent = p ? "Resume" : "Pause";
    this.pauseBtn.setAttribute("aria-pressed", String(p));
  }

  select(name) {
    this.current = name;
    this.tabs.forEach((b) => {
      const on = b.dataset.tab === name;
      b.setAttribute("aria-selected", String(on));
      b.tabIndex = on ? 0 : -1;
      if (on) this.body.setAttribute("aria-labelledby", b.id);
    });
    this.hint.textContent = HINTS[name];
  }

  show(name, animate) {
    this.select(name);
    this.setPaused(false);
    if (animate && !reduced) this.play(name);
    else this.finish();
  }

  // finish prints the whole transcript at once.
  finish() {
    const id = ++this.run;
    this.body.textContent = "";
    const steps = parse(DEMOS[this.current]);
    steps.forEach((st, i) => {
      if (i > 0) this.body.append("\n");
      this.body.append(this.line({ kind: "note", text: "# " + st.caption }));
      st.lines.forEach((l) => this.body.append(this.line(l)));
    });
    this.stepEl.innerHTML = "";
    const b = document.createElement("b");
    b.textContent = `${steps.length} step${steps.length > 1 ? "s" : ""}`;
    this.stepEl.append(b, "shown in full");
    this.body.scrollTop = 0;
    return id;
  }

  line(l) {
    const span = document.createElement("span");
    if (l.kind) span.className = l.kind;
    span.textContent = l.text;
    const wrap = document.createDocumentFragment();
    wrap.append(span, "\n");
    return wrap;
  }

  async wait(ms, id) {
    await sleep(ms);
    while (this.paused && id === this.run) await sleep(120);
    return id === this.run;
  }

  async play(name) {
    const id = ++this.run;
    this.body.textContent = "";
    const steps = parse(DEMOS[name]);
    for (let s = 0; s < steps.length; s++) {
      const st = steps[s];
      this.stepEl.innerHTML = "";
      const b = document.createElement("b");
      b.textContent = `${s + 1}/${steps.length}`;
      this.stepEl.append(b, st.caption);
      if (s > 0) this.body.append("\n");
      for (const l of st.lines) {
        if (l.kind === "cmd") {
          const span = document.createElement("span");
          span.className = "cmd";
          const caret = document.createElement("span");
          caret.className = "caret";
          this.body.append(span, caret);
          const speed = l.text.length > 90 ? 9 : 26;
          for (let i = 1; i <= l.text.length; i++) {
            span.textContent = l.text.slice(0, i);
            this.scroll();
            if (!(await this.wait(speed, id))) return;
          }
          if (!(await this.wait(320, id))) return;
          caret.remove();
          this.body.append("\n");
        } else {
          this.body.append(this.line(l));
          this.scroll();
          if (!(await this.wait(l.kind === "code" ? 60 : 45, id))) return;
        }
      }
      if (!(await this.wait(1400, id))) return;
    }
    this.stepEl.lastChild.textContent += "  (done: Replay to watch again)";
  }

  scroll() {
    this.body.scrollTop = this.body.scrollHeight;
  }
}

const term = new Terminal();
term.show("explore", false);

// Start the first demo when the terminal scrolls into view.
let started = false;
new IntersectionObserver((entries, obs) => {
  if (entries.some((e) => e.isIntersecting) && !started) {
    started = true;
    obs.disconnect();
    term.show(term.current, true);
  }
}, { threshold: 0.35 }).observe(document.getElementById("term"));

// Feature-card links open their demo.
document.querySelectorAll("a[data-tab]").forEach((a) => a.addEventListener("click", () => {
  started = true;
  term.show(a.dataset.tab, true);
}));

// Copy buttons.
document.querySelectorAll("[data-copy]").forEach((btn) => btn.addEventListener("click", async () => {
  const text = document.getElementById(btn.dataset.copy).textContent;
  try {
    await navigator.clipboard.writeText(text);
    btn.textContent = "Copied";
  } catch {
    btn.textContent = "Select and copy";
  }
  setTimeout(() => { btn.textContent = "Copy"; }, 1500);
}));

// Sections fade in once.
const io = new IntersectionObserver((entries) => entries.forEach((e) => {
  if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); }
}), { threshold: 0.08 });
document.querySelectorAll(".reveal").forEach((el) => (reduced ? el.classList.add("in") : io.observe(el)));

// Halftone hero: a dot grid whose dot size follows a soft, slowly drifting field.
(function halftone() {
  const c = document.getElementById("halftone");
  const ctx = c.getContext("2d");
  let w = 0, h = 0, t = 0, frame = 0;
  const dpr = Math.min(devicePixelRatio || 1, 2);
  function size() {
    const r = c.getBoundingClientRect();
    w = r.width; h = r.height;
    c.width = w * dpr; c.height = h * dpr;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    draw();
  }
  function field(x, y) {
    // Two soft blobs on the right side, plus a ripple.
    const nx = x / w, ny = y / h;
    const a = Math.exp(-((nx - 0.78 - 0.03 * Math.sin(t)) ** 2 * 5 + (ny - 0.45) ** 2 * 3));
    const b = Math.exp(-((nx - 0.98) ** 2 * 8 + (ny - 0.85 - 0.04 * Math.cos(t * 0.8)) ** 2 * 6)) * 0.9;
    const ripple = 0.08 * Math.sin(nx * 18 + ny * 9 + t * 2);
    // Wide screens: dots on the right, text on the left. Narrow screens:
    // dots across the top, text below, so the two never overlap.
    const fade = w < 760
      ? Math.min(1, Math.max(0, (0.34 - ny) * 4))
      : Math.min(1, Math.max(0, (nx - 0.46) * 2.2));
    const blob = w < 760
      ? Math.exp(-((nx - 0.7 - 0.05 * Math.sin(t)) ** 2 * 3 + (ny - 0.08) ** 2 * 8)) + 0.35
      : a + b;
    return Math.max(0, Math.min(1, (blob + ripple) * fade));
  }
  function draw() {
    ctx.clearRect(0, 0, w, h);
    const step = w < 600 ? 7 : 8;
    ctx.fillStyle = "#5fe3b1";
    for (let y = step / 2; y < h; y += step) {
      for (let x = step / 2; x < w; x += step) {
        const v = field(x, y);
        if (v < 0.04) continue;
        ctx.globalAlpha = 0.25 + 0.75 * v;
        ctx.beginPath();
        ctx.arc(x, y, v * step * 0.48, 0, Math.PI * 2);
        ctx.fill();
      }
    }
    ctx.globalAlpha = 1;
  }
  function loop() {
    t += 0.004;
    draw();
    frame = requestAnimationFrame(loop);
  }
  size();
  addEventListener("resize", size);
  if (!reduced) {
    // Animate only while the hero is visible.
    new IntersectionObserver(([e]) => {
      if (e.isIntersecting && !frame) loop();
      else if (!e.isIntersecting && frame) { cancelAnimationFrame(frame); frame = 0; }
    }).observe(c);
  }
})();
