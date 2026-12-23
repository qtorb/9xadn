const $ = i => document.getElementById(i), NS = "http://www.w3.org/2000/svg";
const quiet = matchMedia("(prefers-reduced-motion: reduce)");
let font = null, E = null, tria = null, segur = null, text = "", M = null;
const enviant = new Set();

// Dibuixos de 24 × 24, tots amb el mateix traç.
const I = {
  porta: "M5 21h14M7 21V4h10v17M14 12.5v.5",
  oberta: "M4 21h16M7 21V4h10v17M7 4l6 3v17l-6-3M10.6 13.5v.5",
  ull: "M2.5 12S6 5.5 12 5.5 21.500 12 21.500 12 18 18.500 12 18.500 2.500 12 2.500 12ZM12 14.800a2.800 2.800 0 1 0 0-5.600 2.800 2.800 0 0 0 0 5.600Z",
  web: "M3 5h18v14H3ZM3 9.500h18M6 7.200v.1M9 7.200v.1",
  marca: "M6 21.500V4M6 4.500h12l-3 4 3 4H6", pr: "M7 7v10M7 7a2 2 0 1 0 0-4 2 2 0 0 0 0 4ZM7 21a2 2 0 1 0 0-4 2 2 0 0 0 0 4ZM17 17a2 2 0 1 0 0 4 2 2 0 0 0 0-4ZM17 17V9a3 3 0 0 0-3-3h-3",
  desfes: "M9 7 4 12l5 5M4 12h10a6 6 0 0 1 6 6", pausa: "M8 5v14M16 5v14", segueix: "M7 4.500v15l12-7.500Z", fora: "M6 6l12 12M18 6 6 18",
  fill: "M12 16.500a4.500 4.500 0 1 0 0-9 4.500 4.500 0 0 0 0 9ZM12 2v2.500M12 19.500V22M2 12h2.500M19.500 12H22", lloc: "M12 21s7-6.200 7-11.500a7 7 0 1 0-14 0C5 14.800 12 21 12 21ZM12 11.500v.1", prova: "M10 14a4 4 0 0 0 6 .4l3-3a4 4 0 0 0-5.700-5.700l-1 1M14 10a4 4 0 0 0-6-.4l-3 3a4 4 0 0 0 5.700 5.700l1-1",
  dit: "M4 5h16v11H10l-5 4v-4H4Z", troba: "M10.500 17a6.500 6.500 0 1 0 0-13 6.500 6.500 0 0 0 0 13ZM15.500 15.500 21 21",
};
const ICONA = { obre_issue: "marca", obre_pr: "pr", neix: "fill", missatge: "dit", troba: "troba", mira: "ull", desfa: "desfes", canvia_model: "fill", relleu: "segueix" };

function s(t, a, ...f) { const n = document.createElementNS(NS, t); for (const k in a) if (a[k] != null) n.setAttribute(k, a[k]); n.append(...f.filter(x => x != null)); return n; }
function h(t, c, ...f) { const n = document.createElement(t); if (c) n.className = c; n.append(...f.filter(x => x != null)); return n; }
const ic = k => s("svg", { viewBox: "0 0 24 24", "aria-hidden": "true" }, s("path", { d: I[k], class: "icona" }));
function boto(cl, icona, txt, fer) { const b = h("button", cl, icona && ic(icona), txt); b.type = "button"; b.addEventListener("click", fer); return b; }
function enllac(cl, icona, txt, u) { if (typeof u !== "string" || !u.startsWith("https://")) return null; const a = h("a", cl, icona && ic(icona), txt); a.href = u; a.target = "_blank"; a.rel = "noopener noreferrer"; return a; }
function fa(t) { const m = Math.round((Date.now() - new Date(t)) / 6e4); return isNaN(m) ? "" : m < 1 ? "ara" : m < 60 ? "fa " + m + " min" : m < 1440 ? "fa " + Math.round(m / 60) + " h" : "fa " + Math.round(m / 1440) + " d"; }
const repo = u => { const m = /^https:\/\/github\.com\/([\w.-]+\/[\w.-]+)/.exec(u || ""); return m && "github:" + m[1].toLowerCase(); };
const ACTE = f => f.tipus === "obre_issue" || f.tipus === "obre_pr";

// «qtorb/x», «github.com/qtorb/x», «domini.com» → identificador del territori
function lloc(t) {
  t = t.trim().replace(/^https?:\/\//i, "").replace(/^www\./i, "").replace(/[/?#]+$/, "");
  const g = t.replace(/^github\.com\//i, "").replace(/\.git$/, "");
  if (/^github\.com\//i.test(t) || !/^[^/]*\./.test(t)) return /^[\w-]+\/[\w.-]+$/.test(g) ? "github:" + g : null;
  return /^[a-z0-9-]+(\.[a-z0-9-]+)+$/i.test(t) ? "web:" + t.toLowerCase() : null;
}
const pendent = (tipus, obj) => E && E.ordres.find(o => o.estat === "pendent" && [].concat(tipus).includes(o.tipus) && (obj == null || o.objectiu === obj));
function avis(t) { $("avis").textContent = t; $("avis").hidden = false; clearTimeout(avis.t); avis.t = setTimeout(() => $("avis").hidden = true, 5000); }

async function ordre(tipus, objectiu, dades) {
  const clau = tipus + objectiu; if (!font || enviant.has(clau) || pendent(tipus, objectiu)) return false;
  enviant.add(clau); segur = null;
  try {
    await font.ordre({ id: Date.now().toString(36) + "-" + Math.random().toString(36).slice(2, 8), quan: new Date().toISOString(), tipus, objectiu, dades: dades || {}, estat: "pendent", resposta: "" });
    return true;
  } catch (x) { avis("No s'ha desat. Torna-hi."); return false; }
  finally { enviant.delete(clau); fitxa(); }
}

// ── Del que diu el motor al que es dibuixa ──
const estatLloc = t => t.porta === "tancada" ? "tancat" : t.porta === "oberta" && t.permis === "actuar" ? "actua" : t.porta === "trobada" && t.public === false ? "espera" : "mira";
function model() {
  const c = E.colonia, per = {}, grups = [];
  const mare = E.membres.find(m => !m.mare);
  for (const m of E.membres) if (m.mare) { const g = { id: m.id, m, nom: m.nom, llocs: [] }; grups.push(g); for (const r of [].concat(m.habitat || [])) per["github:" + r.toLowerCase()] = g; }
  const solt = { id: "", m: null, nom: "Per situar", llocs: [] };
  for (const t of E.territori) {
    const g = per[t.id.toLowerCase()] || per[String(t.trobat_a || "").toLowerCase()] || solt;
    g.llocs.push({ id: t.id, t, g, estat: estatLloc(t), marques: [] });
  }
  if (solt.llocs.length) grups.push(solt);
  const llocs = grups.flatMap(g => g.llocs), troba = id => llocs.find(l => l.id.toLowerCase() === id);
  const ponts = [];
  for (const f of E.fets.filter(ACTE)) {
    const casa = troba(repo(f.url)); if (casa) casa.marques.push(f);
    // Un pont: les proves d'un sol fet surten de projectes diferents.
    if (!casa || f.desfer === "fet") continue;
    const vist = new Set([casa.g]);
    for (const u of f.proves || []) { const l = troba(repo(u)); if (l && !vist.has(l.g)) { vist.add(l.g); ponts.push({ f, a: casa, b: l }); } }
  }
  const ordre = { espera: 0, actua: 1, mira: 2, tancat: 3 };
  for (const g of grups) g.llocs.sort((a, b) => ordre[a.estat] - ordre[b.estat] || (a.t.tipus === "web" ? 1 : 0) - (b.t.tipus === "web" ? 1 : 0) || a.id.localeCompare(b.id));
  return { c, mare, grups, llocs, ponts };
}
function curt(l) {
  if (l.t.tipus !== "repo") return l.t.nom;
  const n = String(l.t.nom).replace(/^[^/]*\//, ""), p = l.g.nom.toLowerCase(), b = n.toLowerCase();
  return b.startsWith(p) && /^[-_]./.test(n.slice(p.length)) ? n.slice(p.length + 1) : b.endsWith("-" + p) ? n.slice(0, -p.length - 1) : n;
}
function vida(m) {
  if (!m) return "quiet"; if (m.estat === "retirat") return "quiet mort";
  if (m.estat === "pausat" || (E.colonia && E.colonia.estat !== "activa")) return "quiet";
  return Date.now() - new Date(m.ultim) < 18e4 ? "viu feina" : "viu";
}
const DIU = { quiet: "En pausa", "quiet mort": "Retirat", "viu feina": "Treballa", viu: "Descansa" };

// ── Geometria ──
function atzar(t) { let x = 7; for (const c of t) x = x * 31 + c.charCodeAt(0) >>> 0; return () => (x = x * 1664525 + 1013904223 >>> 0) / 4294967296; }
function taca(cx, cy, rx, ry, clau) {
  const r = atzar(clau), n = 9, P = [];
  for (let i = 0; i < n; i++) { const a = i / n * 2 * Math.PI, k = .94 + r() * .12; P.push([cx + Math.cos(a) * rx * k, cy + Math.sin(a) * ry * k]); }
  let d = "";
  for (let i = 0; i < n; i++) { const [p0, p1, p2, p3] = [-1, 0, 1, 2].map(j => P[(i + j + n) % n]); d += (i ? "" : `M${p1}`) + `C${p1[0] + (p2[0] - p0[0]) / 6},${p1[1] + (p2[1] - p0[1]) / 6} ${p2[0] - (p3[0] - p1[0]) / 6},${p2[1] - (p3[1] - p1[1]) / 6} ${p2}`; }
  return d + "Z";
}
function corba(a, b, k) { const mx = (a.x + b.x) / 2, my = (a.y + b.y) / 2; return { x: mx - (b.y - a.y) * k, y: my + (b.x - a.x) * k }; }
const bez = (a, q, b, t) => ({ x: (1 - t) ** 2 * a.x + 2 * t * (1 - t) * q.x + t * t * b.x, y: (1 - t) ** 2 * a.y + 2 * t * (1 - t) * q.y + t * t * b.y });
function helix(a, b, k) {
  const q = corba(a, b, k), L = Math.hypot(b.x - a.x, b.y - a.y), n = Math.max(24, Math.round(L / 4)), g = s("g", {}), A = [], B = [];
  const ones = Math.max(1, Math.round(L / 84));
  for (let i = 0; i <= n; i++) {
    const t = i / n, p = bez(a, q, b, t), p2 = bez(a, q, b, Math.min(1, t + .01)), p1 = bez(a, q, b, Math.max(0, t - .01));
    const l = Math.hypot(p2.x - p1.x, p2.y - p1.y) || 1, nx = -(p2.y - p1.y) / l, ny = (p2.x - p1.x) / l, o = Math.sin(t * ones * 2 * Math.PI) * 13;
    A.push([p.x + nx * o, p.y + ny * o]); B.push([p.x - nx * o, p.y - ny * o]);
    if (i % 4 === 2 && Math.abs(o) > 5) g.append(s("line", { x1: A[i][0], y1: A[i][1], x2: B[i][0], y2: B[i][1], class: "grao" }));
  }
  g.append(s("path", { d: "M" + B.join("L"), class: "h2" }), s("path", { d: "M" + A.join("L"), class: "h1" })); return g;
}
function posa(M, W, H) {
  for (const g of M.grups) { const n = g.llocs.length; g.r = Math.max(98, n * 86 / (2 * Math.PI)); g.R = g.r + 62; }
  const G = [...M.grups].sort((a, b) => b.R - a.R); let w, hh;
  if (W >= 900) {
    const cols = [[], []], alt = [0, 0];
    G.forEach(g => { const i = alt[1] <= alt[0] ? 1 : 0; cols[i].push(g); alt[i] += g.R * 2 + 14; });
    const am = cols.map(c => c.length ? Math.max(...c.map(g => g.R)) * 2 : 0);
    hh = Math.max(...alt, 480); const mig = Math.max(250, hh * W / H - am[0] - am[1] - 40) ; const m2 = Math.min(mig, 420);
    w = am[0] + am[1] + m2 + 20;
    cols.forEach((c, i) => { let y = (hh - alt[i]) / 2; for (const g of c) { g.x = i ? w - 10 - am[1] / 2 : 10 + am[0] / 2; g.y = y + g.R + 7; y += g.R * 2 + 14; } });
    M.o = { x: 10 + am[0] + m2 / 2, y: hh / 2 };
  } else {
    w = W; const l = Math.min(1, (w - 16) / 2 / Math.max(...G.map(g => g.R), 1)); let y = 210; M.o = { x: w / 2, y: 86 };
    G.reverse().forEach((g, i) => { const lliure = Math.max(0, w / 2 - g.R * l - 8); g.sx = l; g.x = w / 2 + (i % 2 ? 1 : -1) * lliure * .8; g.y = y + g.R; y += g.R * 2 + 26; });
    hh = y + 10;
  }
  for (const g of M.grups) {
    const n = g.llocs.length, cap = Math.atan2(M.o.y - g.y, M.o.x - g.x), sx = g.sx || 1, buit = Math.max(1.15, 2 * Math.PI / n);
    g.llocs.forEach((l, i) => {
      // Les que compten, de cara a l'organisme i a banda i banda de l'hèlix.
      const a = cap + (i % 2 ? 1 : -1) * (buit / 2 + Math.floor(i / 2) * (2 * Math.PI - buit) / Math.max(1, n - 1)), r = g.r + (n > 7 ? (g.sx && i % 2 === 0 && i === n - 1 ? 26 : i % 4 < 2 ? 13 : -13) : 0);
      l.x = g.x + Math.cos(a) * r * sx; l.y = g.y + Math.sin(a) * r - 6;
    });
  }
  return [w, hh];
}

// ── Mapa ──
function toc(g, t, id, nom) {
  g.classList.add("toc"); g.setAttribute("role", "button"); g.setAttribute("tabindex", "0"); g.setAttribute("aria-label", nom); g.dataset.k = t + id;
  const f = ev => { ev.stopPropagation(); segur = null; tria = { t, id, k: t + id }; fitxa(); };
  g.addEventListener("click", f); g.addEventListener("keydown", ev => { if (ev.key === "Enter" || ev.key === " ") { ev.preventDefault(); f(ev); } }); return g;
}
function nucli(x, y, r, m, inici) {
  const g = s("g", { class: vida(m) }), p = m && (pendent(["pausa", "repren", "retira"], m.id));
  g.append(s("circle", { cx: x, cy: y, r: r * 1.45, class: "halo" }), s("path", { d: taca(x, y, r * 1.06, r * 1.06, "c" + (m ? m.id : "")), class: "cel" }));
  if (inici) g.append(inici);
  else for (const [dx, dy, k] of [[-.28, -.1, .34], [.34, -.32, .17], [.22, .36, .22]]) g.append(s("circle", { cx: x + dx * r, cy: y + dy * r, r: k * r, class: "cel2" }));
  if (p) g.append(s("circle", { cx: x, cy: y, r: r * 1.35, class: "pend" }));
  g.append(s("circle", { cx: x, cy: y, r: r * 1.35, class: "aro" }), s("circle", { cx: x, cy: y, r: Math.max(26, r * 1.35), fill: "transparent" })); return g;
}
function dibuixa() {
  const box = $("mapa"); M = model();
  const W = Math.max(320, box.clientWidth), H = Math.max(320, innerHeight - $("cap").offsetHeight - 8), [w, hh] = posa(M, W, H);
  const svg = s("svg", { viewBox: `0 0 ${w} ${hh}`, role: "group", "aria-label": "Mapa de la colònia" });
  if (W >= 900) svg.setAttribute("height", H);
  const fons = s("g", {}), terra = s("g", {}), sota = s("g", {}), sobre = s("g", {});
  for (const g of M.grups) {
    const sx = g.sx || 1;
    g.forma = taca(g.x, g.y, g.R * sx, g.R, g.nom);
    terra.append(s("path", { d: g.forma, class: "illa" + (g.m && g.m.estat === "retirat" ? " mort" : "") }), s("path", { d: taca(g.x, g.y, g.R * sx * .62, g.R * .62, g.nom + "2"), class: "illa2" }));
  }
  M.grups.forEach((g, i) => { if (!g.m) return;
    // L'hèlix passa per sota dels altres territoris i es veu dins del seu.
    const k = (W >= 900 ? .12 : .2) * (i % 2 ? 1 : -1), dins = helix(M.o, g, k); fons.append(helix(M.o, g, k));
    fons.append(s("clipPath", { id: "t" + i }, s("path", { d: g.forma }))); dins.setAttribute("clip-path", `url(#t${i})`); sota.append(dins);
  });
  for (const p of M.ponts) {
    const q = corba(p.a, p.b, .22), d = `M${p.a.x},${p.a.y}Q${q.x},${q.y} ${p.b.x},${p.b.y}`, g = toc(s("g", {}, s("path", { d, class: "pont" }), s("path", { d, class: "hit" })), "f", p.f.id, "Pont: " + p.f.titol);
    if (!quiet.matches && vida(M.mare).startsWith("viu")) g.append(s("circle", { r: 5, fill: "#fff" }, s("animateMotion", { dur: "6s", repeatCount: "indefinite", path: d })));
    sota.append(g);
  }
  for (const g of M.grups) {
    for (const l of g.llocs) sota.append(s("path", { d: `M${g.x},${g.y}Q${(g.x + l.x) / 2 + (l.y - g.y) * .14},${(g.y + l.y) / 2 - (l.x - g.x) * .14} ${l.x},${l.y}`, class: "fil" + (l.estat === "actua" ? " fort" : "") }));
    if (g.m) { const n = toc(nucli(g.x, g.y - 12, 27, g.m), "m", g.id, g.nom + ", " + DIU[vida(g.m)]); n.append(s("text", { x: g.x, y: M.o.y > g.y + 60 ? g.y - 56 : g.y + 46, class: "gran" }, g.nom)); sobre.append(n); }
    else sobre.append(s("text", { x: g.x, y: g.y + 6, class: "gran" }, g.nom));
    for (const l of g.llocs) {
      const gran = l.estat === "actua" || l.estat === "espera", r = gran ? 25 : 18, k = gran ? 1.15 : .85, n = s("g", { class: "lloc " + l.estat });
      if (l.estat === "espera") n.append(s("circle", { cx: l.x, cy: l.y, r, class: "ona" }));
      n.append(s("circle", { cx: l.x, cy: l.y, r, class: "cos" }), s("path", { d: I[l.estat === "tancat" || l.estat === "espera" ? "porta" : l.estat === "actua" ? "oberta" : l.t.tipus === "web" ? "web" : "ull"], class: "icona", transform: `translate(${l.x - 12 * k} ${l.y - 12 * k}) scale(${k})` }));
      if (pendent(["porta", "permis"], l.id)) n.append(s("circle", { cx: l.x, cy: l.y, r: r + 7, class: "pend" }));
      n.append(s("text", { x: l.x, y: l.y + r + 16, class: gran ? null : "fluix" }, curt(l)), s("circle", { cx: l.x, cy: l.y, r: r + 5, class: "aro" }), s("circle", { cx: l.x, cy: l.y, r: Math.max(r, 24), fill: "transparent" }));
      sobre.append(toc(n, "t", l.id, l.t.nom + ", " + LLOC[l.estat][0]));
      l.marques.slice(0, 3).forEach((f, i) => {
        const a = Math.atan2(l.y - g.y - 20, l.x - g.x) + (i - (Math.min(3, l.marques.length) - 1) / 2) * 1.05, x = l.x + Math.cos(a) * (r + 9), y = l.y + Math.sin(a) * (r + 9), b = s("g", { class: "marca" + (f.desfer === "fet" ? " fora" : "") });
        b.append(s("circle", { cx: x, cy: y, r: 14, class: "cos" }), s("path", { d: I[ICONA[f.tipus]], class: "icona", transform: `translate(${x - 9} ${y - 9}) scale(.75)`, "stroke-width": 3 }), s("circle", { cx: x, cy: y, r: 18, class: "aro" }), s("circle", { cx: x, cy: y, r: 20, fill: "transparent" }));
        if (pendent("desfes", f.id)) b.append(s("circle", { cx: x, cy: y, r: 18, class: "pend" }));
        sobre.append(toc(b, "f", f.id, f.titol));
      });
    }
  }
  const t = s("text", { x: M.o.x - 2, y: M.o.y + 17, class: "mono", fill: "#fff" }, "9x");
  if (M.mare) sobre.append(toc(nucli(M.o.x, M.o.y, 50, M.mare, t), "m", M.mare.id, "Organisme principal, " + DIU[vida(M.mare)]));
  svg.append(fons, terra, sota, sobre); svg.addEventListener("click", tanca); box.replaceChildren(svg); marcaTria();
}
function marcaTria() { document.querySelectorAll(".toc.tria").forEach(n => n.classList.remove("tria")); if (tria) document.querySelectorAll(".toc").forEach(n => n.dataset.k === tria.k && n.classList.add("tria")); }
function tanca() { const k = tria && tria.k; tria = segur = null; fitxa(); return k; }

// ── Fitxa ──
const LLOC = { actua: ["Hi actua", "oberta", ""], mira: ["Només hi llegeix", "ull", ""], espera: ["Vols que hi entri i hi actuï?", "porta", "cal"], tancat: ["Tancat", "porta", "gris"] };
function cap(icona, cl, titol, sub) { return h("div", "dt", h("div", "bola " + cl, ic(icona)), h("div", "", h("h2", "", titol), sub && h("p", "", sub))); }
function dosTocs(k, icona, txt, conf, fer) { return segur === k ? boto("ple segur", icona, conf, fer) : boto("buit", icona, txt, () => { segur = k; fitxa(); }); }
const fila = (...f) => h("div", "fila", ...f), demanat = t => h("div", "dem", t);
function llista(fets) { return h("ul", "ll", ...fets.map(f => h("li", "", boto("", ICONA[f.tipus] || "marca", h("span", "", f.titol), () => { tria = { t: "f", id: f.id, k: "f" + f.id }; fitxa(); })))); }
function fitxa() {
  const F = $("full"); marcaTria(); F.hidden = !tria; document.body.classList.toggle("obert", !!tria); if (!tria || !M) return;
  const obert = document.activeElement === document.body || F.contains(document.activeElement), escrit = $("nova") && $("nova").value, D = [];
  if (tria.t === "t") {
    const l = M.llocs.find(x => x.id === tria.id); if (!l) return tanca();
    const [diu, icona, cl] = LLOC[l.estat]; D.push(cap(icona, cl, l.t.nom, diu));
    const p = pendent(["porta", "permis"], l.id), obre = l.estat === "espera" || l.estat === "tancat";
    D.push(p ? demanat(p.dades && p.dades.porta === "tancada" ? "Tancant" : "Obrint") : fila(obre && boto("ple verd", "oberta", "Obre", () => ordre("porta", l.id, { porta: "oberta" })) || null, l.estat !== "tancat" ? boto("buit", "porta", "Tanca", () => ordre("porta", l.id, { porta: "tancada" })) : null, enllac("buit", "prova", "Visita", l.t.url)));
    if (l.marques.length) D.push(llista(l.marques));
  } else if (tria.t === "m") {
    const m = E.membres.find(x => x.id === tria.id); if (!m) return tanca();
    const v = vida(m), g = M.grups.find(x => x.id === m.id), p = pendent(["pausa", "repren", "retira"], m.id);
    D.push(cap("fill", v.startsWith("quiet") ? "gris" : "", m.mare ? m.nom : "Organisme principal", [DIU[v], fa(m.ultim)].filter(Boolean).join(" · ")));
    if (p) D.push(demanat({ pausa: "Pausant", repren: "Reprenent", retira: "Retirant" }[p.tipus]));
    else if (m.mare && m.estat !== "retirat") D.push(fila(m.estat === "pausat" ? boto("ple verd", "segueix", "Reprèn", () => ordre("repren", m.id)) : boto("ple", "pausa", "Pausa", () => ordre("pausa", m.id)), dosTocs("r" + m.id, "fora", "Retira", "Segur?", () => ordre("retira", m.id))));
    if (!m.mare && !E.membres.some(x => x.seguent)) D.push(h("p", "", "De moment l'engeguem a mà. Les ordres esperen la passada següent."));
    const actes = m.mare ? (g ? g.llocs.flatMap(l => l.marques) : []) : E.fets.filter(ACTE); if (actes.length) D.push(llista(actes));
  } else if (tria.t === "f") {
    const f = E.fets.find(x => x.id === tria.id); if (!f) return tanca();
    D.push(cap(ICONA[f.tipus] || "marca", f.desfer === "fet" ? "gris" : "", f.titol, fa(f.quan)));
    const nom = u => { const l = M.llocs.find(x => x.id.toLowerCase() === repo(u)); return l ? (l.g.nom === curt(l) ? l.g.nom : l.g.nom + " · " + curt(l)) : "Prova"; };
    const cops = {}, num = t => (cops[t] = (cops[t] || 0) + 1) > 1 ? t + " " + cops[t] : t, pr = (f.proves || []).map(u => enllac("", "prova", num(nom(u)), u)).filter(Boolean); if (pr.length) D.push(h("div", "proves", ...pr));
    const veu = enllac("ple", null, "Obre-la", f.url), p = f.desfer === "demanat" || pendent("desfes", f.id);
    if (ACTE(f)) D.push(fila(veu, f.desfer === "fet" ? demanat("Desfeta") : p ? demanat("Desfent") : f.desfer === "disponible" ? dosTocs("d" + f.id, "desfes", "Desfés", "Segur?", () => ordre("desfes", f.id)) : null));
  } else if (tria.t === "actes") {
    D.push(cap("marca", "", "Què ha fet", ""), llista([...E.fets].filter(f => f.tipus !== "neix").sort((a, b) => ACTE(b) - ACTE(a) || (a.quan < b.quan ? 1 : -1)).slice(0, 60)));
  } else {
    const n = h("input", ""); n.id = "nova"; n.required = true; n.placeholder = "tu/repo o domini.com"; n.autocapitalize = "none"; n.spellcheck = false; n.setAttribute("aria-label", "Lloc nou"); if (escrit) n.value = escrit;
    const fo = h("form", "nova", n, h("button", "ple", "Obre")); fo.addEventListener("submit", async ev => { ev.preventDefault(); const id = lloc(n.value); if (!id) return avis("Així: tu/repo o domini.com"); if (await ordre("porta", id, { porta: "oberta" })) tanca(); });
    const G = h("ul", "ll", ...M.llocs.filter(l => l.estat !== "mira").concat(M.llocs.filter(l => l.estat === "mira")).map(l => h("li", "", boto("", LLOC[l.estat][1], h("span", "", l.t.nom), () => { tria = { t: "t", id: l.id, k: "t" + l.id }; fitxa(); }))));
    D.push(cap("lloc", "", "Territori", ""), fo, G);
  }
  const x = boto("", null, "×", () => { const k = tanca(); const n = [...document.querySelectorAll(".toc")].find(q => q.dataset.k === k); if (n) n.focus({ preventScroll: true }); }); x.id = "x"; x.setAttribute("aria-label", "Tanca la fitxa");
  F.replaceChildren(...D.filter(Boolean), x); if (obert && !$("nova")) x.focus({ preventScroll: true });
  // Al mòbil, el que s'ha tocat no queda mai sota la fitxa.
  const n = [...document.querySelectorAll(".toc")].find(q => q.dataset.k === tria.k), b = n && n.getBoundingClientRect(), f = F.getBoundingClientRect();
  if (b && f.left < 10 && b.bottom > f.top - 12) scrollBy({ top: b.bottom - f.top + 40, behavior: quiet.matches ? "auto" : "smooth" });
}

// ── Capçalera i arrencada ──
function xifra(icona, n, nom, k, cl) { const b = boto(cl || "", icona, String(n), () => { segur = null; tria = k(); fitxa(); }); b.setAttribute("aria-label", n + " " + nom); b.title = nom; return b; }
function pinta() {
  const c = E.colonia, crea = pendent("crea"); $("espera").hidden = !!c || !crea; $("espera").textContent = "Activació demanada";
  $("cap").hidden = !c; $("neix").hidden = !!(c || crea); if (!c) return naixement();
  $("prop").textContent = c.proposit;
  const viva = c.estat === "activa", p = pendent(["pausa", "repren"], c.id), b = $("pausa");
  b.disabled = !!p; b.lastElementChild.textContent = p ? (p.tipus === "pausa" ? "Pausant" : "Reprenent") : viva ? "Pausa" : "Reprèn"; b.querySelector("path").setAttribute("d", viva ? "M5 3h5v18H5zM14 3h5v18h-5z" : "M6 3v18l15-9z");
  M = model(); const esp = M.llocs.filter(l => l.estat === "espera" && !pendent("porta", l.id));
  const X = [xifra("marca", E.fets.filter(f => ACTE(f) && f.desfer !== "fet").length, "accions", () => ({ t: "actes", id: "", k: "" })), xifra("lloc", M.llocs.length, "llocs", () => ({ t: "llocs", id: "", k: "" }))];
  if (esp.length) X.push(xifra("porta", esp.length, "portes que t'esperen", () => ({ t: "t", id: esp[0].id, k: "t" + esp[0].id }), "cal"));
  $("xifres").replaceChildren(...X); dibuixa(); fitxa();
}
function naixement() {
  const r = E.ordres[0]; if (r && r.tipus === "crea" && r.estat === "refusada") avis(r.resposta || "No s'ha pogut activar");
  const t = s("text", { x: 158, y: 137, class: "mono" }, "9x"); const v = s("svg", { viewBox: "0 0 320 240" }, helix({ x: -20, y: 120 }, { x: 340, y: 120 }, 0), nucli(160, 120, 58, { id: "nou", estat: "actiu", ultim: 0 }, t)); v.firstChild.nextSibling.setAttribute("class", "viu"); v.setAttribute("height", 300); $("mapa").replaceChildren(v);
}
$("neix").addEventListener("submit", ev => { ev.preventDefault(); const id = lloc($("fini").value), p = $("fprop").value.trim(); if (!p || !id) return avis("Així: github.com/tu/projecte"); ordre("crea", id, { proposit: p, inici: id }); });
$("pausa").addEventListener("click", () => ordre(E.colonia.estat === "activa" ? "pausa" : "repren", E.colonia.id));
addEventListener("keydown", ev => { if (ev.key === "Escape" && tria) $("x").click(); });
let ample = 0; const mida = new ResizeObserver(() => { if (E && E.colonia && document.documentElement.clientWidth !== ample) { ample = document.documentElement.clientWidth; dibuixa(); } }); mida.observe(document.body);

const mort = t => { clearTimeout(rellotge); if (!E) $("espera").textContent = t; else avis("Sense connexió"); };
const rellotge = setTimeout(() => mort("La colònia no respon"), 12000);
obreFont(e => { clearTimeout(rellotge); const t = JSON.stringify(e); if (t === text) return; text = t; E = e; pinta(); }, () => mort("No s'ha pogut llegir la colònia"))
  .then(f => { font = f; if (!f) mort("Entra amb el teu compte"); }).catch(() => mort("No s'ha pogut obrir la colònia"));
