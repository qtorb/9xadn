// El dibuix de l'organisme. Funcions pures, sense dependències ni estils en línia (la CSP del panell no els permet).
// Una línia és una nota. El nucli negre són les regles. El contorn surt de nou valors fixos de l'organisme.
const TAU = Math.PI * 2;

// Nou valors 0–100 a partir de l'id: el mateix organisme té sempre el mateix contorn.
function trets(id) {
  let h = 2166136261;
  return Array.from({ length: 9 }, (_, i) => {
    for (const c of id + i) h = Math.imul(h ^ c.charCodeAt(0), 16777619);
    h ^= h >>> 13;
    return (h >>> 0) % 101;
  });
}

function contorn(tr, amp = .13) {
  const n = 9, a = tr.map(v => 1 + (v - 50) / 50 * amp), gir = tr[0] / 100 * TAU;
  return t0 => {
    const t = t0 + gir;
    const u = ((t / TAU) % 1 + 1) % 1 * n, i = Math.floor(u), f = u - i, p = j => a[(i + j + n) % n];
    return .5 * (2 * p(0) + (p(1) - p(-1)) * f + (2 * p(-1) - 5 * p(0) + 4 * p(1) - p(2)) * f * f + (3 * p(0) - p(-1) - 3 * p(1) + p(2)) * f * f * f);
  };
}

function linia(f, r) {
  const n = 40, p = [], d = x => Math.round(x * 10) / 10;
  for (let i = 0; i < n; i++) {
    const t = i / n * TAU, m = 1 + (f(t) - 1) * Math.min(1, .3 + r / 150);
    p.push([Math.cos(t) * r * m, Math.sin(t) * r * m]);
  }
  let s = `M${d(p[0][0])} ${d(p[0][1])}`;
  for (let i = 0; i < n; i++) {
    const a = p[(i - 1 + n) % n], b = p[i], c = p[(i + 1) % n], e = p[(i + 2) % n];
    s += `C${d(b[0] + (c[0] - a[0]) / 6)} ${d(b[1] + (c[1] - a[1]) / 6)} ${d(c[0] - (e[0] - b[0]) / 6)} ${d(c[1] - (e[1] - b[1]) / 6)} ${d(c[0])} ${d(c[1])}`;
  }
  return s + 'Z';
}

const SVG_NS = 'http://www.w3.org/2000/svg';
function nodeSVG(nom, atributs, ...fills) {
  const e = document.createElementNS(SVG_NS, nom);
  for (const [k, v] of Object.entries(atributs)) e.setAttribute(k, v);
  e.append(...fills);
  return e;
}

// linies: una entrada per nota, 'veu' | 'tapa' | 'amaga'. Més de 14 notes: cada línia n'agrupa unes quantes.
// opcions.espera: hi ha una proposta que espera, dibuixada com una línia a fora.
function organisme(id, linies, opcions = {}) {
  const f = contorn(trets(id)), max = 14;
  if (linies.length > max) {
    const k = linies.length / max;
    linies = Array.from({ length: max }, (_, i) => linies[Math.floor(i * k)]);
  }
  const pas = linies.length ? Math.min(20, 112 / linies.length) : 0, fora = 52 + pas * linies.length;
  const m = opcions.ajusta || linies.length < 5 ? (fora + 16) * 1.16 : 215;
  const peces = [nodeSVG('path', { class: 'cos', d: linia(f, fora + 16) })];
  linies.forEach((e, i) => peces.push(nodeSVG('path', { class: 'lin ' + e, pathLength: '600', d: linia(f, 52 + pas * i + pas / 2) })));
  if (opcions.espera) peces.push(nodeSVG('path', { class: 'lin espera', pathLength: '600', d: linia(f, fora + 34) }));
  peces.push(nodeSVG('path', { class: 'nucli', d: linia(f, 36) }));
  return nodeSVG('svg', { class: 'org ' + (opcions.cls || ''), viewBox: `${-m} ${-m} ${2 * m} ${2 * m}`, ...(opcions.text ? { role: 'img', 'aria-label': opcions.text } : { 'aria-hidden': 'true' }) }, ...peces);
}
