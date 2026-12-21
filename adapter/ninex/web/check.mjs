// Checks the shared .9x vectors (SYNTHETIC) with WebCrypto, as a browser
// would: writes v2 from the same random bytes and compares it byte for byte,
// and opens v2 and v1. Run: node adapter/ninex/web/check.mjs
import { readFileSync } from "node:fs";
import { open, seal } from "./ninex.mjs";

const dir = new URL("../testdata/", import.meta.url);
const v = JSON.parse(readFileSync(new URL("vectors.json", dir)));
const unhex = (s) => new Uint8Array(s.match(/../g).map((x) => parseInt(x, 16)));
const sha = async (b) => [...new Uint8Array(await crypto.subtle.digest("SHA-256", b))].map((x) => x.toString(16).padStart(2, "0")).join("");
const same = (a, b) => a.length === b.length && a.every((x, i) => x === b[i]);
const fail = (m) => { console.error("webcrypto vectors: " + m); process.exit(1); };

const blocks = Object.fromEntries(Object.entries(v.v2.blocks).map(([n, s]) => [n, Uint8Array.from(atob(s), (c) => c.charCodeAt(0))]));
const rnd = unhex(v.v2.random);
let at = 0;
const made = await seal(blocks, v.v2.pass, (n) => rnd.slice(at, (at += n)));
const disk = new Uint8Array(readFileSync(new URL(v.v2.file, dir)));
if (at !== rnd.length || !same(made, disk) || (await sha(disk)) !== v.v2.sha256) fail("v2 written by WebCrypto differs from the vector");
const o2 = await open(disk, v.v2.pass);
if (o2.version !== 2 || Object.keys(o2.blocks).length !== Object.keys(blocks).length || !Object.keys(blocks).every((n) => same(o2.blocks[n], blocks[n]))) fail("v2 opens with other blocks");
let locked = false;
try { await open(disk, "una altra frase llarga"); } catch { locked = true; }
if (!locked) fail("v2 opened with a wrong passphrase");
const d1 = new Uint8Array(readFileSync(new URL(v.v1.file, dir)));
if ((await sha(d1)) !== v.v1.sha256) fail("v1 hash");
const o1 = await open(d1, v.v1.pass);
if (o1.version !== 1 || new TextDecoder().decode(o1.blocks.life) !== v.v1.life) fail("v1 opens with another Life");
console.log("webcrypto vectors: passed (v2 written byte for byte, v2 and v1 opened)");
