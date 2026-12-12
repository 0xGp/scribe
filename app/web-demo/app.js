// Demo page logic. Uses the session kit compiled into ./kit/ by the
// GitHub Pages workflow (or `scripts/build-demo.sh` locally).
import { SessionKey, buildGrant, allowPaths, guardedSign, isAddress, feeFor, decode, registryOf } from "./kit/index.js";

// Clear-signing descriptors (registry/*.json), served next to the page. A
// realm without one is still shown, raw, with a warning.
let registry = {};
fetch("./registry/tavernbank.json").then((r) => r.json()).then((d) => { registry = registryOf(d); }).catch(() => {});

// Network fees: the chain minimum plus 100% (see feeFor), never a flat 1 GNOT.
const GRANT_GAS = 2_000_000; // a grant used 1.36M gas on a gno v1.8.1 chain
const ORDER_GAS = 3_000_000; // an Order used up to 1.99M

const $ = (id) => document.getElementById(id);
const CHAIN_ID = "onyx-1"; // to confirm: docs/questions/open-questions.md #2

let key = null;
let policy = null;
let grant = null;
let orders = 0;

$("status").textContent = crypto?.subtle ? "Session kit loaded" : "This browser lacks WebCrypto";

// 1. Address
$("connect").onclick = async () => {
  const note = $("addrNote");
  if (!window.adena) {
    note.className = "note warn";
    note.textContent = "Adena is not installed in this browser. Paste an address instead.";
    return;
  }
  try {
    await window.adena.AddEstablish("Scribe session demo");
    const acc = await window.adena.GetAccount();
    const address = acc?.data?.address;
    if (!address) throw new Error(acc?.message || "no account returned");
    $("addr").value = address;
    note.className = "note ok";
    note.textContent = "Connected to Adena.";
  } catch (e) {
    note.className = "note bad";
    note.textContent = "Adena did not connect: " + e.message;
  }
};

// 2. Key + grant
$("makeGrant").onclick = async () => {
  const out = $("grantPreview");
  const creator = $("addr").value.trim();
  try {
    if (!isAddress(creator)) throw new Error("Enter a valid Gno address in step 1 (g1…).");
    const limit = $("limit").value.trim();
    policy = {
      realms: [$("realm").value.trim()],
      spendLimit: limit ? limit + "ugnot" : undefined,
      spendPeriodS: Math.round(Number($("period").value) * 3600) || 0,
      ttlS: Math.round(Number($("ttl").value) * 3600),
    };
    key = await SessionKey.generate(false); // private key cannot leave the browser
    grant = buildGrant(creator, key, policy);
    out.innerHTML = renderGrant(grant);
    $("signGrant").disabled = false;
    $("copyGrant").disabled = false;
    $("order").disabled = false;
    $("outside").disabled = false;
  } catch (e) {
    out.innerHTML = `<div class="note bad">${escapeHTML(e.message)}</div>`;
  }
};

// Clear signing: decode() is the TypeScript port of the Go decoder
// (lib/clearsign), so this is word for word what `scribe decode` prints.
function renderGrant(g) {
  const tx = { msg: [g], fee: { gas_wanted: String(GRANT_GAS), gas_fee: feeFor(GRANT_GAS) }, memo: "" };
  return renderPreview(decode(tx, registry)) +
    `<details><summary>Grant message (amino JSON)</summary><pre>${escapeHTML(JSON.stringify(g, null, 2))}</pre></details>`;
}

const LEVEL_CLASS = { info: "info", warn: "warn", danger: "bad" };

function renderPreview(p) {
  const warn = (w) => `<div class="note ${LEVEL_CLASS[w.level]}">${w.level === "info" ? "" : "⚠ "}${escapeHTML(w.text)}</div>`;
  const actions = p.actions.map((a) => `<div class="preview">
    <div class="title">${escapeHTML(a.title)}${a.verified ? ' <span class="tag">described</span>' : ""}</div>
    <dl>${a.fields.map((f) => `<dt>${escapeHTML(f.label)}</dt><dd>${escapeHTML(f.value)}</dd>`).join("")}</dl>
    ${(a.warnings ?? []).map(warn).join("")}
  </div>`).join("");
  const fee = p.fee ? `<div class="note info">Max fee ${escapeHTML(p.fee)}${p.gas_limit ? ` (gas limit ${escapeHTML(p.gas_limit)})` : ""}</div>` : "";
  return actions + fee + (p.warnings ?? []).map(warn).join("");
}

// 3. Sign the grant
$("copyGrant").onclick = async () => {
  const tx = { msg: [grant], fee: { gas_wanted: String(GRANT_GAS), gas_fee: feeFor(GRANT_GAS) }, signatures: null, memo: "" };
  await navigator.clipboard.writeText(JSON.stringify(tx, null, 2));
  $("signNote").className = "note ok";
  $("signNote").textContent = "Copied. Sign and broadcast it with gnokey.";
};

$("signGrant").onclick = async () => {
  const note = $("signNote");
  if (!window.adena) {
    note.className = "note warn";
    note.textContent = "Adena is not installed. Use “Copy grant JSON” and gnokey.";
    return;
  }
  try {
    const { "@type": type, ...value } = grant;
    const res = await window.adena.DoContract({ messages: [{ type, value }], gasFee: parseInt(feeFor(GRANT_GAS), 10), gasWanted: GRANT_GAS });
    if (res?.status !== "success") throw new Error(res?.message || "refused");
    note.className = "note ok";
    note.textContent = "Grant sent. Hash: " + (res.data?.hash || "(see Adena)");
  } catch (e) {
    note.className = "note warn";
    note.textContent = "Adena did not sign the session grant (" + e.message + "). Use “Copy grant JSON” and gnokey.";
  }
};

// 4. Session-signed actions
async function sessionSign(pkgPath, func, args) {
  const msg = { "@type": "/vm.m_call", caller: grant.creator, send: "", max_deposit: "", pkg_path: pkgPath, func, args };
  const doc = { chainId: CHAIN_ID, accountNumber: 0, sequence: orders, gasWanted: ORDER_GAS, gasFee: feeFor(ORDER_GAS), msgs: [msg], memo: "" };
  const sig = await guardedSign(key, allowPaths(policy), doc);
  return { ...sig, what: decode([msg], registry).actions[0].title };
}

$("order").onclick = async () => {
  try {
    const sig = await sessionSign(policy.realms[0], "Order", ["ale", "450"]);
    orders++;
    log("ok", `Order #${orders}: “${sig.what}”, signed by the session key, no popup. Signature ${sig.signature.slice(0, 18)}…`);
  } catch (e) {
    log("bad", e.message);
  }
};

$("outside").onclick = async () => {
  try {
    await sessionSign("gno.land/r/demo/defi/foo20", "Transfer", [grant.creator, "1"]);
    log("bad", "Unexpected: the guard allowed a call outside the grant.");
  } catch (e) {
    log("warn", "Refused before signing: " + e.message.replace("session: ", ""));
  }
};

function log(level, text) {
  const li = document.createElement("li");
  li.className = "note " + level;
  li.textContent = text;
  $("log").prepend(li);
}

function escapeHTML(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
}
