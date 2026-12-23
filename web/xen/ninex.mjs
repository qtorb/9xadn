// The .9x format (9X02, and 9X01 to read) with WebCrypto, for the browser:
// the passphrase never leaves it. Same format as adapter/ninex (Go); both are
// checked against the shared vectors in ../testdata by check.mjs and the Go
// tests. Specification: docs/builder/15_e17_9x_v2.md.

const enc = new TextEncoder();
const ITER = 600000, MAX_ITER = 10000000, MIN_PASS = 12, MAX_PASS = 1024;
const MAX_FILE = 256 << 20, MAX_FILE_V1 = 1000048, MAX_HEADER = 64 << 10, MAX_SLOTS = 16;
const NAME = /^[a-z0-9_-][a-z0-9._-]*(\/[a-z0-9_-][a-z0-9._-]*)*$/;
const TYPE = /^[a-z0-9_]{1,32}$/;

const cat = (...parts) => {
  const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0));
  let i = 0;
  for (const p of parts) out.set(p, i), (i += p.length);
  return out;
};
const hex = (b) => [...b].map((x) => x.toString(16).padStart(2, "0")).join("");
const unhex = (s) => new Uint8Array(s.match(/../g).map((x) => parseInt(x, 16)));
const b64 = (b) => btoa(String.fromCharCode(...b));
const unb64 = (s) => {
  if (!/^[A-Za-z0-9+/]*={0,2}$/.test(s) || s.length % 4) throw Error("format");
  return Uint8Array.from(atob(s), (c) => c.charCodeAt(0));
};
const u32 = (n) => new Uint8Array([n >>> 24, (n >>> 16) & 255, (n >>> 8) & 255, n & 255]);

function checkPass(pass) {
  if ([...pass].length < MIN_PASS || enc.encode(pass).length > MAX_PASS) throw Error("passphrase");
}
async function kdf(pass, salt, iterations) {
  const k = await crypto.subtle.importKey("raw", enc.encode(pass), "PBKDF2", false, ["deriveKey"]);
  return crypto.subtle.deriveKey({ name: "PBKDF2", hash: "SHA-256", salt, iterations }, k, { name: "AES-GCM", length: 256 }, false, ["encrypt", "decrypt"]);
}
const aes = (raw) => crypto.subtle.importKey("raw", raw, "AES-GCM", false, ["encrypt", "decrypt"]);
const gcm = async (key, iv, data, additionalData) => new Uint8Array(await crypto.subtle.encrypt({ name: "AES-GCM", iv, additionalData }, key, data));
const ungcm = async (key, iv, data, additionalData) => new Uint8Array(await crypto.subtle.decrypt({ name: "AES-GCM", iv, additionalData }, key, data));
const magic2 = enc.encode("9X02");

function encodeBlocks(blocks) {
  const parts = [];
  for (const n of Object.keys(blocks).sort((a, b) => (a < b ? -1 : a > b ? 1 : 0))) {
    if (!NAME.test(n) || n.length > 128) throw Error("blocks");
    parts.push(new Uint8Array([n.length >> 8, n.length & 255]), enc.encode(n), u32(blocks[n].length), blocks[n]);
  }
  if (!parts.length) throw Error("blocks");
  return cat(...parts);
}
function decodeBlocks(b) {
  const out = {}, dv = new DataView(b.buffer, b.byteOffset, b.byteLength);
  let i = 0, prev = null;
  while (i < b.length) {
    if (i + 2 > b.length) throw Error("format");
    const nl = dv.getUint16(i);
    if ((i += 2) + nl + 4 > b.length) throw Error("format");
    const n = new TextDecoder("utf-8", { fatal: true }).decode(b.subarray(i, (i += nl)));
    const dl = dv.getUint32(i);
    if ((i += 4) + dl > b.length || !NAME.test(n) || n.length > 128 || (prev !== null && n <= prev)) throw Error("format");
    out[n] = b.slice(i, (i += dl));
    prev = n;
  }
  if (prev === null) throw Error("format");
  return out;
}

// seal makes a new 9X02 with one "frase" slot. random(n) gives n bytes; it is
// crypto.getRandomValues except in the vectors. Order: data key, key id,
// salt, slot nonce, body nonce.
export async function seal(blocks, pass, random = (n) => crypto.getRandomValues(new Uint8Array(n))) {
  checkPass(pass);
  const body = encodeBlocks(blocks);
  const key = random(32), id = random(16), salt = random(16), slotNonce = random(12);
  const wrapped = await gcm(await kdf(pass, salt, ITER), slotNonce, key, cat(magic2, id, enc.encode("frase")));
  const slot = `{"type":"frase","kdf":"pbkdf2-sha256","iterations":${ITER},"salt":"${b64(salt)}","nonce":"${b64(slotNonce)}","wrapped":"${b64(wrapped)}"}`;
  const header = enc.encode(`{"version":2,"key_id":"${hex(id)}","slots":[${slot}]}`);
  const nonce = random(12);
  return cat(magic2, u32(header.length), header, nonce, await gcm(await aes(key), nonce, body, cat(magic2, id)));
}

// open reads 9X02 or 9X01 and returns {version, blocks}.
export async function open(b, pass) {
  checkPass(pass);
  const m = new TextDecoder().decode(b.subarray(0, 4));
  if (m === "9X01") {
    if (b.length > MAX_FILE_V1 || b.length < 48) throw Error("format");
    const life = await ungcm(await kdf(pass, b.slice(4, 20), ITER), b.slice(20, 32), b.slice(32));
    new TextDecoder("utf-8", { fatal: true }).decode(life);
    return { version: 1, blocks: { life } };
  }
  if (m !== "9X02" || b.length > MAX_FILE || b.length < 8) throw Error("format");
  const hl = new DataView(b.buffer, b.byteOffset).getUint32(4);
  if (hl > MAX_HEADER || b.length < 8 + hl + 28) throw Error("format");
  const htext = new TextDecoder("utf-8", { fatal: true }).decode(b.subarray(8, 8 + hl));
  const h = JSON.parse(htext);
  if (Object.keys(h).join() !== "version,key_id,slots" || h.version !== 2 || !/^[0-9a-f]{32}$/.test(h.key_id) || !Array.isArray(h.slots) || !h.slots.length || h.slots.length > MAX_SLOTS) throw Error("format");
  // JSON.parse does not keep the raw text of each slot, so only the frame of
  // the header is checked here; the Go reader also checks it byte for byte.
  // Sealing again with the slots kept (unknown types intact) is Go only for
  // now: the browser makes new files.
  const prefix = `{"version":2,"key_id":"${h.key_id}","slots":[`;
  if (!htext.startsWith(prefix) || !htext.endsWith("]}")) throw Error("format");
  const id = unhex(h.key_id);
  let key = null, known = false;
  for (const s of h.slots) {
    if (typeof s !== "object" || s === null || !TYPE.test(s.type)) throw Error("format");
    if (s.type !== "frase") continue;
    known = true;
    if (key) continue;
    if (Object.keys(s).join() !== "type,kdf,iterations,salt,nonce,wrapped" || s.kdf !== "pbkdf2-sha256" || !Number.isInteger(s.iterations) || s.iterations < ITER || s.iterations > MAX_ITER) throw Error("format");
    const salt = unb64(s.salt), nonce = unb64(s.nonce), wrapped = unb64(s.wrapped);
    if (salt.length !== 16 || nonce.length !== 12 || wrapped.length !== 48) throw Error("format");
    try {
      key = await ungcm(await kdf(pass, salt, s.iterations), nonce, wrapped, cat(magic2, id, enc.encode("frase")));
    } catch {}
  }
  if (!known) throw Error("no slot");
  if (!key) throw Error("locked");
  const body = b.subarray(8 + hl);
  return { version: 2, keyId: h.key_id, blocks: decodeBlocks(await ungcm(await aes(key), body.slice(0, 12), body.slice(12), cat(magic2, id))) };
}
