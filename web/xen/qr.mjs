// A QR code of a short text, for the screen that adds 9xADN to an
// authenticator app. Byte mode, error correction M, versions 1 to 10 (up
// to 213 bytes): enough for an otpauth:// address. No dependency; the
// address never leaves the page.
//
// qr(text) returns {n, m}: the side in modules and the modules, row by
// row, 1 for dark. It throws if the text does not fit. qrSVG(text) draws
// it: an <svg class="qr"> element, for any page of the app. From a script
// that is not a module: const { qrSVG } = await import('./qr.mjs').

const BLOCS = [null, // [ec codewords per block, [blocks, data codewords]...], level M
  [10, [1, 16]], [16, [1, 28]], [26, [1, 44]], [18, [2, 32]], [24, [2, 43]],
  [16, [4, 27]], [18, [4, 31]], [22, [2, 38], [2, 39]], [22, [3, 36], [2, 37]], [26, [4, 43], [1, 44]]];
const ALINEA = [null, [], [6, 18], [6, 22], [6, 26], [6, 30], [6, 34], [6, 22, 38], [6, 24, 42], [6, 26, 46], [6, 28, 50]];

const EXP = new Uint8Array(512), LOG = new Uint8Array(256);
for (let i = 0, x = 1; i < 255; i++) { EXP[i] = x; LOG[x] = i; x <<= 1; if (x & 256) x ^= 0x11d; }
for (let i = 255; i < 512; i++) EXP[i] = EXP[i - 255];

function reedSolomon(data, nec) {
  let gen = [1];
  for (let i = 0; i < nec; i++) {
    const nou = new Array(gen.length + 1).fill(0);
    for (let j = 0; j < gen.length; j++) {
      nou[j] ^= gen[j];
      nou[j + 1] ^= gen[j] ? EXP[LOG[gen[j]] + i] : 0;
    }
    gen = nou;
  }
  const r = new Array(nec).fill(0);
  for (const d of data) {
    const f = d ^ r.shift();
    r.push(0);
    if (f) for (let j = 0; j < nec; j++) r[j] ^= EXP[LOG[gen[j + 1]] + LOG[f]];
  }
  return r;
}

function paraules(bytes, v) {
  const [nec, ...grups] = BLOCS[v];
  const total = grups.reduce((s, [b, d]) => s + b * d, 0);
  const bits = [];
  const posa = (x, n) => { for (let i = n - 1; i >= 0; i--) bits.push((x >> i) & 1); };
  posa(4, 4);
  posa(bytes.length, v < 10 ? 8 : 16);
  for (const b of bytes) posa(b, 8);
  posa(0, Math.min(4, total * 8 - bits.length));
  while (bits.length % 8) bits.push(0);
  const cw = [];
  for (let i = 0; i < bits.length; i += 8) cw.push(bits.slice(i, i + 8).reduce((a, b) => a << 1 | b, 0));
  for (let i = 0; cw.length < total; i++) cw.push(i % 2 ? 0x11 : 0xec);
  const dades = [], ec = [];
  let p = 0;
  for (const [b, d] of grups) for (let i = 0; i < b; i++) {
    const tros = cw.slice(p, p + d);
    p += d;
    dades.push(tros);
    ec.push(reedSolomon(tros, nec));
  }
  const out = [];
  const max = Math.max(...dades.map((d) => d.length));
  for (let i = 0; i < max; i++) for (const d of dades) if (i < d.length) out.push(d[i]);
  for (let i = 0; i < nec; i++) for (const e of ec) out.push(e[i]);
  return out;
}

function bch(x, bitsDades, gen, bitsGen) {
  let r = x << (bitsGen - 1);
  for (let i = bitsDades - 1; i >= 0; i--) if (r & (1 << (i + bitsGen - 1))) r ^= gen << i;
  return (x << (bitsGen - 1)) | r;
}

const MASCARES = [
  (r, c) => (r + c) % 2 === 0, (r) => r % 2 === 0, (r, c) => c % 3 === 0, (r, c) => (r + c) % 3 === 0,
  (r, c) => ((r >> 1) + Math.floor(c / 3)) % 2 === 0, (r, c) => (r * c) % 2 + (r * c) % 3 === 0,
  (r, c) => ((r * c) % 2 + (r * c) % 3) % 2 === 0, (r, c) => ((r + c) % 2 + (r * c) % 3) % 2 === 0];

function pinta(v, cw, mask) {
  const n = 17 + 4 * v;
  const m = new Uint8Array(n * n), fix = new Uint8Array(n * n);
  const posa = (r, c, x) => { if (r >= 0 && c >= 0 && r < n && c < n) { m[r * n + c] = x ? 1 : 0; fix[r * n + c] = 1; } };
  for (const [r0, c0] of [[0, 0], [0, n - 7], [n - 7, 0]]) {
    for (let r = -1; r <= 7; r++) for (let c = -1; c <= 7; c++) {
      const dins = r >= 0 && r <= 6 && c >= 0 && c <= 6;
      posa(r0 + r, c0 + c, dins && (r === 0 || r === 6 || c === 0 || c === 6 || (r >= 2 && r <= 4 && c >= 2 && c <= 4)));
    }
  }
  const a = ALINEA[v];
  for (const r0 of a) for (const c0 of a) {
    if (fix[r0 * n + c0]) continue;
    for (let r = -2; r <= 2; r++) for (let c = -2; c <= 2; c++) posa(r0 + r, c0 + c, Math.max(Math.abs(r), Math.abs(c)) !== 1);
  }
  for (let i = 8; i < n - 8; i++) { posa(6, i, i % 2 === 0); posa(i, 6, i % 2 === 0); }
  posa(n - 8, 8, 1);
  // Format: level M (00) and the mask, in both copies.
  const f = bch(mask, 5, 0x537, 11) ^ 0x5412;
  for (let i = 0; i < 15; i++) {
    const b = (f >> i) & 1;
    if (i < 6) posa(i, 8, b); else if (i < 8) posa(i + 1, 8, b); else posa(n - 15 + i, 8, b);
    if (i < 8) posa(8, n - 1 - i, b); else if (i < 9) posa(8, 15 - i, b); else posa(8, 14 - i, b);
  }
  if (v >= 7) {
    const x = bch(v, 6, 0x1f25, 13);
    for (let i = 0; i < 18; i++) {
      const b = (x >> i) & 1;
      posa(Math.floor(i / 3), n - 11 + i % 3, b);
      posa(n - 11 + i % 3, Math.floor(i / 3), b);
    }
  }
  let k = 0;
  const total = cw.length * 8;
  for (let c = n - 1, amunt = true; c > 0; c -= 2, amunt = !amunt) {
    if (c === 6) c--;
    for (let i = 0; i < n; i++) {
      const r = amunt ? n - 1 - i : i;
      for (const cc of [c, c - 1]) {
        if (fix[r * n + cc]) continue;
        let b = k < total ? (cw[k >> 3] >> (7 - (k & 7))) & 1 : 0;
        k++;
        if (MASCARES[mask](r, cc)) b ^= 1;
        m[r * n + cc] = b;
      }
    }
  }
  return { n, m };
}

function penalitzacio({ n, m }) {
  let p = 0, foscos = 0;
  const de = (r, c) => m[r * n + c];
  for (let eix = 0; eix < 2; eix++) for (let i = 0; i < n; i++) {
    let seguits = 1;
    for (let j = 1; j <= n; j++) {
      const ara = j < n ? (eix ? de(j, i) : de(i, j)) : -1, abans = eix ? de(j - 1, i) : de(i, j - 1);
      if (ara === abans) { seguits++; continue; }
      if (seguits >= 5) p += seguits - 2;
      seguits = 1;
    }
    for (let j = 0; j + 10 < n; j++) {
      const s = [];
      for (let q = 0; q < 11; q++) s.push(eix ? de(j + q, i) : de(i, j + q));
      const t = s.join('');
      if (t === '10111010000' || t === '00001011101') p += 40;
    }
  }
  for (let r = 0; r < n - 1; r++) for (let c = 0; c < n - 1; c++) {
    const x = de(r, c);
    if (x === de(r, c + 1) && x === de(r + 1, c) && x === de(r + 1, c + 1)) p += 3;
  }
  for (const x of m) foscos += x;
  p += Math.floor(Math.abs(foscos * 20 - n * n * 10) / (n * n)) * 10;
  return p;
}

export function qr(text, mask) {
  const bytes = new TextEncoder().encode(text);
  let v = 1;
  for (; v <= 10; v++) {
    const cap = BLOCS[v].slice(1).reduce((s, [b, d]) => s + b * d, 0) - (v < 10 ? 2 : 3);
    if (bytes.length <= cap) break;
  }
  if (v > 10) throw new Error('qr: text too long');
  const cw = paraules(bytes, v);
  if (mask !== undefined) return pinta(v, cw, mask);
  let millor = null, min = Infinity;
  for (let k = 0; k < 8; k++) {
    const q = pinta(v, cw, k), p = penalitzacio(q);
    if (p < min) { min = p; millor = q; }
  }
  return millor;
}

// qrSVG draws the code of a text as an SVG element with one square per dark
// module. The quiet zone is left to the style of the page (.qr).
export function qrSVG(text) {
  const { n, m } = qr(text);
  const NS = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(NS, 'svg');
  svg.setAttribute('viewBox', `0 0 ${n} ${n}`);
  svg.setAttribute('class', 'qr');
  svg.setAttribute('role', 'img');
  svg.setAttribute('aria-label', 'QR');
  svg.setAttribute('shape-rendering', 'crispEdges');
  for (let r = 0; r < n; r++) for (let c = 0; c < n; c++) {
    if (!m[r * n + c]) continue;
    const q = document.createElementNS(NS, 'rect');
    q.setAttribute('x', c); q.setAttribute('y', r); q.setAttribute('width', 1); q.setAttribute('height', 1);
    svg.append(q);
  }
  return svg;
}
