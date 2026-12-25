"use strict";
// Panell «Empremta» de xen-node (PR 7). Dues vistes de les mateixes dades:
// Gràfic (l'empremta + «Acció ara») i Fitxes (targetes en paraules).
// Tot el DOM es construeix amb createElement/textContent i els SVG amb
// createElementNS: cap dada del node (rutes, noms, identificadors) no passa mai per innerHTML.

const $ = (id) => document.getElementById(id);
const SVGNS = "http://www.w3.org/2000/svg";
const CLAU_MODE = "xen-node.mode";

function el(tag, text, cls) {
  const e = document.createElement(tag);
  if (text !== undefined && text !== null) e.textContent = String(text);
  if (cls) e.className = cls;
  return e;
}

function svg(tag, attrs) {
  const e = document.createElementNS(SVGNS, tag);
  for (const [k, v] of Object.entries(attrs || {})) e.setAttribute(k, String(v));
  return e;
}

async function api(path, body) {
  const opt = body === undefined ? {} : { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) };
  const r = await fetch(path, opt);
  const j = await r.json().catch(() => ({}));
  if (!r.ok) {
    const err = new Error(j.error || ("error " + r.status));
    err.status = r.status;
    err.codi = j.codi || "";
    err.cos = j;
    throw err;
  }
  return j;
}

function mida(b) {
  b = Number(b) || 0;
  const f = (x) => x.toFixed(1).replace(".", ",");
  if (b < 1024) return b + " B";
  if (b < 1024 * 1024) return f(b / 1024) + " KB";
  return f(b / (1024 * 1024)) + " MB";
}

const plural = (n, u, p) => n + " " + (n === 1 ? u : p);

function nomCurt(ruta) {
  const parts = String(ruta || "").split(/[\\/]+/).filter(Boolean);
  return parts.length ? parts[parts.length - 1] : String(ruta || "");
}

function quan(s) {
  if (!s) return "";
  const d = new Date(s);
  if (isNaN(d.getTime())) return String(s);
  return d.toLocaleString("ca", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
}

// ---------- estat de la interfície ----------
let estat = null;          // darrer /api/estat
let mode = "fitxes";
let avancat = false;
let seleccio = null;       // element de l'empremta triat: {tipus, id}
let formulariObert = false;
let formulariAuditaObert = false;
let ocupat = false;

function desaMode(m) { try { localStorage.setItem(CLAU_MODE, m); } catch (_) { /* sense localStorage */ } }
function llegeixMode() { try { return localStorage.getItem(CLAU_MODE); } catch (_) { return null; } }

function aplicaMode(m) {
  // Hub visual (Opció B): una sola vista. L'empremta antiga queda amagada.
  mode = "fitxes";
  $("vista-grafic").hidden = true;
  $("vista-fitxes").hidden = false;
  $("mode-grafic").setAttribute("aria-pressed", String(mode === "grafic"));
  $("mode-fitxes").setAttribute("aria-pressed", String(mode === "fitxes"));
  if (estat) pinta();
}

function avis(text, tipus) {
  const a = $("avis");
  a.textContent = text || "";
  a.className = "avis" + (tipus === "error" ? " error" : "");
  a.hidden = !text;
}

// ---------- lectura de l'estat ----------
function nodeLocal(e) { return (e.nodes || []).find((n) => n.local) || { id: e.node, organs: [] }; }
function teOrganFitxers(e) { return (nodeLocal(e).organs || []).includes("fitxers_locals"); }
function pendents(e) { return (e.aprovacions_pendents || []).filter((s) => !s.aprovada); }
function aprovadesPerFer(e) { return (e.aprovacions_pendents || []).filter((s) => s.aprovada); }

function situacio(e) {
  if (e.aturat) return "aturat";
  if (pendents(e).length) return "espera";
  return "tranquil";
}

// ---------- PR 9: porta MCP i auditoria d'agents ----------
function mcpDe(e) { return e.mcp || null; }
function leasesActius(e) { return (e.mcp && e.mcp.leases_actius) || []; }
function auditoria(e) { return e.auditoria || null; }
function colisions(e) {
  const out = [];
  for (const r of (e.auditoria && e.auditoria.repos) || []) for (const c of r.colisions || []) out.push({ repo: r.repo, ...c });
  return out;
}

const NOM_AGENT = { claude: "Claude", cursor: "Cursor", codex: "Codex", grok: "Grok", copilot: "Copilot", huma: "persona" };
function nomAgent(a) { return NOM_AGENT[a] || a; }
function llistaAgents(as) {
  const n = (as || []).map(nomAgent);
  if (n.length <= 1) return n.join("");
  return n.slice(0, -1).join(", ") + " i " + n[n.length - 1];
}

function codi(t) { return el("span", t, "codi"); }

// «L'agent claude proposa accio sobre recurs»
function fraseProposta(m) {
  const p = el("p", null, "gran");
  p.append(document.createTextNode("L'agent "), codi(m.agent), document.createTextNode(" proposa "), codi(m.accio));
  if (m.recurs) p.append(document.createTextNode(" sobre "), codi(m.recurs));
  return p;
}

function minutsFins(s) {
  const d = new Date(s);
  if (isNaN(d.getTime())) return null;
  return Math.round((d.getTime() - Date.now()) / 60000);
}

function textLease(l) {
  const m = minutsFins(l.caduca);
  let t = "fins a les " + new Date(l.caduca).toLocaleTimeString("ca", { hour: "2-digit", minute: "2-digit" });
  if (m !== null && m >= 0) t += " (" + (m < 1 ? "menys d'1 min" : plural(m, "minut", "minuts")) + ")";
  return t;
}

function textPendent(s, e) {
  if (s.mcp) return "L'agent " + s.mcp.agent + " proposa " + s.mcp.accio + (s.mcp.recurs ? " sobre " + s.mcp.recurs : "");
  if (s.fitxers) {
    const fx = e.fitxers || {};
    return plural(s.fitxers.fitxers, "fitxer nou o canviat", "fitxers nous o canviats") + " per copiar";
  }
  if (s.tipus === "activa") return "Un brot nou espera que l'activis";
  if (s.tipus === "germina") return "Un brot nou espera el teu sí per néixer";
  return "Una acció (" + s.tipus + ") espera el teu sí";
}

// ---------- Aprova / Denega ----------
function botonsDecisio(s, e, fosc) {
  const grup = el("div", null, "botons");
  const a = el("button", s.fitxers ? "Aprova la còpia" : "Aprova", "boto" + (fosc ? " blanc" : ""));
  a.type = "button";
  let res = null;
  a.onclick = () => accio(
    async () => (res = await api("/api/aprova", { solicitud: s.id, decisio: "aprova" })),
    () => s.fitxers ? (res && res.copia_feta ? "Fet: còpia aplicada" : "Aprovat: la còpia es farà a la propera comprovació") : s.mcp ? "Aprovat: l'agent " + s.mcp.agent + " ho veurà quan consulti l'estat" : "Aprovat: es farà tot seguit",
  );
  const d = el("button", "Rebutja", "boto rebutja " + (fosc ? "vora-blanc" : "vora"));
  d.type = "button";
  d.onclick = () => accio(() => api("/api/aprova", { solicitud: s.id, decisio: "denega" }), "Rebutjat: no es farà res");
  if (e.aturat) { a.disabled = true; d.disabled = true; }
  grup.append(a, d);
  return grup;
}

function llistaRutes(f) {
  const ul = el("ul", null, "rutes");
  for (const x of f.mostra || []) {
    ul.append(el("li", x.ruta + " · " + mida(x.mida) + (x.substitueix ? " · substitueix la versió del destí" : " · nou")));
  }
  const mes = f.fitxers - (f.mostra || []).length;
  if (mes > 0) ul.append(el("li", "… i " + plural(mes, "més", "més"), "meta"));
  return ul;
}

function targetaPendent(s, e, fosc) {
  const t = el("div", null, "targeta-pendent");
  if (s.mcp) {
    t.append(fraseProposta(s.mcp));
    if (s.mcp.resum) {
      const r = el("p", null, "resum-proposta");
      r.append(document.createTextNode("Resum de l'agent: "), document.createTextNode(s.mcp.resum));
      t.append(r);
    }
    t.append(el("p", "L'agent no fa res fins que ho aprovis. Aprovar només li dona el sí: l'acció la fa l'agent.", "meta"));
    const dies = Number(s.caducitat_dia) - Number(e.dia);
    if (Number.isFinite(dies)) t.append(el("p", dies <= 0 ? "Caduca avui." : "Caduca d'aquí a " + plural(dies, "dia", "dies") + ".", "meta"));
    t.append(botonsDecisio(s, e, fosc));
    return t;
  }
  t.append(el("p", textPendent(s, e), "gran"));
  if (s.fitxers) {
    const fx = e.fitxers || {};
    const x = el("div", null, "xifres");
    const x1 = el("div", null, "xifra"); x1.append(el("div", s.fitxers.fitxers, "n"), el("div", s.fitxers.fitxers === 1 ? "fitxer" : "fitxers", "t"));
    const x2 = el("div", null, "xifra"); x2.append(el("div", mida(s.fitxers.bytes), "n"), el("div", "en total", "t"));
    x.append(x1, x2);
    t.append(x);
    if (fx.origen) t.append(el("p", nomCurt(fx.origen) + " → " + nomCurt(fx.desti), "rutes-sentit"));
    if (fx.origen) t.append(el("p", fx.origen + " → " + fx.desti, "meta"));
    t.append(llistaRutes(s.fitxers));
    t.append(el("p", "No es copia res fins que ho aprovis. Quan premis Aprova, la còpia es fa tot seguit.", "meta"));
  } else {
    t.append(el("p", s.cuc_id + " demana «" + s.tipus + "» a " + s.desti_id + ".", "meta"));
  }
  const dies = Number(s.caducitat_dia) - Number(e.dia);
  if (Number.isFinite(dies)) t.append(el("p", dies <= 0 ? "Caduca avui." : "Caduca d'aquí a " + plural(dies, "dia", "dies") + ".", "meta"));
  t.append(botonsDecisio(s, e, fosc));
  return t;
}

function resumUltimaCopia(e) {
  const c = e.fitxers && (e.fitxers.ultimes_copies || [])[0];
  if (!c) return null;
  let t = plural(c.copiats, "fitxer copiat", "fitxers copiats");
  if (c.saltats) t += ", " + plural(c.saltats, "saltat perquè havia canviat", "saltats perquè havien canviat");
  return t + " · " + mida(c.bytes) + (c.quan ? " · " + quan(c.quan) : "");
}

// ---------- Mode Gràfic: «Acció ara» ----------
function pintaAccio(e) {
  const cos = $("accio-cos");
  const caixa = $("accio");
  cos.replaceChildren();
  caixa.classList.remove("decisio", "aturat");
  const pend = pendents(e);
  const fetes = aprovadesPerFer(e);

  if (e.aturat) {
    caixa.classList.add("aturat");
    cos.append(el("h3", "Tot està aturat"));
    cos.append(el("p", "No es mira cap carpeta ni es copia res. Quan ho reprenguis, els brots aturats no es reactiven sols.", "suau"));
    const b = el("button", "Reprèn", "boto");
    b.type = "button";
    b.onclick = repren;
    const g = el("div", null, "botons"); g.append(b);
    cos.append(g);
    return;
  }

  // Element triat a l'empremta: ensenya'n el detall si no hi ha cap decisió pendent.
  if (!pend.length && seleccio) {
    const d = detallSeleccio(e, seleccio);
    if (d) { cos.append(...d); return; }
  }

  if (pend.length) {
    caixa.classList.add("decisio");
    cos.append(targetaPendent(pend[0], e, true));
    if (pend.length > 1) cos.append(el("p", "Després d'aquesta en queden " + plural(pend.length - 1, "més", "més") + " (mira-les a Fitxes).", "meta"));
    return;
  }

  if (fetes.length) {
    const f = fetes[0];
    cos.append(el("h3", f.fitxers ? "Còpia aprovada, pendent d'executar" : f.mcp ? "Proposta de " + f.mcp.agent + " aprovada" : "Aprovat, pendent d'executar"));
    if (f.mcp) {
      cos.append(fraseProposta(f.mcp));
      cos.append(el("p", "L'agent ho veurà quan consulti l'estat de la proposta.", "suau"));
      return;
    }
    if (f.fitxers) cos.append(el("p", plural(f.fitxers.fitxers, "fitxer", "fitxers") + " · " + mida(f.fitxers.bytes)));
    cos.append(el("p", avancat ? "Prem Pols ara i es farà." : "Es farà a la propera comprovació automàtica.", "suau"));
    const b = el("button", "Pols ara", "boto");
    b.type = "button";
    b.onclick = pols;
    const g = el("div", null, "botons"); g.append(b);
    cos.append(g);
    return;
  }

  cos.append(el("h3", "Tot al dia"));
  const fx = e.fitxers;
  if (fx) {
    cos.append(el("p", nomCurt(fx.origen) + " → " + nomCurt(fx.desti), "rutes-sentit"));
    if (avancat) cos.append(el("p", fx.brot_actiu ? "Hi ha un brot actiu que vigila la carpeta." : "Cap brot actiu no vigila la carpeta encara: no es proposarà cap còpia.", "suau"));
    const u = resumUltimaCopia(e);
    cos.append(el("p", u ? "Última còpia: " + u : "Encara no s'ha fet cap còpia.", "suau"));
  } else if (teOrganFitxers(e)) {
    cos.append(el("p", "Encara no fas còpia de cap carpeta. Tria quina carpeta vols tenir copiada.", "suau"));
  } else {
    cos.append(el("p", "Aquest node no té l'òrgan de fitxers locals: no pot vigilar carpetes.", "suau"));
  }
  const col = colisions(e);
  if (col.length) {
    const c = col[0];
    const a = el("p", null, "avis-col");
    a.append(document.createTextNode(plural(col.length, "fitxer tocat", "fitxers tocats") + " per més d'un agent: "), codi(c.fitxer), document.createTextNode(" (" + llistaAgents(c.agents) + ")"));
    cos.append(a);
    const b = el("button", "Mira l'auditoria", "boto vora");
    b.type = "button";
    b.onclick = () => { obrePestanya("reserves"); $("f-auditoria-sec").scrollIntoView({ block: "start", behavior: "smooth" }); };
    const g = el("div", null, "botons"); g.append(b);
    cos.append(g);
  }
  if (teOrganFitxers(e)) {
    const b = el("button", fx ? "Canvia la carpeta" : "Configura carpeta", "boto vora");
    b.type = "button";
    b.onclick = () => { obrePestanya("carpetes"); if (avancat) obreFormulari(); else obreSelector(false); };
    const g = el("div", null, "botons"); g.append(b);
    cos.append(g);
  }
}

function detallSeleccio(e, sel) {
  const torna = el("button", "Torna a l'acció", "boto vora petit");
  torna.type = "button";
  torna.onclick = () => { seleccio = null; pinta(); };
  const g = el("div", null, "botons"); g.append(torna);
  if (sel.tipus === "carpeta" && e.fitxers) {
    const fx = e.fitxers;
    const out = [el("h3", "Carpeta vigilada"), el("p", nomCurt(fx.origen) + " → " + nomCurt(fx.desti), "rutes-sentit")];
    const dl = el("dl", null, "dades");
    dl.append(el("dt", "Origen"), el("dd", fx.origen), el("dt", "Destí"), el("dd", fx.desti));
    dl.append(el("dt", "Brot actiu"), el("dd", fx.brot_actiu ? "sí" : "cap encara"));
    out.push(dl);
    const u = resumUltimaCopia(e);
    out.push(el("p", u ? "Última còpia: " + u : "Encara no s'ha fet cap còpia.", "suau"));
    const b = el("button", "Canvia la carpeta", "boto");
    b.type = "button";
    b.onclick = () => obreFormulari();
    g.prepend(b);
    out.push(g);
    return out;
  }
  if (sel.tipus === "node") {
    const n = (e.nodes || []).find((x) => x.id === sel.id);
    if (!n) return null;
    const out = [el("h3", n.id + (n.local ? " (aquest node)" : ""))];
    out.push(el("p", n.local ? "El dispositiu on ets ara." : "Un altre dispositiu teu de la colònia.", "suau"));
    if (n.organs && n.organs.length) out.push(el("p", "Òrgans: " + n.organs.join(", "), "suau"));
    const bs = (e.brots || []).filter((b) => b.node_origen === n.id || b.node_desti === n.id);
    out.push(el("p", bs.length ? plural(bs.length, "brot relacionat", "brots relacionats") + ": " + bs.map((b) => b.estat).join(", ") : "Cap brot relacionat.", "suau"));
    out.push(g);
    return out;
  }
  if (sel.tipus === "brot") {
    const b = (e.brots || []).find((x) => x.id === sel.id);
    if (!b) return null;
    const out = [el("h3", b.proposit || "Brot"), el("p", "Estat: " + estatBrot(b.estat), "suau")];
    out.push(el("p", b.node_origen + " → " + b.node_desti + " · " + (b.estat === "actiu" ? "li queden " + plural(b.ttl_dies, "dia", "dies") : "sense temps restant"), "suau"));
    if (b.motiu) out.push(el("p", b.motiu, "suau"));
    out.push(g);
    return out;
  }
  if (sel.tipus === "lease") {
    const l = leasesActius(e).find((x) => x.recurs === sel.id);
    if (!l) return null;
    const out = [el("h3", "Lease d'intent")];
    const dl = el("dl", null, "dades");
    dl.append(el("dt", "Recurs"), el("dd", l.recurs), el("dt", "Agent"), el("dd", l.agent));
    if (l.node) dl.append(el("dt", "Node"), el("dd", l.node + (l.remot ? " (remot)" : " (aquest node)")));
    dl.append(el("dt", "Propòsit"), el("dd", l.proposit || "—"), el("dt", "Reservat"), el("dd", textLease(l)));
    out.push(dl);
    out.push(el("p", "Mentre duri, cap altre agent no pot reclamar aquest recurs per la porta MCP.", "suau"));
    out.push(g);
    return out;
  }
  if (sel.tipus === "colisio") {
    const c = colisions(e).find((x) => x.repo + "\u0000" + x.fitxer === sel.id);
    if (!c) return null;
    const out = [el("h3", "Dos agents han tocat el mateix fitxer")];
    out.push(el("p", c.fitxer, "rutes-sentit"));
    out.push(el("p", "Hi han fet commits " + llistaAgents(c.agents) + " (" + plural(c.commits, "commit", "commits") + "). Revisa que els canvis no es contradiguin.", "suau"));
    if (c.lease_agent) out.push(el("p", "Ara mateix l'agent " + c.lease_agent + " té un lease sobre " + c.lease_recurs + ".", "suau"));
    out.push(el("p", "Repositori: " + c.repo, "suau"));
    out.push(g);
    return out;
  }
  if (sel.tipus === "auditoria") {
    const a = auditoria(e);
    if (!a) return null;
    const out = [el("h3", "Auditoria d'agents")];
    out.push(...resumAuditoria(a, false));
    out.push(g);
    return out;
  }
  return null;
}

function estatBrot(s) {
  return { actiu: "actiu", quarantena: "en quarantena", completat: "completat", caducat: "caducat", aturat: "aturat" }[s] || s;
}

// ---------- Mode Gràfic: l'empremta ----------
// Dibuix fidel al lliurament 19: anells concèntrics amb un contorn orgànic de
// nou punts (sempre el mateix per a cada node), la taca que ho envolta tot i
// etiquetes blanques amb el nom i què hi passa. Negre = aquí hi ha el que
// espera el teu sí. Cap línia no simula activitat: cada anell és una dada real.
const TAU = Math.PI * 2;
const r1 = (n) => Math.round(n * 10) / 10;

function llavor(s) {
  let h = 2166136261;
  for (const ch of String(s)) { h ^= ch.codePointAt(0); h = Math.imul(h, 16777619) >>> 0; }
  return h >>> 0;
}
function criteriDe(s) {
  let h = llavor(s) || 1;
  const c = [];
  for (let i = 0; i < 9; i++) { h ^= h << 13; h >>>= 0; h ^= h >>> 17; h ^= h << 5; h >>>= 0; c.push(h % 101); }
  return c;
}
function contorn(criteri, amp) {
  const n = 9, a = criteri.map((v) => 1 + ((v - 50) / 50) * amp);
  return (t) => {
    const u = ((((t / TAU) % 1) + 1) % 1) * n, i = Math.floor(u), f = u - i, p = (j) => a[(i + j + n) % n];
    return 0.5 * (2 * p(0) + (p(1) - p(-1)) * f + (2 * p(-1) - 5 * p(0) + 4 * p(1) - p(2)) * f * f + (3 * p(0) - p(-1) - 3 * p(1) + p(2)) * f * f * f);
  };
}
function tancat(p) {
  let d = "";
  const n = p.length;
  for (let i = 0; i < n; i++) {
    const a = p[(i - 1 + n) % n], b = p[i], c = p[(i + 1) % n], e = p[(i + 2) % n];
    if (!i) d += "M" + r1(b[0]) + " " + r1(b[1]);
    d += "C" + r1(b[0] + (c[0] - a[0]) / 6) + " " + r1(b[1] + (c[1] - a[1]) / 6) + " " + r1(c[0] - (e[0] - b[0]) / 6) + " " + r1(c[1] - (e[1] - b[1]) / 6) + " " + r1(c[0]) + " " + r1(c[1]);
  }
  return d + "Z";
}
function anell(p, f, r) {
  const o = [];
  for (let i = 0; i < 36; i++) {
    const t = (i / 36) * TAU, m = 1 + (f(t) - 1) * Math.min(1, 0.35 + r / 110);
    o.push([p.x + Math.cos(t) * r * m, p.y + Math.sin(t) * r * m]);
  }
  return tancat(o);
}

const PAL = {
  viu: { a: ["#073a36", "#0a4a45", "#0c5a54", "#0b6b64", "#08786f", "#067d75"], l: "#4fd8cf", ext: "#ffffff", nucli: "#0b0b0b", mem: ["#14aba2", "#2bb4ac", "#45bfb7"] },
  calma: { a: ["#067d75", "#00938b", "#00a39a", "#2bb4ac", "#58c5be", "#8ad7d1"], l: "#e2faf8", ext: "#ffffff", nucli: "#073a36", mem: ["#e3eeee", "#d3f1ee", "#bdeae6"] },
  troballa: { a: ["#0b0b0b", "#0b0b0b", "#0b0b0b", "#0b0b0b", "#0b0b0b", "#0b0b0b"], l: "#2e7f7a", ext: "#0b0b0b", nucli: "#ffffff", mem: null },
  pausa: { a: ["#7d8088", "#8a8d95", "#989ba2", "#a6a9af", "#b4b7bc", "#c6c8cd"], l: "#e3e5e8", ext: "#f4f5f6", nucli: "#5d6168", mem: ["#d6d9de", "#cdd1d6", "#c3c7cd"] },
  blanc: { a: ["#d3f1ee", "#d3f1ee", "#d3f1ee", "#d3f1ee", "#d3f1ee", "#d3f1ee"], l: "#00857d", ext: "#d3f1ee", nucli: "#0b0b0b", mem: null },
};

// Una empremta: el nucli i, cap a fora, una banda per cada grup de dades
// (bandes = [[quantes línies, és l'última?], ...]).
function dibuixaEmpremta(g, p, f, pal, bandes) {
  const q = PAL[pal];
  const gruixos = bandes.map(([n]) => 7 + Math.min(Math.max(n, 0), 12) * 4.2);
  let R = p.nucli + gruixos.reduce((a, b) => a + b, 0);
  p.radi = R;
  for (let d = bandes.length - 1; d >= 0; d--) {
    const dins = R - gruixos[d];
    g.append(svg("path", { d: anell(p, f, R), fill: d === bandes.length - 1 ? q.ext : q.a[d % q.a.length] }));
    const n = Math.min(Math.max(bandes[d][0], 0), 12);
    let l = "";
    for (let c = 1; c <= n; c++) l += anell(p, f, dins + (c * gruixos[d]) / (n + 1));
    if (l) g.append(svg("path", { d: l, fill: "none", stroke: q.l, "stroke-width": 1.2 }));
    R = dins;
  }
  g.append(svg("path", { d: anell(p, f, p.nucli), fill: q.nucli }));
}

function amplada(text, midaFont) { return String(text).length * midaFont * 0.56; }

function escapca(t, n) { t = String(t); return t.length > n ? t.slice(0, n - 1) + "…" : t; }

// Etiqueta blanca (negra si espera el teu sí) amb el nom i, a sota, què hi passa.
// Tota etiqueta blanca es toca (lliurament 19, v0.2). També es pot tocar l'empremta.
function etiqueta(g, x, y, nom, estatTxt, pendent, accio, emp) {
  const fs = 15, max = 24;
  const t1 = escapca(nom, max), t2 = estatTxt ? escapca(estatTxt, max + 4) : "";
  const w = Math.max(amplada(t1, fs), amplada(t2, fs)) + 44, h = t2 ? 50 : 36;
  const grup = svg("g", { class: "element" + (pendent ? " pendent" : ""), tabindex: "0", role: "button" });
  if (emp) {
    grup.append(svg("path", { class: "zona", d: anell(emp, contorn(criteriDe(emp.id || nom), 0.2), emp.radi + 8) }));
  }
  const et = svg("g", { class: "etq" + (pendent ? " pendent" : "") });
  et.append(svg("rect", { x: r1(x - w / 2), y: r1(y), width: r1(w), height: h, rx: t2 ? 16 : 18 }));
  const tx = svg("text", { x: r1(x - 8), y: r1(y + (t2 ? 21 : 23)), "font-size": fs, "text-anchor": "middle" });
  tx.textContent = t1;
  et.append(tx);
  if (t2) {
    const t2e = svg("text", { x: r1(x - 8), y: r1(y + 40), "font-size": 14, "text-anchor": "middle", "font-weight": 500, class: "sub" });
    t2e.textContent = t2;
    et.append(t2e);
  }
  const fx = x + w / 2 - 17, fy = y + h / 2;
  et.append(svg("path", { d: "M" + r1(fx - 3) + " " + r1(fy - 5) + "l5 5-5 5", fill: "none", "stroke-width": 2, "stroke-linecap": "round", "stroke-linejoin": "round", class: "fletxa" }));
  grup.append(et);
  const tit = svg("title", {}); tit.textContent = nom + (estatTxt ? " · " + estatTxt : "");
  grup.append(tit);
  grup.setAttribute("aria-label", nom + (estatTxt ? " · " + estatTxt : ""));
  grup.addEventListener("click", accio);
  grup.addEventListener("keydown", (ev) => { if (ev.key === "Enter" || ev.key === " ") { ev.preventDefault(); accio(); } });
  g.append(grup);
  return { w, h };
}

function vésAccio() {
  seleccio = null;
  pinta();
  const a = $("accio");
  a.scrollIntoView({ block: "nearest", behavior: "smooth" });
  a.focus({ preventScroll: true });
}

function pintaEmpremta(e) {
  const cont = $("escenari");
  cont.replaceChildren();
  const sit = situacio(e);
  const W = 640, H = 520;
  const s = svg("svg", { viewBox: "0 0 " + W + " " + H, role: "img" });
  const base = sit === "aturat" ? "pausa" : sit === "espera" ? "viu" : "calma";

  // Elements: aquest node al centre; al voltant, la carpeta vigilada, els altres nodes i els brots.
  const local = nodeLocal(e);
  const fx = e.fitxers;
  const pend = pendents(e);
  const pendFitxers = pend.find((p) => p.fitxers);
  const altres = (e.nodes || []).filter((n) => !n.local);
  const brots = (e.brots || []).filter((b) => b.estat === "actiu" || b.estat === "quarantena").slice(0, 4);
  const sat = [];
  if (fx) {
    const n = fx.proposta ? fx.proposta.fitxers : 0;
    sat.push({
      tipus: "carpeta", id: "carpeta", nom: nomCurt(fx.origen) + " → " + nomCurt(fx.desti),
      estat: pendFitxers ? plural(n, "fitxer espera el teu sí", "fitxers esperen el teu sí") : (fx.proposta && fx.proposta.estat === "aprovada" ? "còpia aprovada" : "vigilada"),
      pendent: !!pendFitxers, bandes: [[(fx.ultimes_copies || []).length], [n]], pal: pendFitxers ? "troballa" : null,
    });
  }
  if (sit === "aturat") brots.push(...(e.brots || []).filter((b) => b.estat === "aturat").slice(0, 2));
  for (const b of brots) {
    const espera = pend.some((p) => !p.fitxers && p.cuc_id === b.id);
    sat.push({ tipus: "brot", id: b.id, nom: "Brot: " + (b.proposit || "sense propòsit"), estat: espera ? "espera el teu sí" : estatBrot(b.estat), pendent: espera, bandes: [[b.profunditat], [Math.min(b.ttl_dies, 12)]], pal: espera ? "troballa" : b.estat === "quarantena" ? "blanc" : null });
  }
  for (const n of altres.slice(0, 3)) {
    const bs = (e.brots || []).filter((b) => b.node_origen === n.id || b.node_desti === n.id);
    sat.push({ tipus: "node", id: n.id, nom: n.id, estat: "dispositiu teu", bandes: [[bs.filter((b) => b.estat === "actiu").length], [bs.length]], pal: null });
  }
  // PR 9: propostes MCP pendents, col·lisions entre agents i leases d'intents actius.
  const pendMCP = pend.filter((p) => p.mcp);
  for (const p of pendMCP) {
    sat.push({ tipus: "mcp", id: p.id, nom: "Agent " + p.mcp.agent, estat: "proposa " + p.mcp.accio, pendent: true, bandes: [[1], [0]], pal: "troballa" });
  }
  const cols = colisions(e);
  for (const c of cols) {
    sat.push({ tipus: "colisio", id: c.repo + "\u0000" + c.fitxer, nom: "Col·lisió: " + nomCurt(c.fitxer), estat: llistaAgents(c.agents), pendent: false, bandes: [[c.agents.length], [Math.min(c.commits, 12)]], pal: "blanc", alerta: true });
  }
  for (const l of leasesActius(e)) {
    sat.push({ tipus: "lease", id: l.recurs, nom: "Lease: " + l.agent, estat: nomCurt(l.recurs), pendent: false, bandes: [[1], [0]], pal: null });
  }
  // Els que esperen el teu sí, primer i més a prop de «Acció ara» (a la dreta); després, les col·lisions.
  sat.sort((a, b) => Number(!!b.pendent) - Number(!!a.pendent) || Number(!!b.alerta) - Number(!!a.alerta));
  sat.splice(5);

  const cx = W / 2, cy = 200;
  const centre = { x: cx, y: cy, nucli: 28 };
  const llocs = {
    1: [[cx, cy + 10]],
    2: [[500, cy], [140, cy]],
    3: [[522, 300], [118, 300], [320, 92]],
    4: [[500, 92], [140, 92], [500, 312], [140, 312]],
    5: [[528, 190], [112, 190], [490, 330], [150, 330], [320, 80]],
  };
  if (sat.length === 1) { centre.x = 190; }
  const pos = llocs[Math.min(sat.length, 5)] || [];
  sat.forEach((p, i) => {
    const [x, y] = pos[i] || [cx, cy];
    if (sat.length === 1) { p.x = 450; p.y = cy + 10; } else { p.x = x; p.y = y; }
    p.nucli = 15;
  });

  // La taca que ho envolta tot (l'organisme). Tres corbes suaus al voltant del conjunt.
  const mem = PAL[base].mem;
  const tots = [centre, ...sat];
  const mx = tots.reduce((a, p) => a + p.x, 0) / tots.length, my = tots.reduce((a, p) => a + p.y, 0) / tots.length;
  const ext = Math.max(...tots.map((p) => Math.hypot(p.x - mx, p.y - my))) + 120;
  [1, 0.84, 0.68].forEach((k, i) => {
    const f = contorn(criteriDe(local.id), 0.12);
    const pts = [];
    for (let j = 0; j < 48; j++) {
      const t = (j / 48) * TAU, m = f(t);
      pts.push([mx + Math.cos(t) * ext * k * m * 1.25, my + Math.sin(t) * ext * k * m * 0.8]);
    }
    s.append(svg("path", { d: tancat(pts), fill: mem[i] }));
  });

  const descripcions = [];
  const dibuixa = (p, esCentre) => {
    const f = contorn(criteriDe(esCentre ? local.id : p.id), 0.2);
    const pal = sit === "aturat" ? "pausa" : p.pal || (esCentre ? (sit === "espera" ? "viu" : "calma") : "blanc");
    const g = svg("g", {});
    dibuixaEmpremta(g, p, f, pal, p.bandes);
    s.append(g);
  };

  // Centre: aquest node. Anells: brots actius i entrades del registre (fins a 12 línies cadascun).
  const actius = (e.brots || []).filter((b) => b.estat === "actiu").length;
  centre.bandes = [[actius], [e.entrades_registre || 0]];
  centre.pal = null;
  dibuixa(centre, true);
  for (const p of sat) dibuixa(p, false);

  // Selecció: anell puntejat al voltant de l'element triat.
  const triat = seleccio && (seleccio.tipus === "node" && seleccio.id === local.id ? centre : sat.find((p) => p.tipus === seleccio.tipus && p.id === seleccio.id));
  if (triat) s.append(svg("path", { d: anell(triat, contorn(criteriDe(triat.id || local.id), 0.2), triat.radi + 12), class: "tria" + (sit === "espera" ? " blanc" : "") }));

  // Etiquetes sota cada empremta (mai damunt de les línies), sense encavalcar-se.
  const tria = (p) => () => {
    if (p.pendent) { vésAccio(); return; }
    seleccio = seleccio && seleccio.tipus === p.tipus && seleccio.id === p.id ? null : { tipus: p.tipus, id: p.id };
    pinta();
    $("accio").focus({ preventScroll: true });
  };
  const posades = [];
  const posa = (p, nom, est, pendent, accio) => {
    const t1 = escapca(nom, 24), t2 = est ? escapca(est, 28) : "";
    const w = Math.max(amplada(t1, 15), amplada(t2, 14)) + 44, h = t2 ? 50 : 36;
    let x = Math.max(w / 2 + 6, Math.min(W - w / 2 - 6, p.x));
    let y = p.y + p.radi + 12;
    for (let intents = 0; intents < 12; intents++) {
      const xoca = posades.find((q) => Math.abs(q.x - x) < (q.w + w) / 2 + 6 && y < q.y + q.h + 6 && q.y < y + h + 6);
      if (!xoca) break;
      y = xoca.y + xoca.h + 6;
    }
    posades.push({ x, y, w, h });
    etiqueta(s, x, y, nom, est, pendent, accio, p);
  };
  const elements = [{ p: centre, nom: local.id, est: "aquest node", pendent: false, accio: () => { seleccio = { tipus: "node", id: local.id }; pinta(); } },
    ...sat.map((p) => ({ p, nom: p.nom, est: p.estat, pendent: !!p.pendent && sit !== "aturat", accio: tria(p) }))];
  elements.sort((a, b) => a.p.y - b.p.y);
  for (const x of elements) { posa(x.p, x.nom, x.est, x.pendent, x.accio); descripcions.push(x.nom + ": " + x.est); }
  const alcada = Math.max(...posades.map((q) => q.y + q.h)) + 24;
  s.setAttribute("viewBox", "0 0 " + W + " " + alcada);
  if (sit === "aturat") {
    const t = svg("text", { x: W / 2, y: 30, "text-anchor": "middle", "font-size": 18, "font-weight": 700, fill: "#5d6168" });
    t.textContent = "En pausa";
    s.append(t);
  }
  const desc = svg("desc", {});
  desc.textContent = "Empremta del node. " + descripcions.join(". ") + ".";
  s.append(desc);
  cont.append(s);

  const ll = $("llegenda");
  ll.replaceChildren();
  const item = (cls, txt) => { const li = el("li"); li.append(el("span", null, "mostra " + cls), document.createTextNode(txt)); return li; };
  if (sit === "aturat") ll.append(item("gris", "gris: tot està aturat"));
  else {
    ll.append(item("negre", "negre: espera el teu sí"));
  }
  ll.append(item("blanc", "toca una etiqueta per veure'n el detall"));
}

function pintaFrase(e) {
  const f = $("frase");
  const pend = pendents(e);
  const n = (e.nodes || []).length;
  if (e.aturat) f.textContent = "Tot està aturat.";
  else if (pend.length === 1) f.textContent = pend[0].mcp ? "L'agent " + pend[0].mcp.agent + " espera el teu sí." : pend[0].fitxers ? plural(pend[0].fitxers.fitxers, "fitxer espera", "fitxers esperen") + " el teu sí." : "Una cosa espera el teu sí.";
  else if (pend.length > 1) f.textContent = plural(pend.length, "cosa espera", "coses esperen") + " el teu sí.";
  else if (aprovadesPerFer(e).length && aprovadesPerFer(e).every((x) => x.mcp)) f.textContent = "Proposta aprovada. L'agent ho veurà quan en consulti l'estat.";
  else if (aprovadesPerFer(e).length) f.textContent = avancat ? "Aprovat. Prem Pols ara per fer-ho." : "Aprovat. Es farà a la propera comprovació automàtica.";
  else if (colisions(e).length) f.textContent = plural(colisions(e).length, "fitxer tocat", "fitxers tocats") + " per més d'un agent.";
  else if (e.fitxers) f.textContent = "Tot al dia.";
  else f.textContent = "Els teus assistents d'IA i la memòria compartida, en aquest ordinador.";
}

// ---------- Mode Fitxes ----------
function pintaFitxes(e) {
  const pend = pendents(e);
  const fetes = aprovadesPerFer(e);
  const sec = $("f-pendents-sec");
  const fp = $("f-pendents");
  fp.replaceChildren();
  sec.hidden = !(pend.length || fetes.length);
  for (const s of pend) fp.append(targetaPendent(s, e, true));
  for (const s of fetes) {
    const t = el("div", null, "targeta-pendent");
    if (s.mcp) {
      t.append(el("p", "Proposta de " + s.mcp.agent + " aprovada", "gran"));
      t.append(fraseProposta(s.mcp));
      t.append(el("p", "L'agent ho veurà quan consulti l'estat de la proposta.", "meta"));
      fp.append(t);
      continue;
    }
    t.append(el("p", s.fitxers ? "Còpia aprovada, pendent d'executar" : "Aprovat, pendent d'executar", "gran"));
    if (s.fitxers) t.append(el("p", plural(s.fitxers.fitxers, "fitxer", "fitxers") + " · " + mida(s.fitxers.bytes)));
    t.append(el("p", e.aturat ? "Tot està aturat: no es farà fins que ho reprenguis." : avancat ? "Prem Pols ara i es farà." : "Es farà a la propera comprovació automàtica.", "meta"));
    fp.append(t);
  }
  $("f-pendents-titol").textContent = pend.length ? "Pendents del teu sí" : fetes.length && fetes.every((x) => x.mcp) ? "Propostes aprovades" : "Aprovat, pendent d'executar";

  // Carpetes vigilades
  const fc = $("f-carpetes");
  fc.replaceChildren();
  const fx = e.fitxers;
  const form = $("form-vigila");
  if (fx) {
    fc.append(el("p", nomCurt(fx.origen) + " → " + nomCurt(fx.desti), "sentit"));
    const dl = el("dl", null, "dades");
    dl.append(el("dt", "Origen"), el("dd", fx.origen), el("dt", "Destí"), el("dd", fx.desti));
    dl.append(el("dt", "Brot actiu"), el("dd", e.aturat ? "cap: tot està aturat" : fx.brot_actiu ? "sí, vigila la carpeta a cada pols" : "cap encara"));
    fc.append(dl);
    fc.append(el("h3", "Últimes còpies aprovades"));
    const ul = el("ul", null, "llista");
    for (const k of fx.ultimes_copies || []) {
      const li = el("li");
      let t = plural(k.copiats, "fitxer copiat", "fitxers copiats");
      if (k.saltats) t += ", " + plural(k.saltats, "saltat perquè havia canviat", "saltats perquè havien canviat");
      li.append(el("div", t + " · " + mida(k.bytes)));
      li.append(el("div", quan(k.quan), "meta"));
      if (k.rutes && k.rutes.length) li.append(el("div", k.rutes.join(", "), "meta"));
      ul.append(li);
    }
    if (!ul.children.length) ul.append(el("li", "cap còpia encara", "meta"));
    fc.append(ul);
    if (teOrganFitxers(e)) {
      const g = el("div", null, "botons");
      const c = el("button", "Canvia la carpeta", "boto vora petit");
      c.type = "button";
      c.onclick = () => obreFormulari(true);
      const tr = el("button", "Deixa de vigilar", "boto vora petit");
      tr.type = "button";
      tr.onclick = () => {
        if (confirm("Deixar de vigilar aquesta carpeta? Les còpies ja fetes no s'esborren.")) {
          accio(() => api("/api/vigila", { treu: true }), "Carpeta vigilada treta");
        }
      };
      g.append(c, tr);
      fc.append(g);
    }
  } else if (teOrganFitxers(e)) {
    fc.append(el("p", "Encara no vigiles cap carpeta. Tria'n una d'origen i una de destí: a cada pols, si hi ha fitxers nous o canviats, et demanarà el sí abans de copiar-los."));
    if (!formulariObert) {
      const b = el("button", "Configura carpeta", "boto");
      b.type = "button";
      b.onclick = () => obreFormulari(true);
      const g = el("div", null, "botons"); g.append(b);
      fc.append(g);
    }
  } else {
    fc.append(el("p", "Aquest node no té l'òrgan de fitxers locals (fitxers_locals): no pot vigilar carpetes.", "meta"));
  }
  form.hidden = !(formulariObert && teOrganFitxers(e));
  $("form-titol").textContent = fx ? "Canvia la carpeta vigilada" : "Vigila una carpeta";
  $("b-cancela").hidden = false;
  if (fx) {
    if (!$("in-origen").value && document.activeElement !== $("in-origen")) $("in-origen").placeholder = fx.origen;
    if (!$("in-desti").value && document.activeElement !== $("in-desti")) $("in-desti").placeholder = fx.desti;
  }

  pintaAgents(e);
  pintaAuditoria(e);

  // Brots i colònia
  const fb = $("f-brots");
  fb.replaceChildren();
  const nodes = el("ul", null, "llista");
  for (const n of e.nodes || []) {
    const li = el("li");
    li.append(el("strong", n.id), document.createTextNode(n.local ? " · aquest node" : " · dispositiu teu"));
    if (n.organs && n.organs.length) li.append(el("div", "Òrgans: " + n.organs.join(", "), "meta"));
    nodes.append(li);
  }
  fb.append(el("h3", "Dispositius"), nodes);

  const brots = el("ul", null, "llista");
  for (const b of e.brots || []) {
    const li = el("li");
    li.append(el("span", estatBrot(b.estat), "insig " + b.estat), el("strong", b.proposit || "brot"));
    li.append(el("div", b.node_origen + " → " + b.node_desti + (b.estat === "actiu" ? " · li queden " + plural(b.ttl_dies, "dia", "dies") : ""), "meta"));
    if (b.motiu) li.append(el("div", b.motiu, "meta"));
    const det = el("details");
    det.append(el("summary", "Detall tècnic"));
    det.append(el("div", "id " + b.id + " · pare " + b.pare_id + " · profunditat " + b.profunditat + " · " + b.direccio + " · caduca el dia " + b.caduca_dia, "tecnic"));
    if (b.coneixement && b.coneixement.length) det.append(el("div", "memòria: " + b.coneixement.map((k) => k.desti_id + " = " + k.resum_estat).join("; "), "tecnic"));
    li.append(det);
    brots.append(li);
  }
  if (!brots.children.length) brots.append(el("li", "cap brot", "meta"));
  fb.append(el("h3", "Brots"), brots);

  const det = el("details");
  det.append(el("summary", "Detall tècnic del node"));
  const dl = el("dl", null, "dades tecnic");
  dl.append(el("dt", "Propietari"), el("dd", e.propietari));
  dl.append(el("dt", "Cadena d'auditoria"), el("dd", "", null));
  dl.lastChild.append(el("span", e.cadena, "insig " + e.cadena));
  dl.append(el("dt", "Entrades del registre"), el("dd", e.entrades_registre));
  dl.append(el("dt", "Darrer pols"), el("dd", e.darrer_pols ? quan(e.darrer_pols) : "cap encara"));
  for (const s of e.aprovacions_pendents || []) dl.append(el("dt", "sol·licitud"), el("dd", s.id + " · " + s.tipus));
  det.append(dl);
  fb.append(det);
}

// ---------- Mode Fitxes: agents, leases i auditoria (PR 9) ----------
function pintaAgents(e) {
  const fa = $("f-agents");
  fa.replaceChildren();
  const m = mcpDe(e);
  const ls = leasesActius(e);
  if (!m) {
    fa.append(el("p", "Cap agent no s'ha connectat encara a la porta MCP d'aquest node (xen-node mcp). Quan un agent de qualsevol LLM hi desi memòria, reclami un lease o et proposi una acció, ho veuràs aquí.", "meta"));
    return;
  }
  fa.append(el("h3", "Leases d'intents actius"));
  const ul = el("ul", null, "llista");
  for (const l of ls) {
    const li = el("li");
    li.append(el("strong", l.agent), document.createTextNode(" té reservat "), codi(l.recurs));
    const nodeTxt = l.remot && l.node ? " · node " + l.node + " (remot)" : "";
    li.append(el("div", textLease(l) + nodeTxt + (l.proposit ? " · " + l.proposit : ""), "meta"));
    ul.append(li);
  }
  if (!ls.length) ul.append(el("li", "cap lease actiu: cap agent no té cap recurs reservat ara mateix", "meta"));
  fa.append(ul);

  fa.append(el("h3", "Memòria compartida"));
  fa.append(el("p", m.memoria_entrades ? plural(m.memoria_entrades, "entrada desada", "entrades desades") + " pels teus agents." : "Encara no hi ha cap entrada."));
  if ((m.memoria_recent || []).length) {
    const um = el("ul", null, "llista");
    for (const x of m.memoria_recent) {
      const li = el("li");
      const origTxt = x.node_origen && x.node_origen !== e.node ? " · " + x.node_origen : "";
      li.append(codi(x.clau), document.createTextNode(" · " + x.autor + origTxt + (x.actualitzat ? " · " + quan(x.actualitzat) : "")));
      um.append(li);
    }
    fa.append(el("p", "Últimes entrades (només la clau i qui la va desar):", "meta"), um);
  }

  if ((m.propostes_recents || []).length) {
    fa.append(el("h3", "Últimes propostes dels agents"));
    const up = el("ul", null, "llista");
    const ESTAT = { aprovada: "aprovada", denegada: "denegada", caducada: "caducada", feta: "feta", tancada: "tancada" };
    for (const p of m.propostes_recents) {
      const li = el("li");
      li.append(el("span", ESTAT[p.estat] || p.estat || "", "insig " + (p.estat || "")), el("strong", p.agent), document.createTextNode(" · "), codi(p.accio));
      if (p.recurs) li.append(document.createTextNode(" sobre "), codi(p.recurs));
      if (p.resum) li.append(el("div", p.resum, "meta"));
      up.append(li);
    }
    fa.append(up);
  }
}

function resumAuditoria(a) {
  const out = [];
  for (const r of (a && a.repos) || []) {
    const caixa = el("div", null, "repo-auditat");
    const nom = el("p", null, "sentit");
    nom.append(el("strong", nomCurt(r.repo)));
    if (r.branca) nom.append(document.createTextNode(" · branca " + r.branca));
    caixa.append(nom, el("p", r.repo, "meta"));
    if (r.error) {
      caixa.append(el("p", "No s'ha pogut llegir aquest repositori.", "error"));
      out.push(caixa);
      continue;
    }
    const cols = r.colisions || [];
    if (cols.length) {
      for (const c of cols) {
        const d = el("div", null, "colisio");
        const t = el("strong");
        t.append(document.createTextNode("⚠ "), codi(c.fitxer));
        d.append(t);
        d.append(el("div", "Tocat per " + llistaAgents(c.agents) + " · " + plural(c.commits, "commit", "commits")));
        if (c.lease_agent) d.append(el("div", "Ara l'agent " + c.lease_agent + " té un lease sobre aquest recurs.", "meta"));
        caixa.append(d);
      }
    } else {
      caixa.append(el("p", "Cap fitxer tocat per més d'un agent."));
    }
    caixa.append(el("p", r.commits ? plural(r.commits, "commit recent", "commits recents") + " (últims 7 dies, màxim 20)" : "Cap commit als últims 7 dies.", "meta"));
    if ((r.activitat || []).length) {
      const max = Math.max(...r.activitat.map((x) => x.commits));
      const ul = el("ul", null, "barres");
      for (const x of r.activitat) {
        const li = el("li");
        const b = el("div", null, "barra");
        const fill = el("span");
        // Amplada per classes de 10 en 10 % (sense estils en línia, per la CSP).
        fill.className = "ample-" + Math.max(1, Math.round((x.commits / max) * 10));
        b.append(fill);
        li.append(el("span", nomAgent(x.agent)), b, el("span", plural(x.commits, "commit", "commits")));
        ul.append(li);
      }
      caixa.append(ul);
    }
    if ((r.commits_recents || []).length) {
      const det = el("details");
      det.append(el("summary", "Últims commits"));
      const uc = el("ul", null, "llista");
      for (const c of r.commits_recents) {
        const li = el("li");
        li.append(el("span", llistaAgents(c.agents), "insig"), document.createTextNode(c.assumpte));
        li.append(el("div", plural(c.fitxers, "fitxer", "fitxers") + (c.quan ? " · " + quan(c.quan) : ""), "meta"));
        uc.append(li);
      }
      det.append(uc);
      caixa.append(det);
    }
    out.push(caixa);
  }
  return out;
}

function pintaAuditoria(e) {
  const fa = $("f-auditoria");
  fa.replaceChildren();
  const a = auditoria(e);
  const form = $("form-audita");
  if (a && (a.repos || []).length) {
    if (a.colisions) {
      const p = el("p", null, "avis-col");
      p.textContent = plural(a.colisions, "fitxer tocat", "fitxers tocats") + " per més d'un agent: revisa'ls.";
      fa.append(p);
    }
    fa.append(...resumAuditoria(a, true));
    const g = el("div", null, "botons");
    if (!formulariAuditaObert) {
      const b = el("button", "Afegeix un repositori", "boto vora petit");
      b.type = "button";
      b.onclick = () => obreFormulariAudita();
      g.append(b);
    }
    for (const r of a.repos) {
      const tr = el("button", "Deixa d'auditar " + nomCurt(r.repo), "boto vora petit");
      tr.type = "button";
      tr.onclick = () => {
        if (confirm("Deixar d'auditar " + nomCurt(r.repo) + "? El repositori no es modifica.")) {
          accio(() => api("/api/audita", { repo: r.repo, treu: true }), "Repositori tret de l'auditoria");
        }
      };
      g.append(tr);
    }
    fa.append(g);
  } else {
    fa.append(el("p", "Encara no audites cap repositori. Afegeix-ne un i veuràs quins agents (Claude, Cursor, Codex, Grok, Copilot o tu) hi han fet commits i si dos agents han tocat el mateix fitxer. Només es llegeix: mai es modifica res."));
    if (!formulariAuditaObert) {
      const b = el("button", "Afegeix un repositori", "boto");
      b.type = "button";
      b.onclick = () => obreFormulariAudita();
      const g = el("div", null, "botons"); g.append(b);
      fa.append(g);
    }
  }
  form.hidden = !formulariAuditaObert;
}

function obreFormulariAudita() {
  formulariAuditaObert = true;
  pinta();
  $("form-audita").scrollIntoView({ block: "center", behavior: "smooth" });
  $("in-repo").focus({ preventScroll: true });
}

function errorFormulariAudita(t) {
  const x = $("form-audita-error");
  x.textContent = t || "";
  x.hidden = !t;
}

// ---------- pintat general ----------
function pinta() {
  const e = estat;
  if (!e) return;
  const sit = situacio(e);
  document.body.className = "estat-" + sit + (avancat ? " avancat" : "");
  $("nom-node").textContent = avancat ? e.node : "El meu ordinador";
  const p = $("pastilla");
  const pend = pendents(e);
  p.className = "pastilla " + sit;
  p.textContent = sit === "aturat" ? "Aturat" : sit === "espera" ? "Esperen la teva aprovació" + (pend.length > 1 ? " (" + pend.length + ")" : "") : "Tot bé" + (e.darrer_pols ? " · Última comprovació " + quan(e.darrer_pols) : "");
  $("aturada").hidden = !e.aturat;
  $("b-atura").hidden = !!e.aturat;
  pintaFrase(e);
  pintaEmpremta(e);
  pintaAccio(e);
  pintaFitxes(e);
}

async function refresca() {
  try {
    estat = await api("/api/estat");
    pinta();
  } catch (err) {
    avis("No s'ha pogut llegir l'estat: " + err.message, "error");
  }
}

async function accio(fn, ok) {
  if (ocupat) return null;
  ocupat = true;
  let res = null;
  try {
    res = await fn();
    avis(typeof ok === "function" ? ok(res) : ok);
  } catch (err) {
    avis("No s'ha pogut fer: " + err.message, "error");
  }
  ocupat = false;
  await refresca();
  return res;
}

function pols() {
  return accio(() => api("/api/pols", {}), (r) => {
    if (r && r.aturat) return "Pols fet: tot està aturat, no s'ha fet res";
    const f = r && r.fitxers;
    if (f && (f.estat === "copiat" || f.estat === "copiat_aturat")) {
      let t = plural(f.copiats, "fitxer copiat", "fitxers copiats");
      if (f.saltats) t += ", " + plural(f.saltats, "saltat perquè havia canviat", "saltats perquè havien canviat");
      return t;
    }
    if (f && f.estat === "proposta_nova") return "Pols fet: " + plural(f.fitxers, "fitxer nou o canviat espera", "fitxers nous o canviats esperen") + " el teu sí";
    if (f && f.estat === "proposta_pendent") return "Pols fet: encara hi ha una còpia que espera el teu sí";
    if (f && f.estat === "res_a_copiar") return "Pols fet: cap fitxer nou, tot al dia";
    if (f && f.estat === "sense_brot_actiu") return "Pols fet: cap brot actiu no vigila la carpeta";
    if (f && f.estat === "carpeta_no_disponible") return "Pols fet: no s'ha pogut llegir la carpeta vigilada";
    if (r && r.brots_rebuts) return "Pols fet: " + plural(r.brots_rebuts, "brot rebut", "brots rebuts");
    if (r && r.brots_activats) return "Pols fet: " + plural(r.brots_activats, "brot activat", "brots activats");
    return "Pols fet";
  });
}

function repren() {
  if (confirm("Reprendre la colònia? Els brots aturats no es reactiven.")) accio(() => api("/api/repren", {}), "Colònia represa");
}

function obreFormulari(queda) {
  formulariObert = true;
  obrePestanya("carpetes");
  pinta();
  const f = $("form-vigila");
  f.scrollIntoView({ block: "center", behavior: "smooth" });
  $("in-origen").focus({ preventScroll: true });
}

function errorFormulari(t) {
  const x = $("form-error");
  x.textContent = t || "";
  x.hidden = !t;
}

window.addEventListener("DOMContentLoaded", () => {
  const m = llegeixMode();
  aplicaMode("fitxes");
  aplicaAvancat(llegeixAvancat());
  $("mode-grafic").onclick = () => { aplicaMode("grafic"); desaMode("grafic"); };
  $("mode-fitxes").onclick = () => { aplicaMode("fitxes"); desaMode("fitxes"); };
  $("b-pols").onclick = pols;
  $("b-atura").onclick = () => {
    if (confirm("Pausar la coordinació (Atura tot)? Cap còpia ni cap sí als assistents fins que ho reprenguis.")) accio(() => api("/api/atura-tot", {}), "Coordinació pausada: res no es fa fins que ho reprenguis");
  };
  $("b-repren").onclick = repren;
  $("b-cancela").onclick = () => { formulariObert = false; errorFormulari(""); pinta(); };
  $("form-vigila").addEventListener("submit", async (ev) => {
    ev.preventDefault();
    errorFormulari("");
    const origen = $("in-origen").value.trim(), desti = $("in-desti").value.trim();
    if (!origen || !desti) { errorFormulari("Escriu la ruta completa de l'origen i del destí."); return; }
    try {
      estat = await api("/api/vigila", { origen, desti });
      formulariObert = false;
      $("in-origen").value = "";
      $("in-desti").value = "";
      avis("Carpeta desada. Si hi ha fitxers nous, et demanarem el sí.");
      pinta();
    } catch (err) {
      const m = err.message || "";
      errorFormulari(
        m.includes("organ") ? "Aquest node no té l'òrgan de fitxers locals." :
        m.includes("carpeta") ? "No s'han acceptat les carpetes: han d'existir, ser diferents, no ser l'una dins l'altra i no contenir la carpeta privada del node." :
        m.includes("absoluta") ? "Escriu la ruta completa (començant per / o per la lletra de la unitat)." :
        "No s'ha pogut desar: " + m);
    }
  });
  refresca();
  $("b-cancela-audita").onclick = () => { formulariAuditaObert = false; errorFormulariAudita(""); pinta(); };
  $("form-audita").addEventListener("submit", async (ev) => {
    ev.preventDefault();
    errorFormulariAudita("");
    const repo = $("in-repo").value.trim();
    if (!repo) { errorFormulariAudita("Escriu la ruta completa del repositori."); return; }
    try {
      estat = await api("/api/audita", { repo });
      formulariAuditaObert = false;
      $("in-repo").value = "";
      avis("Repositori afegit a l'auditoria d'agents.");
      pinta();
    } catch (err) {
      const m = err.message || "";
      errorFormulariAudita(
        m.includes("absoluta") ? "Escriu la ruta completa (començant per / o per la lletra de la unitat)." :
        m.includes("repositori") ? "No s'ha acceptat: ha de ser un repositori Git local i no pot contenir ni ser dins de la carpeta privada del node." :
        m.includes("massa") ? "Ja audites el màxim de repositoris." :
        "No s'ha pogut afegir: " + m);
    }
  });
  temporitzador = setInterval(() => { if (!ocupat && !formulariObert && !formulariAuditaObert) refresca(); else if (!ocupat) api("/api/estat").then((e) => { estat = e; /* no repintem mentre s'escriu el formulari */ }).catch(() => {}); }, 5000);
});

// ---------- PR 11: ús senzill per a persones no tècniques ----------
const CLAU_AVANCAT = "xen-node.avancat";
const CLAU_ASSISTENT = "xen-node.assistent-vist";

function llegeixAvancat() { try { return localStorage.getItem(CLAU_AVANCAT) === "1"; } catch (_) { return false; } }
function assistentVist() { try { return localStorage.getItem(CLAU_ASSISTENT) === "1"; } catch (_) { return false; } }
function marcaAssistentVist() { try { localStorage.setItem(CLAU_ASSISTENT, "1"); } catch (_) { /* sense localStorage */ } }

function aplicaAvancat(v) {
  avancat = !!v;
  document.body.classList.toggle("avancat", avancat);
  const c = $("mode-avancat");
  if (c) c.checked = avancat;
  try { localStorage.setItem(CLAU_AVANCAT, avancat ? "1" : "0"); } catch (_) { /* sense localStorage */ }
  if (estat) pinta();
}

function boto(text, cls, fn) {
  const b = el("button", text, "boto" + (cls ? " " + cls : ""));
  b.type = "button";
  b.onclick = fn;
  return b;
}

// «Acció ara» també a la vista de tasques (mateix contingut que a la vista visual).
function pintaAccioSimple() {
  const origen = $("accio-cos"), desti = $("accio-simple-cos");
  if (!origen || !desti) return;
  desti.replaceChildren(...Array.from(origen.childNodes).map((n) => n.cloneNode(true)));
  // Els clons no porten els escoltadors: es tornen a lligar pel text del botó.
  const orig = Array.from(origen.querySelectorAll("button"));
  Array.from(desti.querySelectorAll("button")).forEach((b, i) => { if (orig[i]) { b.onclick = orig[i].onclick; b.disabled = orig[i].disabled; } });
  $("accio-simple").className = $("accio").className;
}

// ---------- selector visual de carpetes ----------
let selector = { obert: false, ruta: "", triada: null, dades: null, error: "" };

async function carregaCarpetes(ruta) {
  selector.error = "";
  try {
    selector.dades = await api("/api/carpetes" + (ruta ? "?ruta=" + encodeURIComponent(ruta) : ""));
    selector.ruta = ruta || "";
  } catch (err) {
    selector.error = "No s'ha pogut obrir aquesta carpeta.";
  }
}

function pintaSelector(caixa, enTriar) {
  caixa.replaceChildren();
  const d = selector.dades || { suggerits: [], carpetes: [] };
  if (selector.triada) {
    caixa.append(el("p", "Carpeta triada: " + selector.triada.nom, "gran"));
    caixa.append(el("p", selector.triada.ruta, "meta avancat"));
    caixa.append(el("p", "Les còpies es desaran en una carpeta nova, «Copies 9xADN», dins la teva carpeta personal. No es copia res sense el teu sí.", "suau"));
    const g = el("div", null, "botons");
    g.append(boto("Sí, fes còpia d'aquesta carpeta", "", async () => {
      const ruta = selector.triada.ruta;
      await accio(() => api("/api/vigila", { origen: ruta, desti_per_defecte: true }), "Carpeta amb còpia activada. Si hi ha fitxers nous, et demanarem el sí.");
      const eraAssistent = selector.assistent;
      selector = { obert: false, ruta: "", triada: null, dades: null, error: "" };
      if (eraAssistent && estat && estat.fitxers) tancaAssistent();
      if (enTriar) enTriar();
      pinta();
    }));
    g.append(boto("Tria'n una altra", "vora", () => { selector.triada = null; pinta(); pintaSelectorsOberts(); }));
    caixa.append(g);
    return;
  }
  if (!selector.ruta) {
    caixa.append(el("p", "Quina carpeta vols tenir copiada?", "subtitol"));
    const op = el("div", null, "opcions");
    for (const s of d.suggerits || []) op.append(boto(s.nom, "vora", () => triaCarpeta(s, enTriar)));
    caixa.append(op);
    const casa = (d.suggerits || [])[0];
    if (casa) caixa.append(boto("Mira dins de " + casa.nom.toLowerCase() + "…", "vora petit", async () => { await carregaCarpetes(casa.ruta); pintaSelectorsOberts(); }));
  } else {
    const nav = el("div", null, "botons");
    nav.append(boto("‹ Enrere", "vora petit", async () => {
      const pare = d.pare;
      const casa = ((await api("/api/carpetes").catch(() => ({}))).suggerits || [])[0];
      if (!pare || (casa && d.ruta === casa.ruta) || !casa) await carregaCarpetes("");
      else await carregaCarpetes(pare);
      pintaSelectorsOberts();
    }));
    nav.append(boto("Tria aquesta carpeta", "petit", () => triaCarpeta({ nom: nomCurt(d.ruta), ruta: d.ruta }, enTriar)));
    caixa.append(nav);
    caixa.append(el("p", d.ruta, "meta"));
    const llista = el("div", null, "llista-carpetes");
    for (const c of d.carpetes || []) {
      const b = el("button", null, "carpeta-tria");
      b.type = "button";
      b.append(el("span", c.nom), el("span", "obre ›", "meta"));
      b.onclick = async () => { await carregaCarpetes(c.ruta); pintaSelectorsOberts(); };
      llista.append(b);
    }
    if (!(d.carpetes || []).length) llista.append(el("p", "Aquesta carpeta no té subcarpetes.", "meta"));
    caixa.append(llista);
  }
  if (selector.error) caixa.append(el("p", selector.error, "error"));
  caixa.append(boto("Cancel·la", "vora petit", () => { selector.obert = false; selector.assistent = false; pinta(); pintaSelectorsOberts(); }));
}

function triaCarpeta(c, enTriar) { selector.triada = c; pintaSelectorsOberts(); void enTriar; }

function pintaSelectorsOberts() {
  const caixa = $("tria-carpeta");
  if (caixa) {
    caixa.hidden = !(selector.obert && !selector.assistent);
    if (!caixa.hidden) pintaSelector(caixa);
  }
  const ass = $("ass-selector");
  if (ass && selector.assistent) pintaSelector(ass, () => { selector.assistent = false; });
}

async function obreSelector(assistent) {
  selector = { obert: true, ruta: "", triada: null, dades: null, error: "", assistent: !!assistent };
  await carregaCarpetes("");
  pinta();
  pintaSelectorsOberts();
}

// ---------- carpetes amb còpia (vista senzilla) ----------
function pintaCarpetesSimple(e) {
  const fc = $("f-carpetes");
  if (!fc || avancat) return;
  const fx = e.fitxers;
  // Es deixa el contingut avançat (rutes) i s'hi afegeix la versió senzilla al davant.
  const simple = el("div", null, "simple");
  if (fx) {
    simple.append(el("p", nomCurt(fx.origen), "sentit"));
    simple.append(el("p", "Les còpies es desen a «" + nomCurt(fx.desti) + "».", "suau"));
    const u = resumUltimaCopia(e);
    simple.append(el("p", u ? "Última còpia: " + u : "Encara no s'ha fet cap còpia.", "suau"));
    if (!fx.brot_actiu && !e.aturat) {
      simple.append(el("p", "La vigilància d'aquesta carpeta està aturada.", "suau"));
      simple.append(boto("Torna a activar la còpia", "", () => accio(() => api("/api/vigila", { activa: true }), "Còpia de la carpeta activada")));
    }
    const g = el("div", null, "botons");
    g.append(boto("Canvia la carpeta", "vora petit", () => obreSelector(false)));
    g.append(boto("Deixa de fer còpies", "vora petit", () => {
      if (confirm("Deixar de fer còpies d'aquesta carpeta? Les còpies ja fetes no s'esborren.")) accio(() => api("/api/vigila", { treu: true }), "Carpeta treta");
    }));
    simple.append(g);
  } else {
    simple.append(el("p", "Encara no fas còpia de cap carpeta. Tria'n una i et demanarem el sí abans de copiar res.", "suau"));
    if (!selector.obert || selector.assistent) simple.append(boto("Tria una carpeta", "", () => obreSelector(false)));
  }
  for (const n of Array.from(fc.childNodes)) n.remove();
  $("form-vigila").hidden = true;
  fc.append(simple);
}

// ---------- connecta els assistents d'IA ----------
function configIA(e, app) {
  const c = e.connexio_mcp;
  if (!c) return "";
  const servidor = { command: c.executable, args: c.arguments || ["mcp", "--casa", c.casa, "--bustia", c.bustia] };
  const arrel = app === "cursor" ? { mcpServers: { "9xadn": servidor } } : { mcpServers: { "9xadn": servidor } };
  return JSON.stringify(arrel, null, 2);
}

async function copiaText(t) {
  try { await navigator.clipboard.writeText(t); avis("Copiat. Enganxa-ho a la configuració de l'assistent."); }
  catch (_) { avis("No s'ha pogut copiar sol: selecciona el text i copia'l.", "error"); }
}

// ---------- connexió MCP en 1 clic ----------
let clientsMCP = null;
let clientsMCPCarregant = false;
const resultatMCP = {};   // client -> darrer resultat de POST /api/mcp/connecta
const confirmaMCP = {};   // client -> confirmació oberta

async function carregaClientsMCP() {
  if (clientsMCPCarregant) return;
  clientsMCPCarregant = true;
  try { clientsMCP = (await api("/api/mcp/clients")).clients || []; }
  catch (_) { clientsMCP = []; }
  clientsMCPCarregant = false;
  if (estat) { pintaIA(estat); pintaAssConfig(); }
}

async function connectaMCP(id) {
  confirmaMCP[id] = false;
  try {
    resultatMCP[id] = await api("/api/mcp/connecta", { client: id });
  } catch (err) {
    resultatMCP[id] = (err && err.cos && err.cos.estat) ? err.cos : { estat: "error", detall: err.message };
  }
  try { clientsMCP = (await api("/api/mcp/clients")).clients || []; } catch (_) { /* es manté l'anterior */ }
  if (estat) { pintaIA(estat); pintaAssConfig(); }
}

function nomClientMCP(id) { return id === "cursor" ? "Cursor" : "Claude Desktop"; }

function targetaClientMCP(c) {
  const nom = c.nom || nomClientMCP(c.id);
  const t = el("div", null, "client-mcp");
  const cap = el("div", null, "client-mcp-cap");
  cap.append(avatar(c.id, false), el("strong", nom));
  let estatTxt = "No configurat", cls = "";
  if (c.configurat) { estatTxt = "Connectat"; cls = " ok"; }
  else if (c.config_invalida) { estatTxt = "Configuració no vàlida"; cls = " avis"; }
  cap.append(el("span", estatTxt, "insig-estat" + cls));
  t.append(cap);
  t.append(el("p", c.instalat ? nom + " detectat en aquest ordinador." : "No s'ha detectat " + nom + " en aquest ordinador; el pots connectar igualment.", "meta"));
  if (c.ruta) t.append(el("p", c.ruta, "meta codi ruta-mcp"));
  const bs = el("div", null, "botons");
  if (confirmaMCP[c.id]) {
    t.append(el("p", "9xADN afegirà la seva connexió a la configuració de " + nom + ". Abans en desarà una còpia de seguretat i no tocarà els altres servidors que hi tinguis.", "suau"));
    bs.append(boto("Sí, connecta", "petit", () => { void connectaMCP(c.id); }));
    bs.append(boto("Cancel·la", "vora petit", () => { confirmaMCP[c.id] = false; pintaIA(estat); pintaAssConfig(); }));
  } else if (!c.configurat) {
    bs.append(boto("Connecta en 1 clic", "petit", () => { confirmaMCP[c.id] = true; pintaIA(estat); pintaAssConfig(); }));
  }
  t.append(bs);
  const r = resultatMCP[c.id];
  if (r) {
    let txt;
    if (r.estat === "connectat") txt = "Connectat. Tanca i torna a obrir " + nom + " perquè vegi 9xADN.";
    else if (r.estat === "ja_connectat") txt = "Ja estava connectat: no ha calgut canviar res.";
    else txt = "No s'ha pogut connectar: " + (r.detall || "error") + " Pots fer servir el JSON manual de sota.";
    const p = el("p", txt, "resultat-mcp" + (r.estat === "error" ? " error" : ""));
    p.setAttribute("role", "status");
    t.append(p);
    if (r.ruta) t.append(el("p", "Fitxer: " + r.ruta, "meta codi ruta-mcp"));
    if (r.copia) t.append(el("p", "Còpia de seguretat: " + r.copia, "meta codi ruta-mcp"));
  }
  return t;
}

function pintaClientsMCP(caixa) {
  if (clientsMCP === null) { void carregaClientsMCP(); }
  const g = el("div", null, "clients-mcp");
  for (const c of clientsMCP || []) g.append(targetaClientMCP(c));
  if (clientsMCP !== null && !clientsMCP.length) g.append(el("p", "No s'ha pogut comprovar la configuració dels assistents. Fes servir el JSON manual.", "meta"));
  caixa.append(g);
}

function pintaConnectaIA(caixa, e) {
  caixa.replaceChildren();
  if (!e.connexio_mcp) return;

  let app = caixa.dataset.app || "claude";
  caixa.append(el("p", "Connecta els teus assistents d'IA en 1 clic", "subtitol"));
  pintaClientsMCP(caixa);
  const contenidor = caixa;
  const manual = el("details", null, "manual-mcp");
  manual.append(el("summary", "Configuració manual (JSON)"));
  if (contenidor.dataset.manual === "1") manual.open = true;
  manual.addEventListener("toggle", () => { contenidor.dataset.manual = manual.open ? "1" : "0"; });
  contenidor.append(manual);
  caixa = manual;
  const pest = el("div", null, "pestanyes");
  for (const [id, nom] of [["claude", "Claude Desktop"], ["cursor", "Cursor"]]) {
    const b = boto(nom, "petit " + (app === id ? "" : "vora"), () => { contenidor.dataset.app = id; pintaConnectaIA(contenidor, estat); });
    b.setAttribute("aria-pressed", String(app === id));
    pest.append(b);
  }
  caixa.append(pest);
  caixa.append(el("p", app === "claude"
    ? "1. Obre Claude Desktop → Configuració → Desenvolupador → Edita la configuració. 2. Enganxa-hi aquest text (si ja hi ha contingut, afegeix «9xadn» dins de mcpServers). 3. Desa i torna a obrir Claude."
    : "1. Obre Cursor → Configuració → MCP → Afegeix un servidor (fitxer mcp.json). 2. Enganxa-hi aquest text. 3. Desa i torna a obrir Cursor.", "suau"));
  const pre = el("pre", configIA(e, app), "config-ia");
  caixa.append(pre);
  caixa.append(boto("Copia", "petit", () => copiaText(configIA(estat, contenidor.dataset.app || "claude"))));
  caixa.append(el("p", "Quan l'assistent vulgui fer una acció, te la proposarà aquí i no farà res sense el teu sí.", "meta"));
}

function pintaIA(e) {
  const f = $("f-ia");
  if (!f) return;
  f.replaceChildren();
  const m = mcpDe(e);
  const altres = (e.nodes || []).filter((n) => !n.local).length;
  if (!m) f.append(el("p", "Encara no hi ha cap assistent d'IA connectat.", "suau"));
  else {
    const pend = (m.propostes_pendents || []).length;
    f.append(el("p", pend ? plural(pend, "proposta espera", "propostes esperen") + " la teva aprovació." : "Cap proposta pendent dels assistents d'IA.", "suau"));
    if ((m.leases_actius || []).length) f.append(el("p", plural(m.leases_actius.length, "tasca reservada", "tasques reservades") + " ara mateix per un assistent.", "meta"));
  }
  if (altres) f.append(el("p", "Els teus dispositius: " + plural(altres + 1, "dispositiu", "dispositius") + " connectats.", "meta"));
  const c = $("connecta-ia");
  if (c) pintaConnectaIA(c, e);
}

// ---------- assistent de primera vegada ----------
let assPas = 1;
const assTries = { carpetes: false, ia: false, codi: false };

function resConfigurat(e) {
  if (!e) return false;
  const m = e.mcp;
  const aud = e.auditoria && (e.auditoria.repos || []).length;
  return !e.fitxers && !aud && !(m && ((m.propostes_pendents || []).length || (m.propostes_recents || []).length || (m.leases_actius || []).length || m.memoria_entrades));
}

function mostraPas(n) {
  assPas = n;
  for (const i of [1, 2, 3]) $("ass-" + i).hidden = i !== n;
  $("ass-pas").textContent = "Pas " + n + " de 3";
  if (n === 3) pintaAssConfig();
}

function pintaAssConfig() {
  const c = $("ass-config");
  c.replaceChildren();
  const e = estat || {};
  if (!assTries.carpetes && !assTries.ia && !assTries.codi) assTries.carpetes = true;
  if (assTries.carpetes) {
    const s = el("div", null, "selector");
    if (e.fitxers) s.append(el("p", "Carpeta amb còpia: " + nomCurt(e.fitxers.origen), "gran"));
    else {
      s.id = "ass-selector";
      selector.assistent = true;
      selector.obert = true;
      pintaSelector(s, () => {});
    }
    c.append(s);
  }
  if (assTries.ia) {
    const s = el("div", null, "connecta");
    pintaConnectaIA(s, e);
    c.append(s);
  }
  if (assTries.codi) {
    c.append(el("p", "Per revisar canvis de codi, tanca l'assistent i afegeix el teu projecte a «Auditoria d'agents».", "suau"));
  }
}

function obreAssistent() {
  $("assistent").hidden = false;
  mostraPas(1);
  $("ass-comenca").focus();
}

function tancaAssistent() {
  marcaAssistentVist();
  $("assistent").hidden = true;
  selector.assistent = false;
  pinta();
}

function preparaAssistent() {
  $("ass-comenca").onclick = () => mostraPas(2);
  $("ass-salta").onclick = tancaAssistent;
  $("ass-torna-1").onclick = () => mostraPas(1);
  $("ass-torna-2").onclick = () => mostraPas(2);
  $("ass-continua").onclick = async () => {
    if (assTries.carpetes) { await carregaCarpetes(""); selector.triada = null; selector.ruta = ""; }
    mostraPas(3);
  };
  $("ass-fet").onclick = tancaAssistent;
  for (const [id, k] of [["tria-carpetes", "carpetes"], ["tria-ia", "ia"], ["tria-codi", "codi"]]) {
    $(id).onclick = () => { assTries[k] = !assTries[k]; $(id).setAttribute("aria-pressed", String(assTries[k])); };
  }
  $("b-assistent").onclick = obreAssistent;
  $("mode-avancat").onchange = (ev) => aplicaAvancat(ev.target.checked);
}

// ---------- ganxo al pintat ----------
const pintaBase = pinta;
pinta = function () {
  pintaBase();
  if (!estat) return;
  pintaAccioSimple();
  pintaCarpetesSimple(estat);
  pintaIA(estat);
  pintaSelectorsOberts();
  if (!$("assistent").hidden && assPas === 3 && !selector.triada) {
    // No es repinta la configuració mentre es tria una carpeta: es faria perdre el pas.
  }
  if (!finestra.assistentComprovat && $("assistent").hidden) {
    finestra.assistentComprovat = true;
    if (!assistentVist() && resConfigurat(estat)) obreAssistent();
  }
};
const finestra = { assistentComprovat: false };

window.addEventListener("DOMContentLoaded", () => preparaAssistent());

// ---------- «Tanca 9xADN» des del panell ----------
let temporitzador = null; // refresc periòdic (cada 5 s)
let tancant = false;

function mostraConfirmacioTanca(mostra) {
  $("confirma-tanca").hidden = !mostra;
  $("b-tanca").hidden = mostra;
  $("b-tanca").setAttribute("aria-expanded", String(mostra));
  ($(mostra ? "b-tanca-si" : "b-tanca")).focus();
}

function mostraTancat() {
  if (temporitzador !== null) { clearInterval(temporitzador); temporitzador = null; }
  $("tancat").hidden = false;
  document.title = "9xADN s'ha tancat";
  $("tancat-titol").focus();
}

$("b-tanca").addEventListener("click", () => mostraConfirmacioTanca(true));
$("b-tanca-no").addEventListener("click", () => mostraConfirmacioTanca(false));
$("confirma-tanca").addEventListener("keydown", (ev) => { if (ev.key === "Escape") mostraConfirmacioTanca(false); });
$("b-tanca-si").addEventListener("click", async () => {
  if (tancant) return;
  tancant = true;
  $("b-tanca-si").disabled = true;
  if (temporitzador !== null) { clearInterval(temporitzador); temporitzador = null; }
  try {
    const r = await api("/api/tanca", {});
    if (!r.tancat) throw new Error("no tancat");
    mostraTancat();
  } catch (err) {
    if (err.status === undefined) {
      // La connexió s'ha tallat: comprovem si 9xADN encara respon.
      try { await api("/api/estat"); } catch (e2) { if (e2.status === undefined) { mostraTancat(); return; } }
    }
    tancant = false;
    $("b-tanca-si").disabled = false;
    mostraConfirmacioTanca(false);
    if (temporitzador === null) temporitzador = setInterval(() => { if (!ocupat && !formulariObert && !formulariAuditaObert) refresca(); }, 5000);
    avis("No s'ha pogut tancar 9xADN. Torna-ho a provar.", "error");
  }
});

// ---------- Hub visual d'assistents (Opció B) ----------
// Tot es construeix amb createElement/textContent i SVG amb createElementNS.
const PESTANYES = ["memoria", "reserves", "carpetes", "connecta"];
let pestanya = "memoria";

function obrePestanya(id, focus) {
  if (!PESTANYES.includes(id)) id = "memoria";
  pestanya = id;
  for (const p of PESTANYES) {
    const b = $("tab-" + p), pan = $("pan-" + p);
    if (!b || !pan) continue;
    const sel = p === id;
    b.setAttribute("aria-selected", String(sel));
    b.tabIndex = sel ? 0 : -1;
    pan.hidden = !sel;
    if (sel && focus) b.focus();
  }
}

function preparaPestanyes() {
  const llista = PESTANYES.map((p) => $("tab-" + p)).filter(Boolean);
  llista.forEach((b, i) => {
    b.onclick = () => obrePestanya(PESTANYES[i]);
    b.onkeydown = (ev) => {
      let j = null;
      if (ev.key === "ArrowRight") j = (i + 1) % llista.length;
      if (ev.key === "ArrowLeft") j = (i - 1 + llista.length) % llista.length;
      if (ev.key === "Home") j = 0;
      if (ev.key === "End") j = llista.length - 1;
      if (j !== null) { ev.preventDefault(); obrePestanya(PESTANYES[j], true); }
    };
  });
  obrePestanya(pestanya);
}

const NOM_ASSISTENT = { claude: "Claude", cursor: "Cursor", codex: "Codex", grok: "Grok", copilot: "Copilot", chatgpt: "ChatGPT", huma: "Tu" };
function nomAssistent(a) {
  const k = String(a || "").toLowerCase().trim();
  return NOM_ASSISTENT[k] || (a ? String(a) : "Assistent");
}
function classeAssistent(a) {
  const k = String(a || "").toLowerCase().trim();
  return ["claude", "cursor", "codex", "grok", "copilot", "huma"].includes(k) ? k : "";
}
function inicials(a) {
  const n = nomAssistent(a);
  if (classeAssistent(a) === "cursor") return "Cu";
  return n.slice(0, 1).toUpperCase() + (n.length > 1 && n === n.toUpperCase() ? n.slice(1, 2).toLowerCase() : "");
}
function avatar(a, petit) {
  return el("span", inicials(a), "av " + classeAssistent(a) + (petit ? " petit" : ""));
}

function fa(s) {
  if (!s) return "";
  const d = new Date(s);
  if (isNaN(d.getTime())) return "";
  const min = Math.round((Date.now() - d.getTime()) / 60000);
  if (min < 1) return "ara mateix";
  if (min < 60) return "fa " + plural(min, "min", "min");
  if (min < 60 * 24) return "fa " + plural(Math.round(min / 60), "h", "h");
  return quan(s);
}

// Assistents que han fet servir la porta MCP: autors de memòria, propostes i reserves.
function assistentsHub(e) {
  const m = mcpDe(e) || {};
  const mapa = new Map();
  const toca = (nom, quanS, tipus) => {
    if (!nom) return;
    const k = String(nom).toLowerCase().trim();
    if (!k) return;
    const a = mapa.get(k) || { id: k, nom, memoria: 0, pendents: 0, reserves: 0, propostes: 0, ultim: "" };
    if (tipus === "memoria") a.memoria++;
    if (tipus === "pendent") a.pendents++;
    if (tipus === "reserva") a.reserves++;
    if (tipus === "proposta") a.propostes++;
    if (quanS && (!a.ultim || new Date(quanS) > new Date(a.ultim))) a.ultim = quanS;
    mapa.set(k, a);
  };
  for (const x of m.memoria_recent || []) toca(x.autor, x.actualitzat, "memoria");
  for (const p of m.propostes_recents || []) toca(p.agent, p.creada, "proposta");
  for (const l of m.leases_actius || []) toca(l.agent, "", "reserva");
  for (const s of pendents(e)) if (s.mcp) toca(s.mcp.agent, s.mcp.creada, "pendent");
  const out = Array.from(mapa.values());
  out.sort((a, b) => (b.pendents - a.pendents) || String(b.ultim).localeCompare(String(a.ultim)));
  return out;
}

function estatAssistent(a, e) {
  if (e.aturat) return { txt: "Coordinació pausada", cls: "pausat" };
  if (a.pendents) return { txt: plural(a.pendents, "acció espera el teu sí", "accions esperen el teu sí") + (a.reserves ? " · reserva activa" : ""), cls: "pendent" };
  const parts = [];
  if (a.memoria) parts.push("Ha desat " + plural(a.memoria, "entrada", "entrades") + " a la memòria");
  else if (a.reserves) parts.push("Reserva activa");
  else if (a.propostes) parts.push("Ha fet propostes");
  else parts.push("Connectat");
  if (a.reserves && a.memoria) parts.push("reserva activa");
  const f = fa(a.ultim);
  if (f) parts.push(f);
  return { txt: parts.join(" · "), cls: "" };
}

function pintaHub(e) {
  const caixa = $("hub-assistents");
  if (!caixa) return;
  caixa.replaceChildren();
  const tots = assistentsHub(e);
  const MAX = 4;
  const llista = tots.slice(0, MAX);
  if (!llista.length) {
    caixa.append(el("p", "Encara no hi ha cap assistent que hagi fet servir 9xADN.", "hub-buit-text"));
  }
  for (const a of llista) {
    const est = estatAssistent(a, e);
    const n = el("div", null, "hub-node" + (a.pendents && !e.aturat ? " pendent" : "") + (e.aturat ? " pausat" : ""));
    n.dataset.hub = "assistent";
    n.dataset.estat = e.aturat ? "pausat" : a.pendents ? "pendent" : "actiu";
    n.append(avatar(a.id));
    const info = el("div", null, "info");
    info.append(el("b", nomAssistent(a.nom)));
    info.append(el("div", null, "st " + est.cls));
    info.lastChild.append(el("i"), document.createTextNode(est.txt));
    n.append(info);
    caixa.append(n);
  }
  if (tots.length > MAX) caixa.append(el("p", "I " + plural(tots.length - MAX, "assistent més", "assistents més") + " (mira «Reserves i activitat»).", "hub-buit-text"));
  const mes = el("button", null, "hub-node buit");
  mes.type = "button";
  mes.dataset.hub = "connecta";
  mes.append(el("span", "+", "av"));
  const inf = el("div", null, "info");
  inf.append(el("b", llista.length ? "Connecta un altre assistent" : "+ Connecta un assistent"));
  inf.append(el("div", llista.length ? "ChatGPT, Codex, Grok…" : "Claude Desktop, Cursor i altres, per MCP", "st"));
  mes.append(inf);
  mes.onclick = () => { obrePestanya("connecta"); $("pan-connecta").scrollIntoView({ block: "start", behavior: "smooth" }); };
  caixa.append(mes);

  const m = mcpDe(e) || {};
  const notes = Number(m.memoria_entrades) || 0;
  const leases = leasesActius(e).length;
  $("hub-memoria").textContent = ".9x local · " + plural(notes, "nota compartida", "notes compartides");
  $("hub-leases").textContent = plural(leases, "reserva activa", "reserves actives");

  const mc = $("hub-memoria-caixa");
  mc.replaceChildren();
  const card = el("div", null, "hub-mem");
  card.append(el("div", "Últim a la memòria", "tit"));
  const rec = m.memoria_recent || [];
  if (rec.length) {
    const x = rec[0];
    card.append(el("div", x.clau, "clau codi"));
    const peu = el("div", null, "peu-mem");
    const tag = el("span", null, "tag");
    tag.append(avatar(x.autor, true), document.createTextNode(nomAssistent(x.autor)));
    peu.append(tag);
    const f = fa(x.actualitzat);
    if (f) peu.append(document.createTextNode(f));
    card.append(peu);
  } else {
    card.append(el("div", "Encara no hi ha cap entrada.", "meta"));
  }
  mc.append(card);
  dibuixaLiniesHub();
}

// Línies de cada targeta d'assistent al node central, sense creuar-se:
// cada línia surt del seu punt i arriba a un punt propi del cercle, en ordre.
function dibuixaLiniesHub() {
  const svgEl = $("hub-linies"), escena = $("hub-escena"), centre = $("hub-centre");
  if (!svgEl || !escena || !centre) return;
  svgEl.replaceChildren();
  const base = escena.getBoundingClientRect();
  if (!base.width) return;
  svgEl.setAttribute("viewBox", "0 0 " + Math.round(base.width) + " " + Math.round(base.height));
  const c = centre.getBoundingClientRect();
  const cx = c.left + c.width / 2 - base.left, cy = c.top + c.height / 2 - base.top, R = c.width / 2;
  const nodes = Array.from($("hub-assistents").querySelectorAll(".hub-node"));
  if (!nodes.length) return;
  const primer = nodes[0].getBoundingClientRect();
  const vertical = primer.bottom - base.top <= c.top - base.top + 1; // mòbil: assistents a sobre del centre
  const r1 = (v) => Math.round(v * 10) / 10;
  const n = nodes.length;
  nodes.forEach((nd, i) => {
    const b = nd.getBoundingClientRect();
    const t = n === 1 ? 0.5 : (i + 0.5) / n;
    let x1, y1, x2, y2, d;
    if (vertical) {
      x1 = b.left + b.width * (n === 1 ? 0.5 : 0.2 + 0.6 * t) - base.left;
      y1 = b.bottom - base.top;
      // Arc superior del cercle: d'esquerra (t=0) a dreta (t=1), en el mateix ordre que les targetes.
      const ang = Math.PI * (1.22 + 0.56 * t);
      x2 = cx + R * Math.cos(ang);
      y2 = cy + R * Math.sin(ang);
      const my = (y1 + y2) / 2;
      d = "M" + r1(x1) + " " + r1(y1) + " C " + r1(x1) + " " + r1(my) + ", " + r1(x2) + " " + r1(my) + ", " + r1(x2) + " " + r1(y2);
    } else {
      x1 = b.right - base.left;
      y1 = b.top + b.height / 2 - base.top;
      // Arc esquerre del cercle, de dalt (t=0) a baix (t=1): mateix ordre que les targetes, sense creuar-se.
      const ang = Math.PI * (1.34 - 0.68 * t);
      x2 = cx + R * Math.cos(ang);
      y2 = cy + R * Math.sin(ang);
      const mx = (x1 + x2) / 2;
      d = "M" + r1(x1) + " " + r1(y1) + " C " + r1(mx) + " " + r1(y1) + ", " + r1(mx) + " " + r1(y2) + ", " + r1(x2) + " " + r1(y2);
    }
    const est = nd.dataset.estat || "actiu";
    const attrs = { d, fill: "none", "stroke-width": 2.2, "stroke-linecap": "round" };
    if (nd.dataset.hub === "connecta") { attrs.stroke = "#d1d5db"; attrs["stroke-dasharray"] = "2 6"; attrs["stroke-width"] = 1.8; }
    else if (est === "pausat") { attrs.stroke = "#c4c9d1"; }
    else if (est === "pendent") { attrs.stroke = "#d97706"; attrs["stroke-dasharray"] = "6 5"; }
    else { attrs.stroke = "#00a39a"; }
    svgEl.append(svg("path", attrs));
    svgEl.append(svg("circle", { cx: r1(x2), cy: r1(y2), r: 3.2, fill: attrs.stroke }));
  });
}

window.addEventListener("resize", () => { if (estat) dibuixaLiniesHub(); });

// ---------- Franja d'aprovacions ----------
function filaAprovacio(s, e, feta) {
  const t = el("div", null, "aprovacio" + (feta ? " feta" : ""));
  const cos = el("div", null, "cos");
  const qui = el("div", null, "qui");
  if (s.mcp) {
    qui.append(avatar(s.mcp.agent, true), el("strong", nomAssistent(s.mcp.agent)));
    qui.append(document.createTextNode(feta ? "proposta aprovada" : "proposa una acció"));
    const f = fa(s.mcp.creada);
    if (f) qui.append(el("span", "·"), el("span", f));
  } else if (s.fitxers) {
    qui.append(el("strong", "Còpia de carpeta"), document.createTextNode(feta ? "aprovada" : "espera el teu sí"));
  } else {
    qui.append(el("strong", "Brot"), document.createTextNode(feta ? "aprovat" : "espera el teu sí"));
  }
  cos.append(qui);
  const intern = targetaPendent(s, e, false);
  if (feta) {
    intern.querySelectorAll(".botons").forEach((b) => b.remove());
    if (s.mcp) intern.prepend(el("p", "L'agent ho veurà quan consulti l'estat de la proposta.", "meta"));
  }
  cos.append(intern);
  t.append(cos);
  // Els botons surten a la dreta a l'escriptori.
  const botons = intern.querySelector(".botons");
  if (botons) t.append(botons);
  return t;
}

function pintaFranja(e) {
  const cos = $("accio-cos");
  if (!cos) return;
  const pend = pendents(e);
  const fetes = aprovadesPerFer(e);
  const compte = $("franja-compte");
  const titol = $("accio-titol");
  $("accio").classList.remove("decisio", "aturat");
  compte.hidden = true;
  if (e.aturat) {
    titol.textContent = "Coordinació pausada";
    cos.replaceChildren();
    const b = el("div", null, "franja-buida");
    b.append(el("span", "❚❚", "ok"), el("span", "Cap acció no s'aprova ni es fa mentre estigui pausada. Prem «Reprèn» per continuar."));
    cos.append(b);
    return;
  }
  if (pend.length) {
    titol.textContent = "Pendent d'aprovació";
    compte.textContent = String(pend.length);
    compte.hidden = false;
    const llista = el("div", null, "llista-aprovacions");
    for (const s of pend) llista.append(filaAprovacio(s, e, false));
    cos.replaceChildren(llista);
    return;
  }
  if (fetes.length) {
    titol.textContent = fetes.every((x) => x.mcp) ? "Propostes aprovades" : "Aprovat, pendent d'executar";
    const llista = el("div", null, "llista-aprovacions");
    for (const s of fetes) llista.append(filaAprovacio(s, e, true));
    if (!fetes.every((x) => x.mcp)) {
      const p = el("p", avancat ? "Prem «Pols ara» i es farà." : "Es farà a la propera comprovació automàtica.", "meta");
      llista.append(p);
    }
    cos.replaceChildren(llista);
    return;
  }
  titol.textContent = "Aprovacions";
  cos.replaceChildren();
  const b = el("div", null, "franja-buida");
  b.append(el("span", "✓", "ok"), el("span", "Tot al dia · Cap acció pendent"));
  cos.append(b);
  const col = colisions(e);
  if (col.length) {
    const a = el("p", null, "avis-col");
    a.append(document.createTextNode(plural(col.length, "fitxer tocat", "fitxers tocats") + " per més d'un agent: "), codi(col[0].fitxer), document.createTextNode(" (" + llistaAgents(col[0].agents) + ")"));
    cos.append(a);
    cos.append(boto("Mira l'auditoria", "vora petit", () => { obrePestanya("reserves"); $("f-auditoria-sec").scrollIntoView({ block: "start", behavior: "smooth" }); }));
  }
}

// ---------- Memòria compartida (pestanya) ----------
let memoriaNotes = null;     // darrera llista de GET /api/memoria
let memoriaError = "";
let memoriaForm = null;      // {mode: "nova"} | {mode: "edita", clau}
let memoriaEsborra = "";     // clau amb la confirmació d'esborrat oberta
let memoriaCarregant = false;

function origenNota(a) {
  const k = String(a || "").toLowerCase().trim();
  if (k === "huma" || k === "humà") return "Humà";
  return nomAssistent(a);
}

async function carregaMemoria() {
  if (memoriaCarregant) return;
  memoriaCarregant = true;
  try {
    const r = await api("/api/memoria");
    memoriaNotes = r.notes || [];
    memoriaError = "";
  } catch (err) {
    memoriaError = "No s'ha pogut llegir la memòria: " + err.message;
  }
  memoriaCarregant = false;
  if (estat) pintaMemoria(estat);
}

function errorMemoria(err) {
  if (err && err.codi === "secret_detectat") return "No s'ha desat: sembla que conté un secret, un token o una clau. La memòria compartida no en pot guardar.";
  if (err && err.codi === "ja_existeix") return "Ja hi ha una nota amb aquesta clau. Edita-la en lloc de crear-ne una de nova.";
  return "No s'ha pogut desar: " + (err ? err.message : "");
}

async function desaNota(cos, ok) {
  try {
    const r = await api("/api/memoria", cos);
    memoriaNotes = r.notes || [];
    memoriaForm = null;
    memoriaEsborra = "";
    avis(ok);
  } catch (err) {
    memoriaError = errorMemoria(err);
  }
  if (estat) pintaMemoria(estat);
  void refresca();
}

function campText(id, etiqueta, valor, opcions) {
  const w = el("div", null, "camp");
  const l = el("label", etiqueta);
  l.htmlFor = id;
  const i = el(opcions && opcions.area ? "textarea" : "input");
  i.id = id;
  if (!(opcions && opcions.area)) i.type = "text";
  i.value = valor || "";
  i.autocomplete = "off";
  i.spellcheck = false;
  if (opcions && opcions.readonly) i.readOnly = true;
  if (opcions && opcions.placeholder) i.placeholder = opcions.placeholder;
  w.append(l, i);
  return { w, i };
}

function formulariNota(nota) {
  const f = el("form", null, "formulari nota-form");
  f.noValidate = true;
  const nova = !nota;
  f.append(el("p", nova ? "Nova nota" : "Edita la nota", "subtitol"));
  const c = campText("nota-clau", "Clau (un nom curt, p. ex. projecte/objectiu)", nota ? nota.clau : "", { readonly: !nova, placeholder: "projecte/objectiu" });
  const v = campText("nota-valor", "Contingut", nota ? nota.valor : "", { area: true });
  f.append(c.w, v.w);
  const lab = el("label", null, "casella");
  const chk = el("input");
  chk.type = "checkbox";
  chk.id = "nota-nomes-lectura";
  chk.checked = !!(nota && nota.nomes_lectura);
  lab.append(chk, el("span", "Només lectura (els assistents la poden llegir però no canviar)"));
  f.append(lab);
  const err = el("p", null, "error");
  err.setAttribute("role", "alert");
  err.hidden = true;
  f.append(err);
  const bs = el("div", null, "botons");
  const desa = el("button", "Desa la nota", "boto");
  desa.type = "submit";
  bs.append(desa, boto("Cancel·la", "vora", () => { memoriaForm = null; memoriaError = ""; if (estat) pintaMemoria(estat); }));
  f.append(bs);
  f.onsubmit = (ev) => {
    ev.preventDefault();
    const clau = c.i.value.trim();
    if (!clau) { err.textContent = "Escriu una clau per a la nota."; err.hidden = false; c.i.focus(); return; }
    const cos = nova ? { accio: "crea", clau, valor: v.i.value, nomes_lectura: chk.checked } : { accio: "edita", clau: nota.clau, valor: v.i.value, nomes_lectura: chk.checked };
    void desaNota(cos, nova ? "Nota desada a la memòria compartida." : "Nota actualitzada.");
  };
  return f;
}

function pintaMemoria(e) {
  const fm = $("f-memoria");
  if (!fm) return;
  if (memoriaNotes === null && !memoriaError) { void carregaMemoria(); }
  // No repintis mentre s'edita una nota (el refresc periòdic no ha d'esborrar el que s'escriu).
  if (fm.contains(document.activeElement) && document.activeElement !== document.body && memoriaForm) return;
  fm.replaceChildren();
  const cap = el("div", null, "mem-cap");
  const notes = memoriaNotes || [];
  cap.append(el("p", notes.length ? plural(notes.length, "nota a la memòria compartida", "notes a la memòria compartida") + "." : "", "suau"));
  if (!memoriaForm) cap.append(boto("+ Nova nota", "petit", () => { memoriaForm = { mode: "nova" }; memoriaEsborra = ""; memoriaError = ""; pintaMemoria(estat); const i = $("nota-clau"); if (i) i.focus(); }));
  fm.append(cap);
  if (memoriaError) { const p = el("p", memoriaError, "error"); p.setAttribute("role", "alert"); fm.append(p); }
  if (memoriaForm && memoriaForm.mode === "nova") fm.append(formulariNota(null));
  if (!notes.length && !memoriaForm) {
    fm.append(el("p", "Encara no hi ha cap nota a la memòria compartida. Crea'n una amb «+ Nova nota» o connecta un assistent perquè n'hi desi.", "suau"));
    fm.append(boto("Com connectar un assistent", "vora petit", () => obrePestanya("connecta", true)));
    return;
  }
  if (!notes.length) return;
  const ul = el("ul", null, "mem-llista editable");
  for (const x of notes) {
    const li = el("li");
    if (memoriaForm && memoriaForm.mode === "edita" && memoriaForm.clau === x.clau) {
      li.className = "editant";
      li.append(formulariNota(x));
      ul.append(li);
      continue;
    }
    const fila = el("div", null, "mem-fila");
    fila.append(el("span", x.clau, "clau codi"));
    const tag = el("span", null, "tag");
    tag.append(avatar(x.autor, true), document.createTextNode(origenNota(x.autor)));
    fila.append(tag);
    if (x.nomes_lectura) fila.append(el("span", "Només lectura", "insig-ro"));
    const origTxt = x.node_origen && x.node_origen !== e.node ? " · " + x.node_origen : "";
    fila.append(el("span", (x.actualitzat ? quan(x.actualitzat) : "") + origTxt, "meta"));
    li.append(fila);
    li.append(el("p", x.valor === "" ? "(buida)" : x.valor, "mem-valor"));
    const acc = el("div", null, "mem-accions");
    if (memoriaEsborra === x.clau) {
      acc.append(el("span", "Vols esborrar aquesta nota? Els assistents deixaran de veure-la.", "meta"));
      acc.append(boto("Sí, esborra", "petit perill", () => { void desaNota({ accio: "esborra", clau: x.clau }, "Nota esborrada."); }));
      acc.append(boto("Cancel·la", "vora petit", () => { memoriaEsborra = ""; pintaMemoria(estat); }));
    } else {
      acc.append(boto("Edita", "vora petit", () => { memoriaForm = { mode: "edita", clau: x.clau }; memoriaEsborra = ""; memoriaError = ""; pintaMemoria(estat); const i = $("nota-valor"); if (i) i.focus(); }));
      acc.append(boto(x.nomes_lectura ? "Permet canvis dels assistents" : "Marca com a només lectura", "vora petit", () => { void desaNota({ accio: "edita", clau: x.clau, nomes_lectura: !x.nomes_lectura }, x.nomes_lectura ? "Els assistents ja poden tornar a canviar aquesta nota." : "Nota marcada com a només lectura."); }));
      acc.append(boto("Esborra", "vora petit", () => { memoriaEsborra = x.clau; memoriaForm = null; pintaMemoria(estat); }));
    }
    li.append(acc);
    ul.append(li);
  }
  fm.append(ul);
}

const pintaHubBase = pinta;
pinta = function () {
  pintaHubBase();
  if (!estat) return;
  pintaHub(estat);
  pintaFranja(estat);
  void carregaMemoria();
  pintaMemoria(estat);
  const p = $("pastilla");
  if (estat.aturat) p.textContent = "Coordinació pausada";
};

window.addEventListener("DOMContentLoaded", () => preparaPestanyes());
