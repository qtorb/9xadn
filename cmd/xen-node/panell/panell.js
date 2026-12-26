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
  return d.toLocaleString(idioma, { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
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

const NOM_AGENT = { claude: "Claude", cursor: "Grok Build", codex: "Codex", grok: "Grok", copilot: "Copilot", huma: "persona" };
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
  let t = "fins a les " + new Date(l.caduca).toLocaleTimeString(idioma, { hour: "2-digit", minute: "2-digit" });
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
  const grup = elT("div", null, "botons");
  const a = elT("button", s.fitxers ? "Aprova la còpia" : "Aprova", "boto" + (fosc ? " blanc" : ""));
  a.type = "button";
  let res = null;
  a.onclick = () => accio(
    async () => (res = await api("/api/aprova", { solicitud: s.id, decisio: "aprova" })),
    () => s.fitxers ? (res && res.copia_feta ? "Fet: còpia aplicada" : "Aprovat: la còpia es farà a la propera comprovació") : s.mcp ? "Aprovat: l'agent " + s.mcp.agent + " ho veurà quan consulti l'estat" : "Aprovat: es farà tot seguit",
  );
  const d = elT("button", "Rebutja", "boto rebutja " + (fosc ? "vora-blanc" : "vora"));
  d.type = "button";
  const dc = botoT("approval.rejectCond", "discret petit boto-condicio", () => {
    // Obre el camp opcional «Reconsidera si…».
    rebuigObert = s.id;
    rebuigText = "";
    if (estat) pinta();
    aplicaIdioma();
    const i = [...document.querySelectorAll("input.reconsidera-si")].find((x) => x.offsetParent !== null);
    if (i) i.focus();
  });
  d.onclick = () => {
    // Rebuig immediat amb 1 clic.
    rebuigObert = "";
    rebuigText = "";
    void accio(() => api("/api/aprova", { solicitud: s.id, decisio: "denega" }), "Rebutjat: no es farà res. Ho trobaràs a «Descartes i reconsideració».").then(() => { void carregaDescartes(); });
  };
  if (e.aturat) { a.disabled = true; d.disabled = true; dc.disabled = true; }
  grup.append(a, d);
  if (rebuigObert !== s.id) grup.append(dc);
  if (rebuigObert === s.id) {
    const f = formulariRebuig(s);
    const w = elT("div", null, "rebuig-caixa");
    w.append(grup, f);
    return w;
  }
  return grup;
}

// Memòria de descartes: rebuig en curs (id de la sol·licitud) i text escrit.
let rebuigObert = "";
let rebuigText = "";

function formulariRebuig(s) {
  const f = elT("form", null, "formulari rebuig-form");
  f.noValidate = true;
  const w = elT("div", null, "camp");
  const l = elT("label", "Reconsidera si… (opcional)");
  formulariRebuig.n = (formulariRebuig.n || 0) + 1;
  const idCamp = "reconsidera-si-" + formulariRebuig.n;
  l.htmlFor = idCamp;
  
  const i = elT("input");
  i.classList.add("reconsidera-si");
  i.id = idCamp;
  i.type = "text";
  i.maxLength = 300;
  i.autocomplete = "off";
  i.value = rebuigText;
  i.placeholder = tx("P. ex. si arriben 3 peticions de clients");
  i.addEventListener("input", () => { rebuigText = i.value; });
  w.append(l, i);
  f.append(w);
  f.append(elT("p", "Pots deixar-ho en blanc: prem Retorn o «Confirma el rebuig».", "meta"));
  const err = elT("p", null, "error");
  err.setAttribute("role", "alert");
  err.hidden = true;
  f.append(err);
  const bs = elT("div", null, "botons");
  const ok = elT("button", "Confirma el rebuig", "boto rebutja vora");
  ok.type = "submit";
  bs.append(ok, botoX("Cancel·la", "vora", () => { rebuigObert = ""; rebuigText = ""; if (estat) pinta(); aplicaIdioma(); }));
  f.append(bs);
  f.onsubmit = (ev) => {
    ev.preventDefault();
    const cond = i.value.replace(/\s+/g, " ").trim();
    if ([...cond].length > 300) { err.textContent = tx("La condició pot tenir com a molt 300 caràcters."); err.hidden = false; return; }
    rebuigObert = "";
    rebuigText = "";
    void accio(() => api("/api/aprova", { solicitud: s.id, decisio: "denega", reconsiderar_si: cond }), "Rebutjat: no es farà res. Ho trobaràs a «Descartes i reconsideració».").then(() => { void carregaDescartes(); });
  };
  return f;
}

function llistaRutes(f) {
  const ul = elT("ul", null, "rutes");
  for (const x of f.mostra || []) {
    ul.append(elT("li", x.ruta + " · " + mida(x.mida) + (x.substitueix ? " · substitueix la versió del destí" : " · nou")));
  }
  const mes = f.fitxers - (f.mostra || []).length;
  if (mes > 0) ul.append(elT("li", "… i " + plural(mes, "més", "més"), "meta"));
  return ul;
}

function targetaPendent(s, e, fosc) {
  const t = elT("div", null, "targeta-pendent");
  if (s.mcp) {
    t.append(fraseProposta(s.mcp));
    if (s.mcp.resum) {
      const r = elT("p", null, "resum-proposta");
      r.append(document.createTextNode(tx("Resum de l'agent: ")), document.createTextNode(s.mcp.resum));
      t.append(r);
    }
    const ev1 = llistaEvidencies(s.mcp);
    if (ev1) t.append(ev1);
    t.append(elT("p", "L'agent no fa res fins que ho aprovis. Aprovar només li dona el sí: l'acció la fa l'agent.", "meta"));
    const dies = Number(s.caducitat_dia) - Number(e.dia);
    if (Number.isFinite(dies)) t.append(elT("p", dies <= 0 ? "Caduca avui." : "Caduca d'aquí a " + plural(dies, "dia", "dies") + ".", "meta"));
    t.append(botonsDecisio(s, e, fosc));
    return t;
  }
  t.append(elT("p", textPendent(s, e), "gran"));
  if (s.fitxers) {
    const fx = e.fitxers || {};
    const x = elT("div", null, "xifres");
    const x1 = elT("div", null, "xifra"); x1.append(elT("div", s.fitxers.fitxers, "n"), elT("div", s.fitxers.fitxers === 1 ? "fitxer" : "fitxers", "t"));
    const x2 = elT("div", null, "xifra"); x2.append(elT("div", mida(s.fitxers.bytes), "n"), elT("div", "en total", "t"));
    x.append(x1, x2);
    t.append(x);
    if (fx.origen) t.append(elT("p", nomCurt(fx.origen) + " → " + nomCurt(fx.desti), "rutes-sentit"));
    if (fx.origen) t.append(elT("p", fx.origen + " → " + fx.desti, "meta"));
    t.append(llistaRutes(s.fitxers));
    t.append(elT("p", "No es copia res fins que ho aprovis. Quan premis Aprova, la còpia es fa tot seguit.", "meta"));
  } else {
    t.append(elT("p", s.cuc_id + " demana «" + s.tipus + "» a " + s.desti_id + ".", "meta"));
  }
  const dies = Number(s.caducitat_dia) - Number(e.dia);
  if (Number.isFinite(dies)) t.append(elT("p", dies <= 0 ? "Caduca avui." : "Caduca d'aquí a " + plural(dies, "dia", "dies") + ".", "meta"));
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
    cos.append(el("p", avancat ? "Prem Actualitza i es farà." : "Es farà a la propera comprovació automàtica.", "suau"));
    const b = el("button", "Actualitza", "boto");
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
  else if (aprovadesPerFer(e).length) f.textContent = avancat ? "Aprovat. Prem Actualitza per fer-ho." : "Aprovat. Es farà a la propera comprovació automàtica.";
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
    t.append(el("p", e.aturat ? "Tot està aturat: no es farà fins que ho reprenguis." : avancat ? "Prem Actualitza i es farà." : "Es farà a la propera comprovació automàtica.", "meta"));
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
    fa.append(el("p", "Encara no audites cap repositori. Afegeix-ne un i veuràs quins agents (Claude, Grok Build, Codex, Grok, Copilot o tu) hi han fet commits i si dos agents han tocat el mateix fitxer. Només es llegeix: mai es modifica res."));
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
  if (confirm("Reprendre la coordinació?")) accio(() => api("/api/repren", {}), "Colònia represa");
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
    if (confirm("Pausar la coordinació? Els assistents no podran desar notes ni proposar accions a través de 9xADN fins que ho reprenguis.")) accio(() => api("/api/atura-tot", {}), "Coordinació pausada: res no es fa fins que ho reprenguis");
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
  temporitzador = setInterval(() => { if (!ocupat && !formulariObert && !formulariAuditaObert && !rebuigObert) refresca(); else if (!ocupat) api("/api/estat").then((e) => { estat = e; /* no repintem mentre s'escriu el formulari */ }).catch(() => {}); }, 5000);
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
  aplicaIdioma();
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
  aplicaIdioma();
}

function nomClientMCP(id) { return id === "cursor" ? "Grok Build" : "Claude Desktop"; }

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
  for (const [id, nom] of [["claude", "Claude Desktop"], ["cursor", "Grok Build"]]) {
    const b = boto(nom, "petit " + (app === id ? "" : "vora"), () => { contenidor.dataset.app = id; pintaConnectaIA(contenidor, estat); });
    b.setAttribute("aria-pressed", String(app === id));
    pest.append(b);
  }
  caixa.append(pest);
  caixa.append(el("p", app === "claude"
    ? "1. Obre Claude Desktop → Configuració → Desenvolupador → Edita la configuració. 2. Enganxa-hi aquest text (si ja hi ha contingut, afegeix «9xadn» dins de mcpServers). 3. Desa i torna a obrir Claude."
    : "1. Obre Grok Build → Configuració → MCP → Afegeix un servidor (fitxer mcp.json). 2. Enganxa-hi aquest text. 3. Desa i torna a obrir Grok Build.", "suau"));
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
    if (temporitzador === null) temporitzador = setInterval(() => { if (!ocupat && !formulariObert && !formulariAuditaObert && !rebuigObert) refresca(); }, 5000);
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

const NOM_ASSISTENT = { claude: "Claude", cursor: "Grok Build", codex: "Codex", grok: "Grok", copilot: "Copilot", chatgpt: "ChatGPT", huma: "Tu" };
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
  if (classeAssistent(a) === "cursor") return "GB";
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
  for (const x of m.memoria_recent || []) if (String(x.autor).toLowerCase() !== "huma") toca(x.autor, x.actualitzat, "memoria");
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
  inf.append(el("div", llista.length ? "ChatGPT, Codex, Grok…" : "Claude Desktop, Grok Build i altres, per MCP", "st"));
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
      const p = el("p", avancat ? "Prem «Actualitza» i es farà." : "Es farà a la propera comprovació automàtica.", "meta");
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
    await carregaEsborradesHist();
  } catch (err) {
    memoriaError = "No s'ha pogut llegir la memòria: " + err.message;
  }
  memoriaCarregant = false;
  if (estat) repintaMemoria();
  aplicaIdioma();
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
  await refrescaHistorial();
  if (estat) repintaMemoria();
  aplicaIdioma();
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
  bs.append(desa, boto("Cancel·la", "vora", () => { memoriaForm = null; memoriaError = ""; if (estat) repintaMemoria(); }));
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
  const act = document.activeElement;
  if (memoriaForm && act && fm.contains(act) && (act.tagName === "INPUT" || act.tagName === "TEXTAREA")) return;
  // Conserva el que s'està escrivint a la nota si es repinta (p. ex. en canviar d'idioma).
  const esborrany = {};
  let focusNota = "";
  if (memoriaForm) {
    for (const id of ["nota-clau", "nota-valor", "nota-nomes-lectura", "criteri-projecte", "criteri-regla", "criteri-excepcio", "criteri-nomes-lectura"]) {
      const c = document.getElementById(id);
      if (c && fm.contains(c)) esborrany[id] = c.type === "checkbox" ? c.checked : c.value;
    }
    if (act && fm.contains(act) && act.id) focusNota = act.id;
  }
  fm.replaceChildren();
  const cap = el("div", null, "mem-cap");
  const totes = memoriaNotes || [];
  const notes = totes.filter(notaAlFiltre);
  cap.append(el("p", totes.length ? plural(totes.length, "nota a la memòria compartida", "notes a la memòria compartida") + "." : "", "suau"));
  if (!memoriaForm) {
    const grup = el("div", null, "mem-botons");
    grup.append(boto("+ Nou criteri", "petit", () => { memoriaForm = { mode: "nou-criteri" }; memoriaEsborra = ""; memoriaError = ""; repintaMemoria(); const i = $("criteri-projecte"); if (i) i.focus(); }));
    grup.append(boto("+ Nova nota", "vora petit", () => { memoriaForm = { mode: "nova" }; memoriaEsborra = ""; memoriaError = ""; repintaMemoria(); const i = $("nota-clau"); if (i) i.focus(); }));
    grup.append(boto("Per què ha tornat a passar?", "vora petit", () => { diagnosticObert = !diagnosticObert; diagnosticResultat = null; repintaMemoria(); aplicaIdioma(); }));
    if (notes.length) grup.append(boto("Copia resum en Markdown", "vora petit", () => { void copiaResum(notes, nomFiltreProjecte()); }));
    cap.append(grup);
  }
  fm.append(cap);
  if (totes.length) fm.append(barraProjectes(totes));
  if (diagnosticObert) fm.append(caixaDiagnostic(totes));
  if (memoriaError) { const p = el("p", memoriaError, "error"); p.setAttribute("role", "alert"); fm.append(p); }
  if (memoriaForm && memoriaForm.mode === "nova") fm.append(formulariNota(null));
  if (memoriaForm && memoriaForm.mode === "nou-criteri") fm.append(formulariCriteri(null));
  if (!notes.length && !memoriaForm) {
    fm.append(el("p", "Encara no hi ha cap nota a la memòria compartida. Crea'n una amb «+ Nova nota» o connecta un assistent perquè n'hi desi.", "suau"));
    fm.append(boto("Com connectar un assistent", "vora petit", () => obrePestanya("connecta", true)));
  } else if (!notes.length && totes.length && !memoriaForm) {
    fm.append(el("p", "No hi ha cap nota en aquest projecte.", "suau"));
  } else if (notes.length) {
  const ul = el("ul", null, "mem-llista editable");
  for (const x of notes) {
    const li = el("li");
    const crit = parseCriteri(x.valor);
    if (memoriaForm && memoriaForm.mode === "edita" && memoriaForm.clau === x.clau) {
      li.className = "editant";
      li.append(crit ? formulariCriteri(x) : formulariNota(x));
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
    if (crit) { li.classList.add("es-criteri"); mostraCriteri(li, crit); }
    else li.append(el("p", x.valor === "" ? "(buida)" : x.valor, "mem-valor"));
    const acc = el("div", null, "mem-accions");
    if (memoriaEsborra === x.clau) {
      acc.append(el("span", "Vols esborrar aquesta nota? Els assistents deixaran de veure-la.", "meta"));
      acc.append(boto("Sí, esborra", "petit perill", () => { void desaNota({ accio: "esborra", clau: x.clau }, "Nota esborrada."); }));
      acc.append(boto("Cancel·la", "vora petit", () => { memoriaEsborra = ""; repintaMemoria(); }));
    } else {
      acc.append(boto("Edita", "vora petit", () => { memoriaForm = { mode: "edita", clau: x.clau }; memoriaEsborra = ""; memoriaError = ""; repintaMemoria(); const i = $(crit ? "criteri-regla" : "nota-valor"); if (i) i.focus(); }));
      acc.append(boto("Copia en Markdown", "vora petit", () => { void copiaResum([x], ""); }));
      acc.append(boto(x.nomes_lectura ? "Permet canvis dels assistents" : "Marca com a només lectura", "vora petit", () => { void desaNota({ accio: "edita", clau: x.clau, nomes_lectura: !x.nomes_lectura }, x.nomes_lectura ? "Els assistents ja poden tornar a canviar aquesta nota." : "Nota marcada com a només lectura."); }));
      acc.append(boto("Esborra", "vora petit", () => { memoriaEsborra = x.clau; memoriaForm = null; repintaMemoria(); }));
    }
    li.append(acc);
    ul.append(li);
  }
  fm.append(ul);
  }
  if (memoriaForm && Object.keys(esborrany).length) {
    for (const [id, v] of Object.entries(esborrany)) {
      const c = document.getElementById(id);
      if (!c) continue;
      if (c.type === "checkbox") c.checked = v; else c.value = v;
    }
    if (focusNota && document.getElementById(focusNota)) document.getElementById(focusNota).focus();
  }
}

// ---------- Criteris estructurats («Nou criteri») ----------
// Un criteri es desa com una nota normal de la memòria compartida, amb un text
// llegible per a persones i assistents (memoria_llegeix el torna tal qual):
//   9xADN criteri
//   Projecte: Tramuntana
//   Regla: 14 dies de prova només per a clients nous
//   Excepció: Els clients actuals mantenen 30 dies
// Les etiquetes es desen sempre en català (format canònic) i el panell les
// mostra traduïdes. Les notes antigues en text lliure es continuen mostrant igual.
const MARCA_CRITERI = "9xADN criteri";

function unaLinia(s) { return String(s || "").replace(/\s+/g, " ").trim(); }

function formatCriteri(c) {
  let t = MARCA_CRITERI + "\nProjecte: " + unaLinia(c.projecte) + "\nRegla: " + unaLinia(c.regla);
  if (unaLinia(c.excepcio)) t += "\nExcepció: " + unaLinia(c.excepcio);
  return t;
}

function parseCriteri(valor) {
  const linies = String(valor || "").replace(/\r/g, "").split("\n").map((l) => l.trim()).filter((l) => l !== "");
  if (!linies.length || linies[0] !== MARCA_CRITERI) return null;
  const c = { projecte: "", regla: "", excepcio: "" };
  for (const l of linies.slice(1)) {
    const m = /^(Projecte|Regla|Excepció|Excepcio):\s*(.*)$/.exec(l);
    if (!m) return null;
    if (m[1] === "Projecte") c.projecte = m[2];
    else if (m[1] === "Regla") c.regla = m[2];
    else c.excepcio = m[2];
  }
  if (!c.projecte || !c.regla) return null;
  return c;
}

function clauCriteri(projecte) {
  const slug = unaLinia(projecte).toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g, "").replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "").slice(0, 80);
  return "criteri/" + (slug || "sense-nom");
}

function formulariCriteri(nota) {
  const previ = nota ? parseCriteri(nota.valor) : null;
  const f = elT("form", null, "formulari nota-form criteri-form");
  f.noValidate = true;
  f.append(elT("p", nota ? "Edita el criteri" : "Nou criteri", "subtitol"));
  f.append(elT("p", "Un criteri té un projecte, la regla i, si cal, una excepció. Els assistents el llegeixen sencer des de la memòria compartida.", "suau"));
  const p = campText("criteri-projecte", "Projecte", previ ? previ.projecte : (filtreProjecte && filtreProjecte !== SENSE_PROJECTE ? nomFiltreProjecte() : ""), { placeholder: "Tramuntana" });
  const r = campText("criteri-regla", "Regla", previ ? previ.regla : "", { placeholder: "14 dies de prova només per a clients nous" });
  const x = campText("criteri-excepcio", "Excepció o abast (opcional)", previ ? previ.excepcio : "", { placeholder: "Els clients actuals mantenen 30 dies" });
  for (const c of [p, r, x]) {
    const lab = c.w.querySelector("label");
    const k = lab && X47[lab.textContent];
    if (k) { lab.dataset.t = k; lab.textContent = t(k); }
    const pk = X47[c.i.placeholder];
    if (pk) { c.i.dataset.t = pk; c.i.dataset.tattr = "placeholder"; c.i.placeholder = t(pk); }
  }
  f.append(p.w, r.w, x.w);
  const lab = elT("label", null, "casella");
  const chk = elT("input");
  chk.type = "checkbox";
  chk.id = "criteri-nomes-lectura";
  chk.checked = !!(nota && nota.nomes_lectura);
  lab.append(chk, elT("span", "Només lectura (els assistents la poden llegir però no canviar)"));
  f.append(lab);
  const err = elT("p", null, "error");
  err.setAttribute("role", "alert");
  err.hidden = true;
  f.append(err);
  const bs = elT("div", null, "botons");
  const desa = elT("button", "Desa el criteri", "boto");
  desa.type = "submit";
  bs.append(desa, botoX("Cancel·la", "vora", () => { memoriaForm = null; memoriaError = ""; if (estat) repintaMemoria(); }));
  f.append(bs);
  f.onsubmit = (ev) => {
    ev.preventDefault();
    const projecte = unaLinia(p.i.value);
    const regla = unaLinia(r.i.value);
    if (!projecte) { err.textContent = tx("Escriu el projecte del criteri."); err.hidden = false; p.i.focus(); return; }
    if (!regla) { err.textContent = tx("Escriu la regla del criteri."); err.hidden = false; r.i.focus(); return; }
    const valor = formatCriteri({ projecte, regla, excepcio: x.i.value });
    let clau = nota ? nota.clau : clauCriteri(projecte);
    if (!nota) {
      const claus = new Set((memoriaNotes || []).map((n) => n.clau));
      let i = 2;
      const base = clau;
      while (claus.has(clau)) { clau = base + "-" + i; i++; }
    }
    const cos = nota ? { accio: "edita", clau, valor, nomes_lectura: chk.checked } : { accio: "crea", clau, valor, nomes_lectura: chk.checked };
    void desaNota(cos, nota ? tx("Criteri actualitzat.") : tx("Criteri desat a la memòria compartida."));
  };
  return f;
}

// ---------- Filtre per projecte ----------
// El projecte d'una nota és el del criteri estructurat («Projecte: …») o, si
// no, el camp «projecte» desat amb la nota (el servidor el torna a «projecte»).
const SENSE_PROJECTE = "\u0000sense";
let filtreProjecte = ""; // "" = tots, SENSE_PROJECTE = sense projecte, o el nom normalitzat

function normProjecte(s) { return unaLinia(s).toLowerCase(); }

function projecteNota(x) {
  const c = parseCriteri(x.valor);
  if (c && c.projecte) return unaLinia(c.projecte);
  return unaLinia(x.projecte || "");
}

// Projectes detectats: [{clau, nom}], ordenats pel nom.
function projectesDetectats(notes) {
  const m = new Map();
  for (const x of notes) {
    const p = projecteNota(x);
    if (p && !m.has(normProjecte(p))) m.set(normProjecte(p), p);
  }
  return [...m.entries()].map(([clau, nom]) => ({ clau, nom })).sort((a, b) => a.nom.localeCompare(b.nom));
}

function notaAlFiltre(x) {
  if (!filtreProjecte) return true;
  const p = normProjecte(projecteNota(x));
  if (filtreProjecte === SENSE_PROJECTE) return p === "";
  return p === filtreProjecte;
}

// Nom del projecte filtrat per a la capçalera del Markdown ("" si no n'hi ha).
function nomFiltreProjecte() {
  if (!filtreProjecte) return "";
  if (filtreProjecte === SENSE_PROJECTE) return tx("Sense projecte");
  const p = projectesDetectats(memoriaNotes || []).find((q) => q.clau === filtreProjecte);
  return p ? p.nom : filtreProjecte;
}


// Traducció semàntica dels textos nous (projectes, descartes, diagnòstic, criteris).
const X47 = {"Reconsidera si… (opcional)": "x47.s01", "P. ex. si arriben 3 peticions de clients": "x47.s02", "Pots deixar-ho en blanc: prem Retorn o «Confirma el rebuig».": "x47.s03", "Confirma el rebuig": "x47.s04", "La condició pot tenir com a molt 300 caràcters.": "x47.s05", "Rebutjat: no es farà res. Ho trobaràs a «Descartes i reconsideració».": "x47.s06", "Descartes i reconsideració": "x47.s07", "Propostes que has rebutjat i, si la vas escriure, la condició per tornar-les a plantejar. Desat només al teu ordinador.": "x47.s08", "No s'han pogut llegir els descartes.": "x47.s09", "Encara no has rebutjat cap proposta.": "x47.s10", "Reconsidera si…": "x47.s11", "No s'han pogut esborrar els descartes.": "x47.s12", "Vols esborrar tots els descartes?": "x47.s13", "Sí, esborra-ho tot": "x47.s14", "Esborra tots els descartes": "x47.s15", "Tots": "x47.s16", "Sense projecte": "x47.s17", "Filtra per projecte": "x47.s18", "No hi ha cap nota en aquest projecte.": "x47.s19", "Per què ha tornat a passar?": "x47.s20", "Diagnòstic local a partir del que 9xADN ja registra: les notes desades i l'última lectura de la memòria de cada assistent. No s'envia res enlloc.": "x47.s21", "Assistent": "x47.s22", "Projecte o regla (opcional)": "x47.s23", "Tots els projectes": "x47.s24", "Fes el diagnòstic": "x47.s25", "Tanca": "x47.s26", "No s'ha pogut fer el diagnòstic.": "x47.s27", "Projecte": "x47.s28", "El criteri no s'ha desat mai": "x47.s29", "No hi ha cap nota ni criteri desat": "x47.s30", " a la memòria compartida.": "x47.s31", "Desa primer el criteri al projecte ": "x47.s32", "Desa primer el criteri amb «+ Nou criteri».": "x47.s33", "L'assistent no ha llegit mai la memòria compartida": "x47.s34", "no té cap lectura registrada de la memòria compartida de 9xADN.": "x47.s35", "Demana a ": "x47.s36", " que llegeixi la teva memòria de 9xADN.": "x47.s37", "L'assistent va llegir una versió antiga": "x47.s38", "va llegir la memòria per última vegada abans de l'últim canvi del criteri.": "x47.s39", " que torni a llegir la teva memòria de 9xADN.": "x47.s40", "Hi ha criteris que es poden trepitjar": "x47.s41", "Hi ha dues o més notes al mateix projecte": "x47.s42", ". Revisa-les i unifica-les si es contradiuen.": "x47.s43", "Revisa les notes llistades i deixa'n una de sola per projecte si diuen coses diferents.": "x47.s44", "L'assistent va llegir la versió vigent": "x47.s45", "va llegir la memòria després de l'últim canvi. Pot ser que el model no hagi aplicat el criteri, o que l'acció passés fora de 9xADN: amb el registre local de MCP no hi ha més evidència.": "x47.s46", "Recorda a ": "x47.s47", " el criteri vigent i, si cal, marca'l com a només lectura.": "x47.s48", "Última lectura de la memòria": "x47.s49", "Últim canvi del criteri": "x47.s50", "Cap lectura registrada": "x47.s51", "Notes del mateix projecte:": "x47.s52", "Següent pas: ": "x47.s53", "+ Nou criteri": "x47.s54", "Copia resum en Markdown": "x47.s55", "Copia en Markdown": "x47.s56", "Edita el criteri": "x47.s57", "Nou criteri": "x47.s58", "Un criteri té un projecte, la regla i, si cal, una excepció. Els assistents el llegeixen sencer des de la memòria compartida.": "x47.s59", "Regla": "x47.s60", "Excepció o abast (opcional)": "x47.s61", "Excepció": "x47.s62", "Només lectura (els assistents la poden llegir però no canviar)": "x47.s63", "Desa el criteri": "x47.s64", "Escriu el projecte del criteri.": "x47.s65", "Escriu la regla del criteri.": "x47.s66", "Criteri actualitzat.": "x47.s67", "Criteri desat a la memòria compartida.": "x47.s68", "Resum en Markdown copiat. Enganxa'l a ChatGPT, a Gemini o envia'l a un col·laborador.": "x47.s69", "No s'ha pogut copiar sol: selecciona el text i copia'l.": "x47.s70", "14 dies de prova només per a clients nous": "x47.s71", "Els clients actuals mantenen 30 dies": "x47.s72", "Cancel·la": "common.cancel", "Rebutja": "approval.reject", "Aprova": "x47.s73", "Aprova la còpia": "x47.s74", "Copia instrucció per a l’assistent": "x47.s75", "Perquè un assistent llegeixi els teus criteris de 9xADN abans de treballar, enganxa aquesta instrucció a les instruccions del projecte o personalitzades de Claude Desktop, o a les regles (Rules) de Grok Build.": "x47.s76", "Instrucció per a l’assistent copiada. Enganxa-la a les instruccions de Claude Desktop o a les regles de Grok Build.": "x47.s77"};
function tx(s) { const k = X47[s]; return k ? t(k) : s; }
function elT(tag, text, cls) { const e = el(tag, typeof text === "string" ? tx(text) : text, cls); const k = typeof text === "string" ? X47[text] : null; if (k) e.dataset.t = k; return e; }
function botoX(text, cls, fn) { const b = boto(tx(text), cls, fn); const k = X47[text]; if (k) b.dataset.t = k; return b; }

function repintaMemoria() { pintaMemoriaNova(); aplicaSemantics(); aplicaIdioma(); }

// La barra de filtre només té sentit si hi ha almenys 2 opcions reals a part de «Tots»:
// 2 projectes o més, o 1 projecte i alguna nota sense projecte.
function calFiltreProjectes(totes) {
  const projectes = projectesDetectats(totes).length;
  const sense = totes.some((x) => !projecteNota(x));
  return projectes + (sense ? 1 : 0) >= 2 && projectes >= 1;
}

// Menú «⋯» de la capçalera de Memòria: accions secundàries (+ Nova nota,
// Per què ha tornat a passar?, Copia instrucció per a l'assistent).
let menuMesObert = false;
function menuMesMemoria() {
  const d = el("details", null, "menu-mes");
  d.open = menuMesObert;
  d.addEventListener("toggle", () => { menuMesObert = d.open; });
  const sm = te("summary", "memory.more", "boto vora petit menu-mes-boto");
  sm.setAttribute("aria-label", t("memory.moreLabel"));
  sm.dataset.t = "memory.moreLabel";
  sm.dataset.tattr = "aria-label";
  sm.title = t("memory.moreLabel");
  d.append(sm);
  const llista = el("div", null, "menu-mes-llista");
  const item = (b) => { b.classList.add("menu-mes-item"); llista.append(b); return b; };
  item(botoT("memory.new", "vora petit", () => { menuMesObert = false; obreNotaNova(); }));
  const diag = item(botoX("Per què ha tornat a passar?", "vora petit", () => { menuMesObert = false; diagnosticObert = !diagnosticObert; diagnosticResultat = null; pintaMemoriaNova(); aplicaIdioma(); const b = $("diag-assistent"); if (b && diagnosticObert) b.focus(); else { const m = document.querySelector(".menu-mes > summary"); if (m) m.focus(); } }));
  diag.setAttribute("aria-expanded", String(diagnosticObert));
  item(botoX("Copia instrucció per a l’assistent", "vora petit", () => { menuMesObert = false; void copiaInstruccioAssistent(); pintaMemoriaNova(); aplicaSemantics(); }));
  d.append(llista);
  return d;
}
function tancaMenuMes(tornaFocus) {
  if (!menuMesObert) return;
  menuMesObert = false;
  const d = document.querySelector(".menu-mes");
  if (d) {
    d.open = false;
    if (tornaFocus) { const sm = d.querySelector("summary"); if (sm) sm.focus(); }
  }
}
document.addEventListener("click", (ev) => {
  if (!menuMesObert) return;
  const d = document.querySelector(".menu-mes");
  if (d && !d.contains(ev.target)) { menuMesObert = false; d.open = false; }
});
document.addEventListener("keydown", (ev) => {
  if (ev.key !== "Escape") return;
  if (menuMesObert) { ev.preventDefault(); tancaMenuMes(true); return; }
  if (rebuigObert) {
    rebuigObert = "";
    rebuigText = "";
    if (estat) pinta();
    aplicaIdioma();
  }
});

function barraProjectes(totes) {
  const projectes = projectesDetectats(totes);
  if (filtreProjecte && filtreProjecte !== SENSE_PROJECTE && !projectes.some((p) => p.clau === filtreProjecte)) filtreProjecte = "";
  const nav = elT("div", null, "filtre-projectes");
  nav.setAttribute("role", "group");
  nav.setAttribute("aria-label", tx("Filtra per projecte"));
  const pill = (clau, text, dades) => {
    const b = elT("button", text, "pill-projecte" + (filtreProjecte === clau ? " triat" : ""));
    b.type = "button";
    b.setAttribute("aria-pressed", String(filtreProjecte === clau));
    if (dades) b.setAttribute("data-notr", "");
    b.onclick = () => { filtreProjecte = clau; diagnosticResultat = null; repintaMemoria(); aplicaIdioma(); };
    nav.append(b);
  };
  pill("", "Tots");
  for (const p of projectes) {
    const b = elT("button", p.nom, "pill-projecte" + (filtreProjecte === p.clau ? " triat" : ""));
    b.type = "button";
    b.setAttribute("aria-pressed", String(filtreProjecte === p.clau));
    b.onclick = () => { filtreProjecte = p.clau; diagnosticResultat = null; repintaMemoria(); aplicaIdioma(); };
    nav.append(b);
  }
  if (totes.some((x) => !projecteNota(x))) pill(SENSE_PROJECTE, "Sense projecte");
  return nav;
}

// ---------- «Per què ha tornat a passar?» (diagnòstic local) ----------
let diagnosticObert = false;
let diagnosticResultat = null; // {codi, …} o {error}
let diagnosticClient = "claude";
let diagnosticAbast = null; // null = segueix el filtre actiu; "" = tots; nom de projecte; o "clau:<clau>"

function campSeleccio(id, etiqueta, opcions, valor) {
  const w = elT("div", null, "camp");
  const l = elT("label", etiqueta);
  l.htmlFor = id;
  const s = elT("select");
  s.id = id;
  for (const [v, txt, notr] of opcions) {
    const o = elT("option", txt);
    o.value = v;
    if (notr) o.setAttribute("data-notr", "");
    s.append(o);
  }
  s.value = valor;
  w.append(l, s);
  return { w, s };
}

function caixaDiagnostic(totes) {
  const caixa = elT("div", null, "diagnostic");
  caixa.append(elT("p", "Per què ha tornat a passar?", "subtitol"));
  caixa.append(elT("p", "Diagnòstic local a partir del que 9xADN ja registra: les notes desades i l'última lectura de la memòria de cada assistent. No s'envia res enlloc.", "suau"));
  const a = campSeleccio("diag-assistent", "Assistent", [["claude", "Claude Desktop", true], ["grok-build", "Grok Build", true]], diagnosticClient);
  a.s.onchange = () => { diagnosticClient = a.s.value; };
  const opcions = [["", "Tots els projectes"]];
  for (const p of projectesDetectats(totes)) opcions.push(["p:" + p.nom, p.nom, true]);
  if (totes.some((x) => !projecteNota(x))) opcions.push(["p:-", "Sense projecte"]);
  for (const x of totes) opcions.push(["clau:" + x.clau, x.clau, true]);
  let valor = diagnosticAbast;
  if (valor === null) {
    valor = "";
    if (filtreProjecte === SENSE_PROJECTE) valor = "p:-";
    else if (filtreProjecte) { const p = projectesDetectats(totes).find((q) => q.clau === filtreProjecte); if (p) valor = "p:" + p.nom; }
  }
  if (!opcions.some(([v]) => v === valor)) valor = "";
  const b = campSeleccio("diag-abast", "Projecte o regla (opcional)", opcions, valor);
  b.s.onchange = () => { diagnosticAbast = b.s.value; };
  const camps = elT("div", null, "diag-camps");
  camps.append(a.w, b.w);
  caixa.append(camps);
  const bs = elT("div", null, "botons");
  bs.append(botoX("Fes el diagnòstic", "petit", () => { diagnosticClient = a.s.value; diagnosticAbast = b.s.value; void fesDiagnostic(); }));
  bs.append(botoX("Tanca", "vora petit", () => { diagnosticObert = false; diagnosticResultat = null; repintaMemoria(); aplicaIdioma(); }));
  caixa.append(bs);
  if (diagnosticResultat) caixa.append(resultatDiagnostic(diagnosticResultat));
  return caixa;
}

async function fesDiagnostic() {
  const q = new URLSearchParams({ client: diagnosticClient });
  const ab = diagnosticAbast || "";
  if (ab.startsWith("p:")) q.set("projecte", ab.slice(2));
  else if (ab.startsWith("clau:")) q.set("clau", ab.slice(5));
  try {
    diagnosticResultat = await api("/api/diagnostic?" + q.toString());
  } catch (err) {
    diagnosticResultat = { error: err.message || "error" };
  }
  repintaMemoria();
  aplicaIdioma();
}

function nomDiag(c) { return c === "grok-build" ? "Grok Build" : "Claude Desktop"; }

function resultatDiagnostic(d) {
  const box = elT("div", null, "diag-resultat");
  box.setAttribute("role", "status");
  if (d.error) { box.append(elT("p", "No s'ha pogut fer el diagnòstic.", "error")); return box; }
  const nom = nomDiag(d.client);
  const sense = d.projecte === "-";
  const abast = () => {
    const sp = elT("span");
    if (d.projecte) {
      sp.append(document.createTextNode(tx(" (")), document.createTextNode(tx("Projecte")), document.createTextNode(tx(": ")));
      const n = elT("span", sense ? "Sense projecte" : d.projecte);
      if (!sense) n.setAttribute("data-notr", "");
      sp.append(n, document.createTextNode(tx(")")));
    } else if (d.clau) {
      const n = elT("span", " (" + d.clau + ")");
      n.setAttribute("data-notr", "");
      sp.append(n);
    }
    return sp;
  };
  const frase = (cls, parts) => {
    const p = elT("p", null, cls);
    for (const x of parts) p.append(typeof x === "string" ? document.createTextNode(tx(x)) : x);
    return p;
  };
  let titol = "", detall = [], accio = [];
  switch (d.codi) {
    case "criteri_no_desat":
      titol = "El criteri no s'ha desat mai";
      detall = ["No hi ha cap nota ni criteri desat", abast(), " a la memòria compartida."];
      accio = d.projecte && !sense ? ["Desa primer el criteri al projecte ", Object.assign(elT("span", d.projecte), {}), "."] : ["Desa primer el criteri amb «+ Nou criteri»."];
      if (d.projecte && !sense) accio[1].setAttribute("data-notr", "");
      break;
    case "sense_lectura_mcp":
      titol = "L'assistent no ha llegit mai la memòria compartida";
      detall = [nom + " ", "no té cap lectura registrada de la memòria compartida de 9xADN."];
      accio = ["Demana a ", nom, " que llegeixi la teva memòria de 9xADN."];
      break;
    case "versio_antiga":
      titol = "L'assistent va llegir una versió antiga";
      detall = [nom + " ", "va llegir la memòria per última vegada abans de l'últim canvi del criteri."];
      accio = ["Demana a ", nom, " que torni a llegir la teva memòria de 9xADN."];
      break;
    case "possible_conflicte":
      titol = "Hi ha criteris que es poden trepitjar";
      detall = ["Hi ha dues o més notes al mateix projecte", abast(), ". Revisa-les i unifica-les si es contradiuen."];
      accio = ["Revisa les notes llistades i deixa'n una de sola per projecte si diuen coses diferents."];
      break;
    default:
      titol = "L'assistent va llegir la versió vigent";
      detall = [nom + " ", "va llegir la memòria després de l'últim canvi. Pot ser que el model no hagi aplicat el criteri, o que l'acció passés fora de 9xADN: amb el registre local de MCP no hi ha més evidència."];
      accio = ["Recorda a ", nom, " el criteri vigent i, si cal, marca'l com a només lectura."];
  }
  box.dataset.codi = d.codi || "";
  box.append(elT("p", titol, "diag-titol"));
  box.append(frase("", detall));
  if (d.codi !== "criteri_no_desat") {
    const dl = elT("dl", null, "diag-hores");
    const dd1 = elT("dd", d.ultima_lectura_memoria ? dataHora(d.ultima_lectura_memoria) : "Cap lectura registrada");
    if (d.ultima_lectura_memoria) dd1.setAttribute("data-notr", "");
    const dd2 = elT("dd", d.ultima_modificacio ? dataHora(d.ultima_modificacio) : "—");
    dd2.setAttribute("data-notr", "");
    dl.append(elT("dt", "Última lectura de la memòria"), dd1, elT("dt", "Últim canvi del criteri"), dd2);
    box.append(dl);
  }
  if ((d.conflictes || []).length >= 2 && d.codi !== "criteri_no_desat") {
    box.append(elT("p", "Notes del mateix projecte:", "meta"));
    const ul = elT("ul", null, "diag-conflictes");
    for (const c of d.conflictes) {
      const li = elT("li", c.clau + (c.projecte ? " · " + c.projecte : "") + (c.actualitzat ? " · " + dataHora(c.actualitzat) : ""));
      li.setAttribute("data-notr", "");
      ul.append(li);
    }
    box.append(ul);
  }
  const p = frase("diag-accio", accio);
  p.prepend(elT("strong", "Següent pas: "));
  box.append(p);
  return box;
}

// ---------- Descartes i reconsideració ----------
let descartes = null;
let descartesObert = false;
let descartesBuida = false;

async function carregaDescartes() {
  try { const r = await api("/api/descartes"); descartes = r.descartes || []; } catch (_) { descartes = null; }
  pintaDescartes();
  aplicaIdioma();
}

// El resum es desa en català («claude proposa 9x_memoria_desa sobre projecte X: …»).
// En EN/ES es tradueixen només els connectors fixos; la resta (agent, acció, recurs, resum) no es toca.
function resumDescartVisible(resum) {
  const s = String(resum || "");
  if (idioma === "ca" || !s) return s;
  const m = /^(\S+) proposa (\S+)(?: sobre (\S+))?([\s\S]*)$/.exec(s);
  if (!m) return s;
  const verb = idioma === "es" ? " propone " : " proposes ";
  const sobre = idioma === "es" ? " sobre " : " on ";
  return m[1] + verb + m[2] + (m[3] ? sobre + m[3] : "") + (m[4] || "");
}

function pintaDescartes() {
  const caixa = $("f-descartes");
  if (!caixa) return;
  caixa.replaceChildren();
  const d = elT("details", null, "us-local descartes");
  d.open = descartesObert;
  d.addEventListener("toggle", () => { descartesObert = d.open; });
  const llista = descartes || [];
  const sm = elT("summary", "Descartes i reconsideració");
  if (llista.length) { const n = elT("span", " (" + llista.length + ")"); n.setAttribute("data-notr", ""); sm.append(n); }
  d.append(sm);
  d.append(elT("p", "Propostes que has rebutjat i, si la vas escriure, la condició per tornar-les a plantejar. Desat només al teu ordinador.", "suau"));
  if (descartes === null) {
    d.append(elT("p", "No s'han pogut llegir els descartes.", "suau"));
  } else if (!llista.length) {
    d.append(elT("p", "Encara no has rebutjat cap proposta.", "suau"));
  } else {
    const ul = elT("ul", null, "descartes-llista");
    for (const x of llista) {
      const li = elT("li");
      const r = elT("p", null, "descart-resum");
      r.setAttribute("data-notr", "");
      r.textContent = resumDescartVisible(x.resum || "");
      li.append(r);
      const meta = [x.assistent ? nomAssistent(x.assistent) : "", x.quan ? dataHora(x.quan) : ""].filter(Boolean).join(" · ");
      if (meta) li.append(elT("p", meta, "meta"));
      if (x.reconsiderar_si) {
        const c = elT("p", null, "descart-condicio");
        c.append(elT("strong", "Reconsidera si…"), document.createTextNode(" " + x.reconsiderar_si));
        li.append(c);
      }
      li.append(botoT("memory.delete", "vora petit", async () => {
        try { const r = await api("/api/descartes", { accio: "esborra", id: x.id }); descartes = r.descartes || []; } catch (_) { avis("No s'han pogut esborrar els descartes.", "error"); }
        pintaDescartes(); aplicaIdioma();
      }));
      ul.append(li);
    }
    d.append(ul);
    if (descartesBuida) {
      const c = elT("div", null, "confirma-inline");
      c.append(elT("span", "Vols esborrar tots els descartes?"));
      c.append(botoX("Sí, esborra-ho tot", "petit perill", async () => {
        try { const r = await api("/api/descartes", { accio: "buida" }); descartes = r.descartes || []; } catch (_) { avis("No s'han pogut esborrar els descartes.", "error"); }
        descartesBuida = false; pintaDescartes(); aplicaIdioma();
      }));
      c.append(botoX("Cancel·la", "vora petit", () => { descartesBuida = false; pintaDescartes(); aplicaIdioma(); }));
      d.append(c);
    } else {
      d.append(botoX("Esborra tots els descartes", "vora petit", () => { descartesBuida = true; pintaDescartes(); aplicaIdioma(); }));
    }
  }
  caixa.append(d);
}

function mostraCriteri(li, c) {
  const dl = elT("dl", null, "criteri");
  const fila = (etiq, val, cls) => {
    dl.append(elT("dt", etiq, "criteri-etiqueta " + cls), elT("dd", val, "criteri-valor"));
  };
  fila("Projecte", c.projecte, "criteri-projecte");
  fila("Regla", c.regla, "criteri-regla");
  if (c.excepcio) fila("Excepció", c.excepcio, "criteri-excepcio");
  li.append(dl);
}

// ---------- Resum en Markdown ----------
const TEXT_RESUM = {
  ca: { titol: "# Criteris compartits de 9xADN", projecte: "Projecte", regla: "Regla", excepcio: "Excepció", nota: "Segueix aquests criteris tal com estan escrits, incloses les excepcions, abans de proposar canvis." },
  es: { titol: "# Criterios compartidos de 9xADN", projecte: "Proyecto", regla: "Regla", excepcio: "Excepción", nota: "Sigue estos criterios tal como están escritos, incluidas las excepciones, antes de proponer cambios." },
  en: { titol: "# 9xADN shared rules", projecte: "Project", regla: "Rule", excepcio: "Exception", nota: "Follow these rules as written, exceptions included, before proposing changes." },
};

function mdText(s) { return String(s || "").replace(/\s+/g, " ").trim(); }

// Només el contingut triat: mai dates, autors, rutes ni identificadors interns.
function resumMarkdown(notes, lang, projecte) {
  const tx = TEXT_RESUM[lang] || TEXT_RESUM.en;
  const out = [tx.titol + (projecte ? " · " + tx.projecte + ": " + mdText(projecte) : ""), ""];
  for (const n of notes) {
    const c = parseCriteri(n.valor);
    if (c) {
      out.push("## " + mdText(c.projecte), "", "- **" + tx.regla + "**: " + mdText(c.regla));
      if (c.excepcio) out.push("- **" + tx.excepcio + "**: " + mdText(c.excepcio));
    } else {
      out.push("## " + mdText(n.clau), "");
      for (const l of String(n.valor || "").split("\n")) out.push(l.trim() === "" ? "" : l);
    }
    out.push("");
  }
  out.push("---", "", tx.nota, "");
  return out.join("\n");
}


// Instrucció permanent (2 línies) perquè un assistent consulti 9xADN sol.
const INSTRUCCIO_ASSISTENT = {
  en: "Before drafting, editing, or answering about one of my projects, call 9x_memoria_llegeix in 9xADN (pass projecte when you know the project name) and follow every current rule and exception.\nNever overwrite protected (read-only) notes. When you propose a meaningful change or action through 9xADN, call 9x_accio_proposa and wait for my approval.",
  ca: "Abans de redactar, editar o respondre sobre un dels meus projectes, crida 9x_memoria_llegeix de 9xADN (passa projecte quan sàpigues el nom del projecte) i segueix totes les regles i excepcions vigents.\nNo sobreescriguis mai les notes protegides (només lectura). Quan proposis un canvi o una acció rellevant a través de 9xADN, crida 9x_accio_proposa i espera la meva aprovació.",
  es: "Antes de redactar, editar o responder sobre uno de mis proyectos, llama a 9x_memoria_llegeix de 9xADN (pasa projecte cuando sepas el nombre del proyecto) y sigue todas las reglas y excepciones vigentes.\nNo sobrescribas nunca las notas protegidas (solo lectura). Cuando propongas un cambio o una acción relevante a través de 9xADN, llama a 9x_accio_proposa y espera mi aprobación.",
};
function instruccioAssistent() {
  return INSTRUCCIO_ASSISTENT[idioma] || INSTRUCCIO_ASSISTENT.en;
}
async function copiaInstruccioAssistent() {
  const ok = await copiaAlPortaretalls(instruccioAssistent());
  if (ok) avis(tx("Instrucció per a l’assistent copiada. Enganxa-la a les instruccions de Claude Desktop o a les regles de Grok Build."));
  else avis(tx("No s'ha pogut copiar sol: selecciona el text i copia'l."), "error");
}
function blocInstruccioAssistent() {
  const caixa = elT("div", null, "instruccio-assistent");
  caixa.append(botoX("Copia instrucció per a l’assistent", "vora petit", () => { void copiaInstruccioAssistent(); }));
  caixa.append(elT("p", "Perquè un assistent llegeixi els teus criteris de 9xADN abans de treballar, enganxa aquesta instrucció a les instruccions del projecte o personalitzades de Claude Desktop, o a les regles (Rules) de Grok Build.", "meta"));
  return caixa;
}

async function copiaAlPortaretalls(text) {
  try {
    if (navigator.clipboard && window.isSecureContext !== false) {
      await navigator.clipboard.writeText(text);
      return true;
    }
  } catch (_) { /* provem el mètode alternatiu */ }
  const ta = elT("textarea");
  ta.value = text;
  ta.setAttribute("readonly", "");
  ta.style.position = "fixed";
  ta.style.opacity = "0";
  document.body.append(ta);
  ta.select();
  let ok = false;
  try { ok = document.execCommand("copy"); } catch (_) { ok = false; }
  ta.remove();
  return ok;
}

async function copiaResum(notes, projecte) {
  const ok = await copiaAlPortaretalls(resumMarkdown(notes, idioma, projecte || ""));
  if (ok) {
    avis(tx("Resum en Markdown copiat. Enganxa'l a ChatGPT, a Gemini o envia'l a un col·laborador."));
    try { await api("/api/comptadors/copia", { fet: true }); } catch (_) { /* comptador opcional */ }
    void carregaComptadors();
  } else {
    avis(tx("No s'ha pogut copiar sol: selecciona el text i copia'l."), "error");
  }
}

// ---------- Ús local (comptadors només en aquest ordinador) ----------
let comptadors = null;
let comptadorsObert = false;
let comptadorsConfirma = false;

async function carregaComptadors() {
  try { comptadors = await api("/api/comptadors"); } catch (_) { comptadors = null; }
  pintaUsLocal();
  aplicaIdioma();
}

function pintaUsLocal() {
  const caixa = $("f-us-local");
  if (!caixa) return;
  caixa.replaceChildren();
  const d = el("details", null, "us-local");
  d.open = comptadorsObert;
  d.addEventListener("toggle", () => { comptadorsObert = d.open; });
  d.append(te("summary", "usage.title"));
  d.append(el("p", "Desat només al teu ordinador · No s'envia enlloc", "suau"));
  if (!comptadors) {
    d.append(el("p", "No s'han pogut llegir els comptadors locals.", "suau"));
  } else {
    const ul = el("ul", null, "us-llista");
    const fila = (n, txt) => { const li = el("li"); li.append(el("strong", String(Number(n) || 0)), document.createTextNode(" " + txt)); ul.append(li); };
    fila(comptadors.dies_actius, "dies actius");
    fila(comptadors.sessions_iniciades, "sessions iniciades");
    fila(comptadors.lectures_sessio_posterior, "lectures de la memòria en un dia posterior al primer desat");
    fila(comptadors.assistents_verificats, "assistents verificats (Claude Desktop, Grok Build)");
    fila(comptadors.criteris_desats, "notes i criteris desats");
    fila(comptadors.resums_copiats, "resums copiats");
    d.append(ul);
  }
  if (comptadorsConfirma) {
    const c = el("div", null, "confirma-inline");
    c.append(el("span", "Vols posar a zero els comptadors locals? Les notes no es toquen."));
    c.append(boto("Sí, reinicia", "petit perill", async () => {
      try { comptadors = await api("/api/comptadors/reinicia", { confirma: true }); avis("Comptadors locals reiniciats."); } catch (_) { avis("No s'han pogut reiniciar els comptadors locals.", "error"); }
      comptadorsConfirma = false;
      pintaUsLocal();
      aplicaIdioma();
    }));
    c.append(boto("Cancel·la", "vora petit", () => { comptadorsConfirma = false; pintaUsLocal(); aplicaIdioma(); }));
    d.append(c);
  } else {
    d.append(boto("Reinicia els comptadors", "vora petit", () => { comptadorsConfirma = true; comptadorsObert = true; pintaUsLocal(); aplicaIdioma(); }));
  }
  caixa.append(d);
}

const pintaHubBase = pinta;
pinta = function () {
  pintaHubBase();
  if (!estat) return;
  pintaHub(estat);
  pintaFranja(estat);
  void carregaMemoria();
  repintaMemoria();
  void carregaComptadors();
  void carregaDescartes();
  const p = $("pastilla");
  if (estat.aturat) p.textContent = "Coordinació pausada";
};

window.addEventListener("DOMContentLoaded", () => preparaPestanyes());

// ---------- Idioma del panell: CA · ES · EN ----------
// El català és el text per defecte de l'HTML i del codi. En ES o EN, després de
// cada pintat es tradueixen els textos visibles (mai el contingut de les notes,
// les claus, les rutes ni el JSON de configuració).
const CLAU_LANG = "9xadn_lang";
const I18N = {
  es: {
 "9xADN · el meu ordinador": "9xADN · mi ordenador",
 "Vés a l'acció": "Ir a la acción",
 "El meu ordinador": "Mi ordenador",
 "Carregant…": "Cargando…",
 "Tasques": "Tareas",
 "Vista visual": "Vista visual",
 "Actualitza": "Actualizar",
 "Pausa la coordinació": "Pausar coordinación",
 "Pausa": "Pausa",
 "Tanca 9xADN": "Cerrar 9xADN",
 "Vols tancar 9xADN?": "¿Quieres cerrar 9xADN?",
 "Sí, tanca": "Sí, cerrar",
 "Cancel·la": "Cancelar",
 "Tot està aturat.": "Todo está detenido.",
 "No es copia cap fitxer i cap assistent d'IA no rep cap sí fins que ho reprenguis.": "No se copia ningún archivo y ningún asistente de IA recibe un sí hasta que lo reanudes.",
 "Reprèn": "Reanudar",
 "Salta": "Saltar",
 "Hola!": "¡Hola!",
 "9xADN et dona una memòria compartida per als teus assistents d'IA i et deixa aprovar les accions que et proposen per la connexió MCP.": "9xADN te da una memoria compartida para tus asistentes de IA y te deja aprobar las acciones que te proponen por la conexión MCP.",
 "Tot passa en aquest ordinador. És un govern cooperatiu: els assistents que passen per 9xADN et demanen el sí aquí.": "Todo pasa en este ordenador. Es un gobierno cooperativo: los asistentes que pasan por 9xADN te piden el sí aquí.",
 "Comença": "Empezar",
 "Què vols activar?": "¿Qué quieres activar?",
 "Pots triar-ne més d'una. Ho podràs canviar quan vulguis.": "Puedes elegir más de una. Podrás cambiarlo cuando quieras.",
 "Còpia de seguretat d'una carpeta": "Copia de seguridad de una carpeta",
 "Tria una carpeta (Documents, fotos…). Quan hi hagi fitxers nous, et demanarem el sí abans de copiar-los.": "Elige una carpeta (Documentos, fotos…). Cuando haya archivos nuevos, te pediremos el sí antes de copiarlos.",
 "Connectar els meus assistents d'IA": "Conectar mis asistentes de IA",
 "Claude, Grok Build i altres et proposaran accions aquí per la connexió MCP.": "Claude, Grok Build y otros te propondrán acciones aquí por la conexión MCP.",
 "Revisar canvis de codi": "Revisar cambios de código",
 "Per a qui programa: avisa si dos assistents han tocat el mateix fitxer d'un projecte.": "Para quien programa: avisa si dos asistentes han tocado el mismo archivo de un proyecto.",
 "Continua": "Continuar",
 "Enrere": "Atrás",
 "Configura-ho": "Configúralo",
 "Fet": "Hecho",
 "Els teus assistents d'IA i 9xADN": "Tus asistentes de IA y 9xADN",
 "Llegint l'estat…": "Leyendo el estado…",
 "Memòria compartida i activitat": "Memoria compartida y actividad",
 "Espera el teu sí": "Espera tu sí",
 "El teu ordinador": "Tu ordenador",
 "9xADN coordina els assistents que es connecten per la porta MCP local. No és un antivirus: no controla el que un assistent faci fora d'aquesta connexió.": "9xADN coordina los asistentes que se conectan por la puerta MCP local. No es un antivirus: no controla lo que un asistente haga fuera de esta conexión.",
 "Acció ara": "Acción ahora",
 "Memòria compartida": "Memoria compartida",
 "Reserves i activitat": "Reservas y actividad",
 "Carpetes i sincronització": "Carpetas y sincronización",
 "Connectar assistents (MCP)": "Conectar asistentes (MCP)",
 "El que els teus assistents desen perquè un altre ho pugui reprendre. Aquí ho pots llegir, crear, editar i esborrar. Marca com a «Només lectura» les regles o criteris que els assistents han de poder llegir però no canviar.": "Lo que tus asistentes guardan para que otro pueda retomarlo. Aquí puedes leerlo, crearlo, editarlo y borrarlo. Marca como «Solo lectura» las reglas o criterios que los asistentes deben poder leer pero no cambiar.",
 "Agents i leases actius": "Agentes y leases activos",
 "Auditoria d'agents": "Auditoría de agentes",
 "Revisar canvis de codi · per a qui programa": "Revisar cambios de código · para quien programa",
 "Audita un repositori Git": "Auditar un repositorio Git",
 "Carpeta del repositori Git (només es llegeix, mai es modifica)": "Carpeta del repositorio Git (solo se lee, nunca se modifica)",
 "Escriu la ruta completa. Ha de ser un repositori Git local i no pot contenir la carpeta privada del node.": "Escribe la ruta completa. Debe ser un repositorio Git local y no puede contener la carpeta privada del nodo.",
 "Afegeix el repositori": "Añadir el repositorio",
 "Esperen la teva aprovació": "Esperan tu aprobación",
 "Carpetes amb còpia": "Carpetas con copia",
 "Vigila una carpeta": "Vigilar una carpeta",
 "Carpeta d'origen (la que es mira)": "Carpeta de origen (la que se observa)",
 "Carpeta de destí (on es desen les còpies aprovades)": "Carpeta de destino (donde se guardan las copias aprobadas)",
 "Escriu la ruta completa. Les dues carpetes han d'existir, no poden ser l'una dins l'altra i no poden contenir la carpeta privada del node.": "Escribe la ruta completa. Las dos carpetas deben existir, no pueden estar una dentro de la otra y no pueden contener la carpeta privada del nodo.",
 "Desa la carpeta": "Guardar la carpeta",
 "Brots i colònia": "Brotes y colonia",
 "Els teus dispositius i la sincronització entre ells.": "Tus dispositivos y la sincronización entre ellos.",
 "Assistents d'IA": "Asistentes de IA",
 "Els assistents connectats per MCP et proposen accions i tu les aproves o les rebutges. Si un assistent té accés directe als teus fitxers per fora de 9xADN, aquesta aprovació no el controla.": "Los asistentes conectados por MCP te proponen acciones y tú las apruebas o las rechazas. Si un asistente tiene acceso directo a tus archivos por fuera de 9xADN, esta aprobación no lo controla.",
 "Ordres de terminal": "Órdenes de terminal",
 "Per a ús avançat.": "Para uso avanzado.",
 "mostra totes les ordres: inicialitza, aparella, germina, pols, aprova, vigila, audita, mcp, panell.": "muestra todas las órdenes: inicialitza, aparella, germina, pols, aprova, vigila, audita, mcp, panell.",
 "Mode avançat": "Modo avanzado",
 "Torna a l'assistent": "Volver al asistente",
 "9xADN s'ha tancat": "9xADN se ha cerrado",
 "Ja pots tancar aquesta pestanya. Per tornar-lo a obrir, fes doble clic a 9xADN.": "Ya puedes cerrar esta pestaña. Para volver a abrirlo, haz doble clic en 9xADN.",
 "Com ho vols veure": "Cómo quieres verlo",
 "Atura tot": "Detener todo",
 "Llegenda de les línies": "Leyenda de las líneas",
 "Seccions del panell": "Secciones del panel",
 "Idioma": "Idioma",
 "(aquest node)": "(este nodo)",
 " (aquest node)": " (este nodo)",
 "Pots fer servir el JSON manual de sota.": "Puedes usar el JSON manual de abajo.",
 "+ Connecta un assistent": "+ Conectar un asistente",
 "Connecta un altre assistent": "Conectar otro asistente",
 "+ Nova nota": "+ Nueva nota",
 "1. Obre Claude Desktop → Configuració → Desenvolupador → Edita la configuració. 2. Enganxa-hi aquest text (si ja hi ha contingut, afegeix «9xadn» dins de mcpServers). 3. Desa i torna a obrir Claude.": "1. Abre Claude Desktop → Configuración → Desarrollador → Editar la configuración. 2. Pega este texto (si ya hay contenido, añade «9xadn» dentro de mcpServers). 3. Guarda y vuelve a abrir Claude.",
 "1. Obre Grok Build → Configuració → MCP → Afegeix un servidor (fitxer mcp.json). 2. Enganxa-hi aquest text. 3. Desa i torna a obrir Grok Build.": "1. Abre Grok Build → Configuración → MCP → Añadir un servidor (archivo mcp.json). 2. Pega este texto. 3. Guarda y vuelve a abrir Grok Build.",
 "? El repositori no es modifica.": "? El repositorio no se modifica.",
 "Afegeix un repositori": "Añadir un repositorio",
 "Aprovat, pendent d'executar": "Aprobado, pendiente de ejecutar",
 "Aprovat. Es farà a la propera comprovació automàtica.": "Aprobado. Se hará en la próxima comprobación automática.",
 "Aprovat. Prem Actualitza per fer-ho.": "Aprobado. Pulsa Actualizar para hacerlo.",
 "Aprovat: es farà tot seguit": "Aprobado: se hará enseguida",
 "Aprovat: la còpia es farà a la propera comprovació": "Aprobado: la copia se hará en la próxima comprobación",
 "Aquest node no té l'òrgan de fitxers locals (fitxers_locals): no pot vigilar carpetes.": "Este nodo no tiene el órgano de archivos locales (fitxers_locals): no puede vigilar carpetas.",
 "Aquest node no té l'òrgan de fitxers locals.": "Este nodo no tiene el órgano de archivos locales.",
 "Aquest node no té l'òrgan de fitxers locals: no pot vigilar carpetes.": "Este nodo no tiene el órgano de archivos locales: no puede vigilar carpetas.",
 "Aquesta carpeta no té subcarpetes.": "Esta carpeta no tiene subcarpetas.",
 "Brot actiu": "Brote activo",
 "Cadena d'auditoria": "Cadena de auditoría",
 "Canvia la carpeta": "Cambiar la carpeta",
 "Cap acció no s'aprova ni es fa mentre estigui pausada. Prem «Reprèn» per continuar.": "Ninguna acción se aprueba ni se hace mientras esté en pausa. Pulsa «Reanudar» para continuar.",
 "Cap agent no s'ha connectat encara a la porta MCP d'aquest node (xen-node mcp). Quan un agent de qualsevol LLM hi desi memòria, reclami un lease o et proposi una acció, ho veuràs aquí.": "Ningún agente se ha conectado todavía a la puerta MCP de este nodo (xen-node mcp). Cuando un agente de cualquier LLM guarde memoria, reclame un lease o te proponga una acción, lo verás aquí.",
 "Cap brot actiu no vigila la carpeta encara: no es proposarà cap còpia.": "Ningún brote activo vigila todavía la carpeta: no se propondrá ninguna copia.",
 "Cap brot relacionat.": "Ningún brote relacionado.",
 "Cap commit als últims 7 dies.": "Ningún commit en los últimos 7 días.",
 "Cap fitxer tocat per més d'un agent.": "Ningún archivo tocado por más de un agente.",
 "Cap proposta pendent dels assistents d'IA.": "Ninguna propuesta pendiente de los asistentes de IA.",
 "Carpeta desada. Si hi ha fitxers nous, et demanarem el sí.": "Carpeta guardada. Si hay archivos nuevos, te pediremos el sí.",
 "Carpeta vigilada": "Carpeta vigilada",
 "Clau (un nom curt, p. ex. projecte/objectiu)": "Clave (un nombre corto, p. ej. proyecto/objetivo)",
 "Claude Desktop, Grok Build i altres, per MCP": "Claude Desktop, Grok Build y otros, por MCP",
 "Colònia represa": "Colonia reanudada",
 "Com connectar un assistent": "Cómo conectar un asistente",
 "Configura carpeta": "Configurar carpeta",
 "Configuració manual (JSON)": "Configuración manual (JSON)",
 "Configuració no vàlida": "Configuración no válida",
 "Connecta els teus assistents d'IA en 1 clic": "Conecta tus asistentes de IA en 1 clic",
 "Connecta en 1 clic": "Conectar en 1 clic",
 "Coordinació pausada": "Coordinación pausada",
 "Coordinació pausada: res no es fa fins que ho reprenguis": "Coordinación pausada: no se hace nada hasta que la reanudes",
 "Copiat. Enganxa-ho a la configuració de l'assistent.": "Copiado. Pégalo en la configuración del asistente.",
 "Còpia de carpeta": "Copia de carpeta",
 "Darrer pols": "Última comprobación",
 "Deixa de fer còpies": "Dejar de hacer copias",
 "Deixa de vigilar": "Dejar de vigilar",
 "Deixar de fer còpies d'aquesta carpeta? Les còpies ja fetes no s'esborren.": "¿Dejar de hacer copias de esta carpeta? Las copias ya hechas no se borran.",
 "Deixar de vigilar aquesta carpeta? Les còpies ja fetes no s'esborren.": "¿Dejar de vigilar esta carpeta? Las copias ya hechas no se borran.",
 "Desa la nota": "Guardar la nota",
 "Detall tècnic del node": "Detalle técnico del nodo",
 "Detall tècnic": "Detalle técnico",
 "Dos agents han tocat el mateix fitxer": "Dos agentes han tocado el mismo archivo",
 "Edita la nota": "Editar la nota",
 "Nova nota": "Nueva nota",
 "Els teus assistents d'IA i la memòria compartida, en aquest ordinador.": "Tus asistentes de IA y la memoria compartida, en este ordenador.",
 "En pausa": "En pausa",
 "Encara no audites cap repositori. Afegeix-ne un i veuràs quins agents (Claude, Grok Build, Codex, Grok, Copilot o tu) hi han fet commits i si dos agents han tocat el mateix fitxer. Només es llegeix: mai es modifica res.": "Todavía no auditas ningún repositorio. Añade uno y verás qué agentes (Claude, Grok Build, Codex, Grok, Copilot o tú) han hecho commits y si dos agentes han tocado el mismo archivo. Solo se lee: nunca se modifica nada.",
 "Encara no fas còpia de cap carpeta. Tria quina carpeta vols tenir copiada.": "Todavía no haces copia de ninguna carpeta. Elige qué carpeta quieres tener copiada.",
 "Encara no fas còpia de cap carpeta. Tria'n una i et demanarem el sí abans de copiar res.": "Todavía no haces copia de ninguna carpeta. Elige una y te pediremos el sí antes de copiar nada.",
 "Encara no hi ha cap assistent d'IA connectat.": "Todavía no hay ningún asistente de IA conectado.",
 "Encara no hi ha cap assistent que hagi fet servir 9xADN.": "Todavía no hay ningún asistente que haya usado 9xADN.",
 "Encara no hi ha cap entrada.": "Todavía no hay ninguna entrada.",
 "Encara no hi ha cap nota a la memòria compartida. Crea'n una amb «+ Nova nota» o connecta un assistent perquè n'hi desi.": "Todavía no hay ninguna nota en la memoria compartida. Crea una con «+ Nueva nota» o conecta un asistente para que guarde alguna.",
 "Encara no vigiles cap carpeta. Tria'n una d'origen i una de destí: a cada pols, si hi ha fitxers nous o canviats, et demanarà el sí abans de copiar-los.": "Todavía no vigilas ninguna carpeta. Elige una de origen y una de destino: en cada comprobación, si hay archivos nuevos o cambiados, te pedirá el sí antes de copiarlos.",
 "Entrades del registre": "Entradas del registro",
 "Es farà a la propera comprovació automàtica.": "Se hará en la próxima comprobación automática.",
 "Escriu la ruta completa (començant per / o per la lletra de la unitat).": "Escribe la ruta completa (empezando por / o por la letra de la unidad).",
 "Escriu la ruta completa de l'origen i del destí.": "Escribe la ruta completa del origen y del destino.",
 "Escriu la ruta completa del repositori.": "Escribe la ruta completa del repositorio.",
 "Escriu una clau per a la nota.": "Escribe una clave para la nota.",
 "Fet: còpia aplicada": "Hecho: copia aplicada",
 "Ha fet propostes": "Ha hecho propuestas",
 "Ja audites el màxim de repositoris.": "Ya auditas el máximo de repositorios.",
 "L'agent ho veurà quan consulti l'estat de la proposta.": "El agente lo verá cuando consulte el estado de la propuesta.",
 "L'agent no fa res fins que ho aprovis. Aprovar només li dona el sí: l'acció la fa l'agent.": "El agente no hace nada hasta que lo apruebes. Aprobar solo le da el sí: la acción la hace el agente.",
 "La vigilància d'aquesta carpeta està aturada.": "La vigilancia de esta carpeta está detenida.",
 "Lease d'intent": "Lease de intención",
 "Leases d'intents actius": "Leases de intención activos",
 "Les còpies es desaran en una carpeta nova, «Copies 9xADN», dins la teva carpeta personal. No es copia res sense el teu sí.": "Las copias se guardarán en una carpeta nueva, «Copies 9xADN», dentro de tu carpeta personal. No se copia nada sin tu sí.",
 "Marca com a només lectura": "Marcar como solo lectura",
 "Mentre duri, cap altre agent no pot reclamar aquest recurs per la porta MCP.": "Mientras dure, ningún otro agente puede reclamar este recurso por la puerta MCP.",
 "Mira l'auditoria": "Ver la auditoría",
 "No configurat": "No configurado",
 "Connectat": "Conectado",
 "No es copia res fins que ho aprovis. Quan premis Aprova, la còpia es fa tot seguit.": "No se copia nada hasta que lo apruebes. Cuando pulses Aprobar, la copia se hace enseguida.",
 "No es mira cap carpeta ni es copia res. Quan ho reprenguis, els brots aturats no es reactiven sols.": "No se observa ninguna carpeta ni se copia nada. Cuando lo reanudes, los brotes detenidos no se reactivan solos.",
 "No s'ha acceptat: ha de ser un repositori Git local i no pot contenir ni ser dins de la carpeta privada del node.": "No se ha aceptado: debe ser un repositorio Git local y no puede contener ni estar dentro de la carpeta privada del nodo.",
 "No s'ha pogut comprovar la configuració dels assistents. Fes servir el JSON manual.": "No se ha podido comprobar la configuración de los asistentes. Usa el JSON manual.",
 "No s'ha pogut copiar sol: selecciona el text i copia'l.": "No se ha podido copiar solo: selecciona el texto y cópialo.",
 "No s'ha pogut llegir aquest repositori.": "No se ha podido leer este repositorio.",
 "No s'ha pogut obrir aquesta carpeta.": "No se ha podido abrir esta carpeta.",
 "No s'ha pogut tancar 9xADN. Torna-ho a provar.": "No se ha podido cerrar 9xADN. Vuelve a intentarlo.",
 "No s'han acceptat les carpetes: han d'existir, ser diferents, no ser l'una dins l'altra i no contenir la carpeta privada del node.": "No se han aceptado las carpetas: deben existir, ser distintas, no estar una dentro de la otra y no contener la carpeta privada del nodo.",
 "Només lectura (els assistents la poden llegir però no canviar)": "Solo lectura (los asistentes la pueden leer pero no cambiar)",
 "Només lectura": "Solo lectura",
 "Nota actualitzada.": "Nota actualizada.",
 "Nota desada a la memòria compartida.": "Nota guardada en la memoria compartida.",
 "Nota marcada com a només lectura.": "Nota marcada como solo lectura.",
 "Nota esborrada.": "Nota borrada.",
 "Els assistents ja poden tornar a canviar aquesta nota.": "Los asistentes ya pueden volver a cambiar esta nota.",
 "Pausar la coordinació? Els assistents no podran desar notes ni proposar accions a través de 9xADN fins que ho reprenguis.": "¿Pausar la coordinación? Los asistentes no podrán guardar notas ni proponer acciones a través de 9xADN hasta que la reanudes.",
 "Pendent d'aprovació": "Pendiente de aprobación",
 "Per revisar canvis de codi, tanca l'assistent i afegeix el teu projecte a «Auditoria d'agents».": "Para revisar cambios de código, cierra el asistente y añade tu proyecto en «Auditoría de agentes».",
 "Permet canvis dels assistents": "Permitir cambios de los asistentes",
 "Pols fet": "Comprobación hecha",
 "Pols fet: tot està aturat, no s'ha fet res": "Comprobación hecha: todo está detenido, no se ha hecho nada",
 "Proposta aprovada. L'agent ho veurà quan en consulti l'estat.": "Propuesta aprobada. El agente lo verá cuando consulte su estado.",
 "Propostes aprovades": "Propuestas aprobadas",
 "Quan l'assistent vulgui fer una acció, te la proposarà aquí i no farà res sense el teu sí.": "Cuando el asistente quiera hacer una acción, te la propondrá aquí y no hará nada sin tu sí.",
 "Quina carpeta vols tenir copiada?": "¿Qué carpeta quieres tener copiada?",
 "Rebutjat: no es farà res": "Rechazado: no se hará nada",
 "Repositori afegit a l'auditoria d'agents.": "Repositorio añadido a la auditoría de agentes.",
 "Reprendre la coordinació?": "¿Reanudar la coordinación?",
 "Reserva activa": "Reserva activa",
 "Sí, fes còpia d'aquesta carpeta": "Sí, haz copia de esta carpeta",
 "Torna a activar la còpia": "Volver a activar la copia",
 "Torna a l'acció": "Volver a la acción",
 "Tot al dia · Cap acció pendent": "Todo al día · Ninguna acción pendiente",
 "Tot al dia": "Todo al día",
 "Tot al dia.": "Todo al día.",
 "Tot bé": "Todo bien",
 "Tot està aturat": "Todo está detenido",
 "Tria aquesta carpeta": "Elegir esta carpeta",
 "Tria una carpeta": "Elegir una carpeta",
 "Tria'n una altra": "Elegir otra",
 "Un altre dispositiu teu de la colònia.": "Otro dispositivo tuyo de la colonia.",
 "Una cosa espera el teu sí.": "Una cosa espera tu sí.",
 "Vols esborrar aquesta nota? Els assistents deixaran de veure-la.": "¿Quieres borrar esta nota? Los asistentes dejarán de verla.",
 "Aprova": "Aprobar",
 "Rebutja": "Rechazar",
 "Edita": "Editar",
 "Esborra": "Borrar",
 "Sí, esborra": "Sí, borrar",
 "Sí, connecta": "Sí, conectar",
 "Copia": "Copiar",
 "Humà": "Humano",
 "Tu": "Tú",
 "Assistent": "Asistente",
 "(buida)": "(vacía)",
 "aquest node": "este nodo",
 "ara mateix": "ahora mismo",
 "dispositiu teu": "dispositivo tuyo",
 " · dispositiu teu": " · dispositivo tuyo",
 "en quarantena": "en cuarentena",
 "en total": "en total",
 "cap brot": "ningún brote",
 "cap còpia encara": "ninguna copia todavía",
 "cap encara": "ninguno todavía",
 "cap lease actiu: cap agent no té cap recurs reservat ara mateix": "ningún lease activo: ningún agente tiene ningún recurso reservado ahora mismo",
 "brot activat": "brote activado",
 "brot rebut": "brote recibido",
 "brots activats": "brotes activados",
 "brots rebuts": "brotes recibidos",
 "brots relacionats": "brotes relacionados",
 "còpia aprovada": "copia aprobada",
 "espera el teu sí": "espera tu sí",
 "proposa una acció": "propone una acción",
 "proposta aprovada": "propuesta aprobada",
 "reserva activa": "reserva activa",
 "reserves actives": "reservas activas",
 " · reserva activa": " · reserva activa",
 "sense temps restant": "sin tiempo restante",
 "toca una etiqueta per veure'n el detall": "toca una etiqueta para ver el detalle",
 "Últim a la memòria": "Último en la memoria",
 "Últimes còpies aprovades": "Últimas copias aprobadas",
 "Últimes entrades (només la clau i qui la va desar):": "Últimas entradas (solo la clave y quién la guardó):",
 "Últimes propostes dels agents": "Últimas propuestas de los agentes",
 "Últims commits": "Últimos commits",
 "commits recents": "commits recientes",
 "fitxer copiat": "archivo copiado",
 "fitxers copiats": "archivos copiados",
 "fitxer tocat": "archivo tocado",
 "fitxers tocats": "archivos tocados",
 "saltat perquè havia canviat": "omitido porque había cambiado",
 "saltats perquè havien canviat": "omitidos porque habían cambiado",
 "gris: tot està aturat": "gris: todo está detenido",
 "negre: espera el teu sí": "negro: espera tu sí",
 "no tancat": "no cerrado",
 "obre ›": "abrir ›",
 ".9x local": ".9x local",
 "L'agent": "El agente",
 "proposa": "propone",
 "sobre": "sobre",
 "Resum de l'agent:": "Resumen del agente:",
 "Pendents del teu sí": "Pendientes de tu sí",
 "Propietari": "Propietario",
 "Dispositius": "Dispositivos",
 "Brots": "Brotes",
 "sol·licitud": "solicitud",
 "té reservat": "tiene reservado",
 "verificada": "verificada",
 "alterada": "alterada",
 "executa": "ejecuta",
 "· aquest node": "· este nodo",
 "espera el teu sí.": "espera tu sí.",
 "+ Nou criteri": "+ Nuevo criterio",
 "Nou criteri": "Nuevo criterio",
 "Edita el criteri": "Editar el criterio",
 "Un criteri té un projecte, la regla i, si cal, una excepció. Els assistents el llegeixen sencer des de la memòria compartida.": "Un criterio tiene un proyecto, la regla y, si hace falta, una excepción. Los asistentes lo leen entero desde la memoria compartida.",
 "Projecte": "Proyecto",
 "Regla": "Regla",
 "Excepció": "Excepción",
 "Excepció o abast (opcional)": "Excepción o alcance (opcional)",
 "Desa el criteri": "Guardar el criterio",
 "Escriu el projecte del criteri.": "Escribe el proyecto del criterio.",
 "Escriu la regla del criteri.": "Escribe la regla del criterio.",
 "Criteri desat a la memòria compartida.": "Criterio guardado en la memoria compartida.",
 "Criteri actualitzat.": "Criterio actualizado.",
 "Copia resum en Markdown": "Copiar resumen en Markdown",
 "Copia en Markdown": "Copiar en Markdown",
 "Resum en Markdown copiat. Enganxa'l a ChatGPT, a Gemini o envia'l a un col·laborador.": "Resumen en Markdown copiado. Pégalo en ChatGPT, en Gemini o envíalo a un colaborador.",
 "No s'ha pogut copiar sol: selecciona el text i copia'l.": "No se ha podido copiar solo: selecciona el texto y cópialo.",
 "Ús local": "Uso local",
 "Desat només al teu ordinador · No s'envia enlloc": "Guardado solo en tu ordenador · No se envía a ningún sitio",
 "No s'han pogut llegir els comptadors locals.": "No se han podido leer los contadores locales.",
 "dies actius": "días activos",
 "sessions iniciades": "sesiones iniciadas",
 "lectures de la memòria en un dia posterior al primer desat": "lecturas de la memoria en un día posterior al primer guardado",
 "assistents verificats (Claude Desktop, Grok Build)": "asistentes verificados (Claude Desktop, Grok Build)",
 "notes i criteris desats": "notas y criterios guardados",
 "resums copiats": "resúmenes copiados",
 "Vols posar a zero els comptadors locals? Les notes no es toquen.": "¿Quieres poner a cero los contadores locales? Las notas no se tocan.",
 "Sí, reinicia": "Sí, reiniciar",
 "Reinicia els comptadors": "Reiniciar los contadores",
 "Comptadors locals reiniciats.": "Contadores locales reiniciados.",
 "No s'han pogut reiniciar els comptadors locals.": "No se han podido reiniciar los contadores locales.",
 "Reconsidera si… (opcional)": "Reconsiderar si… (opcional)",
 "P. ex. si arriben 3 peticions de clients": "P. ej., si llegan 3 peticiones de clientes",
 "Pots deixar-ho en blanc: prem Retorn o «Confirma el rebuig».": "Puedes dejarlo en blanco: pulsa Intro o «Confirmar el rechazo».",
 "Confirma el rebuig": "Confirmar el rechazo",
 "La condició pot tenir com a molt 300 caràcters.": "La condición puede tener como máximo 300 caracteres.",
 "Rebutjat: no es farà res. Ho trobaràs a «Descartes i reconsideració».": "Rechazado: no se hará nada. Lo encontrarás en «Descartes y reconsideración».",
 "Descartes i reconsideració": "Descartes y reconsideración",
 "Propostes que has rebutjat i, si la vas escriure, la condició per tornar-les a plantejar. Desat només al teu ordinador.": "Propuestas que has rechazado y, si la escribiste, la condición para volver a plantearlas. Guardado solo en tu ordenador.",
 "No s'han pogut llegir els descartes.": "No se han podido leer los descartes.",
 "Encara no has rebutjat cap proposta.": "Todavía no has rechazado ninguna propuesta.",
 "Reconsidera si…": "Reconsiderar si…",
 "No s'han pogut esborrar els descartes.": "No se han podido borrar los descartes.",
 "Vols esborrar tots els descartes?": "¿Quieres borrar todos los descartes?",
 "Sí, esborra-ho tot": "Sí, borrarlo todo",
 "Esborra tots els descartes": "Borrar todos los descartes",
 "Tots": "Todos",
 "Sense projecte": "Sin proyecto",
 "Filtra per projecte": "Filtrar por proyecto",
 "No hi ha cap nota en aquest projecte.": "No hay ninguna nota en este proyecto.",
 "Per què ha tornat a passar?": "¿Por qué ha vuelto a pasar?",
 "Diagnòstic local a partir del que 9xADN ja registra: les notes desades i l'última lectura de la memòria de cada assistent. No s'envia res enlloc.": "Diagnóstico local a partir de lo que 9xADN ya registra: las notas guardadas y la última lectura de la memoria de cada asistente. No se envía nada a ningún sitio.",
 "Projecte o regla (opcional)": "Proyecto o regla (opcional)",
 "Tots els projectes": "Todos los proyectos",
 "Fes el diagnòstic": "Hacer el diagnóstico",
 "Tanca": "Cerrar",
 "No s'ha pogut fer el diagnòstic.": "No se ha podido hacer el diagnóstico.",
 "El criteri no s'ha desat mai": "El criterio nunca se guardó",
 "No hi ha cap nota ni criteri desat": "No hay ninguna nota ni criterio guardado",
 " a la memòria compartida.": " en la memoria compartida.",
 "Desa primer el criteri al projecte ": "Guarda primero el criterio en el proyecto ",
 "Desa primer el criteri amb «+ Nou criteri».": "Guarda primero el criterio con «+ Nuevo criterio».",
 "L'assistent no ha llegit mai la memòria compartida": "El asistente nunca ha leído la memoria compartida",
 "no té cap lectura registrada de la memòria compartida de 9xADN.": "no tiene ninguna lectura registrada de la memoria compartida de 9xADN.",
 "Demana a ": "Pide a ",
 " que llegeixi la teva memòria de 9xADN.": " que lea tu memoria de 9xADN.",
 "L'assistent va llegir una versió antiga": "El asistente leyó una versión antigua",
 "va llegir la memòria per última vegada abans de l'últim canvi del criteri.": "leyó la memoria por última vez antes del último cambio del criterio.",
 " que torni a llegir la teva memòria de 9xADN.": " que vuelva a leer tu memoria de 9xADN.",
 "Hi ha criteris que es poden trepitjar": "Hay criterios que pueden solaparse",
 "Hi ha dues o més notes al mateix projecte": "Hay dos o más notas en el mismo proyecto",
 ". Revisa-les i unifica-les si es contradiuen.": ". Revísalas y unifícalas si se contradicen.",
 "Revisa les notes llistades i deixa'n una de sola per projecte si diuen coses diferents.": "Revisa las notas listadas y deja solo una por proyecto si dicen cosas distintas.",
 "L'assistent va llegir la versió vigent": "El asistente leyó la versión vigente",
 "va llegir la memòria després de l'últim canvi. Pot ser que el model no hagi aplicat el criteri, o que l'acció passés fora de 9xADN: amb el registre local de MCP no hi ha més evidència.": "leyó la memoria después del último cambio. Puede que el modelo no haya aplicado el criterio, o que la acción ocurriera fuera de 9xADN: con el registro local de MCP no hay más evidencia.",
 "Recorda a ": "Recuerda a ",
 " el criteri vigent i, si cal, marca'l com a només lectura.": " el criterio vigente y, si hace falta, márcalo como solo lectura.",
 "Última lectura de la memòria": "Última lectura de la memoria",
 "Últim canvi del criteri": "Último cambio del criterio",
 "Cap lectura registrada": "Ninguna lectura registrada",
 "Notes del mateix projecte:": "Notas del mismo proyecto:",
 "Següent pas: ": "Siguiente paso: ",
},
  en: {
 "9xADN · el meu ordinador": "9xADN · my computer",
 "Vés a l'acció": "Skip to action",
 "El meu ordinador": "My computer",
 "Carregant…": "Loading…",
 "Tasques": "Tasks",
 "Vista visual": "Visual view",
 "Actualitza": "Refresh",
 "Pausa la coordinació": "Pause coordination",
 "Pausa": "Pause",
 "Tanca 9xADN": "Close 9xADN",
 "Vols tancar 9xADN?": "Close 9xADN?",
 "Sí, tanca": "Yes, close",
 "Cancel·la": "Cancel",
 "Tot està aturat.": "Everything is paused.",
 "No es copia cap fitxer i cap assistent d'IA no rep cap sí fins que ho reprenguis.": "No file is copied and no AI assistant gets a yes until you resume.",
 "Reprèn": "Resume",
 "Salta": "Skip",
 "Hola!": "Hello!",
 "9xADN et dona una memòria compartida per als teus assistents d'IA i et deixa aprovar les accions que et proposen per la connexió MCP.": "9xADN gives your AI assistants a shared memory and lets you approve the actions they propose through the MCP connection.",
 "Tot passa en aquest ordinador. És un govern cooperatiu: els assistents que passen per 9xADN et demanen el sí aquí.": "Everything happens on this computer. It is cooperative governance: assistants that go through 9xADN ask for your yes here.",
 "Comença": "Start",
 "Què vols activar?": "What do you want to turn on?",
 "Pots triar-ne més d'una. Ho podràs canviar quan vulguis.": "You can pick more than one. You can change this whenever you want.",
 "Còpia de seguretat d'una carpeta": "Backup of a folder",
 "Tria una carpeta (Documents, fotos…). Quan hi hagi fitxers nous, et demanarem el sí abans de copiar-los.": "Choose a folder (Documents, photos…). When there are new files, we will ask for your yes before copying them.",
 "Connectar els meus assistents d'IA": "Connect my AI assistants",
 "Claude, Grok Build i altres et proposaran accions aquí per la connexió MCP.": "Claude, Grok Build and others will propose actions here through the MCP connection.",
 "Revisar canvis de codi": "Review code changes",
 "Per a qui programa: avisa si dos assistents han tocat el mateix fitxer d'un projecte.": "For people who code: warns if two assistants touched the same file in a project.",
 "Continua": "Continue",
 "Enrere": "Back",
 "Configura-ho": "Set it up",
 "Fet": "Done",
 "Els teus assistents d'IA i 9xADN": "Your AI assistants and 9xADN",
 "Llegint l'estat…": "Reading status…",
 "Memòria compartida i activitat": "Shared memory and activity",
 "Espera el teu sí": "Waiting for your yes",
 "El teu ordinador": "Your computer",
 "9xADN coordina els assistents que es connecten per la porta MCP local. No és un antivirus: no controla el que un assistent faci fora d'aquesta connexió.": "9xADN coordinates the assistants that connect through the local MCP gate. It is not an antivirus: it does not control what an assistant does outside this connection.",
 "Acció ara": "Action now",
 "Memòria compartida": "Shared memory",
 "Reserves i activitat": "Reservations and activity",
 "Carpetes i sincronització": "Folders and sync",
 "Connectar assistents (MCP)": "Connect assistants (MCP)",
 "El que els teus assistents desen perquè un altre ho pugui reprendre. Aquí ho pots llegir, crear, editar i esborrar. Marca com a «Només lectura» les regles o criteris que els assistents han de poder llegir però no canviar.": "What your assistants save so another one can pick it up. Here you can read, create, edit and delete it. Mark as “Read-only” the rules or criteria that assistants may read but not change.",
 "Agents i leases actius": "Active agents and leases",
 "Auditoria d'agents": "Agent audit",
 "Revisar canvis de codi · per a qui programa": "Review code changes · for people who code",
 "Audita un repositori Git": "Audit a Git repository",
 "Carpeta del repositori Git (només es llegeix, mai es modifica)": "Git repository folder (read only, never modified)",
 "Escriu la ruta completa. Ha de ser un repositori Git local i no pot contenir la carpeta privada del node.": "Enter the full path. It must be a local Git repository and cannot contain the node's private folder.",
 "Afegeix el repositori": "Add repository",
 "Esperen la teva aprovació": "Waiting for your approval",
 "Carpetes amb còpia": "Backed-up folders",
 "Vigila una carpeta": "Watch a folder",
 "Carpeta d'origen (la que es mira)": "Source folder (the one being watched)",
 "Carpeta de destí (on es desen les còpies aprovades)": "Destination folder (where approved copies are saved)",
 "Escriu la ruta completa. Les dues carpetes han d'existir, no poden ser l'una dins l'altra i no poden contenir la carpeta privada del node.": "Enter the full path. Both folders must exist, neither can be inside the other, and neither can contain the node's private folder.",
 "Desa la carpeta": "Save folder",
 "Brots i colònia": "Sprouts and colony",
 "Els teus dispositius i la sincronització entre ells.": "Your devices and the sync between them.",
 "Assistents d'IA": "AI assistants",
 "Els assistents connectats per MCP et proposen accions i tu les aproves o les rebutges. Si un assistent té accés directe als teus fitxers per fora de 9xADN, aquesta aprovació no el controla.": "Assistants connected through MCP propose actions and you approve or reject them. If an assistant has direct access to your files outside 9xADN, this approval does not control it.",
 "Ordres de terminal": "Terminal commands",
 "Per a ús avançat.": "For advanced use.",
 "mostra totes les ordres: inicialitza, aparella, germina, pols, aprova, vigila, audita, mcp, panell.": "lists every command: inicialitza, aparella, germina, pols, aprova, vigila, audita, mcp, panell.",
 "Mode avançat": "Advanced mode",
 "Torna a l'assistent": "Back to the setup guide",
 "9xADN s'ha tancat": "9xADN has closed",
 "Ja pots tancar aquesta pestanya. Per tornar-lo a obrir, fes doble clic a 9xADN.": "You can close this tab. To open it again, double-click 9xADN.",
 "Com ho vols veure": "How you want to see it",
 "Atura tot": "Stop everything",
 "Llegenda de les línies": "Line legend",
 "Seccions del panell": "Panel sections",
 "Idioma": "Language",
 "(aquest node)": "(this node)",
 " (aquest node)": " (this node)",
 "Pots fer servir el JSON manual de sota.": "You can use the manual JSON below.",
 "+ Connecta un assistent": "+ Connect an assistant",
 "Connecta un altre assistent": "Connect another assistant",
 "+ Nova nota": "+ New note",
 "1. Obre Claude Desktop → Configuració → Desenvolupador → Edita la configuració. 2. Enganxa-hi aquest text (si ja hi ha contingut, afegeix «9xadn» dins de mcpServers). 3. Desa i torna a obrir Claude.": "1. Open Claude Desktop → Settings → Developer → Edit config. 2. Paste this text (if there is already content, add “9xadn” inside mcpServers). 3. Save and reopen Claude.",
 "1. Obre Grok Build → Configuració → MCP → Afegeix un servidor (fitxer mcp.json). 2. Enganxa-hi aquest text. 3. Desa i torna a obrir Grok Build.": "1. Open Grok Build → Settings → MCP → Add a server (mcp.json file). 2. Paste this text. 3. Save and reopen Grok Build.",
 "? El repositori no es modifica.": "? The repository is not modified.",
 "Afegeix un repositori": "Add a repository",
 "Aprovat, pendent d'executar": "Approved, waiting to run",
 "Aprovat. Es farà a la propera comprovació automàtica.": "Approved. It will run at the next automatic check.",
 "Aprovat. Prem Actualitza per fer-ho.": "Approved. Press Refresh to do it.",
 "Aprovat: es farà tot seguit": "Approved: it will run right away",
 "Aprovat: la còpia es farà a la propera comprovació": "Approved: the copy will run at the next check",
 "Aquest node no té l'òrgan de fitxers locals (fitxers_locals): no pot vigilar carpetes.": "This node does not have the local files organ (fitxers_locals): it cannot watch folders.",
 "Aquest node no té l'òrgan de fitxers locals.": "This node does not have the local files organ.",
 "Aquest node no té l'òrgan de fitxers locals: no pot vigilar carpetes.": "This node does not have the local files organ: it cannot watch folders.",
 "Aquesta carpeta no té subcarpetes.": "This folder has no subfolders.",
 "Brot actiu": "Active sprout",
 "Cadena d'auditoria": "Audit chain",
 "Canvia la carpeta": "Change folder",
 "Cap acció no s'aprova ni es fa mentre estigui pausada. Prem «Reprèn» per continuar.": "No action is approved or carried out while paused. Press “Resume” to continue.",
 "Cap agent no s'ha connectat encara a la porta MCP d'aquest node (xen-node mcp). Quan un agent de qualsevol LLM hi desi memòria, reclami un lease o et proposi una acció, ho veuràs aquí.": "No agent has connected to this node's MCP gate yet (xen-node mcp). When an agent from any LLM saves memory, claims a lease or proposes an action, you will see it here.",
 "Cap brot actiu no vigila la carpeta encara: no es proposarà cap còpia.": "No active sprout is watching the folder yet: no copy will be proposed.",
 "Cap brot relacionat.": "No related sprouts.",
 "Cap commit als últims 7 dies.": "No commits in the last 7 days.",
 "Cap fitxer tocat per més d'un agent.": "No file touched by more than one agent.",
 "Cap proposta pendent dels assistents d'IA.": "No pending proposals from AI assistants.",
 "Carpeta desada. Si hi ha fitxers nous, et demanarem el sí.": "Folder saved. If there are new files, we will ask for your yes.",
 "Carpeta vigilada": "Watched folder",
 "Clau (un nom curt, p. ex. projecte/objectiu)": "Key (a short name, e.g. project/goal)",
 "Claude Desktop, Grok Build i altres, per MCP": "Claude Desktop, Grok Build and others, via MCP",
 "Colònia represa": "Colony resumed",
 "Com connectar un assistent": "How to connect an assistant",
 "Configura carpeta": "Set up folder",
 "Configuració manual (JSON)": "Manual setup (JSON)",
 "Configuració no vàlida": "Invalid configuration",
 "Connecta els teus assistents d'IA en 1 clic": "Connect your AI assistants in 1 click",
 "Connecta en 1 clic": "Connect in 1 click",
 "Coordinació pausada": "Coordination paused",
 "Coordinació pausada: res no es fa fins que ho reprenguis": "Coordination paused: nothing happens until you resume",
 "Copiat. Enganxa-ho a la configuració de l'assistent.": "Copied. Paste it into the assistant's configuration.",
 "Còpia de carpeta": "Folder copy",
 "Darrer pols": "Last check",
 "Deixa de fer còpies": "Stop backups",
 "Deixa de vigilar": "Stop watching",
 "Deixar de fer còpies d'aquesta carpeta? Les còpies ja fetes no s'esborren.": "Stop backing up this folder? Copies already made are not deleted.",
 "Deixar de vigilar aquesta carpeta? Les còpies ja fetes no s'esborren.": "Stop watching this folder? Copies already made are not deleted.",
 "Desa la nota": "Save note",
 "Detall tècnic del node": "Technical details of the node",
 "Detall tècnic": "Technical details",
 "Dos agents han tocat el mateix fitxer": "Two agents touched the same file",
 "Edita la nota": "Edit note",
 "Nova nota": "New note",
 "Els teus assistents d'IA i la memòria compartida, en aquest ordinador.": "Your AI assistants and the shared memory, on this computer.",
 "En pausa": "Paused",
 "Encara no audites cap repositori. Afegeix-ne un i veuràs quins agents (Claude, Grok Build, Codex, Grok, Copilot o tu) hi han fet commits i si dos agents han tocat el mateix fitxer. Només es llegeix: mai es modifica res.": "You are not auditing any repository yet. Add one and you will see which agents (Claude, Grok Build, Codex, Grok, Copilot or you) made commits and whether two agents touched the same file. It is read only: nothing is ever modified.",
 "Encara no fas còpia de cap carpeta. Tria quina carpeta vols tenir copiada.": "You are not backing up any folder yet. Choose which folder you want copied.",
 "Encara no fas còpia de cap carpeta. Tria'n una i et demanarem el sí abans de copiar res.": "You are not backing up any folder yet. Choose one and we will ask for your yes before copying anything.",
 "Encara no hi ha cap assistent d'IA connectat.": "No AI assistant is connected yet.",
 "Encara no hi ha cap assistent que hagi fet servir 9xADN.": "No assistant has used 9xADN yet.",
 "Encara no hi ha cap entrada.": "No entries yet.",
 "Encara no hi ha cap nota a la memòria compartida. Crea'n una amb «+ Nova nota» o connecta un assistent perquè n'hi desi.": "There are no notes in the shared memory yet. Create one with “+ New note” or connect an assistant so it can save one.",
 "Encara no vigiles cap carpeta. Tria'n una d'origen i una de destí: a cada pols, si hi ha fitxers nous o canviats, et demanarà el sí abans de copiar-los.": "You are not watching any folder yet. Choose a source and a destination: on each check, if there are new or changed files, it will ask for your yes before copying them.",
 "Entrades del registre": "Log entries",
 "Es farà a la propera comprovació automàtica.": "It will run at the next automatic check.",
 "Escriu la ruta completa (començant per / o per la lletra de la unitat).": "Enter the full path (starting with / or the drive letter).",
 "Escriu la ruta completa de l'origen i del destí.": "Enter the full path of the source and the destination.",
 "Escriu la ruta completa del repositori.": "Enter the full path of the repository.",
 "Escriu una clau per a la nota.": "Enter a key for the note.",
 "Fet: còpia aplicada": "Done: copy applied",
 "Ha fet propostes": "Has made proposals",
 "Ja audites el màxim de repositoris.": "You are already auditing the maximum number of repositories.",
 "L'agent ho veurà quan consulti l'estat de la proposta.": "The agent will see it when it checks the proposal status.",
 "L'agent no fa res fins que ho aprovis. Aprovar només li dona el sí: l'acció la fa l'agent.": "The agent does nothing until you approve. Approving only gives it your yes: the agent carries out the action.",
 "La vigilància d'aquesta carpeta està aturada.": "Watching this folder is stopped.",
 "Lease d'intent": "Intent lease",
 "Leases d'intents actius": "Active intent leases",
 "Les còpies es desaran en una carpeta nova, «Copies 9xADN», dins la teva carpeta personal. No es copia res sense el teu sí.": "Copies will be saved in a new folder, “Copies 9xADN”, inside your personal folder. Nothing is copied without your yes.",
 "Marca com a només lectura": "Mark as read-only",
 "Mentre duri, cap altre agent no pot reclamar aquest recurs per la porta MCP.": "While it lasts, no other agent can claim this resource through the MCP gate.",
 "Mira l'auditoria": "View audit",
 "No configurat": "Not configured",
 "Connectat": "Connected",
 "No es copia res fins que ho aprovis. Quan premis Aprova, la còpia es fa tot seguit.": "Nothing is copied until you approve. When you press Approve, the copy is made right away.",
 "No es mira cap carpeta ni es copia res. Quan ho reprenguis, els brots aturats no es reactiven sols.": "No folder is watched and nothing is copied. When you resume, stopped sprouts do not reactivate on their own.",
 "No s'ha acceptat: ha de ser un repositori Git local i no pot contenir ni ser dins de la carpeta privada del node.": "Not accepted: it must be a local Git repository and cannot contain or be inside the node's private folder.",
 "No s'ha pogut comprovar la configuració dels assistents. Fes servir el JSON manual.": "Could not check the assistants' configuration. Use the manual JSON.",
 "No s'ha pogut copiar sol: selecciona el text i copia'l.": "Could not copy automatically: select the text and copy it.",
 "No s'ha pogut llegir aquest repositori.": "Could not read this repository.",
 "No s'ha pogut obrir aquesta carpeta.": "Could not open this folder.",
 "No s'ha pogut tancar 9xADN. Torna-ho a provar.": "Could not close 9xADN. Try again.",
 "No s'han acceptat les carpetes: han d'existir, ser diferents, no ser l'una dins l'altra i no contenir la carpeta privada del node.": "The folders were not accepted: they must exist, be different, not be inside each other and not contain the node's private folder.",
 "Només lectura (els assistents la poden llegir però no canviar)": "Read-only (assistants can read it but not change it)",
 "Només lectura": "Read-only",
 "Nota actualitzada.": "Note updated.",
 "Nota desada a la memòria compartida.": "Note saved to the shared memory.",
 "Nota marcada com a només lectura.": "Note marked as read-only.",
 "Nota esborrada.": "Note deleted.",
 "Els assistents ja poden tornar a canviar aquesta nota.": "Assistants can change this note again.",
 "Pausar la coordinació? Els assistents no podran desar notes ni proposar accions a través de 9xADN fins que ho reprenguis.": "Pause coordination? Assistants will not be able to save notes or propose actions through 9xADN until you resume it.",
 "Pendent d'aprovació": "Waiting for approval",
 "Per revisar canvis de codi, tanca l'assistent i afegeix el teu projecte a «Auditoria d'agents».": "To review code changes, close the setup guide and add your project under “Agent audit”.",
 "Permet canvis dels assistents": "Allow assistant changes",
 "Pols fet": "Check done",
 "Pols fet: tot està aturat, no s'ha fet res": "Check done: everything is paused, nothing was done",
 "Proposta aprovada. L'agent ho veurà quan en consulti l'estat.": "Proposal approved. The agent will see it when it checks the status.",
 "Propostes aprovades": "Approved proposals",
 "Quan l'assistent vulgui fer una acció, te la proposarà aquí i no farà res sense el teu sí.": "When the assistant wants to take an action, it will propose it here and do nothing without your yes.",
 "Quina carpeta vols tenir copiada?": "Which folder do you want backed up?",
 "Rebutjat: no es farà res": "Rejected: nothing will be done",
 "Repositori afegit a l'auditoria d'agents.": "Repository added to the agent audit.",
 "Reprendre la coordinació?": "Resume coordination?",
 "Reserva activa": "Active reservation",
 "Sí, fes còpia d'aquesta carpeta": "Yes, back up this folder",
 "Torna a activar la còpia": "Turn backup back on",
 "Torna a l'acció": "Back to action",
 "Tot al dia · Cap acció pendent": "All up to date · No pending actions",
 "Tot al dia": "All up to date",
 "Tot al dia.": "All up to date.",
 "Tot bé": "All good",
 "Tot està aturat": "Everything is paused",
 "Tria aquesta carpeta": "Choose this folder",
 "Tria una carpeta": "Choose a folder",
 "Tria'n una altra": "Choose another",
 "Un altre dispositiu teu de la colònia.": "Another of your devices in the colony.",
 "Una cosa espera el teu sí.": "One thing is waiting for your yes.",
 "Vols esborrar aquesta nota? Els assistents deixaran de veure-la.": "Delete this note? Assistants will no longer see it.",
 "Aprova": "Approve",
 "Rebutja": "Reject",
 "Edita": "Edit",
 "Esborra": "Delete",
 "Sí, esborra": "Yes, delete",
 "Sí, connecta": "Yes, connect",
 "Copia": "Copy",
 "Humà": "Human",
 "Tu": "You",
 "Assistent": "Assistant",
 "(buida)": "(empty)",
 "aquest node": "this node",
 "ara mateix": "right now",
 "dispositiu teu": "your device",
 " · dispositiu teu": " · your device",
 "en quarantena": "quarantined",
 "en total": "in total",
 "cap brot": "no sprouts",
 "cap còpia encara": "no copies yet",
 "cap encara": "none yet",
 "cap lease actiu: cap agent no té cap recurs reservat ara mateix": "no active lease: no agent has a resource reserved right now",
 "brot activat": "sprout activated",
 "brot rebut": "sprout received",
 "brots activats": "sprouts activated",
 "brots rebuts": "sprouts received",
 "brots relacionats": "related sprouts",
 "còpia aprovada": "approved copy",
 "espera el teu sí": "waiting for your yes",
 "proposa una acció": "proposes an action",
 "proposta aprovada": "proposal approved",
 "reserva activa": "active reservation",
 "reserves actives": "active reservations",
 " · reserva activa": " · active reservation",
 "sense temps restant": "no time left",
 "toca una etiqueta per veure'n el detall": "tap a label to see its details",
 "Últim a la memòria": "Latest in memory",
 "Últimes còpies aprovades": "Latest approved copies",
 "Últimes entrades (només la clau i qui la va desar):": "Latest entries (only the key and who saved it):",
 "Últimes propostes dels agents": "Latest proposals from agents",
 "Últims commits": "Latest commits",
 "commits recents": "recent commits",
 "fitxer copiat": "file copied",
 "fitxers copiats": "files copied",
 "fitxer tocat": "file touched",
 "fitxers tocats": "files touched",
 "saltat perquè havia canviat": "skipped because it had changed",
 "saltats perquè havien canviat": "skipped because they had changed",
 "gris: tot està aturat": "grey: everything is paused",
 "negre: espera el teu sí": "black: waiting for your yes",
 "no tancat": "not closed",
 "obre ›": "open ›",
 ".9x local": ".9x local",
 "L'agent": "Agent",
 "proposa": "proposes",
 "sobre": "on",
 "Resum de l'agent:": "Agent summary:",
 "Pendents del teu sí": "Waiting for your yes",
 "Propietari": "Owner",
 "Dispositius": "Devices",
 "Brots": "Sprouts",
 "sol·licitud": "request",
 "té reservat": "has reserved",
 "verificada": "verified",
 "alterada": "altered",
 "executa": "execute",
 "· aquest node": "· this node",
 "espera el teu sí.": "is waiting for your yes.",
 "+ Nou criteri": "+ New rule",
 "Nou criteri": "New rule",
 "Edita el criteri": "Edit rule",
 "Un criteri té un projecte, la regla i, si cal, una excepció. Els assistents el llegeixen sencer des de la memòria compartida.": "A rule has a project, the rule itself and, if needed, an exception. Assistants read all of it from the shared memory.",
 "Projecte": "Project",
 "Regla": "Rule",
 "Excepció": "Exception",
 "Excepció o abast (opcional)": "Exception or scope (optional)",
 "Desa el criteri": "Save rule",
 "Escriu el projecte del criteri.": "Enter the project for this rule.",
 "Escriu la regla del criteri.": "Enter the rule.",
 "Criteri desat a la memòria compartida.": "Rule saved to the shared memory.",
 "Criteri actualitzat.": "Rule updated.",
 "Copia resum en Markdown": "Copy Markdown summary",
 "Copia en Markdown": "Copy as Markdown",
 "Resum en Markdown copiat. Enganxa'l a ChatGPT, a Gemini o envia'l a un col·laborador.": "Markdown summary copied. Paste it into ChatGPT, Gemini or send it to a collaborator.",
 "No s'ha pogut copiar sol: selecciona el text i copia'l.": "Could not copy automatically: select the text and copy it.",
 "Ús local": "Local usage",
 "Desat només al teu ordinador · No s'envia enlloc": "Stored only on your computer · Never sent anywhere",
 "No s'han pogut llegir els comptadors locals.": "Could not read the local counters.",
 "dies actius": "active days",
 "sessions iniciades": "sessions started",
 "lectures de la memòria en un dia posterior al primer desat": "memory reads on a day after the first save",
 "assistents verificats (Claude Desktop, Grok Build)": "verified assistants (Claude Desktop, Grok Build)",
 "notes i criteris desats": "notes and rules saved",
 "resums copiats": "summaries copied",
 "Vols posar a zero els comptadors locals? Les notes no es toquen.": "Reset the local counters to zero? Notes are not touched.",
 "Sí, reinicia": "Yes, reset",
 "Reinicia els comptadors": "Reset counters",
 "Comptadors locals reiniciats.": "Local counters reset.",
 "No s'han pogut reiniciar els comptadors locals.": "Could not reset the local counters.",
 "Reconsidera si… (opcional)": "Reconsider if… (optional)",
 "P. ex. si arriben 3 peticions de clients": "E.g. if 3 customer requests come in",
 "Pots deixar-ho en blanc: prem Retorn o «Confirma el rebuig».": "You can leave it blank: press Enter or “Confirm rejection”.",
 "Confirma el rebuig": "Confirm rejection",
 "La condició pot tenir com a molt 300 caràcters.": "The condition can be at most 300 characters.",
 "Rebutjat: no es farà res. Ho trobaràs a «Descartes i reconsideració».": "Rejected: nothing will happen. You will find it under “Rejected & reconsider conditions”.",
 "Descartes i reconsideració": "Rejected & reconsider conditions",
 "Propostes que has rebutjat i, si la vas escriure, la condició per tornar-les a plantejar. Desat només al teu ordinador.": "Proposals you rejected and, if you wrote one, the condition for raising them again. Saved only on your computer.",
 "No s'han pogut llegir els descartes.": "Could not read the rejected proposals.",
 "Encara no has rebutjat cap proposta.": "You have not rejected any proposal yet.",
 "Reconsidera si…": "Reconsider if…",
 "No s'han pogut esborrar els descartes.": "Could not delete the rejected proposals.",
 "Vols esborrar tots els descartes?": "Delete all rejected proposals?",
 "Sí, esborra-ho tot": "Yes, delete all",
 "Esborra tots els descartes": "Delete all rejected proposals",
 "Tots": "All",
 "Sense projecte": "No project",
 "Filtra per projecte": "Filter by project",
 "No hi ha cap nota en aquest projecte.": "There are no notes in this project.",
 "Per què ha tornat a passar?": "Why did this happen again?",
 "Diagnòstic local a partir del que 9xADN ja registra: les notes desades i l'última lectura de la memòria de cada assistent. No s'envia res enlloc.": "Local diagnosis based on what 9xADN already records: the saved notes and each assistant's last memory read. Nothing is sent anywhere.",
 "Projecte o regla (opcional)": "Project or rule (optional)",
 "Tots els projectes": "All projects",
 "Fes el diagnòstic": "Run the diagnosis",
 "Tanca": "Close",
 "No s'ha pogut fer el diagnòstic.": "Could not run the diagnosis.",
 "El criteri no s'ha desat mai": "The rule was never saved",
 "No hi ha cap nota ni criteri desat": "There is no saved note or rule",
 " a la memòria compartida.": " in the shared memory.",
 "Desa primer el criteri al projecte ": "Save the rule under project ",
 "Desa primer el criteri amb «+ Nou criteri».": "Save the rule first with “+ New rule”.",
 "L'assistent no ha llegit mai la memòria compartida": "The assistant has never read the shared memory",
 "no té cap lectura registrada de la memòria compartida de 9xADN.": "has no recorded read of the 9xADN shared memory.",
 "Demana a ": "Ask ",
 " que llegeixi la teva memòria de 9xADN.": " to read your 9xADN memory.",
 "L'assistent va llegir una versió antiga": "The assistant read an older version",
 "va llegir la memòria per última vegada abans de l'últim canvi del criteri.": "last read the memory before the rule's latest change.",
 " que torni a llegir la teva memòria de 9xADN.": " to read your 9xADN memory again.",
 "Hi ha criteris que es poden trepitjar": "Some rules may overlap",
 "Hi ha dues o més notes al mateix projecte": "There are two or more notes in the same project",
 ". Revisa-les i unifica-les si es contradiuen.": ". Review them and merge them if they contradict each other.",
 "Revisa les notes llistades i deixa'n una de sola per projecte si diuen coses diferents.": "Review the listed notes and keep only one per project if they say different things.",
 "L'assistent va llegir la versió vigent": "The assistant read the current version",
 "va llegir la memòria després de l'últim canvi. Pot ser que el model no hagi aplicat el criteri, o que l'acció passés fora de 9xADN: amb el registre local de MCP no hi ha més evidència.": "read the memory after the latest change. The model may not have applied the rule, or the action may have happened outside 9xADN: the local MCP record has no further evidence.",
 "Recorda a ": "Remind ",
 " el criteri vigent i, si cal, marca'l com a només lectura.": " of the current rule and, if needed, mark it as read-only.",
 "Última lectura de la memòria": "Last memory read",
 "Últim canvi del criteri": "Latest rule change",
 "Cap lectura registrada": "No recorded read",
 "Notes del mateix projecte:": "Notes in the same project:",
 "Següent pas: ": "Next step: ",
},
};
const I18N_PATRONS = [["^9xADN afegirà la seva connexió a la configuració de (.+)\\. Abans en desarà una còpia de seguretat i no tocarà els altres servidors que hi tinguis\\.$", "9xADN añadirá su conexión a la configuración de $1. Antes guardará una copia de seguridad y no tocará los demás servidores que tengas.", "9xADN will add its connection to $1's configuration. It will save a backup first and will not touch the other servers you have."], ["^No s'ha desat: sembla que conté un secret, un token o una clau\\. La memòria compartida no en pot guardar\\.$", "No se ha guardado: parece que contiene un secreto, un token o una clave. La memoria compartida no puede guardarlos.", "Not saved: it looks like it contains a secret, a token or a key. The shared memory cannot store those."], ["^Ja hi ha una nota amb aquesta clau\\. Edita-la en lloc de crear-ne una de nova\\.$", "Ya hay una nota con esta clave. Edítala en lugar de crear una nueva.", "There is already a note with this key. Edit it instead of creating a new one."], ["^No s'ha detectat (.+) en aquest ordinador; el pots connectar igualment\\.$", "No se ha detectado $1 en este ordenador; puedes conectarlo igualmente.", "$1 was not detected on this computer; you can still connect it."], ["^(\\d+) (acció espera|accions esperen) el teu sí · reserves? actives?$", "$1 acciones esperan tu sí · reserva activa", "$1 actions waiting for your yes · active reservation"], ["^Connectat\\. Tanca i torna a obrir (.+) perquè vegi 9xADN\\.$", "Conectado. Cierra y vuelve a abrir $1 para que vea 9xADN.", "Connected. Close and reopen $1 so it can see 9xADN."], ["^(\\d+) acció espera el teu sí · (\\d+) reserves? actives?$", "$1 acción espera tu sí · $2 reservas activas", "$1 action is waiting for your yes · $2 active reservations"], ["^(\\d+) tasques reservades ara mateix per un assistent\\.$", "$1 tareas reservadas ahora mismo por un asistente.", "$1 tasks reserved right now by an assistant."], ["^Deixar d'auditar (.+)\\? El repositori no es modifica\\.$", "¿Dejar de auditar $1? El repositorio no se modifica.", "Stop auditing $1? The repository is not modified."], ["^Els teus dispositius: (\\d+) dispositius? connectats\\.$", "Tus dispositivos: $1 dispositivos conectados.", "Your devices: $1 devices connected."], ["^(\\d+) tasca reservada ara mateix per un assistent\\.$", "$1 tarea reservada ahora mismo por un asistente.", "$1 task reserved right now by an assistant."], ["^(\\d+) (fitxer|fitxers) (espera|esperen) el teu sí\\.$", "$1 archivos esperan tu sí.", "$1 files are waiting for your yes."], ["^Ha desat (\\d+) entrades a la memòria · ara mateix$", "Ha guardado $1 entradas en la memoria · ahora mismo", "Saved $1 entries to memory · just now"], ["^(\\d+) accions esperen el teu sí · reserva activa$", "$1 acciones esperan tu sí · reservas activas", "$1 actions are waiting for your yes · active reservations"], ["^Ha desat (\\d+) entrada a la memòria · ara mateix$", "Ha guardado $1 entrada en la memoria · ahora mismo", "Saved $1 entry to memory · just now"], ["^Els teus dispositius: 1 dispositiu connectats\\.$", "Tus dispositivos: 1 dispositivo conectado.", "Your devices: 1 device connected."], ["^Ja estava connectat: no ha calgut canviar res\\.$", "Ya estaba conectado: no ha hecho falta cambiar nada.", "Already connected: nothing needed to change."], ["^(\\d+) acció espera el teu sí · reserva activa$", "$1 acción espera tu sí · reserva activa", "$1 action is waiting for your yes · active reservation"], ["^(\\d+) propostes esperen la teva aprovació\\.$", "$1 propuestas esperan tu aprobación.", "$1 proposals are waiting for your approval."], ["^Es mostren les (\\d+) entrades més recents\\.$", "Se muestran las $1 entradas más recientes.", "Showing the $1 most recent entries."], ["^(\\d+) entrades desades pels teus agents\\.$", "$1 entradas guardadas por tus agentes.", "$1 entries saved by your agents."], ["^(\\d+) proposta espera la teva aprovació\\.$", "$1 propuesta espera tu aprobación.", "$1 proposal is waiting for your approval."], ["^(\\d+) entrada desada pels teus agents\\.$", "$1 entrada guardada por tus agentes.", "$1 entry saved by your agents."], ["^(\\d+) notes a la memòria compartida\\.$", "$1 notas en la memoria compartida.", "$1 notes in the shared memory."], ["^(\\d+) nota a la memòria compartida\\.$", "$1 nota en la memoria compartida.", "$1 note in the shared memory."], ["^\\.9x local · (\\d+) notes compartides$", ".9x local · $1 notas compartidas", ".9x local · $1 shared notes"], ["^Ha desat (\\d+) entrades a la memòria$", "Ha guardado $1 entradas en la memoria", "Saved $1 entries to memory"], ["^Després d'aquesta en queden (\\d+)\\.?$", "Después de esta quedan $1.", "$1 left after this one."], ["^(\\d+) (assistent més|assistents més)$", "$1 asistentes más", "$1 more assistants"], ["^Agent (.+) is waiting for your yes\\.$", "El agente $1 espera tu sí.", "Agent $1 is waiting for your yes."], ["^Esperen la teva aprovació \\((\\d+)\\)$", "Esperan tu aprobación ($1)", "Waiting for your approval ($1)"], ["^Ha desat (\\d+) entrada a la memòria$", "Ha guardado $1 entrada en la memoria", "Saved $1 entry to memory"], ["^(.+) detectat en aquest ordinador\\.$", "$1 detectado en este ordenador.", "$1 detected on this computer."], ["^\\.9x local · (\\d+) nota compartida$", ".9x local · $1 nota compartida", ".9x local · $1 shared note"], ["^El agente (.+) espera el teu sí\\.$", "El agente $1 espera tu sí.", "Agent $1 is waiting for your yes."], ["^(\\d+) accions esperen el teu sí$", "$1 acciones esperan tu sí", "$1 actions are waiting for your yes"], ["^L'agent (.+) espera el teu sí\\.$", "El agente $1 espera tu sí.", "Agent $1 is waiting for your yes."], ["^Caduca d'aquí a (\\d+) dies?\\.$", "Caduca dentro de $1 días.", "Expires in $1 days."], ["^(\\d+) acció espera el teu sí$", "$1 acción espera tu sí", "$1 action is waiting for your yes"], ["^Les còpies es desen a «(.+)»$", "Las copias se guardan en «$1»", "Copies are saved in “$1”"], ["^Proposta de (.+) aprovada$", "Propuesta de $1 aprobada", "Proposal from $1 approved"], ["^(\\d+) reserves? actives?$", "$1 reservas activas", "$1 active reservations"], ["^Caduca d'aquí a 1 dia\\.$", "Caduca dentro de 1 día.", "Expires in 1 day."], ["^(\\d+) reserves actives$", "$1 reservas activas", "$1 active reservations"], ["^Caduca en (\\d+) dies\\.$", "Caduca en $1 días.", "Expires in $1 days."], ["^ · profunditat (\\d+)$", " · profundidad $1", " · depth $1"], ["^(\\d+) reserva activa$", "$1 reserva activa", "$1 active reservation"], ["^Pas (\\d+) de (\\d+)$", "Paso $1 de $2", "Step $1 of $2"], ["^Caduca en 1 dia\\.$", "Caduca en 1 día.", "Expires in 1 day."], ["^1 reserva activa$", "1 reserva activa", "1 active reservation"], ["^(\\d+) min$", "$1 min", "$1 min"], ["^Ha desat (\\d+) entrades a la memòria · fa (.+)$", "Ha guardado $1 entradas en la memoria · hace $2", "Saved $1 entries to memory · $2 ago"], ["^Ha desat (\\d+) entrada a la memòria · fa (.+)$", "Ha guardado $1 entrada en la memoria · hace $2", "Saved $1 entry to memory · $2 ago"], ["^Tot bé · Última comprovació (.+)$", "Todo bien · Última comprobación $1", "All good · Last check $1"], ["^Còpia de seguretat: (.+)$", "Copia de seguridad: $1", "Backup: $1"], ["^Carpeta amb còpia: (.+)$", "Carpeta con copia: $1", "Backed-up folder: $1"], ["^Hi han fet commits (.+)$", "Han hecho commits $1", "Commits by $1"], ["^Ara mateix l'agent (.+)$", "Ahora mismo el agente $1", "Right now agent $1"], ["^Resum de l'agent: (.+)$", "Resumen del agente: $1", "Agent summary: $1"], ["^Aprovat: l'agent (.+)$", "Aprobado: el agente $1", "Approved: agent $1"], ["^Caduca d'aquí a (.+)$", "Caduca en $1", "Expires in $1"], ["^Carpeta triada: (.+)$", "Carpeta elegida: $1", "Chosen folder: $1"], ["^Deixa d'auditar (.+)$", "Dejar de auditar $1", "Stop auditing $1"], ["^Mira dins de (.+)$", "Ver dentro de $1", "Look inside $1"], ["^ · li queden (.+)$", " · le quedan $1", " · $1 left"], ["^Proposta de (.+)$", "Propuesta de $1", "Proposal from $1"], ["^Ara l'agent (.+)$", "Ahora el agente $1", "Now agent $1"], ["^fins a les (.+)$", "hasta las $1", "until $1"], ["^Tocat per (.+)$", "Tocado por $1", "Touched by $1"], ["^Pols fet: (.+)$", "Comprobación hecha: $1", "Check done: $1"], ["^li queden (.+)$", "le quedan $1", "$1 left"], ["^ · branca (.+)$", " · rama $1", " · branch $1"], ["^Fitxer: (.+)$", "Archivo: $1", "File: $1"], ["^L'agent (.+)$", "El agente $1", "Agent $1"], ["^ · node (.+)$", " · nodo $1", " · node $1"], ["^ · pare (.+)$", " · padre $1", " · parent $1"], ["^Òrgans: (.+)$", "Órganos: $1", "Organs: $1"], ["^proposa (.+)$", "propone $1", "proposes $1"], ["^Agent (.+)$", "Agente $1", "Agent $1"], ["^fa (.+)$", "hace $1", "$1 ago"]];
const I18N_PREFIXOS = {"es": [["No s'ha pogut connectar: ", "No se ha podido conectar: "], ["No s'ha pogut desar: ", "No se ha podido guardar: "], ["No s'ha pogut fer: ", "No se ha podido hacer: "], ["No s'ha pogut llegir l'estat: ", "No se ha podido leer el estado: "], ["No s'ha pogut llegir la memòria: ", "No se ha podido leer la memoria: "], ["No s'ha pogut afegir: ", "No se ha podido añadir: "]], "en": [["No s'ha pogut connectar: ", "Could not connect: "], ["No s'ha pogut desar: ", "Could not save: "], ["No s'ha pogut fer: ", "Could not do it: "], ["No s'ha pogut llegir l'estat: ", "Could not read the status: "], ["No s'ha pogut llegir la memòria: ", "Could not read the memory: "], ["No s'ha pogut afegir: ", "Could not add: "]]};
const SENSE_TRADUIR = "[data-notr], .mem-valor, .criteri-valor, .clau, .config-ia, .ruta-mcp, .codi.ruta, #nom-node .codi, textarea, script, style";

function idiomaDesat() { try { return localStorage.getItem(CLAU_LANG); } catch (_) { return null; } }
function triaIdioma() {
  const d = idiomaDesat();
  if (d === "ca" || d === "es" || d === "en") return d;
  const n = String(navigator.language || "").toLowerCase();
  // Sense preferència desada: català o castellà segons el navegador;
  // qualsevol altre idioma (o si no se sap) → anglès per defecte.
  if (n.startsWith("ca")) return "ca";
  if (n.startsWith("es")) return "es";
  return "en";
}
let idioma = triaIdioma();

function tradueixText(s) { return tradueixDes(s, idioma); }

function tradueixDes(s, idioma) {
  if (idioma === "ca" || !s) return s;
  const m = /^(\s*)([\s\S]*?)(\s*)$/.exec(s);
  const core = m[2].replace(/\s+/g, " ");
  if (!core) return s;
  const dic = I18N[idioma];
  if (Object.prototype.hasOwnProperty.call(dic, core)) return m[1] + dic[core] + m[3];
  const idx = idioma === "es" ? 1 : 2;
  for (const p of I18N_PREFIXOS[idioma]) {
    if (core.startsWith(p[0])) return m[1] + p[1] + core.slice(p[0].length) + m[3];
  }
  for (const p of I18N_PATRONS) {
    const re = new RegExp(p[0]);
    if (re.test(core)) return m[1] + core.replace(re, p[idx]) + m[3];
  }
  return s;
}

function protegit(node) {
  const e = node.nodeType === 1 ? node : node.parentElement;
  return !!(e && e.closest(SENSE_TRADUIR));
}

// Text català original de cada node, per poder canviar d'idioma sense recarregar.
const originalText = new WeakMap();
const originalAttr = new WeakMap();

function aplicaIdioma() {
  document.documentElement.lang = idioma;
  document.title = tradueixText("9xADN · el meu ordinador");
  for (const b of document.querySelectorAll("#idioma button")) b.setAttribute("aria-pressed", String(b.dataset.lang === idioma));
  const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  const nodes = [];
  while (w.nextNode()) nodes.push(w.currentNode);
  for (const n of nodes) {
    if (protegit(n)) continue;
    if (!originalText.has(n)) originalText.set(n, n.nodeValue);
    else {
      // Si el codi ha canviat el text (no és la traducció que hi vam posar), el nou text és el català original.
      const base0 = originalText.get(n);
      if (n.nodeValue !== base0 && n.nodeValue !== tradueixDes(base0, "es") && n.nodeValue !== tradueixDes(base0, "en")) originalText.set(n, n.nodeValue);
    }
    const base = originalText.get(n);
    const t = idioma === "ca" ? base : tradueixText(base);
    if (t !== n.nodeValue) n.nodeValue = t;
  }
  for (const e of document.querySelectorAll("[placeholder], [title], [aria-label]")) {
    if (e.closest(".mem-valor")) continue;
    for (const a of ["placeholder", "title", "aria-label"]) {
      if (e.hasAttribute(a)) {
        let m = originalAttr.get(e);
        if (!m) { m = {}; originalAttr.set(e, m); }
        const v = e.getAttribute(a);
        if (!(a in m) || (v !== m[a] && v !== tradueixDes(m[a], "es") && v !== tradueixDes(m[a], "en"))) m[a] = v;
        const t = idioma === "ca" ? m[a] : tradueixText(m[a]);
        if (t !== v) e.setAttribute(a, t);
      }
    }
  }
}

function canviaIdioma(l) {
  if (l !== "ca" && l !== "es" && l !== "en") return;
  idioma = l;
  try { localStorage.setItem(CLAU_LANG, l); } catch (_) { /* sense localStorage */ }
  // Conserva el que s'està escrivint i el focus.
  const camps = [...document.querySelectorAll("input[id], textarea[id]")].map((e) => [e.id, e.value, e.type === "checkbox" ? e.checked : null]);
  const focus = document.activeElement && document.activeElement.id;
  if (estat) pinta();
  for (const [id, v, c] of camps) {
    const e = document.getElementById(id);
    if (!e) continue;
    if (c !== null) e.checked = c; else if (e.value !== v) e.value = v;
  }
  if (focus && document.getElementById(focus)) document.getElementById(focus).focus();
  aplicaIdioma();
}

function preparaIdioma() {
  for (const b of document.querySelectorAll("#idioma button")) b.addEventListener("click", () => canviaIdioma(b.dataset.lang));
  aplicaIdioma();
}

const confirmaOriginal = window.confirm.bind(window);
window.confirm = (msg) => confirmaOriginal(tradueixText(String(msg)));

const pintaAbansIdioma = pinta;
pinta = function () {
  pintaAbansIdioma();
  aplicaIdioma();
};
window.addEventListener("DOMContentLoaded", () => preparaIdioma());

// Qualsevol repintat parcial (memòria, targetes MCP, assistent) també es tradueix.
for (const nom of ["pintaMemoria", "pintaIA", "pintaConnectaIA", "pintaAssConfig", "pintaSelector", "pintaSelectorsOberts", "obreAssistent", "mostraPas", "obrePestanya", "avis"]) {
  const original = window[nom];
  if (typeof original !== "function") continue;
  const embolcall = function (...args) {
    const r = original.apply(this, args);
    aplicaIdioma();
    return r;
  };
  switch (nom) {
    case "pintaMemoria": pintaMemoria = embolcall; break;
    case "pintaIA": pintaIA = embolcall; break;
    case "pintaConnectaIA": pintaConnectaIA = embolcall; break;
    case "pintaAssConfig": pintaAssConfig = embolcall; break;
    case "pintaSelector": pintaSelector = embolcall; break;
    case "pintaSelectorsOberts": pintaSelectorsOberts = embolcall; break;
    case "obreAssistent": obreAssistent = embolcall; break;
    case "mostraPas": mostraPas = embolcall; break;
    case "obrePestanya": obrePestanya = embolcall; break;
    case "avis": avis = embolcall; break;
  }
}

// ======================================================================
// Auditoria UX/UI: onboarding guiat, estats honestos, quadern de memòria,
// jerarquia de decisions, navegació simplificada i i18n semàntic CA/ES/EN.
// Tot el DOM es crea amb createElement/textContent (mai innerHTML).
// ======================================================================

const MSG = {
  "nav.skip": { ca: "Vés a l'acció", es: "Ir a la acción", en: "Skip to the action" },
  "node.name": { ca: "El meu ordinador", es: "Mi ordenador", en: "My computer" },
  "status.loading": { ca: "Carregant…", es: "Cargando…", en: "Loading…" },
  "status.paused": { ca: "Coordinació pausada", es: "Coordinación pausada", en: "Coordination paused" },
  "status.pending": { ca: "Necessita la teva aprovació", es: "Necesita tu aprobación", en: "Requires your approval" },
  "status.lastCheck": { ca: "Última comprovació {t}", es: "Última comprobación {t}", en: "Last check {t}" },
  "status.ok": { ca: "Tot al dia", es: "Todo al día", en: "All up to date" },
  "header.refresh": { ca: "Actualitza", es: "Actualizar", en: "Refresh" },
  "header.pause": { ca: "Pausa la coordinació", es: "Pausar la coordinación", en: "Pause coordination" },
  "header.pauseShort": { ca: "Pausa", es: "Pausa", en: "Pause" },
  "header.quit": { ca: "Tanca 9xADN", es: "Cerrar 9xADN", en: "Quit 9xADN" },
  "header.quitAsk": { ca: "Vols tancar 9xADN?", es: "¿Quieres cerrar 9xADN?", en: "Quit 9xADN?" },
  "header.quitYes": { ca: "Sí, tanca", es: "Sí, cerrar", en: "Yes, quit" },
  "common.cancel": { ca: "Cancel·la", es: "Cancelar", en: "Cancel" },
  "lang.label": { ca: "Idioma", es: "Idioma", en: "Language" },

  "pause.title": { ca: "La coordinació de 9xADN està pausada.", es: "La coordinación de 9xADN está pausada.", en: "9xADN coordination is paused." },
  "pause.body": { ca: "Els assistents no poden desar notes, reservar recursos ni presentar noves propostes a través de 9xADN. Poden continuar treballant fora d'aquesta connexió.", es: "Los asistentes no pueden guardar notas, reservar recursos ni presentar nuevas propuestas a través de 9xADN. Pueden seguir trabajando fuera de esta conexión.", en: "Assistants cannot save notes, reserve resources or submit new proposals through 9xADN. They can keep working outside this connection." },
  "pause.resume": { ca: "Reprèn la coordinació", es: "Reanudar la coordinación", en: "Resume coordination" },
  "pause.confirm": { ca: "Vols pausar la coordinació de 9xADN? Els assistents no podran desar notes, reservar recursos ni presentar propostes a través de 9xADN fins que la reprenguis.", es: "¿Quieres pausar la coordinación de 9xADN? Los asistentes no podrán guardar notas, reservar recursos ni presentar propuestas a través de 9xADN hasta que la reanudes.", en: "Pause 9xADN coordination? Assistants will not be able to save notes, reserve resources or submit proposals through 9xADN until you resume it." },
  "pause.done": { ca: "Coordinació pausada.", es: "Coordinación pausada.", en: "Coordination paused." },
  "pause.resumeConfirm": { ca: "Vols reprendre la coordinació de 9xADN?", es: "¿Quieres reanudar la coordinación de 9xADN?", en: "Resume 9xADN coordination?" },
  "pause.resumed": { ca: "Coordinació represa.", es: "Coordinación reanudada.", en: "Coordination resumed." },

  "tab.home": { ca: "Inici", es: "Inicio", en: "Home" },
  "tab.memory": { ca: "Memòria", es: "Memoria", en: "Memory" },
  "tab.assistants": { ca: "Assistents", es: "Asistentes", en: "Assistants" },
  "tab.activity": { ca: "Activitat", es: "Actividad", en: "Activity" },
  "tab.settings": { ca: "Configuració", es: "Configuración", en: "Settings" },
  "tabs.label": { ca: "Seccions del panell", es: "Secciones del panel", en: "Panel sections" },

  "hub.phrase": { ca: "Els teus assistents d'IA i la memòria compartida, en aquest ordinador.", es: "Tus asistentes de IA y la memoria compartida, en este ordenador.", en: "Your AI assistants and the shared memory, on this computer." },
  "hub.title": { ca: "Els teus assistents d'IA i 9xADN", es: "Tus asistentes de IA y 9xADN", en: "Your AI assistants and 9xADN" },
  "hub.legendMemory": { ca: "Memòria compartida i activitat", es: "Memoria compartida y actividad", en: "Shared memory and activity" },
  "hub.legendPending": { ca: "Necessita la teva aprovació", es: "Necesita tu aprobación", en: "Requires your approval" },
  "hub.legendLabel": { ca: "Llegenda de les línies", es: "Leyenda de las líneas", en: "Line legend" },
  "hub.computer": { ca: "El teu ordinador", es: "Tu ordenador", en: "Your computer" },
  "hub.openMemory": { ca: "Obre la memòria compartida", es: "Abrir la memoria compartida", en: "Open the shared memory" },
  "hub.notes": { ca: "{n} nota compartida", es: "{n} nota compartida", en: "{n} shared note" },
  "hub.notesPlural": { ca: "{n} notes compartides", es: "{n} notas compartidas", en: "{n} shared notes" },
  "hub.reservations": { ca: "{n} reserva temporal", es: "{n} reserva temporal", en: "{n} temporary reservation" },
  "hub.reservationsPlural": { ca: "{n} reserves temporals", es: "{n} reservas temporales", en: "{n} temporary reservations" },
  "hub.empty": { ca: "Encara no hi ha cap assistent que hagi fet servir 9xADN.", es: "Todavía no hay ningún asistente que haya usado 9xADN.", en: "No assistant has used 9xADN yet." },
  "hub.connect": { ca: "Connecta un assistent", es: "Conecta un asistente", en: "Connect an assistant" },
  "hub.connectMore": { ca: "Connecta un altre assistent", es: "Conecta otro asistente", en: "Connect another assistant" },
  "hub.connectHint": { ca: "Claude Desktop, Grok Build i altres", es: "Claude Desktop, Grok Build y otros", en: "Claude Desktop, Grok Build and others" },
  "hub.more": { ca: "I {n} més (mira «Activitat»)", es: "Y {n} más (mira «Actividad»)", en: "And {n} more (see “Activity”)" },
  "hub.lastNote": { ca: "Última nota a la memòria", es: "Última nota en la memoria", en: "Latest note in memory" },
  "hub.noNotes": { ca: "Encara no hi ha cap nota.", es: "Todavía no hay ninguna nota.", en: "No notes yet." },
  "hub.note": { ca: "9xADN coordina els assistents que es connecten per la porta MCP local. No és un antivirus: no controla el que un assistent faci fora d'aquesta connexió.", es: "9xADN coordina los asistentes que se conectan por la puerta MCP local. No es un antivirus: no controla lo que un asistente haga fuera de esta conexión.", en: "9xADN coordinates the assistants that connect through the local MCP connection. It is not an antivirus: it does not control what an assistant does outside this connection." },
  "hub.paused": { ca: "Coordinació pausada", es: "Coordinación pausada", en: "Coordination paused" },
  "hub.pendingN": { ca: "{n} acció necessita la teva aprovació", es: "{n} acción necesita tu aprobación", en: "{n} action requires your approval" },
  "hub.pendingNPlural": { ca: "{n} accions necessiten la teva aprovació", es: "{n} acciones necesitan tu aprobación", en: "{n} actions require your approval" },
  "hub.savedN": { ca: "Ha desat {n} nota a la memòria", es: "Ha guardado {n} nota en la memoria", en: "Saved {n} note to memory" },
  "hub.savedNPlural": { ca: "Ha desat {n} notes a la memòria", es: "Ha guardado {n} notas en la memoria", en: "Saved {n} notes to memory" },
  "hub.reserved": { ca: "Té una reserva temporal", es: "Tiene una reserva temporal", en: "Has a temporary reservation" },
  "hub.proposed": { ca: "Ha fet propostes", es: "Ha hecho propuestas", en: "Has made proposals" },
  "hub.used": { ca: "Ha fet servir 9xADN", es: "Ha usado 9xADN", en: "Has used 9xADN" },
  "hub.showMap": { ca: "Veure mapa d'assistents", es: "Ver mapa de asistentes", en: "Show assistant map" },
  "hub.summaryAssistants": { ca: "Assistents", es: "Asistentes", en: "Assistants" },
  "hub.summaryMemory": { ca: "Memòria compartida", es: "Memoria compartida", en: "Shared memory" },
  "hub.summaryNone": { ca: "Cap encara", es: "Ninguno todavía", en: "None yet" },
  "time.now": { ca: "ara mateix", es: "ahora mismo", en: "just now" },
  "time.ago": { ca: "fa {t}", es: "hace {t}", en: "{t} ago" },

  "approval.title": { ca: "Aprovacions", es: "Aprobaciones", en: "Approvals" },
  "approval.pendingTitle": { ca: "Necessita la teva aprovació", es: "Necesita tu aprobación", en: "Requires your approval" },
  "approval.asks": { ca: "{qui} et demana permís", es: "{qui} te pide permiso", en: "{qui} is asking for your permission" },
  "approval.action": { ca: "Acció proposada", es: "Acción propuesta", en: "Proposed action" },
  "approval.reason": { ca: "Motiu que dona l'assistent", es: "Motivo que da el asistente", en: "Reason given by the assistant" },
  "approval.target": { ca: "Sobre", es: "Sobre", en: "Target" },
  "approval.noTarget": { ca: "L'assistent no ha indicat cap fitxer ni recurs concret.", es: "El asistente no ha indicado ningún archivo ni recurso concreto.", en: "The assistant did not specify any particular file or resource." },
  "approval.scope": { ca: "Aprovar només dona el sí a aquesta proposta dins de 9xADN. L'assistent no fa res amb aquesta proposta fins que l'aprovis.", es: "Aprobar solo da el sí a esta propuesta dentro de 9xADN. El asistente no hace nada con esta propuesta hasta que la apruebes.", en: "Approving only gives the go-ahead for this proposal within 9xADN. The assistant does nothing with this proposal until you approve it." },
  "approval.approve": { ca: "Aprova", es: "Aprobar", en: "Approve" },
  "approval.reject": { ca: "Rebutja", es: "Rechazar", en: "Reject" },
  "approval.approved": { ca: "Has aprovat la proposta de {qui}. L'assistent ho veurà quan consulti l'estat de la proposta.", es: "Has aprobado la propuesta de {qui}. El asistente lo verá cuando consulte el estado de la propuesta.", en: "You approved the proposal from {qui}. The assistant will see it when it checks the proposal status." },
  "approval.rejected": { ca: "Has rebutjat la proposta de {qui}. No es farà a través de 9xADN.", es: "Has rechazado la propuesta de {qui}. No se hará a través de 9xADN.", en: "You rejected the proposal from {qui}. It will not happen through 9xADN." },
  "approval.approvedShort": { ca: "Has aprovat la proposta de {qui}.", es: "Has aprobado la propuesta de {qui}.", en: "You approved the proposal from {qui}." },
  "approval.rejectedShort": { ca: "Has rebutjat la proposta de {qui}.", es: "Has rechazado la propuesta de {qui}.", en: "You rejected the proposal from {qui}." },
  "approval.doneTitle": { ca: "Decisió presa", es: "Decisión tomada", en: "Decision made" },
  "approval.allGood": { ca: "Tot al dia · Cap acció pendent", es: "Todo al día · Ninguna acción pendiente", en: "All up to date · No pending actions" },
  "approval.pausedNote": { ca: "Mentre estigui pausada, no es pot aprovar cap proposta.", es: "Mientras esté pausada, no se puede aprobar ninguna propuesta.", en: "While paused, no proposal can be approved." },
  "approval.files": { ca: "Còpia de carpeta: {n} fitxers nous o canviats", es: "Copia de carpeta: {n} archivos nuevos o cambiados", en: "Folder backup: {n} new or changed files" },
  "approval.other": { ca: "Una acció de la colònia espera la teva decisió", es: "Una acción de la colonia espera tu decisión", en: "A colony action is waiting for your decision" },
  "approval.expires": { ca: "Caduca d'aquí a {n} dies", es: "Caduca dentro de {n} días", en: "Expires in {n} days" },
  "approval.expiresOne": { ca: "Caduca d'aquí a 1 dia", es: "Caduca dentro de 1 día", en: "Expires in 1 day" },
  "approval.expiresToday": { ca: "Caduca avui", es: "Caduca hoy", en: "Expires today" },

  "memory.title": { ca: "Memòria compartida", es: "Memoria compartida", en: "Shared memory" },
  "memory.intro": { ca: "El quadern que els teus assistents d'IA poden llegir i on poden desar coses perquè un altre les reprengui. Aquí ho pots llegir, crear, editar i esborrar. Pots protegir les notes que no vols que els assistents canviïn.", es: "El cuaderno que tus asistentes de IA pueden leer y donde pueden guardar cosas para que otro las retome. Aquí puedes leerlo, crear, editar y borrar. Puedes proteger las notas que no quieres que los asistentes cambien.", en: "The notebook your AI assistants can read and write to, so another one can pick up where they left off. Here you can read, create, edit and delete notes. You can protect notes you don't want assistants to change." },
  "memory.new": { ca: "+ Nova nota", es: "+ Nueva nota", en: "+ New note" },
  "memory.newTitle": { ca: "Nova nota", es: "Nueva nota", en: "New note" },
  "memory.editTitle": { ca: "Edita la nota", es: "Editar la nota", en: "Edit note" },
  "memory.noteTitle": { ca: "Títol de la nota", es: "Título de la nota", en: "Note title" },
  "memory.titlePlaceholder": { ca: "Per exemple: Com m'agrada treballar", es: "Por ejemplo: Cómo me gusta trabajar", en: "For example: How I like to work" },
  "memory.content": { ca: "Contingut", es: "Contenido", en: "Content" },
  "memory.keyDetail": { ca: "Nom intern (per a ús avançat)", es: "Nombre interno (para uso avanzado)", en: "Internal name (advanced)" },
  "memory.keyHelp": { ca: "Els assistents fan servir aquest nom per trobar la nota. Es crea sol a partir del títol.", es: "Los asistentes usan este nombre para encontrar la nota. Se crea solo a partir del título.", en: "Assistants use this name to find the note. It is created automatically from the title." },
  "memory.protect": { ca: "Impedeix que els assistents modifiquin aquesta nota", es: "Impide que los asistentes modifiquen esta nota", en: "Prevent assistants from changing this note" },
  "memory.protected": { ca: "Protegida contra canvis de les IA", es: "Protegida contra cambios de las IA", en: "Protected from AI edits" },
  "memory.protectHelp": { ca: "Evita que els assistents canviïn el text a través de 9xADN. No garanteix que segueixin sempre la instrucció.", es: "Evita que los asistentes cambien el texto a través de 9xADN. No garantiza que sigan siempre la instrucción.", en: "Stops assistants from changing the text through 9xADN. It does not guarantee they will always follow the instruction." },
  "memory.save": { ca: "Desa la nota", es: "Guardar la nota", en: "Save note" },
  "memory.saved": { ca: "Nota desada a la memòria compartida.", es: "Nota guardada en la memoria compartida.", en: "Note saved to the shared memory." },
  "memory.updated": { ca: "Nota actualitzada.", es: "Nota actualizada.", en: "Note updated." },
  "memory.deleted": { ca: "Nota esborrada.", es: "Nota borrada.", en: "Note deleted." },
  "memory.needTitle": { ca: "Escriu un títol per a la nota.", es: "Escribe un título para la nota.", en: "Write a title for the note." },
  "memory.needContent": { ca: "Escriu el contingut de la nota.", es: "Escribe el contenido de la nota.", en: "Write the content of the note." },
  "memory.exists": { ca: "Ja hi ha una nota amb aquest títol. Edita-la en lloc de crear-ne una de nova.", es: "Ya hay una nota con este título. Edítala en lugar de crear una nueva.", en: "There is already a note with this title. Edit it instead of creating a new one." },
  "memory.secret": { ca: "No s'ha desat: sembla que conté un secret, un token o una clau. La memòria compartida no en pot guardar.", es: "No se ha guardado: parece que contiene un secreto, un token o una clave. La memoria compartida no puede guardarlos.", en: "Not saved: it looks like it contains a secret, a token or a key. The shared memory cannot store those." },
  "memory.saveError": { ca: "No s'ha pogut desar: {e}", es: "No se ha podido guardar: {e}", en: "Could not save: {e}" },
  "memory.count": { ca: "{n} nota", es: "{n} nota", en: "{n} note" },
  "memory.countPlural": { ca: "{n} notes", es: "{n} notas", en: "{n} notes" },
  "memory.empty": { ca: "Encara no hi ha cap nota. Comença amb una d'aquestes plantilles o crea'n una de nova:", es: "Todavía no hay ninguna nota. Empieza con una de estas plantillas o crea una nueva:", en: "No notes yet. Start with one of these templates or create a new one:" },
  "memory.tpl1": { ca: "Com m'agrada treballar", es: "Cómo me gusta trabajar", en: "How I like to work" },
  "memory.tpl1Text": { ca: "Escriu sempre en català, amb frases curtes i un to proper.", es: "Escribe siempre en castellano, con frases cortas y un tono cercano.", en: "Always write in English, with short sentences and a friendly tone." },
  "memory.tpl2": { ca: "Context d'un projecte", es: "Contexto de un proyecto", en: "Project context" },
  "memory.tpl2Text": { ca: "Projecte: [nom]. Objectiu: [què volem aconseguir]. Estat actual: [on som]. Proper pas: [què toca ara].", es: "Proyecto: [nombre]. Objetivo: [qué queremos conseguir]. Estado actual: [dónde estamos]. Siguiente paso: [qué toca ahora].", en: "Project: [name]. Goal: [what we want to achieve]. Current status: [where we are]. Next step: [what comes next]." },
  "memory.tpl3": { ca: "Criteris que cal mantenir", es: "Criterios que hay que mantener", en: "Criteria to keep" },
  "memory.tpl3Text": { ca: "Abans d'enviar una proposta a un client, revisa preus, terminis i condicions amb mi.", es: "Antes de enviar una propuesta a un cliente, revisa precios, plazos y condiciones conmigo.", en: "Before sending a proposal to a client, check prices, deadlines and terms with me." },
  "memory.edit": { ca: "Edita", es: "Editar", en: "Edit" },
  "memory.delete": { ca: "Esborra", es: "Borrar", en: "Delete" },
  "memory.deleteAsk": { ca: "Vols esborrar aquesta nota? Els assistents deixaran de veure-la.", es: "¿Quieres borrar esta nota? Los asistentes dejarán de verla.", en: "Delete this note? Assistants will no longer see it." },
  "memory.deleteYes": { ca: "Sí, esborra", es: "Sí, borrar", en: "Yes, delete" },
  "memory.protectAction": { ca: "Protegeix contra canvis de les IA", es: "Proteger contra cambios de las IA", en: "Protect from AI edits" },
  "memory.unprotectAction": { ca: "Permet que les IA la modifiquin", es: "Permitir que las IA la modifiquen", en: "Allow AI edits" },
  "memory.protectedDone": { ca: "Nota protegida contra canvis de les IA.", es: "Nota protegida contra cambios de las IA.", en: "Note protected from AI edits." },
  "memory.unprotectedDone": { ca: "Els assistents ja poden tornar a modificar aquesta nota.", es: "Los asistentes ya pueden volver a modificar esta nota.", en: "Assistants can change this note again." },
  "memory.byYou": { ca: "Tu", es: "Tú", en: "You" },
  "memory.empty2": { ca: "(buida)", es: "(vacía)", en: "(empty)" },

  "assist.title": { ca: "Assistents d'IA", es: "Asistentes de IA", en: "AI assistants" },
  "assist.intro": { ca: "Configura Claude Desktop o Grok Build perquè puguin llegir i desar notes a la memòria compartida i proposar-te accions.", es: "Configura Claude Desktop o Grok Build para que puedan leer y guardar notas en la memoria compartida y proponerte acciones.", en: "Set up Claude Desktop or Grok Build so they can read and save notes in the shared memory and propose actions to you." },
  "assist.auto": { ca: "Configuració automàtica", es: "Configuración automática", en: "Automatic setup" },
  "assist.disconnect": { ca: "Desconnecta", es: "Desconectar", en: "Disconnect" },
  "assist.disconnectAsk": { ca: "Traurem la connexió de 9xADN de la configuració de {nom}. Les notes compartides es conservaran.", es: "Quitaremos la conexión de 9xADN de la configuración de {nom}. Las notas compartidas se conservarán.", en: "We will remove the 9xADN connection from {nom}'s configuration. Shared notes will be kept." },
  "assist.disconnectYes": { ca: "Sí, desconnecta", es: "Sí, desconectar", en: "Yes, disconnect" },
  "assist.disconnected": { ca: "9xADN s'ha tret de la configuració de {nom}. Tanca'l i torna'l a obrir perquè deixi de veure'l. Les notes compartides es conserven.", es: "9xADN se ha quitado de la configuración de {nom}. Ciérralo y vuelve a abrirlo para que deje de verlo. Las notas compartidas se conservan.", en: "9xADN was removed from {nom}'s configuration. Quit and reopen it so it stops seeing 9xADN. Shared notes are kept." },
  "assist.alreadyDisconnected": { ca: "{nom} ja no tenia 9xADN a la seva configuració.", es: "{nom} ya no tenía 9xADN en su configuración.", en: "{nom} no longer had 9xADN in its configuration." },
  "assist.disconnectError": { ca: "No s'ha pogut desconnectar: {e}", es: "No se ha podido desconectar: {e}", en: "Could not disconnect: {e}" },
  "assist.setupAsk": { ca: "9xADN afegirà la seva connexió a la configuració de {nom}. Abans en desarà una còpia de seguretat i no tocarà els altres servidors que hi tinguis.", es: "9xADN añadirá su conexión a la configuración de {nom}. Antes guardará una copia de seguridad y no tocará los demás servidores que tengas.", en: "9xADN will add its connection to {nom}'s configuration. It will save a backup first and will not touch the other servers you have." },
  "assist.setupYes": { ca: "Sí, configura", es: "Sí, configurar", en: "Yes, set up" },
  "assist.whatCan": { ca: "Què podrà fer {nom} amb 9xADN?", es: "¿Qué podrá hacer {nom} con 9xADN?", en: "What will {nom} be able to do with 9xADN?" },
  "assist.can1": { ca: "Llegir les notes de la memòria compartida i desar-n'hi de noves.", es: "Leer las notas de la memoria compartida y guardar otras nuevas.", en: "Read the notes in the shared memory and save new ones." },
  "assist.can2": { ca: "Proposar-te accions, que tu aproves o rebutges des d'Inici.", es: "Proponerte acciones, que tú apruebas o rechazas desde Inicio.", en: "Propose actions to you, which you approve or reject from Home." },
  "assist.can3": { ca: "No podrà modificar les notes protegides contra canvis de les IA.", es: "No podrá modificar las notas protegidas contra cambios de las IA.", en: "It will not be able to change notes protected from AI edits." },
  "assist.notConfigured": { ca: "No configurat", es: "No configurado", en: "Not set up" },
  "assist.detected": { ca: "Detectat · no configurat", es: "Detectado · no configurado", en: "Detected · not set up" },
  "assist.awaiting": { ca: "Configurat · pendent de comprovació", es: "Configurado · pendiente de comprobación", en: "Set up · awaiting verification" },
  "assist.verified": { ca: "Connexió verificada", es: "Conexión verificada", en: "Connection verified" },
  "assist.error": { ca: "Error de configuració", es: "Error de configuración", en: "Configuration error" },
  "assist.restart": { ca: "Tanca completament {nom} i torna'l a obrir perquè reconegui 9xADN. Després demana-li que consulti la memòria compartida.", es: "Cierra completamente {nom} y vuelve a abrirlo para que reconozca 9xADN. Después pídele que consulte la memoria compartida.", en: "Fully quit {nom} and open it again so it recognises 9xADN. Then ask it to check the shared memory." },
  "assist.lastActivity": { ca: "Última activitat: {t}", es: "Última actividad: {t}", en: "Last activity: {t}" },
  "assist.unattributed": { ca: "Hi ha activitat MCP d'un assistent que no s'ha identificat ({t}). Encara no podem confirmar que sigui {nom}.", es: "Hay actividad MCP de un asistente que no se ha identificado ({t}). Todavía no podemos confirmar que sea {nom}.", en: "There is MCP activity from an assistant that did not identify itself ({t}). We cannot yet confirm it is {nom}." },
  "assist.detectedYes": { ca: "{nom} detectat en aquest ordinador.", es: "{nom} detectado en este ordenador.", en: "{nom} detected on this computer." },
  "assist.detectedNo": { ca: "No s'ha detectat {nom} en aquest ordinador; el pots configurar igualment.", es: "No se ha detectado {nom} en este ordenador; puedes configurarlo igualmente.", en: "{nom} was not detected on this computer; you can still set it up." },
  "assist.invalid": { ca: "El fitxer de configuració no és JSON vàlid. 9xADN no el modificarà: revisa'l o fes servir la configuració manual (JSON) de Configuració.", es: "El archivo de configuración no es JSON válido. 9xADN no lo modificará: revísalo o usa la configuración manual (JSON) de Configuración.", en: "The configuration file is not valid JSON. 9xADN will not change it: check it or use the manual setup (JSON) in Settings." },
  "assist.setupDone": { ca: "Configurat. Tanca completament {nom} i torna'l a obrir perquè reconegui 9xADN.", es: "Configurado. Cierra completamente {nom} y vuelve a abrirlo para que reconozca 9xADN.", en: "Set up. Fully quit {nom} and open it again so it recognises 9xADN." },
  "assist.alreadySetup": { ca: "Ja estava configurat: no ha calgut canviar res.", es: "Ya estaba configurado: no ha hecho falta cambiar nada.", en: "Already set up: nothing needed to change." },
  "assist.setupError": { ca: "No s'ha pogut configurar: {e}", es: "No se ha podido configurar: {e}", en: "Could not set up: {e}" },
  "assist.backup": { ca: "Còpia de seguretat: {r}", es: "Copia de seguridad: {r}", en: "Backup: {r}" },
  "assist.check": { ca: "Comprova la connexió", es: "Comprobar la conexión", en: "Check connection" },
  "assist.none": { ca: "No s'ha pogut comprovar la configuració dels assistents.", es: "No se ha podido comprobar la configuración de los asistentes.", en: "Could not check the assistants' configuration." },
  "assist.honest": { ca: "Els assistents connectats per MCP et proposen accions i tu les aproves o les rebutges. Si un assistent té accés directe als teus fitxers per fora de 9xADN, aquesta aprovació no el controla.", es: "Los asistentes conectados por MCP te proponen acciones y tú las apruebas o las rechazas. Si un asistente tiene acceso directo a tus archivos fuera de 9xADN, esta aprobación no lo controla.", en: "Assistants connected through MCP propose actions to you, and you approve or reject them. If an assistant has direct access to your files outside 9xADN, this approval does not control it." },
  "assist.pendingN": { ca: "{n} proposta espera la teva aprovació.", es: "{n} propuesta espera tu aprobación.", en: "{n} proposal is waiting for your approval." },
  "assist.pendingNPlural": { ca: "{n} propostes esperen la teva aprovació.", es: "{n} propuestas esperan tu aprobación.", en: "{n} proposals are waiting for your approval." },
  "assist.noPending": { ca: "Cap proposta pendent dels assistents d'IA.", es: "Ninguna propuesta pendiente de los asistentes de IA.", en: "No pending proposals from AI assistants." },
  "assist.manualMoved": { ca: "La configuració manual (JSON) és a Configuració.", es: "La configuración manual (JSON) está en Configuración.", en: "Manual setup (JSON) is in Settings." },

  "activity.reservations": { ca: "Reserves temporals", es: "Reservas temporales", en: "Temporary reservations" },
  "activity.reservationsIntro": { ca: "Quan un assistent reserva un recurs (per exemple, un fitxer), els altres ho veuen i no hi treballen alhora.", es: "Cuando un asistente reserva un recurso (por ejemplo, un archivo), los demás lo ven y no trabajan en él a la vez.", en: "When an assistant reserves a resource (for example, a file), the others see it and do not work on it at the same time." },
  "activity.noReservations": { ca: "Cap reserva temporal activa ara mateix.", es: "Ninguna reserva temporal activa ahora mismo.", en: "No active temporary reservations right now." },
  "activity.reserves": { ca: "té reservat", es: "tiene reservado", en: "has reserved" },
  "activity.history": { ca: "Historial de propostes", es: "Historial de propuestas", en: "Proposal history" },
  "activity.noHistory": { ca: "Encara no hi ha cap proposta dels assistents.", es: "Todavía no hay ninguna propuesta de los asistentes.", en: "No proposals from assistants yet." },
  "activity.noAssistants": { ca: "Cap assistent no ha fet servir encara 9xADN.", es: "Ningún asistente ha usado todavía 9xADN.", en: "No assistant has used 9xADN yet." },
  "state.aprovada": { ca: "aprovada", es: "aprobada", en: "approved" },
  "state.denegada": { ca: "rebutjada", es: "rechazada", en: "rejected" },
  "state.caducada": { ca: "caducada", es: "caducada", en: "expired" },
  "state.feta": { ca: "feta", es: "hecha", en: "done" },
  "state.tancada": { ca: "tancada", es: "cerrada", en: "closed" },
  "state.pendent": { ca: "pendent", es: "pendiente", en: "pending" },

  "settings.title": { ca: "Configuració", es: "Configuración", en: "Settings" },
  "settings.intro": { ca: "Opcions addicionals. No cal tocar-les per compartir memòria entre assistents.", es: "Opciones adicionales. No hace falta tocarlas para compartir memoria entre asistentes.", en: "Additional options. You don't need them to share memory between assistants." },
  "settings.wizard": { ca: "Torna a l'assistent de primera vegada", es: "Volver al asistente de primera vez", en: "Restart the first-time guide" },
  "settings.advanced": { ca: "Mostra detalls tècnics", es: "Mostrar detalles técnicos", en: "Show technical details" },
  "settings.folders": { ca: "Carpetes i còpies", es: "Carpetas y copias", en: "Folders and backups" },
  "settings.audit": { ca: "Auditoria Git (per a qui programa)", es: "Auditoría Git (para quien programa)", en: "Git audit (for developers)" },
  "settings.manual": { ca: "Configuració manual dels assistents (JSON)", es: "Configuración manual de los asistentes (JSON)", en: "Manual assistant setup (JSON)" },
  "settings.manualIntro": { ca: "Si la configuració automàtica no funciona, pots afegir 9xADN a mà.", es: "Si la configuración automática no funciona, puedes añadir 9xADN a mano.", en: "If automatic setup does not work, you can add 9xADN by hand." },
  "settings.copy": { ca: "Copia", es: "Copiar", en: "Copy" },
  "settings.copied": { ca: "Copiat.", es: "Copiado.", en: "Copied." },
  "settings.copyFail": { ca: "No s'ha pogut copiar sol: selecciona el text i copia'l.", es: "No se ha podido copiar solo: selecciona el texto y cópialo.", en: "Could not copy automatically: select the text and copy it." },
  "footer.local": { ca: "9xADN funciona només en aquest ordinador. No envia telemetria.", es: "9xADN funciona solo en este ordenador. No envía telemetría.", en: "9xADN runs only on this computer. It sends no telemetry." },

  "onb.step": { ca: "Pas {n} de 4", es: "Paso {n} de 4", en: "Step {n} of 4" },
  "onb.explore": { ca: "Explora el panell pel teu compte", es: "Explorar el panel por tu cuenta", en: "Explore the panel on your own" },
  "onb.welcome": { ca: "Deixa de repetir-te cada vegada que canvies d'IA", es: "Deja de repetirte cada vez que cambias de IA", en: "Stop repeating yourself every time you switch AI" },
  "onb.welcomeBody": { ca: "9xADN desa en aquest ordinador una memòria compartida que els teus assistents d'IA poden llegir i ampliar. Tu decideixes què hi ha i aproves les accions que et proposen a través de 9xADN.", es: "9xADN guarda en este ordenador una memoria compartida que tus asistentes de IA pueden leer y ampliar. Tú decides qué hay y apruebas las acciones que te proponen a través de 9xADN.", en: "9xADN keeps a shared memory on this computer that your AI assistants can read and add to. You decide what is in it and approve the actions they propose through 9xADN." },
  "onb.connectFirst": { ca: "Connecta el primer assistent", es: "Conectar el primer asistente", en: "Connect your first assistant" },
  "onb.connectTitle": { ca: "Connecta el primer assistent", es: "Conecta el primer asistente", en: "Connect your first assistant" },
  "onb.pick": { ca: "Tria l'assistent que fas servir més.", es: "Elige el asistente que usas más.", en: "Choose the assistant you use most." },
  "onb.reopened": { ca: "Ja l'he tornat a obrir", es: "Ya lo he vuelto a abrir", en: "I've opened it again" },
  "onb.restart": { ca: "Tanca completament {nom} i torna'l a obrir perquè reconegui 9xADN", es: "Cierra completamente {nom} y vuelve a abrirlo para que reconozca 9xADN", en: "Fully quit {nom} and open it again so it recognises 9xADN" },
  "onb.back": { ca: "Enrere", es: "Atrás", en: "Back" },
  "onb.noteTitle": { ca: "Què vols que recordin els teus assistents?", es: "¿Qué quieres que recuerden tus asistentes?", en: "What do you want your assistants to remember?" },
  "onb.noteHint": { ca: "Tria un exemple per començar o escriu la teva nota.", es: "Elige un ejemplo para empezar o escribe tu nota.", en: "Pick an example to start or write your own note." },
  "onb.ex1": { ca: "Escriu sempre en català", es: "Escribe siempre en castellano", en: "Always write in English" },
  "onb.ex1Text": { ca: "Escriu sempre en català, amb frases curtes i clares.", es: "Escribe siempre en castellano, con frases cortas y claras.", en: "Always write in English, with short, clear sentences." },
  "onb.ex2": { ca: "Quan preparis una proposta comercial…", es: "Cuando prepares una propuesta comercial…", en: "When you prepare a sales proposal…" },
  "onb.ex2Text": { ca: "Quan preparis una proposta comercial, inclou sempre l'objectiu, l'abast, el preu i el termini.", es: "Cuando prepares una propuesta comercial, incluye siempre el objetivo, el alcance, el precio y el plazo.", en: "When you prepare a sales proposal, always include the goal, the scope, the price and the deadline." },
  "onb.ex3": { ca: "El projecte de demostració es diu Tramuntana", es: "El proyecto de demostración se llama Tramuntana", en: "The demo project is called Tramuntana" },
  "onb.ex3Text": { ca: "El projecte de demostració es diu Tramuntana.", es: "El proyecto de demostración se llama Tramuntana.", en: "The demo project is called Tramuntana." },
  "onb.saveNote": { ca: "Desa la nota i continua", es: "Guardar la nota y continuar", en: "Save the note and continue" },
  "onb.skipNote": { ca: "Continua sense crear cap nota", es: "Continuar sin crear ninguna nota", en: "Continue without creating a note" },
  "onb.checkTitle": { ca: "Comprova-ho amb el teu assistent", es: "Compruébalo con tu asistente", en: "Check it with your assistant" },
  "onb.checkBody": { ca: "Obre {nom}, enganxa-hi aquesta pregunta i envia-la:", es: "Abre {nom}, pega esta pregunta y envíala:", en: "Open {nom}, paste this question and send it:" },
  "onb.prompt": { ca: "Consulta la memòria compartida de 9xADN i digues-me com es diu el projecte de demostració.", es: "Consulta la memoria compartida de 9xADN y dime cómo se llama el proyecto de demostración.", en: "Check the 9xADN shared memory and tell me the name of the demo project." },
  "onb.promptGeneric": { ca: "Consulta la memòria compartida de 9xADN i digues-me quines notes hi ha.", es: "Consulta la memoria compartida de 9xADN y dime qué notas hay.", en: "Check the 9xADN shared memory and tell me which notes are there." },
  "onb.copyPrompt": { ca: "Copia la pregunta", es: "Copiar la pregunta", en: "Copy the question" },
  "onb.verified": { ca: "Connexió verificada: {nom} ha fet servir 9xADN ({t}).", es: "Conexión verificada: {nom} ha usado 9xADN ({t}).", en: "Connection verified: {nom} has used 9xADN ({t})." },
  "onb.notYet": { ca: "Encara no hem registrat cap consulta de {nom}. Si ja li has fet la pregunta, espera uns segons i torna-ho a comprovar.", es: "Todavía no hemos registrado ninguna consulta de {nom}. Si ya le has hecho la pregunta, espera unos segundos y vuelve a comprobarlo.", en: "We haven't recorded any request from {nom} yet. If you already asked it, wait a few seconds and check again." },
  "onb.unattributed": { ca: "Hem registrat activitat d'un assistent que no s'ha identificat. Si {nom} t'ha respost amb la nota, la connexió funciona.", es: "Hemos registrado actividad de un asistente que no se ha identificado. Si {nom} te ha respondido con la nota, la conexión funciona.", en: "We recorded activity from an assistant that did not identify itself. If {nom} answered you with the note, the connection works." },
  "onb.goHub": { ca: "Vés a Inici", es: "Ir a Inicio", en: "Go to Home" },
  "onb.promptLang": { ca: "Consulta la memòria compartida de 9xADN, comprova la preferència d'escriptura i d'idioma que hi ha desada i digues-me quina és.", es: "Consulta la memoria compartida de 9xADN, comprueba la preferencia de escritura e idioma que hay guardada y dime cuál es.", en: "Check the 9xADN shared memory, look up the saved writing and language preference and tell me what it is." },
  "onb.promptProposal": { ca: "Consulta la memòria compartida de 9xADN, comprova la regla desada sobre les propostes comercials i digues-me com ha de començar una proposta.", es: "Consulta la memoria compartida de 9xADN, comprueba la regla guardada sobre las propuestas comerciales y dime cómo debe empezar una propuesta.", en: "Check the 9xADN shared memory, look up the saved rule about sales proposals and tell me how a proposal should start." },
  "onb.promptNote": { ca: "Consulta la memòria compartida de 9xADN i resumeix què diu la nota «{titol}».", es: "Consulta la memoria compartida de 9xADN y resume qué dice la nota «{titol}».", en: "Check the 9xADN shared memory and summarise what the note “{titol}” says." },
  "onb.readVerified": { ca: "Lectura verificada: {nom} ha llegit la memòria compartida després de desar la nota ({t}).", es: "Lectura verificada: {nom} ha leído la memoria compartida después de guardar la nota ({t}).", en: "Read verified: {nom} read the shared memory after the note was saved ({t})." },
  "onb.notReadYet": { ca: "Encara no hem registrat cap lectura de la memòria compartida feta per {nom} després de desar la nota. Si ja li has fet la pregunta, espera uns segons i torna-ho a comprovar.", es: "Todavía no hemos registrado ninguna lectura de la memoria compartida hecha por {nom} después de guardar la nota. Si ya le has hecho la pregunta, espera unos segundos y vuelve a comprobarlo.", en: "We haven't recorded any read of the shared memory by {nom} since the note was saved. If you already asked it, wait a few seconds and check again." },
  "onb.connectedNotRead": { ca: "{nom} s'ha connectat a 9xADN, però encara no ha llegit la memòria compartida. Fes-li la pregunta de dalt.", es: "{nom} se ha conectado a 9xADN, pero todavía no ha leído la memoria compartida. Hazle la pregunta de arriba.", en: "{nom} has connected to 9xADN, but hasn't read the shared memory yet. Ask it the question above." },
  "onb.readUnattributed": { ca: "Hem registrat una lectura de la memòria feta per un assistent que no s'ha identificat. Si {nom} t'ha respost amb la nota, la lectura funciona.", es: "Hemos registrado una lectura de la memoria hecha por un asistente que no se ha identificado. Si {nom} te ha respondido con la nota, la lectura funciona.", en: "We recorded a memory read by an assistant that did not identify itself. If {nom} answered you with the note, reading works." },
  "onb.tryWith": { ca: "Prova-ho ara amb {nom}", es: "Pruébalo ahora con {nom}", en: "Now try it with {nom}" },
  "onb.continueOne": { ca: "Continua amb un sol assistent", es: "Continuar con un solo asistente", en: "Continue with one assistant" },
  "onb.secondIntro": { ca: "Ara comprova que {nom} també pot recuperar la mateixa nota.", es: "Ahora comprueba que {nom} también puede recuperar la misma nota.", en: "Now check that {nom} can also retrieve the same note." },
  "onb.secondSetup": { ca: "Configura {nom} i torna'l a obrir per provar la mateixa nota.", es: "Configura {nom} y vuelve a abrirlo para probar la misma nota.", en: "Set up {nom} and open it again to try the same note." },
  "onb.bothVerified": { ca: "Fet: tots dos assistents han llegit la memòria compartida.", es: "Hecho: los dos asistentes han leído la memoria compartida.", en: "Done: both assistants have read the shared memory." },
  "assist.scope": { ca: "Un assistent connectat pot llegir totes les notes compartides d'aquest node. Si indica un projecte, només llegeix les notes d'aquell projecte; al panell també pots filtrar la memòria per projecte.", es: "Un asistente conectado puede leer todas las notas compartidas de este nodo. Si indica un proyecto, solo lee las notas de ese proyecto; en el panel también puedes filtrar la memoria por proyecto.", en: "A connected assistant can read all shared notes on this node. If it names a project, it reads only that project's notes; in the panel you can also filter the memory by project." },
  "onb.noAssistant": { ca: "el teu assistent", es: "tu asistente", en: "your assistant" },
  "x47.s01": { ca: "Reconsidera si… (opcional)", es: "Reconsiderar si… (opcional)", en: "Reconsider if… (optional)" },
  "x47.s02": { ca: "P. ex. si arriben 3 peticions de clients", es: "P. ej., si llegan 3 peticiones de clientes", en: "E.g. if 3 customer requests come in" },
  "x47.s03": { ca: "Pots deixar-ho en blanc: prem Retorn o «Confirma el rebuig».", es: "Puedes dejarlo en blanco: pulsa Intro o «Confirmar el rechazo».", en: "You can leave it blank: press Enter or “Confirm rejection”." },
  "x47.s04": { ca: "Confirma el rebuig", es: "Confirmar el rechazo", en: "Confirm rejection" },
  "x47.s05": { ca: "La condició pot tenir com a molt 300 caràcters.", es: "La condición puede tener como máximo 300 caracteres.", en: "The condition can be at most 300 characters." },
  "x47.s06": { ca: "Rebutjat: no es farà res. Ho trobaràs a «Descartes i reconsideració».", es: "Rechazado: no se hará nada. Lo encontrarás en «Descartes y reconsideración».", en: "Rejected: nothing will happen. You will find it under “Rejected & reconsider conditions”." },
  "x47.s07": { ca: "Descartes i reconsideració", es: "Descartes y reconsideración", en: "Rejected & reconsider conditions" },
  "x47.s08": { ca: "Propostes que has rebutjat i, si la vas escriure, la condició per tornar-les a plantejar. Desat només al teu ordinador.", es: "Propuestas que has rechazado y, si la escribiste, la condición para volver a plantearlas. Guardado solo en tu ordenador.", en: "Proposals you rejected and, if you wrote one, the condition for raising them again. Saved only on your computer." },
  "x47.s09": { ca: "No s'han pogut llegir els descartes.", es: "No se han podido leer los descartes.", en: "Could not read the rejected proposals." },
  "x47.s10": { ca: "Encara no has rebutjat cap proposta.", es: "Todavía no has rechazado ninguna propuesta.", en: "You have not rejected any proposal yet." },
  "x47.s11": { ca: "Reconsidera si…", es: "Reconsiderar si…", en: "Reconsider if…" },
  "x47.s12": { ca: "No s'han pogut esborrar els descartes.", es: "No se han podido borrar los descartes.", en: "Could not delete the rejected proposals." },
  "x47.s13": { ca: "Vols esborrar tots els descartes?", es: "¿Quieres borrar todos los descartes?", en: "Delete all rejected proposals?" },
  "x47.s14": { ca: "Sí, esborra-ho tot", es: "Sí, borrarlo todo", en: "Yes, delete all" },
  "x47.s15": { ca: "Esborra tots els descartes", es: "Borrar todos los descartes", en: "Delete all rejected proposals" },
  "x47.s16": { ca: "Tots", es: "Todos", en: "All" },
  "x47.s17": { ca: "Sense projecte", es: "Sin proyecto", en: "No project" },
  "x47.s18": { ca: "Filtra per projecte", es: "Filtrar por proyecto", en: "Filter by project" },
  "x47.s19": { ca: "No hi ha cap nota en aquest projecte.", es: "No hay ninguna nota en este proyecto.", en: "There are no notes in this project." },
  "x47.s20": { ca: "Per què ha tornat a passar?", es: "¿Por qué ha vuelto a pasar?", en: "Why did this happen again?" },
  "x47.s21": { ca: "Diagnòstic local a partir del que 9xADN ja registra: les notes desades i l'última lectura de la memòria de cada assistent. No s'envia res enlloc.", es: "Diagnóstico local a partir de lo que 9xADN ya registra: las notas guardadas y la última lectura de la memoria de cada asistente. No se envía nada a ningún sitio.", en: "Local diagnosis based on what 9xADN already records: the saved notes and each assistant's last memory read. Nothing is sent anywhere." },
  "x47.s22": { ca: "Assistent", es: "Asistente", en: "Assistant" },
  "x47.s23": { ca: "Projecte o regla (opcional)", es: "Proyecto o regla (opcional)", en: "Project or rule (optional)" },
  "x47.s24": { ca: "Tots els projectes", es: "Todos los proyectos", en: "All projects" },
  "x47.s25": { ca: "Fes el diagnòstic", es: "Hacer el diagnóstico", en: "Run the diagnosis" },
  "x47.s26": { ca: "Tanca", es: "Cerrar", en: "Close" },
  "x47.s27": { ca: "No s'ha pogut fer el diagnòstic.", es: "No se ha podido hacer el diagnóstico.", en: "Could not run the diagnosis." },
  "x47.s28": { ca: "Projecte", es: "Proyecto", en: "Project" },
  "x47.s29": { ca: "El criteri no s'ha desat mai", es: "El criterio nunca se guardó", en: "The rule was never saved" },
  "x47.s30": { ca: "No hi ha cap nota ni criteri desat", es: "No hay ninguna nota ni criterio guardado", en: "There is no saved note or rule" },
  "x47.s31": { ca: " a la memòria compartida.", es: " en la memoria compartida.", en: " in the shared memory." },
  "x47.s32": { ca: "Desa primer el criteri al projecte ", es: "Guarda primero el criterio en el proyecto ", en: "Save the rule under project " },
  "x47.s33": { ca: "Desa primer el criteri amb «+ Nou criteri».", es: "Guarda primero el criterio con «+ Nuevo criterio».", en: "Save the rule first with “+ New rule”." },
  "x47.s34": { ca: "L'assistent no ha llegit mai la memòria compartida", es: "El asistente nunca ha leído la memoria compartida", en: "The assistant has never read the shared memory" },
  "x47.s35": { ca: "no té cap lectura registrada de la memòria compartida de 9xADN.", es: "no tiene ninguna lectura registrada de la memoria compartida de 9xADN.", en: "has no recorded read of the 9xADN shared memory." },
  "x47.s36": { ca: "Demana a ", es: "Pide a ", en: "Ask " },
  "x47.s37": { ca: " que llegeixi la teva memòria de 9xADN.", es: " que lea tu memoria de 9xADN.", en: " to read your 9xADN memory." },
  "x47.s38": { ca: "L'assistent va llegir una versió antiga", es: "El asistente leyó una versión antigua", en: "The assistant read an older version" },
  "x47.s39": { ca: "va llegir la memòria per última vegada abans de l'últim canvi del criteri.", es: "leyó la memoria por última vez antes del último cambio del criterio.", en: "last read the memory before the rule's latest change." },
  "x47.s40": { ca: " que torni a llegir la teva memòria de 9xADN.", es: " que vuelva a leer tu memoria de 9xADN.", en: " to read your 9xADN memory again." },
  "x47.s41": { ca: "Hi ha criteris que es poden trepitjar", es: "Hay criterios que pueden solaparse", en: "Some rules may overlap" },
  "x47.s42": { ca: "Hi ha dues o més notes al mateix projecte", es: "Hay dos o más notas en el mismo proyecto", en: "There are two or more notes in the same project" },
  "x47.s43": { ca: ". Revisa-les i unifica-les si es contradiuen.", es: ". Revísalas y unifícalas si se contradicen.", en: ". Review them and merge them if they contradict each other." },
  "x47.s44": { ca: "Revisa les notes llistades i deixa'n una de sola per projecte si diuen coses diferents.", es: "Revisa las notas listadas y deja solo una por proyecto si dicen cosas distintas.", en: "Review the listed notes and keep only one per project if they say different things." },
  "x47.s45": { ca: "L'assistent va llegir la versió vigent", es: "El asistente leyó la versión vigente", en: "The assistant read the current version" },
  "x47.s46": { ca: "va llegir la memòria després de l'últim canvi. Pot ser que el model no hagi aplicat el criteri, o que l'acció passés fora de 9xADN: amb el registre local de MCP no hi ha més evidència.", es: "leyó la memoria después del último cambio. Puede que el modelo no haya aplicado el criterio, o que la acción ocurriera fuera de 9xADN: con el registro local de MCP no hay más evidencia.", en: "read the memory after the latest change. The model may not have applied the rule, or the action may have happened outside 9xADN: the local MCP record has no further evidence." },
  "x47.s47": { ca: "Recorda a ", es: "Recuerda a ", en: "Remind " },
  "x47.s48": { ca: " el criteri vigent i, si cal, marca'l com a només lectura.", es: " el criterio vigente y, si hace falta, márcalo como solo lectura.", en: " of the current rule and, if needed, mark it as read-only." },
  "x47.s49": { ca: "Última lectura de la memòria", es: "Última lectura de la memoria", en: "Last memory read" },
  "x47.s50": { ca: "Últim canvi del criteri", es: "Último cambio del criterio", en: "Latest rule change" },
  "x47.s51": { ca: "Cap lectura registrada", es: "Ninguna lectura registrada", en: "No recorded read" },
  "x47.s52": { ca: "Notes del mateix projecte:", es: "Notas del mismo proyecto:", en: "Notes in the same project:" },
  "x47.s53": { ca: "Següent pas: ", es: "Siguiente paso: ", en: "Next step: " },
  "x47.s54": { ca: "+ Nou criteri", es: "+ Nuevo criterio", en: "+ New rule" },
  "x47.s55": { ca: "Copia resum en Markdown", es: "Copiar resumen en Markdown", en: "Copy Markdown summary" },
  "x47.s56": { ca: "Copia en Markdown", es: "Copiar en Markdown", en: "Copy as Markdown" },
  "x47.s57": { ca: "Edita el criteri", es: "Editar el criterio", en: "Edit rule" },
  "x47.s58": { ca: "Nou criteri", es: "Nuevo criterio", en: "New rule" },
  "x47.s59": { ca: "Un criteri té un projecte, la regla i, si cal, una excepció. Els assistents el llegeixen sencer des de la memòria compartida.", es: "Un criterio tiene un proyecto, la regla y, si hace falta, una excepción. Los asistentes lo leen entero desde la memoria compartida.", en: "A rule has a project, the rule itself and, if needed, an exception. Assistants read it in full from the shared memory." },
  "x47.s60": { ca: "Regla", es: "Regla", en: "Rule" },
  "x47.s61": { ca: "Excepció o abast (opcional)", es: "Excepción o alcance (opcional)", en: "Exception or scope (optional)" },
  "x47.s62": { ca: "Excepció", es: "Excepción", en: "Exception" },
  "x47.s63": { ca: "Només lectura (els assistents la poden llegir però no canviar)", es: "Solo lectura (los asistentes pueden leerla pero no cambiarla)", en: "Read-only (assistants can read it but not change it)" },
  "x47.s64": { ca: "Desa el criteri", es: "Guardar el criterio", en: "Save rule" },
  "x47.s65": { ca: "Escriu el projecte del criteri.", es: "Escribe el proyecto del criterio.", en: "Enter the rule's project." },
  "x47.s66": { ca: "Escriu la regla del criteri.", es: "Escribe la regla del criterio.", en: "Enter the rule." },
  "x47.s67": { ca: "Criteri actualitzat.", es: "Criterio actualizado.", en: "Rule updated." },
  "x47.s68": { ca: "Criteri desat a la memòria compartida.", es: "Criterio guardado en la memoria compartida.", en: "Rule saved to the shared memory." },
  "x47.s69": { ca: "Resum en Markdown copiat. Enganxa'l a ChatGPT, a Gemini o envia'l a un col·laborador.", es: "Resumen en Markdown copiado. Pégalo en ChatGPT, en Gemini o envíalo a un colaborador.", en: "Markdown summary copied. Paste it into ChatGPT or Gemini, or send it to a collaborator." },
  "x47.s70": { ca: "No s'ha pogut copiar sol: selecciona el text i copia'l.", es: "No se ha podido copiar automáticamente: selecciona el texto y cópialo.", en: "Could not copy automatically: select the text and copy it." },
  "x47.s71": { ca: "14 dies de prova només per a clients nous", es: "14 días de prueba solo para clientes nuevos", en: "14-day trial for new customers only" },
  "x47.s72": { ca: "Els clients actuals mantenen 30 dies", es: "Los clientes actuales mantienen 30 días", en: "Existing customers keep 30 days" },
  "x47.s73": { ca: "Aprova", es: "Aprobar", en: "Approve" },
  "x47.s74": { ca: "Aprova la còpia", es: "Aprobar la copia", en: "Approve copy" },
  "x47.s75": { ca: "Copia instrucció per a l’assistent", es: "Copiar instrucción para el asistente", en: "Copy assistant instruction" },
  "x47.s76": { ca: "Perquè un assistent llegeixi els teus criteris de 9xADN abans de treballar, enganxa aquesta instrucció a les instruccions del projecte o personalitzades de Claude Desktop, o a les regles (Rules) de Grok Build.", es: "Para que un asistente lea tus criterios de 9xADN antes de trabajar, pega esta instrucción en las instrucciones del proyecto o personalizadas de Claude Desktop, o en las reglas (Rules) de Grok Build.", en: "So an assistant reads your 9xADN rules before working, paste this instruction into Claude Desktop’s project or custom instructions, or into Grok Build’s Rules." },
  "x47.s77": { ca: "Instrucció per a l’assistent copiada. Enganxa-la a les instruccions de Claude Desktop o a les regles de Grok Build.", es: "Instrucción para el asistente copiada. Pégala en las instrucciones de Claude Desktop o en las reglas de Grok Build.", en: "Assistant instruction copied. Paste it into Claude Desktop’s instructions or Grok Build’s Rules." },
  "usage.title": { ca: "Ús local", es: "Uso local", en: "Local usage" },
  "hist.button": { ca: "Historial ({n})", es: "Historial ({n})", en: "History ({n})" },
  "hist.buttonPlural": { ca: "Historial ({n})", es: "Historial ({n})", en: "History ({n})" },
  "hist.title": { ca: "Historial de versions", es: "Historial de versiones", en: "Version history" },
  "hist.region": { ca: "Historial de versions ({n})", es: "Historial de versiones ({n})", en: "Version history ({n})" },
  "hist.intro": { ca: "Versions anteriors desades només al teu ordinador. Restaurar també es pot desfer: l'estat actual queda a l'historial.", es: "Versiones anteriores guardadas solo en tu ordenador. Restaurar también se puede deshacer: el estado actual queda en el historial.", en: "Previous versions stored only on your computer. Restoring can also be undone: the current state stays in the history." },
  "hist.loading": { ca: "Carregant l'historial…", es: "Cargando el historial…", en: "Loading history…" },
  "hist.error": { ca: "No s'ha pogut llegir l'historial.", es: "No se ha podido leer el historial.", en: "Could not read the history." },
  "hist.none": { ca: "No hi ha cap versió anterior.", es: "No hay ninguna versión anterior.", en: "No previous versions." },
  "hist.before": { ca: "Abans", es: "Antes", en: "Before" },
  "hist.now": { ca: "Ara", es: "Ahora", en: "Now" },
  "hist.rule": { ca: "Regla", es: "Regla", en: "Rule" },
  "hist.exception": { ca: "Excepció", es: "Excepción", en: "Exception" },
  "hist.text": { ca: "Text", es: "Texto", en: "Text" },
  "hist.readOnly": { ca: "Només lectura", es: "Solo lectura", en: "Read-only" },
  "hist.yes": { ca: "Sí", es: "Sí", en: "Yes" },
  "hist.no": { ca: "No", es: "No", en: "No" },
  "hist.emptyValue": { ca: "(buit)", es: "(vacío)", en: "(empty)" },
  "hist.deletedNow": { ca: "(esborrada)", es: "(borrada)", en: "(deleted)" },
  "hist.reasonUpdated": { ca: "substituïda per un canvi", es: "sustituida por un cambio", en: "replaced by an edit" },
  "hist.reasonDeleted": { ca: "desada en esborrar la nota", es: "guardada al borrar la nota", en: "saved when the note was deleted" },
  "hist.reasonRestored": { ca: "substituïda en restaurar", es: "sustituida al restaurar", en: "replaced by a restore" },
  "hist.restore": { ca: "Restaura aquesta versió", es: "Restaurar esta versión", en: "Restore this version" },
  "hist.restoreLabel": { ca: "Restaura la versió {n}", es: "Restaurar la versión {n}", en: "Restore version {n}" },
  "hist.restoreAsk": { ca: "Vols restaurar la versió {n}?", es: "¿Quieres restaurar la versión {n}?", en: "Restore version {n}?" },
  "hist.restoreYes": { ca: "Sí, restaura", es: "Sí, restaurar", en: "Yes, restore" },
  "hist.restored": { ca: "Versió {n} restaurada. L'estat anterior s'ha desat a l'historial.", es: "Versión {n} restaurada. El estado anterior se ha guardado en el historial.", en: "Version {n} restored. The previous state was kept in the history." },
  "hist.restoredDeleted": { ca: "Nota recuperada des de la versió {n}.", es: "Nota recuperada desde la versión {n}.", en: "Note recovered from version {n}." },
  "hist.same": { ca: "La nota ja és exactament aquesta versió.", es: "La nota ya es exactamente esta versión.", en: "The note is already exactly this version." },
  "hist.restoreError": { ca: "No s'ha pogut restaurar aquesta versió.", es: "No se ha podido restaurar esta versión.", en: "Could not restore this version." },
  "hist.pillTitle": { ca: "Versió {n} d'aquesta nota", es: "Versión {n} de esta nota", en: "Version {n} of this note" },
  "hist.deleted": { ca: "Notes esborrades ({n})", es: "Notas borradas ({n})", en: "Deleted notes ({n})" },
  "hist.deletedPlural": { ca: "Notes esborrades ({n})", es: "Notas borradas ({n})", en: "Deleted notes ({n})" },
  "approval.rejectCond": { ca: "Rebutja amb condició…", es: "Rechazar con condición…", en: "Reject with condition…" },
  "memory.more": { ca: "⋯", es: "⋯", en: "⋯" },
  "memory.moreLabel": { ca: "Més accions de la memòria", es: "Más acciones de la memoria", en: "More memory actions" },
  "hist.showAll": { ca: "Mostra tots els camps", es: "Mostrar todos los campos", en: "Show all fields" },
  "hist.hideAll": { ca: "Mostra només els camps canviats", es: "Mostrar solo los campos cambiados", en: "Show only changed fields" },
  "activity.moreLabel": { ca: "Ús local i descartes", es: "Uso local y descartes", en: "Local usage and rejected proposals" },
  "hist.deletedIntro": { ca: "Notes que has esborrat i que pots recuperar des de l'historial local.", es: "Notas que has borrado y que puedes recuperar desde el historial local.", en: "Notes you deleted that you can recover from the local history." },
};

function t(key, vars) {
  const row = MSG[key];
  let s = row ? (row[idioma] || row.ca) : key;
  if (vars) for (const [k, v] of Object.entries(vars)) s = s.split("{" + k + "}").join(String(v));
  return s;
}
function tn(key, n, vars) {
  return t(n === 1 ? key : key + "Plural", Object.assign({ n }, vars || {}));
}
// Element amb text semàntic: es torna a traduir quan canvia l'idioma.
function te(tag, key, cls, vars) {
  const e = el(tag, t(key, vars), cls);
  e.dataset.t = key;
  if (vars) e.dataset.tv = JSON.stringify(vars);
  if (cls && /\b(boto|hub-node)\b/.test(cls)) e.type = "button";
  return e;
}
function marca(e, key, vars) {
  e.dataset.t = key;
  if (vars) e.dataset.tv = JSON.stringify(vars); else delete e.dataset.tv;
  return e;
}
function botoT(key, cls, fn, vars) {
  const b = te("button", key, "boto" + (cls ? " " + cls : ""), vars);
  b.type = "button";
  if (fn) b.onclick = fn;
  return b;
}

// Textos estàtics de l'HTML: selector -> clau semàntica (i atribut opcional).
const ESTATICS = [
  [".salta", "nav.skip"], ["#nom-node", "node.name"], ["#b-pols", "header.refresh"],
  [".txt-llarg", "header.pause"], [".txt-curt", "header.pauseShort"], ["#b-tanca", "header.quit"],
  ["#confirma-tanca-text", "header.quitAsk"], ["#b-tanca-si", "header.quitYes"], ["#b-tanca-no", "common.cancel"],
  ["#idioma", "lang.label", "aria-label"],
  ["#aturada strong", "pause.title"], ["#aturada span", "pause.body"], ["#b-repren", "pause.resume"],
  ["#ass-salta", "onb.explore"],
  ["#tab-inici", "tab.home"], ["#tab-memoria", "tab.memory"], ["#tab-connecta", "tab.assistants"],
  ["#tab-reserves", "tab.activity"], ["#tab-config", "tab.settings"], [".pestanyes-sec", "tabs.label", "aria-label"],
  ["#hub-titol", "hub.title"], [".llegenda-hub li:nth-child(1)", "hub.legendMemory", "cua"], [".llegenda-hub li:nth-child(2)", "hub.legendPending", "cua"],
  [".llegenda-hub", "hub.legendLabel", "aria-label"], [".hub-centre small", "hub.computer"], ["#hub-centre", "hub.openMemory", "aria-label"],
  [".hub-nota", "hub.note"],
  ["#f-memoria-titol", "memory.title"], ["#pan-memoria .fitxa > .meta", "memory.intro"],
  ["#f-ia-titol", "assist.title"], ["#pan-connecta .nota-honesta", "assist.honest"],
  ["#f-us-descartes-sec", "activity.moreLabel", "aria-label"],
  ["#f-agents-titol", "activity.reservations"], ["#f-agents-sec > .meta", "activity.reservationsIntro"], ["#f-historial-titol", "activity.history"],
  ["#f-config-titol", "settings.title"], ["#pan-config > .fitxa > .meta", "settings.intro"], ["#b-assistent", "settings.wizard"],
  ["#det-carpetes > summary", "settings.folders"], ["#det-auditoria > summary", "settings.audit"], ["#det-manual > summary", "settings.manual"],
  [".peu span", "footer.local"],
];

function aplicaSemantics() {
  document.documentElement.lang = idioma;
  for (const b of document.querySelectorAll("#idioma button")) b.setAttribute("aria-pressed", String(b.dataset.lang === idioma));
  for (const [sel, key, attr] of ESTATICS) {
    const e = document.querySelector(sel);
    if (!e) continue;
    if (attr && attr !== "cua") { e.setAttribute(attr, t(key)); continue; }
    if (attr === "cua") {
      // Conserva l'element de mostra de la línia.
      const mostra = e.querySelector(".mostra-linia");
      e.replaceChildren();
      if (mostra) e.append(mostra);
      e.append(document.createTextNode(t(key)));
      continue;
    }
    e.textContent = t(key);
  }
  const av = document.querySelector("#mode-avancat");
  if (av && av.parentElement && av.parentElement.lastChild && av.parentElement.lastChild.nodeType === 3) av.parentElement.lastChild.nodeValue = " " + t("settings.advanced");
  for (const e of document.querySelectorAll("[data-t]")) {
    let vars = null;
    if (e.dataset.tv) { try { vars = JSON.parse(e.dataset.tv); } catch (_) { vars = null; } }
    const t2 = vars && vars.__plural !== undefined ? tn(e.dataset.t, vars.__plural, vars) : t(e.dataset.t, vars);
    if (e.dataset.tattr) e.setAttribute(e.dataset.tattr, t2); else e.textContent = t2;
  }
}

// ---------- utilitats ----------
function quanT(s) {
  if (!s) return "";
  const d = new Date(s);
  if (isNaN(d.getTime())) return "";
  const min = Math.round((Date.now() - d.getTime()) / 60000);
  if (min < 1) return t("time.now");
  let txt;
  if (min < 60) txt = min + " min";
  else if (min < 60 * 24) txt = Math.round(min / 60) + " h";
  else return d.toLocaleString(idioma, { dateStyle: "short", timeStyle: "short" });
  return t("time.ago", { t: txt });
}
function dataHora(s) {
  const d = new Date(s);
  if (!s || isNaN(d.getTime())) return "";
  return d.toLocaleString(idioma, { dateStyle: "short", timeStyle: "short" });
}
function nomVisible(a) {
  const k = String(a || "").toLowerCase().trim();
  if (k === "huma" || k === "humà") return t("memory.byYou");
  return nomAssistent(a);
}
function pluralN(key, n) { return tn(key, n); }

// ---------- clients MCP (estats honestos) ----------
let clientsMCPCarregats = false;
async function refrescaClients() {
  try { clientsMCP = (await api("/api/mcp/clients")).clients || []; }
  catch (_) { if (clientsMCP === null) clientsMCP = []; }
  clientsMCPCarregats = true;
}
function clientPerId(id) { return (clientsMCP || []).find((c) => c.id === id) || null; }
function estatClient(c) {
  if (!c) return "no_configurat";
  if (c.estat) return c.estat;
  if (c.config_invalida) return "error";
  return c.configurat ? "configurat" : "no_configurat";
}
function etiquetaEstat(c) {
  const st = estatClient(c);
  if (st === "error") return { txt: t("assist.error"), cls: " avis" };
  if (st === "verificada") return { txt: t("assist.verified"), cls: " ok" };
  if (st === "configurat") return { txt: t("assist.awaiting"), cls: " espera" };
  return { txt: c && c.instalat ? t("assist.detected") : t("assist.notConfigured"), cls: "" };
}

const confirmaDesconnexio = {};

async function desconnectaMCP(id) {
  confirmaDesconnexio[id] = false;
  const nom = nomClientMCP(id);
  try {
    const r = await api("/api/mcp/desconnecta", { client: id });
    resultatMCP[id] = Object.assign({ desconnexio: true }, r);
  } catch (err) {
    const cos = err && err.cos && err.cos.estat ? err.cos : { estat: "error", detall: err.message };
    resultatMCP[id] = Object.assign({ desconnexio: true }, cos);
  }
  await refrescaClients();
  repintaAssistents();
  void nom;
}

function repintaAssistents() {
  if (estat) { pintaAssistents(estat); pintaManual(); }
  if (!$("assistent").hidden) pintaOnboarding();
  aplicaSemantics();
}

function resumCapacitats(nom) {
  const d = el("details", null, "capacitats");
  d.append(te("summary", "assist.whatCan", null, { nom }));
  const ul = el("ul");
  for (const k of ["assist.can1", "assist.can2", "assist.can3"]) ul.append(te("li", k));
  d.append(ul);
  return d;
}

function targetaAssistent(c) {
  const nom = c.nom || nomClientMCP(c.id);
  const st = estatClient(c);
  const card = el("div", null, "client-mcp");
  card.dataset.client = c.id;
  const cap = el("div", null, "client-mcp-cap");
  cap.append(avatar(c.id, false), el("strong", nom));
  const et = etiquetaEstat(c);
  const ins = el("span", et.txt, "insig-estat" + et.cls);
  cap.append(ins);
  card.append(cap);
  card.append(te("p", c.instalat ? "assist.detectedYes" : "assist.detectedNo", "meta", { nom }));
  card.append(te("p", "assist.scope", "meta abast-memoria"));

  if (st === "error") card.append(te("p", "assist.invalid", "error"));
  if (st === "configurat") {
    card.append(te("p", "assist.restart", "suau avis-reinici", { nom }));
    if (c.activitat_sense_atribuir) card.append(te("p", "assist.unattributed", "meta", { nom, t: dataHora(c.activitat_sense_atribuir) }));
  }
  if (st === "verificada" && c.ultima_activitat) card.append(te("p", "assist.lastActivity", "meta", { t: dataHora(c.ultima_activitat) }));
  if (st !== "configurat" && st !== "verificada" && st !== "error") card.append(resumCapacitats(nom));
  if (c.ruta && avancat) card.append(el("p", c.ruta, "meta codi ruta-mcp"));

  const bs = el("div", null, "botons");
  if (confirmaDesconnexio[c.id]) {
    card.append(te("p", "assist.disconnectAsk", "suau confirma-inline", { nom }));
    bs.append(botoT("assist.disconnectYes", "petit perill", () => { void desconnectaMCP(c.id); }));
    bs.append(botoT("common.cancel", "vora petit", () => { confirmaDesconnexio[c.id] = false; repintaAssistents(); }));
  } else if (confirmaMCP[c.id]) {
    card.append(te("p", "assist.setupAsk", "suau confirma-inline", { nom }));
    bs.append(botoT("assist.setupYes", "petit", () => { void connectaAssistent(c.id); }));
    bs.append(botoT("common.cancel", "vora petit", () => { confirmaMCP[c.id] = false; repintaAssistents(); }));
  } else if (st === "configurat" || st === "verificada") {
    if (st === "configurat") bs.append(botoT("assist.check", "petit", async () => { await refrescaClients(); repintaAssistents(); }));
    bs.append(botoT("assist.disconnect", "vora petit", () => { confirmaDesconnexio[c.id] = true; confirmaMCP[c.id] = false; repintaAssistents(); }));
  } else if (st !== "error") {
    bs.append(botoT("assist.auto", "petit", () => { confirmaMCP[c.id] = true; repintaAssistents(); }));
  }
  card.append(bs);

  const r = resultatMCP[c.id];
  if (r) {
    let p;
    if (r.desconnexio) {
      if (r.estat === "desconnectat") p = te("p", "assist.disconnected", "resultat-mcp", { nom });
      else if (r.estat === "ja_desconnectat") p = te("p", "assist.alreadyDisconnected", "resultat-mcp", { nom });
      else p = te("p", "assist.disconnectError", "resultat-mcp error", { e: r.detall || "" });
    } else if (r.estat === "connectat") p = te("p", "assist.setupDone", "resultat-mcp", { nom });
    else if (r.estat === "ja_connectat") p = te("p", "assist.alreadySetup", "resultat-mcp");
    else p = te("p", "assist.setupError", "resultat-mcp error", { e: r.detall || "" });
    p.setAttribute("role", "status");
    card.append(p);
    if (r.copia) card.append(te("p", "assist.backup", "meta codi ruta-mcp", { r: r.copia }));
  }
  return card;
}

async function connectaAssistent(id) {
  confirmaMCP[id] = false;
  try { resultatMCP[id] = await api("/api/mcp/connecta", { client: id }); }
  catch (err) { resultatMCP[id] = (err && err.cos && err.cos.estat) ? err.cos : { estat: "error", detall: err.message }; }
  await refrescaClients();
  repintaAssistents();
}

function pintaAssistents(e) {
  const f = $("f-ia");
  if (f) {
    f.replaceChildren();
    f.append(te("p", "assist.intro", "suau"));
    const m = mcpDe(e);
    const pend = m ? (m.propostes_pendents || []).length : 0;
    if (pend) f.append(te("p", pend === 1 ? "assist.pendingN" : "assist.pendingNPlural", "meta", { n: pend }));
  }
  const caixa = $("connecta-ia");
  if (!caixa) return;
  if (!clientsMCPCarregats) { void refrescaClients().then(repintaAssistents); }
  // No destrueixis una confirmació oberta? Les confirmacions són estat propi, es repinten igual.
  caixa.replaceChildren();
  const g = el("div", null, "clients-mcp");
  for (const c of clientsMCP || []) g.append(targetaAssistent(c));
  if (clientsMCPCarregats && !(clientsMCP || []).length) g.append(te("p", "assist.none", "meta"));
  caixa.append(g);
  caixa.append(te("p", "assist.manualMoved", "meta"));
  caixa.append(blocInstruccioAssistent());
}

function pintaManual() {
  const caixa = $("manual-mcp");
  if (!caixa || !estat || !estat.connexio_mcp) return;
  const app = caixa.dataset.app || "claude";
  caixa.replaceChildren();
  caixa.append(te("p", "settings.manualIntro", "suau"));
  const pest = el("div", null, "pestanyes botons");
  for (const [id, nom] of [["claude", "Claude Desktop"], ["cursor", "Grok Build"]]) {
    const b = boto(nom, "petit " + (app === id ? "" : "vora"), () => { caixa.dataset.app = id; pintaManual(); aplicaSemantics(); });
    b.setAttribute("aria-pressed", String(app === id));
    pest.append(b);
  }
  caixa.append(pest);
  caixa.append(el("pre", configIA(estat, app), "config-ia"));
  caixa.append(botoT("settings.copy", "petit", async () => {
    try { await navigator.clipboard.writeText(configIA(estat, caixa.dataset.app || "claude")); avis(t("settings.copied")); }
    catch (_) { avis(t("settings.copyFail"), "error"); }
  }));
}

// ---------- Memòria: quadern diari ----------
let notaEsborrany = null; // {titol, valor, protegeix, clau, clauManual}

function clauDesDeTitol(titol) {
  let s = String(titol || "").normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
  s = s.replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "");
  if (!s) s = "nota";
  return s.slice(0, 120);
}
function clauLliure(base, notes) {
  const ocupades = new Set((notes || []).map((x) => x.clau));
  if (!ocupades.has(base)) return base;
  for (let i = 2; i < 1000; i++) if (!ocupades.has(base + "-" + i)) return base + "-" + i;
  return base + "-" + Date.now();
}
function titolDeNota(x) {
  // Notes antigues amb claus tipus «projecte/objectiu»: es mostren llegibles.
  return x.clau;
}

function obreNotaNova(titol, valor, protegeix) {
  memoriaForm = { mode: "nova" };
  memoriaEsborra = "";
  memoriaError = "";
  notaEsborrany = { titol: titol || "", valor: valor || "", protegeix: !!protegeix, clau: "", clauManual: false };
  pintaMemoriaNova();
  aplicaSemantics();
  const i = $("nota-titol");
  if (i) { i.focus(); if (titol) { const v = $("nota-valor"); if (v) v.focus(); } }
}

function llegeixEsborrany() {
  if (!memoriaForm) return;
  const a = $("nota-titol"), v = $("nota-valor"), c = $("nota-protegeix"), k = $("nota-clau-interna");
  if (!notaEsborrany) notaEsborrany = { titol: "", valor: "", protegeix: false, clau: "", clauManual: false };
  if (a) notaEsborrany.titol = a.value;
  if (v) notaEsborrany.valor = v.value;
  if (c) notaEsborrany.protegeix = c.checked;
  if (k && notaEsborrany.clauManual) notaEsborrany.clau = k.value;
}

function formulariNotaNova(nota) {
  const nova = !nota;
  if (!notaEsborrany) notaEsborrany = { titol: nota ? nota.clau : "", valor: nota ? nota.valor : "", protegeix: !!(nota && nota.nomes_lectura), clau: nota ? nota.clau : "", clauManual: false };
  const d = notaEsborrany;
  const f = el("form", null, "formulari nota-form");
  f.noValidate = true;
  f.append(te("p", nova ? "memory.newTitle" : "memory.editTitle", "subtitol"));

  const w = el("div", null, "camp");
  const l = te("label", "memory.noteTitle");
  l.htmlFor = "nota-titol";
  const ti = el("input");
  ti.type = "text"; ti.id = "nota-titol"; ti.value = d.titol; ti.autocomplete = "off";
  ti.placeholder = t("memory.titlePlaceholder");
  ti.dataset.t = "memory.titlePlaceholder"; ti.dataset.tattr = "placeholder";
  w.append(l, ti);
  f.append(w);

  const wv = el("div", null, "camp");
  const lv = te("label", "memory.content");
  lv.htmlFor = "nota-valor";
  const va = el("textarea");
  va.id = "nota-valor"; va.value = d.valor;
  wv.append(lv, va);
  f.append(wv);

  const det = el("details", null, "clau-interna avancat");
  det.append(te("summary", "memory.keyDetail"));
  const ki = el("input");
  ki.type = "text"; ki.id = "nota-clau-interna"; ki.autocomplete = "off"; ki.spellcheck = false;
  ki.value = nova ? (d.clauManual ? d.clau : clauDesDeTitol(d.titol)) : nota.clau;
  if (!nova) ki.readOnly = true;
  ki.addEventListener("input", () => { d.clauManual = true; d.clau = ki.value; });
  det.append(ki, te("p", "memory.keyHelp", "ajuda"));
  if (!nova || avancat) f.append(det);
  ti.addEventListener("input", () => { if (!d.clauManual) ki.value = clauDesDeTitol(ti.value); });

  const lab = el("label", null, "casella");
  const chk = el("input");
  chk.type = "checkbox"; chk.id = "nota-protegeix"; chk.checked = !!d.protegeix;
  lab.append(chk, te("span", "memory.protect"));
  f.append(lab, te("p", "memory.protectHelp", "ajuda ajuda-proteccio"));

  const err = el("p", null, "error");
  err.id = "nota-error";
  err.setAttribute("role", "alert");
  err.hidden = true;
  f.append(err);
  const bs = el("div", null, "botons");
  const desa = te("button", "memory.save", "boto");
  desa.type = "submit";
  bs.append(desa, botoT("common.cancel", "vora", () => { memoriaForm = null; notaEsborrany = null; memoriaError = ""; pintaMemoriaNova(); aplicaSemantics(); }));
  f.append(bs);
  f.onsubmit = async (ev) => {
    ev.preventDefault();
    llegeixEsborrany();
    const titol = d.titol.trim();
    if (nova && !titol) { err.textContent = t("memory.needTitle"); err.hidden = false; ti.focus(); return; }
    let cos;
    if (nova) {
      const base = d.clauManual && d.clau.trim() ? d.clau.trim() : clauDesDeTitol(titol);
      const clau = d.clauManual ? base : clauLliure(base, memoriaNotes);
      cos = { accio: "crea", clau, valor: d.valor, nomes_lectura: !!d.protegeix };
    } else {
      cos = { accio: "edita", clau: nota.clau, valor: d.valor, nomes_lectura: !!d.protegeix };
    }
    try {
      const r = await api("/api/memoria", cos);
      memoriaNotes = r.notes || [];
      memoriaForm = null; notaEsborrany = null; memoriaError = "";
      avis(t(nova ? "memory.saved" : "memory.updated"));
      await refrescaHistorial();
    } catch (e2) {
      if (e2 && e2.codi === "secret_detectat") memoriaError = t("memory.secret");
      else if (e2 && e2.codi === "ja_existeix") memoriaError = t("memory.exists");
      else memoriaError = t("memory.saveError", { e: e2 ? e2.message : "" });
    }
    pintaMemoriaNova();
    aplicaSemantics();
    void refresca();
  };
  return f;
}

function plantilles() {
  const g = el("div", null, "plantilles");
  for (const n of [1, 2, 3]) {
    const b = el("button", null, "plantilla");
    b.type = "button";
    b.append(te("strong", "memory.tpl" + n), te("span", "memory.tpl" + n + "Text"));
    b.onclick = () => obreNotaNova(t("memory.tpl" + n), t("memory.tpl" + n + "Text"), n === 3);
    g.append(b);
  }
  return g;
}

function pintaMemoriaNova() {
  const fm = $("f-memoria");
  if (!fm) return;
  if (memoriaNotes === null && !memoriaError) { void carregaMemoria(); }
  llegeixEsborrany();
  const act = document.activeElement;
  const focusId = act && fm.contains(act) ? act.id : "";
  const sel = focusId && typeof act.selectionStart === "number" ? [act.selectionStart, act.selectionEnd] : null;
  // Conserva el que s'està escrivint en un criteri si es repinta.
  const esborranyCriteri = {};
  if (memoriaForm && (memoriaForm.mode === "nou-criteri" || memoriaForm.mode === "edita")) {
    for (const id of ["criteri-projecte", "criteri-regla", "criteri-excepcio", "criteri-nomes-lectura"]) {
      const c = document.getElementById(id);
      if (c && fm.contains(c)) esborranyCriteri[id] = c.type === "checkbox" ? c.checked : c.value;
    }
  }
  fm.replaceChildren();
  const cap = elT("div", null, "mem-cap");
  const totes = memoriaNotes || [];
  const notes = totes.filter(notaAlFiltre);
  cap.append(totes.length ? te("p", totes.length === 1 ? "memory.count" : "memory.countPlural", "suau", { n: totes.length }) : elT("p", "", "suau"));
  if (!memoriaForm) {
    const grup = elT("div", null, "mem-botons");
    grup.append(botoX("+ Nou criteri", "petit", () => { menuMesObert = false; memoriaForm = { mode: "nou-criteri" }; notaEsborrany = null; memoriaEsborra = ""; memoriaError = ""; pintaMemoriaNova(); aplicaIdioma(); const i = $("criteri-projecte"); if (i) i.focus(); }));
    if (notes.length) grup.append(botoX("Copia resum en Markdown", "vora petit", () => { void copiaResum(notes, nomFiltreProjecte()); }));
    grup.append(menuMesMemoria());
    cap.append(grup);
  }
  fm.append(cap);
  if (totes.length && calFiltreProjectes(totes)) fm.append(barraProjectes(totes));
  else if (!calFiltreProjectes(totes)) filtreProjecte = "";
  if (diagnosticObert) fm.append(caixaDiagnostic(totes));
  if (memoriaError) { const p = elT("p", memoriaError, "error"); p.setAttribute("role", "alert"); fm.append(p); }
  if (memoriaForm && memoriaForm.mode === "nova") fm.append(formulariNotaNova(null));
  if (memoriaForm && memoriaForm.mode === "nou-criteri") fm.append(formulariCriteri(null));
  if (!totes.length && !memoriaForm) {
    fm.append(te("p", "memory.empty", "suau"));
    fm.append(plantilles());
  } else if (!notes.length && totes.length && !memoriaForm) {
    fm.append(elT("p", "No hi ha cap nota en aquest projecte.", "suau"));
  } else if (notes.length) {
    const ul = elT("ul", null, "mem-llista editable quadern");
    for (const x of notes) {
      const li = elT("li");
      const crit = parseCriteri(x.valor);
      if (memoriaForm && memoriaForm.mode === "edita" && memoriaForm.clau === x.clau) {
        li.className = "editant";
        li.append(crit ? formulariCriteri(x) : formulariNotaNova(x));
        ul.append(li);
        continue;
      }
      if (crit) { li.classList.add("es-criteri"); mostraCriteri(li, crit); }
      else li.append(elT("h3", titolDeNota(x), "nota-titol codi clau"), elT("p", x.valor === "" ? t("memory.empty2") : x.valor, "mem-valor"));
      const fila = elT("div", null, "mem-fila");
      const tag = elT("span", null, "tag");
      tag.append(avatar(x.autor, true), document.createTextNode(nomVisible(x.autor)));
      fila.append(tag);
      if (x.nomes_lectura) fila.append(te("span", "memory.protected", "insig-ro"));
      if ((Number(x.versions) || 0) + 1 > 1) fila.append(pillVersio(x));
      const origTxt = x.node_origen && estat && x.node_origen !== estat.node ? " · " + x.node_origen : "";
      fila.append(elT("span", (x.actualitzat ? dataHora(x.actualitzat) : "") + origTxt, "meta"));
      li.append(fila);
      const acc = elT("div", null, "mem-accions");
      if (memoriaEsborra === x.clau) {
        acc.append(te("span", "memory.deleteAsk", "meta"));
        acc.append(botoT("memory.deleteYes", "petit perill", () => { void accioNota({ accio: "esborra", clau: x.clau }, "memory.deleted"); }));
        acc.append(botoT("common.cancel", "vora petit", () => { memoriaEsborra = ""; pintaMemoriaNova(); aplicaSemantics(); }));
      } else {
        acc.append(botoT("memory.edit", "vora petit", () => { memoriaForm = { mode: "edita", clau: x.clau }; notaEsborrany = null; memoriaEsborra = ""; memoriaError = ""; pintaMemoriaNova(); aplicaSemantics(); const i = $("nota-valor"); if (i) i.focus(); }));
        acc.append(botoX("Copia en Markdown", "vora petit", () => { void copiaResum([x], ""); }));
        acc.append(botoT(x.nomes_lectura ? "memory.unprotectAction" : "memory.protectAction", "vora petit", () => { void accioNota({ accio: "edita", clau: x.clau, nomes_lectura: !x.nomes_lectura }, x.nomes_lectura ? "memory.unprotectedDone" : "memory.protectedDone"); }));
        acc.append(botoT("memory.delete", "vora petit", () => { memoriaEsborra = x.clau; memoriaForm = null; notaEsborrany = null; pintaMemoriaNova(); aplicaSemantics(); }));
        if ((Number(x.versions) || 0) > 0) acc.append(botoHistorial(x));
      }
      li.append(acc);
      if (historialObert === x.clau && (Number(x.versions) || 0) > 0) li.append(calaixHistorial(x));
      ul.append(li);
    }
    fm.append(ul);
  }
  const esbSec = seccioEsborrades();
  if (esbSec) fm.append(esbSec);
  if (Object.keys(esborranyCriteri).length) {
    for (const [id, v] of Object.entries(esborranyCriteri)) {
      const c = document.getElementById(id);
      if (!c) continue;
      if (c.type === "checkbox") c.checked = v; else c.value = v;
    }
  }
  if (focusId) {
    const e = document.getElementById(focusId);
    if (e && fm.contains(e)) {
      e.focus();
      if (sel && typeof e.setSelectionRange === "function") { try { e.setSelectionRange(sel[0], sel[1]); } catch (_) { /* tipus sense selecció */ } }
    }
  }
}

async function accioNota(cos, okKey) {
  try {
    const r = await api("/api/memoria", cos);
    memoriaNotes = r.notes || [];
    memoriaEsborra = "";
    memoriaError = "";
    avis(t(okKey));
  } catch (e2) {
    memoriaError = t("memory.saveError", { e: e2 ? e2.message : "" });
  }
  await refrescaHistorial();
  pintaMemoriaNova();
  aplicaSemantics();
  void refresca();
}

// ---------- Decisions (aprovacions) ----------
const decisionsPreses = {}; // solicitud -> "aprova" | "denega"
let darreraDecisio = null;  // {qui, decisio}

function textCaducitat(s, e) {
  const dies = Number(s.caducitat_dia) - Number(e.dia);
  if (!Number.isFinite(dies)) return null;
  if (dies <= 0) return te("p", "approval.expiresToday", "meta");
  return te("p", dies === 1 ? "approval.expiresOne" : "approval.expires", "meta", { n: dies });
}

function targetaDecisio(s, e) {
  const card = elT("article", null, "decisio-targeta");
  const qui = s.mcp ? nomAssistent(s.mcp.agent) : "";
  const cap = elT("div", null, "qui");
  if (s.mcp) {
    cap.append(avatar(s.mcp.agent, true));
    cap.append(te("strong", "approval.asks", null, { qui }));
    const f = quanT(s.mcp.creada);
    if (f) cap.append(elT("span", "· " + f, "meta"));
  } else if (s.fitxers) {
    cap.append(te("strong", "approval.files", null, { n: s.fitxers.fitxers }));
  } else {
    cap.append(te("strong", "approval.other"));
  }
  card.append(cap);
  if (s.mcp) {
    const dl = elT("dl", null, "decisio-detall");
    dl.append(te("dt", "approval.action"), elT("dd", s.mcp.accio, "codi"));
    if (s.mcp.resum) dl.append(te("dt", "approval.reason"), elT("dd", s.mcp.resum));
    if (Array.isArray(s.mcp.evidencies) && s.mcp.evidencies.length) {
      dl.append(te("dt", "approval.evidence"));
      const dd = elT("dd");
      const ul = elT("ul", null, "evidencies");
      for (const x of s.mcp.evidencies) { const li = elT("li", String(x)); li.setAttribute("data-notr", ""); ul.append(li); }
      dd.append(ul);
      dl.append(dd);
    }
    if (s.mcp.organisme_id) { dl.append(te("dt", "approval.organism"), elT("dd", s.mcp.organisme_id, "codi")); }
    dl.append(te("dt", "approval.target"));
    dl.append(s.mcp.recurs ? elT("dd", s.mcp.recurs, "codi") : te("dd", "approval.noTarget", "meta"));
    card.append(dl);
    card.append(te("p", "approval.scope", "meta"));
  } else {
    const intern = targetaPendent(s, e, false);
    intern.querySelectorAll(".botons").forEach((b) => b.remove());
    card.append(intern);
  }
  const cad = textCaducitat(s, e);
  if (cad && s.mcp) card.append(cad);
  const bs = elT("div", null, "botons decisio-botons");
  const a = botoT("approval.approve", "", () => decideix(s, "aprova"));
  const d = botoT("approval.reject", "rebutja", () => decideix(s, "denega"));
  if (e.aturat) { a.disabled = true; d.disabled = true; }
  const dc = botoT("approval.rejectCond", "discret petit boto-condicio", () => {
    // Obre el camp opcional «Reconsidera si…».
    rebuigObert = s.id;
    rebuigText = "";
    if (estat) pinta();
    aplicaIdioma();
    const i = [...document.querySelectorAll("input.reconsidera-si")].find((x) => x.offsetParent !== null);
    if (i) i.focus();
  });
  d.onclick = () => {
    // Rebuig immediat amb 1 clic.
    rebuigObert = "";
    rebuigText = "";
    void decideix(s, "denega");
  };
  if (e.aturat) dc.disabled = true;
  bs.append(a, d);
  if (rebuigObert !== s.id) bs.append(dc);
  card.append(bs);
  if (rebuigObert === s.id) card.append(formulariRebuig(s));
  return card;
}

async function decideix(s, decisio) {
  if (ocupat) return;
  ocupat = true;
  try {
    await api("/api/aprova", { solicitud: s.id, decisio });
    decisionsPreses[s.id] = decisio;
    darreraDecisio = { qui: s.mcp ? nomAssistent(s.mcp.agent) : "", decisio, mcp: !!s.mcp };
  } catch (err) {
    avis(t("memory.saveError", { e: err.message }), "error");
  }
  ocupat = false;
  await refresca();
}

function pintaDecisions(e) {
  const cos = $("accio-cos");
  if (!cos) return;
  const pend = pendents(e);
  const compte = $("franja-compte");
  const titol = $("accio-titol");
  const sec = $("accio");
  sec.classList.toggle("decisio", pend.length > 0 && !e.aturat);
  sec.classList.toggle("amb-decisio", pend.length > 0);
  compte.hidden = true;
  cos.replaceChildren();
  if (pend.length) {
    marca(titol, "approval.pendingTitle");
    titol.textContent = t("approval.pendingTitle");
    compte.textContent = String(pend.length);
    compte.hidden = false;
    const llista = el("div", null, "llista-decisions");
    for (const s of pend) llista.append(targetaDecisio(s, e));
    cos.append(llista);
    if (e.aturat) cos.append(te("p", "approval.pausedNote", "meta"));
  } else {
    marca(titol, "approval.title");
    titol.textContent = t("approval.title");
  }
  if (darreraDecisio && darreraDecisio.mcp) {
    const p = te("p", darreraDecisio.decisio === "aprova" ? "approval.approved" : "approval.rejected", "decisio-feta", { qui: darreraDecisio.qui });
    p.setAttribute("role", "status");
    cos.append(p);
  }
  if (!pend.length) {
    const b = el("div", null, "franja-buida");
    b.append(el("span", "✓", "ok"), te("span", "approval.allGood"));
    cos.append(b);
  }
  // Ordre: decisió pendent (o pausa) damunt del Hub.
  const hub = $("hub");
  const inici = $("pan-inici");
  const resum = $("resum-mobil");
  if (pend.length && !e.aturat) {
    inici.insertBefore(sec, hub);
    inici.insertBefore(resum, hub);
  } else {
    inici.insertBefore(resum, sec);
    inici.insertBefore(hub, resum);
  }
  const ban = $("aturada");
  if (ban) inici.insertBefore(ban, inici.firstChild);
}

// ---------- Hub ----------
function estatAssistentT(a, e) {
  if (e.aturat) return { txt: t("hub.paused"), cls: "pausat" };
  if (a.pendents) return { txt: tn("hub.pendingN", a.pendents), cls: "pendent" };
  const parts = [];
  if (a.memoria) parts.push(tn("hub.savedN", a.memoria));
  else if (a.reserves) parts.push(t("hub.reserved"));
  else if (a.propostes) parts.push(t("hub.proposed"));
  else parts.push(t("hub.used"));
  const f = quanT(a.ultim);
  if (f) parts.push(f);
  return { txt: parts.join(" · "), cls: "" };
}

function pintaHubNou(e) {
  const caixa = $("hub-assistents");
  if (!caixa) return;
  caixa.replaceChildren();
  const tots = assistentsHub(e);
  const MAX = 4;
  const llista = tots.slice(0, MAX);
  if (!llista.length) caixa.append(te("p", "hub.empty", "hub-buit-text"));
  for (const a of llista) {
    const est = estatAssistentT(a, e);
    const n = el("button", null, "hub-node" + (a.pendents && !e.aturat ? " pendent" : "") + (e.aturat ? " pausat" : ""));
    n.type = "button";
    n.dataset.hub = "assistent";
    n.dataset.estat = e.aturat ? "pausat" : a.pendents ? "pendent" : "actiu";
    n.append(avatar(a.id));
    const info = el("div", null, "info");
    info.append(el("b", nomAssistent(a.nom)));
    const st = el("div", null, "st " + est.cls);
    st.append(el("i"), document.createTextNode(est.txt));
    info.append(st);
    n.append(info);
    n.onclick = () => { if (a.pendents) { obrePestanya("inici"); $("accio").scrollIntoView({ block: "start" }); } else { obrePestanya("connecta", true); } };
    caixa.append(n);
  }
  if (tots.length > MAX) caixa.append(te("p", "hub.more", "hub-buit-text", { n: tots.length - MAX }));
  const mes = el("button", null, "hub-node buit");
  mes.type = "button";
  mes.dataset.hub = "connecta";
  mes.append(el("span", "+", "av"));
  const inf = el("div", null, "info");
  inf.append(te("b", llista.length ? "hub.connectMore" : "hub.connect"));
  inf.append(te("div", "hub.connectHint", "st"));
  mes.append(inf);
  mes.onclick = () => obrePestanya("connecta", true);
  caixa.append(mes);

  const m = mcpDe(e) || {};
  const notes = Number(m.memoria_entrades) || 0;
  const leases = leasesActius(e).length;
  $("hub-memoria").textContent = ".9x local · " + tn("hub.notes", notes);
  $("hub-leases").textContent = tn("hub.reservations", leases);
  const centre = $("hub-centre");
  centre.onclick = () => obrePestanya("memoria", true);

  const mc = $("hub-memoria-caixa");
  mc.replaceChildren();
  const card = el("button", null, "hub-mem");
  card.type = "button";
  card.onclick = () => obrePestanya("memoria", true);
  card.append(te("div", "hub.lastNote", "tit"));
  const rec = m.memoria_recent || [];
  if (rec.length) {
    const x = rec[0];
    card.append(el("div", x.clau, "clau codi"));
    const peu = el("div", null, "peu-mem");
    const tag = el("span", null, "tag");
    tag.append(avatar(x.autor, true), document.createTextNode(nomVisible(x.autor)));
    peu.append(tag);
    const f = quanT(x.actualitzat);
    if (f) peu.append(document.createTextNode(f));
    card.append(peu);
  } else {
    card.append(te("div", "hub.noNotes", "meta"));
  }
  mc.append(card);
  dibuixaLiniesHub();
  pintaResumMobil(e, tots, notes);
}

let mapaObert = false;
function pintaResumMobil(e, tots, notes) {
  const r = $("resum-mobil");
  if (!r) return;
  r.replaceChildren();
  const c1 = el("button", null, "resum-item");
  c1.type = "button";
  c1.append(te("span", "hub.summaryAssistants", "tit"));
  const noms = tots.map((a) => nomAssistent(a.nom)).join(", ");
  if (noms) c1.append(el("strong", noms)); else c1.append(te("strong", "hub.summaryNone"));
  c1.onclick = () => obrePestanya("connecta", true);
  const c2 = el("button", null, "resum-item");
  c2.type = "button";
  c2.append(te("span", "hub.summaryMemory", "tit"));
  c2.append(el("strong", tn("hub.notes", notes)));
  c2.onclick = () => obrePestanya("memoria", true);
  r.append(c1, c2);
  const b = botoT("hub.showMap", "vora petit resum-mapa", () => {
    mapaObert = !mapaObert;
    $("hub").classList.toggle("mapa-obert", mapaObert);
    b.setAttribute("aria-expanded", String(mapaObert));
    dibuixaLiniesHub();
  });
  b.setAttribute("aria-expanded", String(mapaObert));
  b.setAttribute("aria-controls", "hub");
  r.append(b);
  $("hub").classList.toggle("mapa-obert", mapaObert);
}

// ---------- Activitat ----------
function pintaActivitat(e) {
  const fa = $("f-agents");
  if (fa) {
    fa.replaceChildren();
    const ls = leasesActius(e);
    if (!ls.length) fa.append(te("p", "activity.noReservations", "meta"));
    const ul = el("ul", null, "llista");
    for (const l of ls) {
      const li = el("li");
      li.append(el("strong", nomAssistent(l.agent)), document.createTextNode(" "), te("span", "activity.reserves"), document.createTextNode(" "), codi(l.recurs));
      if (l.proposit) li.append(el("div", l.proposit, "meta"));
      if (l.caduca) li.append(el("div", dataHora(l.caduca), "meta"));
      ul.append(li);
    }
    if (ls.length) fa.append(ul);
  }
  const h = $("f-historial");
  if (h) {
    h.replaceChildren();
    const m = mcpDe(e) || {};
    const rec = m.propostes_recents || [];
    if (!rec.length) { h.append(te("p", "activity.noHistory", "meta")); return; }
    const ul = el("ul", null, "llista");
    for (const p of rec) {
      const li = el("li");
      const est = decisionsPreses[p.solicitud] === "denega" ? "denegada" : p.estat;
      li.append(te("span", "state." + (MSG["state." + est] ? est : "pendent"), "insig " + (est || "")), el("strong", nomAssistent(p.agent)), document.createTextNode(" · "), codi(p.accio));
      if (p.recurs) li.append(document.createTextNode(" · "), codi(p.recurs));
      if (p.resum) li.append(el("div", p.resum, "meta"));
      if (p.creada) li.append(el("div", dataHora(p.creada), "meta"));
      ul.append(li);
    }
    h.append(ul);
  }
}

// ---------- Onboarding guiat (4 passos) ----------
let onbPas = 1;
let onbClient = "";
let onbNota = { titol: "", valor: "", protegeix: false };
let onbDesada = false;
let onbComprovat = "";
// Nota desada al pas 3: títol i plantilla (1, 2, 3 o 0 si és pròpia), per fer
// la pregunta del pas 4 sobre aquesta nota concreta.
let onbDesadaInfo = null;
// Moment (ISO) a partir del qual una lectura de memòria compta com a prova.
let onbIniciProva = "";
// Segon assistent: "" (encara no), l'id del segon assistent mentre es prova, o "fet".
let onbSegon = "";
let onbPrimerVerificat = "";

function araISO() { return new Date().toISOString(); }

// plantillaDesada reconeix quina de les 3 plantilles s'ha desat (en qualsevol
// dels tres idiomes); 0 si és una nota pròpia o modificada.
function plantillaDesada(titol, valor) {
  const ti = String(titol || "").trim(), va = String(valor || "").trim();
  for (const n of [1, 2, 3]) {
    for (const l of ["ca", "es", "en"]) {
      if (MSG["onb.ex" + n][l] === ti && MSG["onb.ex" + n + "Text"][l] === va) return n;
    }
  }
  return 0;
}

function preguntaComprovacio() {
  if (!onbDesada || !onbDesadaInfo) return t("onb.promptGeneric");
  if (onbDesadaInfo.plantilla === 1) return t("onb.promptLang");
  if (onbDesadaInfo.plantilla === 2) return t("onb.promptProposal");
  if (onbDesadaInfo.plantilla === 3) return t("onb.prompt");
  return t("onb.promptNote", { titol: onbDesadaInfo.titol });
}

// posteriorA: l'hora a és estrictament posterior a b.
function posteriorA(a, b) {
  if (!a || !b) return false;
  const ta = new Date(a).getTime(), tb = new Date(b).getTime();
  return !isNaN(ta) && !isNaN(tb) && ta > tb;
}

// lecturaVerificada: l'assistent ha llegit de debò la memòria compartida
// (9x_memoria_llegeix) després de desar la nota. Ni initialize, ni 9x_estat,
// ni activitat anterior compten.
function lecturaVerificada(c) {
  if (!c || !["configurat", "verificada"].includes(estatClient(c))) return false;
  return posteriorA(c.ultima_lectura_memoria, onbIniciProva);
}

function altreAssistent(id) { return id === "cursor" ? "claude" : "cursor"; }

function mostraOnboarding(pas) {
  onbPas = pas;
  $("assistent").hidden = false;
  pintaOnboarding();
  aplicaSemantics();
}

function tancaOnboarding() {
  marcaAssistentVist();
  $("assistent").hidden = true;
  pinta();
}

function pintaOnboarding() {
  const cos = $("ass-cos");
  if (!cos) return;
  // Conserva el que s'escriu a la nota.
  const vt = $("onb-titol"), vv = $("onb-valor"), vp = $("onb-protegeix");
  if (vt) onbNota.titol = vt.value;
  if (vv) onbNota.valor = vv.value;
  if (vp) onbNota.protegeix = vp.checked;
  const act = document.activeElement;
  const focusId = act && cos.contains(act) ? act.id : "";
  cos.replaceChildren();
  $("ass-pas").textContent = t("onb.step", { n: onbPas });
  const nom = onbClient ? nomClientMCP(onbClient) : t("onb.noAssistant");
  const titol = (key, vars) => { const h = te("h1", key, null, vars); h.id = "ass-titol"; h.tabIndex = -1; return h; };
  const botons = () => el("div", null, "botons");

  if (onbPas === 1) {
    cos.append(titol("onb.welcome"), te("p", "onb.welcomeBody", "gran"));
    const bs = botons();
    bs.append(botoT("onb.connectFirst", "gran-boto", () => mostraOnboarding(2)));
    cos.append(bs);
    return;
  }
  if (onbPas === 2) {
    cos.append(titol("onb.connectTitle"), te("p", "onb.pick", "suau"));
    if (onbSegon && onbSegon !== "fet" && onbClient) cos.append(te("p", "onb.secondSetup", "suau", { nom }));
    const g = el("div", null, "clients-mcp");
    for (const c of clientsMCP || []) {
      const card = targetaAssistent(c);
      // En triar un assistent, el recordem per als passos següents.
      card.addEventListener("click", () => { onbClient = c.id; }, true);
      g.append(card);
    }
    if (!clientsMCPCarregats) { void refrescaClients().then(() => { if (!$("assistent").hidden) { pintaOnboarding(); aplicaSemantics(); } }); }
    cos.append(g);
    const triat = onbClient ? clientPerId(onbClient) : null;
    const configurat = triat && ["configurat", "verificada"].includes(estatClient(triat));
    if (false && configurat) {
      const avisR = te("p", "onb.restart", "gran avis-reinici", { nom });
      avisR.setAttribute("role", "status");
      cos.append(avisR);
    }
    const bs = botons();
    if (configurat) bs.append(botoT("onb.reopened", "", () => {
      if (onbSegon && onbSegon !== "fet" && onbIniciProva) { onbIniciProva = araISO(); onbComprovat = ""; mostraOnboarding(4); }
      else mostraOnboarding(3);
    }));
    bs.append(botoT("onb.back", "vora", () => {
      if (onbSegon && onbSegon !== "fet") { onbClient = onbPrimerVerificat || altreAssistent(onbClient); onbSegon = ""; mostraOnboarding(4); return; }
      mostraOnboarding(1);
    }));
    cos.append(bs);
    return;
  }
  if (onbPas === 3) {
    cos.append(titol("onb.noteTitle"), te("p", "onb.noteHint", "suau"));
    const g = el("div", null, "plantilles");
    for (const n of [1, 2, 3]) {
      const b = el("button", null, "plantilla");
      b.type = "button";
      b.append(te("strong", "onb.ex" + n));
      b.onclick = () => {
        onbNota = { titol: t("onb.ex" + n), valor: t("onb.ex" + n + "Text"), protegeix: n !== 3 ? onbNota.protegeix : false };
        const a = $("onb-titol"), v = $("onb-valor");
        if (a) a.value = onbNota.titol;
        if (v) v.value = onbNota.valor;
        if (v) v.focus();
      };
      g.append(b);
    }
    cos.append(g);
    const f = el("form", null, "formulari nota-form");
    f.noValidate = true;
    const w = el("div", null, "camp");
    const l = te("label", "memory.noteTitle"); l.htmlFor = "onb-titol";
    const ti = el("input"); ti.type = "text"; ti.id = "onb-titol"; ti.value = onbNota.titol; ti.autocomplete = "off";
    w.append(l, ti);
    const wv = el("div", null, "camp");
    const lv = te("label", "memory.content"); lv.htmlFor = "onb-valor";
    const va = el("textarea"); va.id = "onb-valor"; va.value = onbNota.valor;
    wv.append(lv, va);
    f.append(w, wv);
    const lab = el("label", null, "casella");
    const chk = el("input"); chk.type = "checkbox"; chk.id = "onb-protegeix"; chk.checked = !!onbNota.protegeix;
    lab.append(chk, te("span", "memory.protect"));
    f.append(lab, te("p", "memory.protectHelp", "ajuda ajuda-proteccio"));
    const err = el("p", null, "error"); err.id = "onb-error"; err.setAttribute("role", "alert"); err.hidden = true;
    f.append(err);
    const bs = botons();
    const desa = te("button", "onb.saveNote", "boto"); desa.type = "submit";
    bs.append(desa, botoT("onb.skipNote", "vora", () => { onbDesada = false; onbDesadaInfo = null; onbIniciProva = araISO(); onbComprovat = ""; mostraOnboarding(4); }), botoT("onb.back", "vora", () => mostraOnboarding(2)));
    f.append(bs);
    f.onsubmit = async (ev) => {
      ev.preventDefault();
      onbNota = { titol: ti.value, valor: va.value, protegeix: chk.checked };
      if (!ti.value.trim()) { err.textContent = t("memory.needTitle"); err.hidden = false; ti.focus(); return; }
      if (!va.value.trim()) { err.textContent = t("memory.needContent"); err.hidden = false; va.focus(); return; }
      const clau = clauLliure(clauDesDeTitol(ti.value), memoriaNotes);
      try {
        const r = await api("/api/memoria", { accio: "crea", clau, valor: va.value, nomes_lectura: chk.checked });
        memoriaNotes = r.notes || [];
        onbDesada = true;
        onbDesadaInfo = { titol: ti.value.trim(), plantilla: plantillaDesada(ti.value, va.value) };
        onbIniciProva = araISO();
        onbComprovat = "";
        onbNota = { titol: "", valor: "", protegeix: false };
        mostraOnboarding(4);
        void refresca();
      } catch (e2) {
        err.textContent = e2 && e2.codi === "secret_detectat" ? t("memory.secret") : t("memory.saveError", { e: e2.message });
        err.hidden = false;
      }
    };
    cos.append(f);
    return;
  }
  // Pas 4: comprovació
  if (!onbIniciProva) onbIniciProva = araISO();
  const segon = !!onbSegon && onbSegon !== "fet";
  if (segon) cos.append(te("p", "onb.secondIntro", "suau", { nom }));
  cos.append(titol("onb.checkTitle"), te("p", "onb.checkBody", "suau", { nom }));
  const prompt = preguntaComprovacio();
  const pre = el("pre", prompt, "prompt-prova");
  cos.append(pre);
  const bs0 = botons();
  bs0.append(botoT("onb.copyPrompt", "vora petit", async () => {
    try { await navigator.clipboard.writeText(prompt); avis(t("settings.copied")); } catch (_) { avis(t("settings.copyFail"), "error"); }
  }));
  bs0.append(botoT("assist.check", "petit", async () => { await refrescaClients(); onbComprovat = "fet"; pintaOnboarding(); aplicaSemantics(); }));
  cos.append(bs0);
  const c = onbClient ? clientPerId(onbClient) : null;
  const st = estatClient(c);
  const llegit = lecturaVerificada(c);
  const res = el("div", null, "onb-resultat");
  res.setAttribute("role", "status");
  res.setAttribute("aria-live", "polite");
  if (llegit) res.append(te("p", "onb.readVerified", "resultat-mcp", { nom, t: dataHora(c.ultima_lectura_memoria) }));
  else if (c && c.lectura_sense_atribuir && posteriorA(c.lectura_sense_atribuir, onbIniciProva)) res.append(te("p", "onb.readUnattributed", "suau", { nom }));
  else if (st === "verificada" && c.ultima_activitat && posteriorA(c.ultima_activitat, onbIniciProva)) res.append(te("p", "onb.connectedNotRead", "suau", { nom }));
  else if (onbComprovat) res.append(te("p", "onb.notReadYet", "suau", { nom }));
  if (segon && llegit) res.append(te("p", "onb.bothVerified", "resultat-mcp"));
  cos.append(res);
  const bs = botons();
  const vesAlHub = () => { tancaOnboarding(); obrePestanya("inici"); };
  if (llegit && !onbSegon && (onbClient === "claude" || onbClient === "cursor")) {
    const altre = altreAssistent(onbClient);
    bs.append(botoT("onb.tryWith", "", () => {
      onbPrimerVerificat = onbClient;
      onbSegon = altre;
      onbClient = altre;
      onbComprovat = "";
      const ca = clientPerId(altre);
      if (ca && ["configurat", "verificada"].includes(estatClient(ca))) { onbIniciProva = araISO(); mostraOnboarding(4); }
      else mostraOnboarding(2);
    }, { nom: nomClientMCP(altre) }));
    bs.append(botoT("onb.continueOne", "vora", vesAlHub));
  } else {
    bs.append(botoT("onb.goHub", llegit ? "" : "vora", vesAlHub));
  }
  bs.append(botoT("onb.back", "vora", () => {
    if (segon) { onbClient = onbPrimerVerificat || altreAssistent(onbClient); onbSegon = ""; onbComprovat = ""; mostraOnboarding(4); return; }
    mostraOnboarding(3);
  }));
  cos.append(bs);
  if (focusId) { const e = document.getElementById(focusId); if (e) e.focus(); }
}

// ---------- Navegació ----------
const PESTANYES_NOVES = ["inici", "memoria", "connecta", "reserves", "config"];

function obrePestanyaNova(id, focus) {
  if (id === "carpetes") id = "config";
  if (!PESTANYES_NOVES.includes(id)) id = "inici";
  pestanya = id;
  for (const p of PESTANYES_NOVES) {
    const b = $("tab-" + p), pan = $("pan-" + p);
    if (!b || !pan) continue;
    const sel = p === id;
    b.setAttribute("aria-selected", String(sel));
    b.tabIndex = sel ? 0 : -1;
    pan.hidden = !sel;
    if (sel && focus) b.focus();
  }
  if (id === "inici" && estat) dibuixaLiniesHub();
  if (id === "memoria" && estat) { pintaMemoriaNova(); aplicaSemantics(); }
  if (id === "connecta") { void refrescaClients().then(repintaAssistents); }
}

function preparaPestanyesNoves() {
  const llista = PESTANYES_NOVES.map((p) => $("tab-" + p)).filter(Boolean);
  llista.forEach((b, i) => {
    b.onclick = () => obrePestanyaNova(PESTANYES_NOVES[i]);
    b.onkeydown = (ev) => {
      let j = null;
      if (ev.key === "ArrowRight") j = (i + 1) % llista.length;
      if (ev.key === "ArrowLeft") j = (i - 1 + llista.length) % llista.length;
      if (ev.key === "Home") j = 0;
      if (ev.key === "End") j = llista.length - 1;
      if (j !== null) { ev.preventDefault(); obrePestanyaNova(PESTANYES_NOVES[j], true); }
    };
  });
  obrePestanyaNova("inici");
}

// ---------- Substitucions de les funcions antigues ----------
obrePestanya = obrePestanyaNova;
preparaPestanyes = preparaPestanyesNoves;
pintaMemoria = function () { pintaMemoriaNova(); };
pintaIA = function (e) { pintaAssistents(e); };
pintaConnectaIA = function () { pintaManual(); };
pintaAssConfig = function () {};
mostraPas = function (n) { mostraOnboarding(Math.min(4, Math.max(1, n))); };
obreAssistent = function () { onbPas = 1; mostraOnboarding(1); };
tancaAssistent = tancaOnboarding;
preparaAssistent = function () {
  $("ass-salta").onclick = tancaOnboarding;
  $("b-assistent").onclick = () => { onbPas = 1; onbComprovat = ""; onbSegon = ""; onbPrimerVerificat = ""; onbIniciProva = ""; onbDesada = false; onbDesadaInfo = null; mostraOnboarding(1); };
  $("mode-avancat").onchange = (ev) => { aplicaAvancat(ev.target.checked); pinta(); };
};
pintaHub = pintaHubNou;
pintaFranja = pintaDecisions;
repren = function () {
  if (confirm(t("pause.resumeConfirm"))) accio(() => api("/api/repren", {}), t("pause.resumed"));
};

// Refresc periòdic: no repintis un formulari obert ni mentre s'escriu.
refresca = async function () {
  try {
    estat = await api("/api/estat");
    const act = document.activeElement;
    const escrivint = act && (act.tagName === "INPUT" || act.tagName === "TEXTAREA" || act.tagName === "SELECT") && act.type !== "checkbox";
    if (escrivint && !$("assistent").hidden) {
      // Onboarding: actualitza només l'estat de comprovació si som al pas 4 i no s'escriu.
      return;
    }
    pinta();
    if (clientsMCPCarregats) { await refrescaClients(); repintaAssistents(); }
    await refrescaOrganismesPeriodic();
  } catch (err) {
    avis("No s'ha pogut llegir l'estat: " + err.message, "error");
  }
};

const pintaUX = pinta;
pinta = function () {
  // Evita repintar la memòria antiga.
  pintaUX();
  if (!estat) return;
  const e = estat;
  $("aturada").hidden = !e.aturat;
  const p = $("pastilla");
  const pend = pendents(e);
  if (e.aturat) { p.textContent = t("status.paused"); }
  else if (pend.length) { p.textContent = t("status.pending") + (pend.length > 1 ? " (" + pend.length + ")" : ""); }
  pintaActivitat(e);
  pintaManual();
  if (!$("assistent").hidden && onbPas === 4) { /* no es repinta el pas 4 per no perdre el focus */ }
  aplicaSemantics();
};

// Idioma: substitueix el recorregut antic basat en coincidències de text català.
// Primer la traducció semàntica (data-t) i després el recorregut de textos
// catalans originals, que cobreix els textos antics que no tenen clau semàntica
// (Ús local, Carpetes i còpies, Auditoria Git, avisos, <title>…).
const aplicaIdiomaTextos = aplicaIdioma;
aplicaIdioma = function () { aplicaSemantics(); aplicaIdiomaTextos(); };
canviaIdioma = function (l) {
  if (l !== "ca" && l !== "es" && l !== "en") return;
  idioma = l;
  try { localStorage.setItem(CLAU_LANG, l); } catch (_) { /* sense localStorage */ }
  const act = document.activeElement;
  const focusId = act && act.id;
  if (estat) pinta();
  if (!$("assistent").hidden) pintaOnboarding();
  aplicaSemantics();
  if (focusId && document.getElementById(focusId)) document.getElementById(focusId).focus();
};

window.addEventListener("DOMContentLoaded", () => {
  preparaPestanyesNoves();
  $("b-atura").onclick = () => {
    if (confirm(t("pause.confirm"))) accio(() => api("/api/atura-tot", {}), t("pause.done"));
  };
  $("b-repren").onclick = () => repren();
  aplicaSemantics();
});

pintaFrase = function (e) {
  const f = $("frase");
  if (!f) return;
  const pend = pendents(e);
  if (e.aturat) { marca(f, "hub.paused"); f.textContent = t("hub.paused"); return; }
  if (pend.length) {
    marca(f, pend.length === 1 ? "hub.pendingN" : "hub.pendingNPlural", { n: pend.length });
    f.textContent = tn("hub.pendingN", pend.length);
    return;
  }
  marca(f, "hub.phrase");
  f.textContent = t("hub.phrase");
};

const pintaPill = pinta;
pinta = function () {
  pintaPill();
  if (!estat) return;
  const p = $("pastilla");
  if (!estat.aturat && !pendents(estat).length) {
    p.textContent = t("status.ok") + (estat.darrer_pols ? " · " + t("status.lastCheck", { t: dataHora(estat.darrer_pols) }) : "");
  }
};

// ---------- Memòria versionada: historial, comparació Abans / Ara i restauració ----------
let historialObert = "";        // clau amb el calaix d'historial obert
let historialVersions = null;   // versions de la clau oberta (la més nova primer)
let historialError = false;
let historialConfirma = "";     // "clau\u0000versio" pendent de confirmar
let esborradesHist = [];        // última versió de cada nota esborrada recuperable
let esborradesObert = false;
let historialCarregant = false;

async function carregaEsborradesHist() {
  if (historialCarregant) return;
  historialCarregant = true;
  try {
    const r = await api("/api/memoria/historial");
    esborradesHist = Array.isArray(r.esborrades) ? r.esborrades : [];
  } catch (_) { esborradesHist = []; }
  historialCarregant = false;
}

async function carregaHistorial(clau) {
  try {
    const r = await api("/api/memoria/historial?clau=" + encodeURIComponent(clau));
    if (historialObert !== clau) return;
    historialVersions = Array.isArray(r.historial) ? r.historial : [];
    historialError = false;
  } catch (_) {
    if (historialObert !== clau) return;
    historialVersions = [];
    historialError = true;
  }
  pintaMemoriaNova();
  aplicaSemantics();
}

async function refrescaHistorial() {
  await carregaEsborradesHist();
  if (historialObert) await carregaHistorial(historialObert);
}

function motiuVersio(m) {
  if (m === "esborrada") return t("hist.reasonDeleted");
  if (m === "restaurada") return t("hist.reasonRestored");
  return t("hist.reasonUpdated");
}

// Comparació Abans (versió desada) / Ara (nota vigent).
// Per defecte només es mostren els camps canviats; «Mostra tots els camps» els desplega.
const histTotsCamps = new Set(); // "clau\u0000versio" amb tots els camps visibles
function comparacioVersio(v, actual) {
  const taula = el("div", null, "hist-compara");
  taula.setAttribute("role", "table");
  const cap = el("div", null, "hist-fila hist-cap");
  cap.setAttribute("role", "row");
  for (const k of ["", "hist.before", "hist.now"]) {
    const c = k ? te("span", k) : el("span", "");
    c.setAttribute("role", "columnheader");
    cap.append(c);
  }
  taula.append(cap);
  const fila = (etiqueta, abans, ara, notr) => {
    const canviat = String(abans) !== String(ara);
    if (canviat) hiHaCanvis = true; else hiHaIguals = true;
    const f = el("div", null, "hist-fila" + (canviat ? " canvi" : " igual"));
    f.setAttribute("role", "row");
    const e = typeof etiqueta === "string" ? te("span", etiqueta, "hist-etiqueta") : etiqueta;
    e.setAttribute("role", "rowheader");
    const a = el("span", abans, "hist-abans");
    const n = el("span", ara, "hist-ara");
    a.setAttribute("role", "cell");
    n.setAttribute("role", "cell");
    if (notr) { a.setAttribute("data-notr", ""); n.setAttribute("data-notr", ""); }
    f.append(e, a, n);
    taula.append(f);
  };
  let hiHaCanvis = false;
  let hiHaIguals = false;
  const buit = t("hist.emptyValue");
  const siNo = (b) => t(b ? "hist.yes" : "hist.no");
  const ca = parseCriteri(v.valor);
  const cn = actual ? parseCriteri(actual.valor) : null;
  if (ca && cn) {
    fila("x47.s28", ca.projecte, cn.projecte, true);
    fila("hist.rule", ca.regla, cn.regla, true);
    fila("hist.exception", ca.excepcio || buit, cn.excepcio || buit, true);
  } else {
    if (ca || cn || v.projecte || (actual && actual.projecte)) {
      const pa = ca ? ca.projecte : (v.projecte || buit);
      const pn = actual ? (cn ? cn.projecte : (actual.projecte || buit)) : buit;
      fila("x47.s28", pa, pn, true);
    }
    fila("hist.text", v.valor === "" ? buit : v.valor, actual ? (actual.valor === "" ? buit : actual.valor) : t("hist.deletedNow"), true);
  }
  fila("hist.readOnly", siNo(v.nomes_lectura), actual ? siNo(actual.nomes_lectura) : buit, false);
  if (hiHaCanvis && hiHaIguals) {
    const id = v.clau + "\u0000" + v.versio;
    const tot = histTotsCamps.has(id);
    taula.classList.toggle("nomes-canvis", !tot);
    const b = botoT(tot ? "hist.hideAll" : "hist.showAll", "discret petit hist-tots", () => {
      if (histTotsCamps.has(id)) histTotsCamps.delete(id); else histTotsCamps.add(id);
      pintaMemoriaNova();
      aplicaSemantics();
      const n = [...document.querySelectorAll(".hist-tots")].find((x) => x.dataset.histId === id);
      if (n) n.focus();
    });
    b.dataset.histId = id;
    b.setAttribute("aria-expanded", String(tot));
    const w = el("div", null, "hist-compara-caixa");
    w.append(taula, b);
    return w;
  }
  return taula;
}

function botoRestaura(v, cls) {
  const id = v.clau + "\u0000" + v.versio;
  if (historialConfirma === id) {
    const c = el("div", null, "confirma-inline hist-confirma");
    c.append(te("span", "hist.restoreAsk", null, { n: v.versio }));
    c.append(botoT("hist.restoreYes", "petit", () => { void restauraVersio(v); }));
    c.append(botoT("common.cancel", "vora petit", () => { historialConfirma = ""; pintaMemoriaNova(); aplicaSemantics(); }));
    return c;
  }
  const b = botoT("hist.restore", cls || "vora petit", () => { historialConfirma = id; pintaMemoriaNova(); aplicaSemantics(); });
  b.setAttribute("aria-label", t("hist.restoreLabel", { n: v.versio }));
  return b;
}

async function restauraVersio(v) {
  historialConfirma = "";
  try {
    const r = await api("/api/memoria/restaura", { clau: v.clau, versio: v.versio });
    memoriaNotes = r.notes || [];
    memoriaError = "";
    avis(t(v.existeix ? "hist.restored" : "hist.restoredDeleted", { n: v.versio }));
  } catch (e2) {
    if (e2 && e2.codi === "sense_canvis") avis(t("hist.same"));
    else avis(t("hist.restoreError"), "error");
  }
  await refrescaHistorial();
  pintaMemoriaNova();
  aplicaSemantics();
  void refresca();
}

function calaixHistorial(x) {
  const caixa = el("div", null, "hist-calaix");
  caixa.setAttribute("role", "region");
  caixa.setAttribute("aria-label", t("hist.region", { n: x.versions || 0 }));
  caixa.append(te("h4", "hist.title", "hist-titol"));
  caixa.append(te("p", "hist.intro", "suau"));
  if (historialVersions === null) {
    caixa.append(te("p", "hist.loading", "suau"));
    return caixa;
  }
  if (historialError) {
    caixa.append(te("p", "hist.error", "error"));
    return caixa;
  }
  if (!historialVersions.length) {
    caixa.append(te("p", "hist.none", "suau"));
    return caixa;
  }
  const ol = el("ol", null, "hist-llista");
  for (const v of historialVersions) {
    const li = el("li", null, "hist-versio");
    const meta = el("p", null, "hist-meta");
    const pill = el("span", "v" + v.versio, "pill-versio");
    pill.setAttribute("data-notr", "");
    meta.append(pill);
    const txt = [v.modificat ? dataHora(v.modificat) : "", v.autor ? nomVisible(v.autor) : "", motiuVersio(v.motiu)].filter(Boolean).join(" · ");
    meta.append(document.createTextNode(" " + txt));
    li.append(meta);
    li.append(comparacioVersio(v, x));
    li.append(botoRestaura(Object.assign({}, v, { existeix: true })));
    ol.append(li);
  }
  caixa.append(ol);
  return caixa;
}

function botoHistorial(x) {
  const n = Number(x.versions) || 0;
  const obert = historialObert === x.clau;
  const b = botoT(n === 1 ? "hist.button" : "hist.buttonPlural", "vora petit boto-historial", () => {
    historialConfirma = "";
    if (obert) { historialObert = ""; historialVersions = null; pintaMemoriaNova(); aplicaSemantics(); return; }
    historialObert = x.clau;
    historialVersions = null;
    historialError = false;
    pintaMemoriaNova();
    aplicaSemantics();
    void carregaHistorial(x.clau);
  }, { n });
  b.setAttribute("aria-expanded", String(obert));
  return b;
}

function pillVersio(x) {
  const p = el("span", "v" + ((Number(x.versions) || 0) + 1), "pill-versio");
  p.setAttribute("data-notr", "");
  p.title = t("hist.pillTitle", { n: (Number(x.versions) || 0) + 1 });
  return p;
}

function seccioEsborrades() {
  const llista = (esborradesHist || []).filter((v) => !(memoriaNotes || []).some((x) => x.clau === v.clau));
  if (!llista.length) return null;
  const d = el("details", null, "us-local esborrades-hist");
  d.open = esborradesObert;
  d.addEventListener("toggle", () => { esborradesObert = d.open; });
  const sm = te("summary", llista.length === 1 ? "hist.deleted" : "hist.deletedPlural", null, { n: llista.length });
  d.append(sm);
  d.append(te("p", "hist.deletedIntro", "suau"));
  const ul = el("ul", null, "descartes-llista");
  for (const v of llista) {
    const li = el("li");
    const c = parseCriteri(v.valor);
    const titol = el("p", c ? c.projecte : v.clau, "descart-resum codi");
    titol.setAttribute("data-notr", "");
    li.append(titol);
    const cos = el("p", c ? c.regla + (c.excepcio ? " · " + c.excepcio : "") : v.valor, "mem-valor");
    li.append(cos);
    const meta = [v.modificat ? dataHora(v.modificat) : "", v.autor ? nomVisible(v.autor) : ""].filter(Boolean).join(" · ");
    if (meta) li.append(el("p", meta, "meta"));
    li.append(botoRestaura(Object.assign({}, v, { existeix: false })));
    ul.append(li);
  }
  d.append(ul);
  return d;
}


// v0.03.1: el refresc periòdic (cada 5 s) també rellegeix /api/organismes i,
// si ha canviat l'organisme actiu o la memòria, /api/memoria. Mai no
// repinta mentre hi ha un formulari o un diàleg obert, una confirmació
// pendent o el focus dins d'un camp, un botó o el diàleg d'organismes: en
// aquest cas només desa les dades i repinta la barra superior.
let orgMemoriaVista = null;   // JSON de la darrera memòria vista pel refresc periòdic
let orgPendentPintar = false; // hi ha canvis d'organismes pendents de repintar
let orgMemoriaPendent = false; // cal rellegir la memòria quan acabi la interacció

function organismeInteraccioOberta() {
  if (orgDialegObert || orgReglaForm || orgEsborra || orgReglaEsborra || memoriaForm || memoriaEsborra || diagnosticObert || historialObert) return true;
  const dialeg = $("org-dialeg");
  const act = document.activeElement;
  if (!act || act === document.body) return false;
  if (dialeg && !dialeg.hidden && dialeg.contains(act)) return true;
  const tag = act.tagName;
  if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || tag === "BUTTON" || act.isContentEditable) return true;
  return false;
}

async function refrescaOrganismesPeriodic() {
  if (orgCarregant) return;
  let nou;
  try { nou = await api("/api/organismes"); } catch (_) { return; }
  const abans = orgDades;
  const canviOrg = !abans || JSON.stringify(abans) !== JSON.stringify(nou);
  const canviActiu = !abans || abans.actiu_id !== nou.actiu_id;
  let mem = null;
  try { mem = await api("/api/memoria"); } catch (_) { mem = null; }
  const memJSON = mem ? JSON.stringify(mem.notes || []) : null;
  const canviMem = memJSON !== null && orgMemoriaVista !== null && memJSON !== orgMemoriaVista;
  if (organismeInteraccioOberta()) {
    // No toquem el DOM que la persona està fent servir: desem les dades i
    // deixem el repintat per al primer refresc sense interacció.
    if (canviOrg) { orgDades = nou; orgPendentPintar = true; pintaBarraOrganismes(); }
    if (canviActiu || canviMem) orgMemoriaPendent = true;
    return;
  }
  if (canviOrg || orgPendentPintar) { orgDades = nou; orgPendentPintar = false; pintaOrganismes(); }
  if (mem && (canviActiu || canviMem || orgMemoriaPendent || memoriaNotes === null)) {
    orgMemoriaPendent = false;
    memoriaNotes = mem.notes || [];
    memoriaError = "";
    await carregaEsborradesHist();
    if (estat) repintaMemoria();
  }
  if (memJSON !== null) orgMemoriaVista = memJSON;
}

// ---------- Organismes digitals (v0.03.0): creador i gestor, plantilles .9x i regles humanes ----------
let orgDades = null;          // darrera resposta de GET /api/organismes
let orgCarregant = false;
let orgDialegObert = false;
let orgDialegTorna = null;    // element que tenia el focus abans d'obrir el diàleg
let orgError = "";
let orgEsborra = "";          // id amb la confirmació d'esborrat oberta
let orgReglaForm = false;     // formulari de regla humana obert
let orgReglaEsborra = "";     // id de regla amb confirmació
let orgImportText = "";
let orgEdita = "";            // id de l'organisme amb el formulari d'edició obert

function llistaEvidencies(mcp) {
  if (!mcp || !Array.isArray(mcp.evidencies) || !mcp.evidencies.length) return null;
  const box = elT("div", null, "evidencies-bloc");
  box.append(te("p", "approval.evidence", "meta"));
  const ul = elT("ul", null, "evidencies");
  for (const x of mcp.evidencies) { const li = elT("li", String(x)); li.setAttribute("data-notr", ""); ul.append(li); }
  box.append(ul);
  return box;
}

function llistaDeComes(v) {
  return String(v || "").split(",").map((x) => x.trim()).filter(Boolean);
}

function formulariEdicioOrganisme(o) {
  const f = elT("div", null, "org-edita");
  f.append(te("h4", "org.editTitle", null, { nom: o.nom }));
  const camps = [
    ["org-edita-nom", "org.editName", o.nom || "", 80],
    ["org-edita-missio", "org.editMission", o.missio || "", 280],
    ["org-edita-estil", "org.editStyle", o.estil || "", 280],
    ["org-edita-temes", "org.editTopics", (o.temes || []).join(", "), 1600],
    ["org-edita-trets", "org.editTraits", (o.trets || []).join(", "), 1600],
  ];
  for (const [id, key, val, max] of camps) {
    const c = elT("div", null, "org-camp");
    const l = te("label", key); l.htmlFor = id;
    const i = elT("input"); i.id = id; i.type = "text"; i.maxLength = max; i.autocomplete = "off"; i.value = val;
    c.append(l, i);
    f.append(c);
  }
  const acc = elT("div", null, "org-accions");
  acc.append(botoOrg("org.editSave", "petit", () => {
    const nom = ($("org-edita-nom").value || "").trim();
    if (!nom) { orgError = t("org.errName"); pintaDialegOrganismes(); return; }
    const cos = { id: o.id, nom, missio: ($("org-edita-missio").value || "").trim(), estil: ($("org-edita-estil").value || "").trim(),
      temes: llistaDeComes($("org-edita-temes").value), trets: llistaDeComes($("org-edita-trets").value) };
    orgEdita = "";
    void accioOrganisme(() => api("/api/organismes/edita", cos), t("org.edited"));
  }));
  acc.append(botoOrg("org.cancel", "vora petit", () => { orgEdita = ""; pintaDialegOrganismes(); }));
  f.append(acc);
  return f;
}

const ORG_MSG = {
  "org.label": { ca: "Organisme digital", es: "Organismo digital", en: "Digital organism" },
  "org.switch": { ca: "Canvia d'organisme digital", es: "Cambiar de organismo digital", en: "Switch digital organism" },
  "org.manage": { ca: "Organismes", es: "Organismos", en: "Organisms" },
  "org.dialogTitle": { ca: "Els teus organismes digitals", es: "Tus organismos digitales", en: "Your digital organisms" },
  "org.close": { ca: "Tanca", es: "Cerrar", en: "Close" },
  "org.intro": { ca: "Cada organisme digital té la seva missió, les seves regles humanes i la seva memòria. Els assistents connectats treballen amb l'organisme actiu.", es: "Cada organismo digital tiene su misión, sus reglas humanas y su memoria. Los asistentes conectados trabajan con el organismo activo.", en: "Each digital organism has its own mission, human rules and memory. Connected assistants work with the active organism." },
  "org.state.actiu": { ca: "Actiu", es: "Activo", en: "Active" },
  "org.state.pausat": { ca: "Pausat", es: "Pausado", en: "Paused" },
  "org.state.hibernat": { ca: "Hibernat", es: "Hibernado", en: "Hibernated" },
  "org.current": { ca: "En ús", es: "En uso", en: "In use" },
  "org.use": { ca: "Fes-lo servir", es: "Usar este", en: "Use this one" },
  "org.pause": { ca: "Pausa", es: "Pausar", en: "Pause" },
  "org.resume": { ca: "Reprèn", es: "Reanudar", en: "Resume" },
  "org.hibernate": { ca: "Hiberna", es: "Hibernar", en: "Hibernate" },
  "org.export": { ca: "Exporta la plantilla .9x", es: "Exportar plantilla .9x", en: "Export .9x template" },
  "org.exportFull": { ca: "Exporta l'organisme complet", es: "Exportar el organismo completo", en: "Export full organism" },
  "org.exportedFull": { ca: "Organisme .9x complet exportat.", es: "Organismo .9x completo exportado.", en: "Full .9x organism exported." },
  "org.edit": { ca: "Edita", es: "Editar", en: "Edit" },
  "org.editTitle": { ca: "Edita «{nom}»", es: "Editar «{nom}»", en: "Edit “{nom}”" },
  "org.editName": { ca: "Nom", es: "Nombre", en: "Name" },
  "org.editMission": { ca: "Missió", es: "Misión", en: "Mission" },
  "org.editStyle": { ca: "Estil (opcional)", es: "Estilo (opcional)", en: "Style (optional)" },
  "org.editTopics": { ca: "Temes (opcional, separats per comes)", es: "Temas (opcional, separados por comas)", en: "Topics (optional, comma-separated)" },
  "org.editTraits": { ca: "Trets (opcional, separats per comes)", es: "Rasgos (opcional, separados por comas)", en: "Traits (optional, comma-separated)" },
  "org.editSave": { ca: "Desa els canvis", es: "Guardar los cambios", en: "Save changes" },
  "org.edited": { ca: "Organisme digital actualitzat.", es: "Organismo digital actualizado.", en: "Digital organism updated." },
  "approval.evidence": { ca: "Què diu haver comprovat l'assistent", es: "Qué dice haber comprobado el asistente", en: "What the assistant says it checked" },
  "approval.organism": { ca: "Organisme digital", es: "Organismo digital", en: "Digital organism" },
  "org.delete": { ca: "Esborra", es: "Eliminar", en: "Delete" },
  "org.deleteConfirm": { ca: "Vols esborrar «{nom}» i la seva memòria d'aquest ordinador?", es: "¿Quieres eliminar «{nom}» y su memoria de este ordenador?", en: "Delete “{nom}” and its memory from this computer?" },
  "org.deleteYes": { ca: "Sí, esborra", es: "Sí, eliminar", en: "Yes, delete" },
  "org.cancel": { ca: "Cancel·la", es: "Cancelar", en: "Cancel" },
  "org.createTitle": { ca: "Crea un organisme digital", es: "Crear un organismo digital", en: "Create a digital organism" },
  "org.createIntro": { ca: "Comença amb una plantilla de sèrie, amb regles humanes d'exemple, o des de zero.", es: "Empieza con una plantilla incluida, con reglas humanas de ejemplo, o desde cero.", en: "Start from a built-in template, with example human rules, or from scratch." },
  "org.tpl.multi-llm-context": { ca: "Context multi-LLM", es: "Contexto multi-LLM", en: "Multi-LLM Context" },
  "org.tpl.project-guardian": { ca: "Guardià de projecte o client", es: "Guardián de proyecto o cliente", en: "Project / Client Guardian" },
  "org.tpl.personal-sentinel": { ca: "Sentinella personal", es: "Centinela personal", en: "Personal Sentinel" },
  "org.tplText.multi-llm-context": { ca: "Regles i aprovacions compartides entre els teus assistents d'escriptori.", es: "Reglas y aprobaciones compartidas entre tus asistentes de escritorio.", en: "Shared rules and approvals across your desktop assistants." },
  "org.tplText.project-guardian": { ca: "Comprova preus, abast i decisions abans de lliurar res.", es: "Comprueba precios, alcance y decisiones antes de entregar nada.", en: "Checks prices, scope and decisions before anything is shipped." },
  "org.tplText.personal-sentinel": { ca: "Carpetes endreçades, cap secret compartit i el teu permís abans de canviar fitxers.", es: "Carpetas ordenadas, ningún secreto compartido y tu permiso antes de cambiar archivos.", en: "Tidy folders, no shared secrets and your approval before file changes." },
  "org.blankName": { ca: "Nom del nou organisme digital", es: "Nombre del nuevo organismo digital", en: "Name of the new digital organism" },
  "org.blankMission": { ca: "Missió (opcional)", es: "Misión (opcional)", en: "Mission (optional)" },
  "org.blankCreate": { ca: "Crea'l des de zero", es: "Crearlo desde cero", en: "Create from scratch" },
  "org.importTitle": { ca: "Importa una plantilla .9x", es: "Importar una plantilla .9x", en: "Import a .9x template" },
  "org.importIntro": { ca: "Tria un fitxer .9x-template.json o enganxa'n el contingut. S'importen només el nom, la missió i les regles humanes.", es: "Elige un archivo .9x-template.json o pega su contenido. Solo se importan el nombre, la misión y las reglas humanas.", en: "Choose a .9x-template.json file or paste its contents. Only the name, mission and human rules are imported." },
  "org.importFile": { ca: "Fitxer de plantilla .9x", es: "Archivo de plantilla .9x", en: ".9x template file" },
  "org.importPaste": { ca: "O enganxa aquí el contingut de la plantilla", es: "O pega aquí el contenido de la plantilla", en: "Or paste the template contents here" },
  "org.importDo": { ca: "Importa", es: "Importar", en: "Import" },
  "org.perimeter": { ca: "Els organismes digitals viuen només en aquest ordinador. Una plantilla .9x només conté dades (nom, missió i regles humanes), mai programes.", es: "Los organismos digitales viven solo en este ordenador. Una plantilla .9x solo contiene datos (nombre, misión y reglas humanas), nunca programas.", en: "Digital organisms live only on this computer. A .9x template holds only data (name, mission and human rules), never programs." },
  "org.created": { ca: "Organisme digital creat.", es: "Organismo digital creado.", en: "Digital organism created." },
  "org.imported": { ca: "Plantilla .9x importada.", es: "Plantilla .9x importada.", en: ".9x template imported." },
  "org.exported": { ca: "Plantilla .9x exportada.", es: "Plantilla .9x exportada.", en: ".9x template exported." },
  "org.switched": { ca: "Ara fas servir «{nom}».", es: "Ahora usas «{nom}».", en: "You are now using “{nom}”." },
  "org.deleted": { ca: "Organisme digital esborrat.", es: "Organismo digital eliminado.", en: "Digital organism deleted." },
  "org.stateChanged": { ca: "Estat actualitzat.", es: "Estado actualizado.", en: "Status updated." },
  "org.errGeneric": { ca: "No s'ha pogut fer el canvi. Torna-ho a provar.", es: "No se ha podido hacer el cambio. Inténtalo de nuevo.", en: "The change could not be made. Please try again." },
  "org.errSecret": { ca: "No s'ha desat: sembla que conté un secret, un token o una clau.", es: "No se ha guardado: parece que contiene un secreto, un token o una clave.", en: "Not saved: it seems to contain a secret, token or key." },
  "org.errTemplate": { ca: "Aquest fitxer no és una plantilla .9x vàlida.", es: "Este archivo no es una plantilla .9x válida.", en: "This file is not a valid .9x template." },
  "org.errBig": { ca: "La plantilla .9x és massa gran (màxim 64 KiB).", es: "La plantilla .9x es demasiado grande (máximo 64 KiB).", en: "The .9x template is too large (64 KiB maximum)." },
  "org.errLast": { ca: "No es pot esborrar l'últim organisme digital.", es: "No se puede eliminar el último organismo digital.", en: "The last digital organism cannot be deleted." },
  "org.errName": { ca: "Escriu un nom per a l'organisme digital.", es: "Escribe un nombre para el organismo digital.", en: "Enter a name for the digital organism." },
  "org.errLoad": { ca: "No s'han pogut llegir els organismes digitals.", es: "No se han podido leer los organismos digitales.", en: "The digital organisms could not be loaded." },
  "org.pausedNote": { ca: "Aquest organisme digital està pausat o hibernat: els assistents el poden llegir, però no hi poden desar res ni presentar propostes.", es: "Este organismo digital está pausado o hibernado: los asistentes pueden leerlo, pero no pueden guardar nada ni presentar propuestas.", en: "This digital organism is paused or hibernated: assistants can read it, but cannot save anything or submit proposals." },
  "rules.title": { ca: "Regles humanes (només lectura per a la IA)", es: "Reglas humanas (solo lectura para la IA)", en: "Human rules (read-only for AI)" },
  "rules.sub": { ca: "Els assistents connectats sempre llegeixen aquestes regles, però mai no les poden crear, canviar ni esborrar. Només tu les canvies des d'aquí.", es: "Los asistentes conectados siempre leen estas reglas, pero nunca pueden crearlas, cambiarlas ni eliminarlas. Solo tú las cambias desde aquí.", en: "Connected AI assistants always read these rules, but can never create, edit or delete them. Only you change them here." },
  "rules.empty": { ca: "Encara no hi ha cap regla humana en aquest organisme digital.", es: "Todavía no hay ninguna regla humana en este organismo digital.", en: "This digital organism has no human rules yet." },
  "rules.add": { ca: "+ Afegeix una regla humana", es: "+ Añadir una regla humana", en: "+ Add a human rule" },
  "rules.titleField": { ca: "Títol (opcional)", es: "Título (opcional)", en: "Title (optional)" },
  "rules.ruleField": { ca: "Regla", es: "Regla", en: "Rule" },
  "rules.excField": { ca: "Excepció (opcional)", es: "Excepción (opcional)", en: "Exception (optional)" },
  "rules.save": { ca: "Desa la regla", es: "Guardar la regla", en: "Save rule" },
  "rules.remove": { ca: "Treu", es: "Quitar", en: "Remove" },
  "rules.removeConfirm": { ca: "Vols treure aquesta regla humana?", es: "¿Quieres quitar esta regla humana?", en: "Remove this human rule?" },
  "rules.saved": { ca: "Regla humana desada.", es: "Regla humana guardada.", en: "Human rule saved." },
  "rules.removed": { ca: "Regla humana treta.", es: "Regla humana quitada.", en: "Human rule removed." },
  "rules.except": { ca: "Excepció: ", es: "Excepción: ", en: "Exception: " },
  "rules.badge": { ca: "Només lectura per a la IA", es: "Solo lectura para la IA", en: "Read-only for AI" },
};
Object.assign(MSG, ORG_MSG);

function orgActiu() {
  if (!orgDades) return null;
  return (orgDades.organismes || []).find((o) => o.id === orgDades.actiu_id) || (orgDades.organismes || [])[0] || null;
}

function orgErrorText(err) {
  const c = err && err.codi;
  if (c === "secret_detectat") return t("org.errSecret");
  if (c === "plantilla_no_valida") return t("org.errTemplate");
  if (c === "massa_gran" || (err && err.status === 413)) return t("org.errBig");
  if (c === "ultim_organisme") return t("org.errLast");
  return t("org.errGeneric");
}

async function carregaOrganismes() {
  if (orgCarregant) return;
  orgCarregant = true;
  try {
    orgDades = await api("/api/organismes");
  } catch (_) {
    if (!orgDades) orgError = t("org.errLoad");
  }
  orgCarregant = false;
  pintaOrganismes();
}

function estatBadge(estat) {
  const s = el("span", t("org.state." + (estat || "actiu")), "org-estat" + (estat && estat !== "actiu" ? " " + estat : ""));
  return s;
}

function pintaBarraOrganismes() {
  const barra = $("barra-organismes");
  if (!barra) return;
  const o = orgActiu();
  if (!o) { barra.hidden = true; return; }
  barra.hidden = false;
  $("org-nom").textContent = o.nom;
  const b = $("org-estat");
  b.textContent = t("org.state." + o.estat);
  b.className = "org-estat" + (o.estat !== "actiu" ? " " + o.estat : "");
  const sel = $("org-tria");
  if (document.activeElement !== sel) {
    sel.replaceChildren();
    for (const x of orgDades.organismes || []) {
      const op = el("option", x.nom + (x.estat !== "actiu" ? " · " + t("org.state." + x.estat) : ""));
      op.value = x.id;
      op.selected = x.id === o.id;
      sel.append(op);
    }
  }
  sel.hidden = (orgDades.organismes || []).length < 2;
}

async function refrescaDespresOrganisme() {
  memoriaNotes = null;
  await carregaOrganismes();
  await carregaMemoria();
  if (estat) pinta();
}

async function accioOrganisme(fn, okMsg) {
  orgError = "";
  try {
    const r = await fn();
    await refrescaDespresOrganisme();
    if (okMsg) avis(typeof okMsg === "function" ? okMsg(r) : okMsg);
    return r;
  } catch (err) {
    orgError = orgErrorText(err);
  }
  pintaDialegOrganismes();
  pintaReglesHumanes();
  return null;
}

function pintaOrganismes() {
  pintaBarraOrganismes();
  if (orgDialegObert) pintaDialegOrganismes();
  pintaReglesHumanes();
}

function botoOrg(key, cls, fn, vars) {
  return botoT(key, cls, fn, vars);
}

function pintaDialegOrganismes() {
  const cos = $("org-dialeg-cos");
  if (!cos || !orgDades) return;
  const act = document.activeElement;
  const focusId = act && cos.contains(act) ? act.id : "";
  const esborranys = {};
  for (const id of ["org-nou-nom", "org-nou-missio", "org-importa-text"]) {
    const c = document.getElementById(id);
    if (c) esborranys[id] = c.value;
  }
  cos.replaceChildren();
  cos.append(te("p", "org.intro", "org-dialeg-intro"));
  if (orgError) { const p = el("p", orgError, "error org-avis"); p.setAttribute("role", "alert"); cos.append(p); }
  const ul = el("ul", null, "org-llista");
  const tots = orgDades.organismes || [];
  for (const o of tots) {
    const li = el("li", null, "org-item" + (o.id === orgDades.actiu_id ? " actiu" : ""));
    const cap = el("div", null, "org-item-cap");
    const nom = el("span", o.nom, "org-item-nom");
    nom.setAttribute("data-notr", "");
    cap.append(nom, estatBadge(o.estat));
    if (o.id === orgDades.actiu_id) cap.append(te("span", "org.current", "insig-ro"));
    li.append(cap);
    if (o.missio) { const m = el("p", o.missio, "org-item-missio"); m.setAttribute("data-notr", ""); li.append(m); }
    if (orgEdita === o.id) {
      li.append(formulariEdicioOrganisme(o));
    } else if (orgEsborra === o.id) {
      const c = el("div", null, "org-accions");
      c.append(te("span", "org.deleteConfirm", null, { nom: o.nom }));
      c.append(botoOrg("org.deleteYes", "rebutja vora petit", () => { orgEsborra = ""; void accioOrganisme(() => api("/api/organismes/elimina", { id: o.id }), t("org.deleted")); }));
      c.append(botoOrg("org.cancel", "vora petit", () => { orgEsborra = ""; pintaDialegOrganismes(); }));
      li.append(c);
    } else {
      const acc = el("div", null, "org-accions");
      if (o.id !== orgDades.actiu_id) acc.append(botoOrg("org.use", "petit", () => { void accioOrganisme(() => api("/api/organismes/actiu", { id: o.id }), () => t("org.switched", { nom: o.nom })); }));
      if (o.estat === "actiu") {
        acc.append(botoOrg("org.pause", "vora petit", () => { void accioOrganisme(() => api("/api/organismes/estat", { id: o.id, estat: "pausat" }), t("org.stateChanged")); }));
        acc.append(botoOrg("org.hibernate", "vora petit", () => { void accioOrganisme(() => api("/api/organismes/estat", { id: o.id, estat: "hibernat" }), t("org.stateChanged")); }));
      } else {
        acc.append(botoOrg("org.resume", "petit", () => { void accioOrganisme(() => api("/api/organismes/estat", { id: o.id, estat: "actiu" }), t("org.stateChanged")); }));
      }
      acc.append(botoOrg("org.edit", "vora petit", () => { orgEdita = o.id; orgEsborra = ""; pintaDialegOrganismes(); }));
      acc.append(botoOrg("org.export", "vora petit", () => { void exportaPlantilla(o.id); }));
      acc.append(botoOrg("org.exportFull", "vora petit", () => { void exportaOrganismeComplet(o.id); }));
      if (tots.length > 1) acc.append(botoOrg("org.delete", "discret petit", () => { orgEsborra = o.id; pintaDialegOrganismes(); }));
      li.append(acc);
    }
    ul.append(li);
  }
  cos.append(ul);

  const crea = el("section", null, "org-crea");
  crea.append(te("h3", "org.createTitle"), te("p", "org.createIntro", "sub"));
  const pl = el("div", null, "org-plantilles");
  for (const p of orgDades.plantilles || []) {
    const b = el("button", null, "org-plantilla");
    b.type = "button";
    b.append(te("strong", "org.tpl." + p.id), te("span", "org.tplText." + p.id));
    b.onclick = () => { void accioOrganisme(() => api("/api/organismes", { plantilla_id: p.id }), t("org.created")); };
    pl.append(b);
  }
  crea.append(pl);
  const cn = el("div", null, "org-camp");
  const ln = te("label", "org.blankName"); ln.htmlFor = "org-nou-nom";
  const inn = el("input"); inn.id = "org-nou-nom"; inn.type = "text"; inn.maxLength = 80; inn.autocomplete = "off";
  cn.append(ln, inn);
  const cm = el("div", null, "org-camp");
  const lm = te("label", "org.blankMission"); lm.htmlFor = "org-nou-missio";
  const inm = el("input"); inm.id = "org-nou-missio"; inm.type = "text"; inm.maxLength = 280; inm.autocomplete = "off";
  cm.append(lm, inm);
  crea.append(cn, cm);
  const bc = botoOrg("org.blankCreate", "petit", () => {
    const nom = inn.value.trim();
    if (!nom) { orgError = t("org.errName"); pintaDialegOrganismes(); return; }
    void accioOrganisme(() => api("/api/organismes", { nom, missio: inm.value.trim() }), t("org.created")).then((r) => { if (r) { inn.value = ""; inm.value = ""; pintaDialegOrganismes(); } });
  });
  const gb = el("div", null, "org-accions"); gb.append(bc);
  crea.append(gb);
  cos.append(crea);

  const imp = el("section", null, "org-crea org-importa-bloc");
  imp.append(te("h3", "org.importTitle"), te("p", "org.importIntro", "sub"));
  const fi = el("div", null, "org-importa");
  const lf = te("label", "org.importFile"); lf.htmlFor = "org-importa-fitxer";
  const inf = el("input"); inf.id = "org-importa-fitxer"; inf.type = "file"; inf.accept = ".json,application/json";
  inf.onchange = async () => {
    const f = inf.files && inf.files[0];
    if (!f) return;
    if (f.size > 2 * 1024 * 1024) { orgError = t("org.errBig"); pintaDialegOrganismes(); return; }
    const text = await f.text();
    void importaPlantilla(text);
  };
  fi.append(lf, inf);
  imp.append(fi);
  const cp = el("div", null, "org-camp");
  const lp = te("label", "org.importPaste"); lp.htmlFor = "org-importa-text";
  const tx = el("textarea"); tx.id = "org-importa-text"; tx.rows = 4;
  cp.append(lp, tx);
  imp.append(cp);
  const bi = botoOrg("org.importDo", "vora petit", () => { void importaPlantilla(tx.value); });
  const gi = el("div", null, "org-accions"); gi.append(bi);
  imp.append(gi);
  imp.append(te("p", "org.perimeter", "meta"));
  cos.append(imp);

  for (const [id, v] of Object.entries(esborranys)) { const c = document.getElementById(id); if (c && !c.value) c.value = v; }
  if (focusId && document.getElementById(focusId)) document.getElementById(focusId).focus();
}

async function importaPlantilla(text) {
  text = String(text || "").trim();
  if (!text) { orgError = t("org.errTemplate"); pintaDialegOrganismes(); return; }
  if (new Blob([text]).size > 2 * 1024 * 1024) { orgError = t("org.errBig"); pintaDialegOrganismes(); return; }
  let obj;
  try { obj = JSON.parse(text); } catch (_) { orgError = t("org.errTemplate"); pintaDialegOrganismes(); return; }
  const r = await accioOrganisme(() => api("/api/organismes/importa", obj), t("org.imported"));
  if (r) { const c = $("org-importa-text"); if (c) c.value = ""; }
}

async function exportaOrganismeComplet(id) {
  orgError = "";
  try {
    const r = await fetch("/api/organismes/exporta-complet?id=" + encodeURIComponent(id));
    if (!r.ok) {
      const j = await r.json().catch(() => ({}));
      const err = new Error(j.error || "error"); err.codi = j.codi || ""; err.status = r.status;
      throw err;
    }
    const blob = await r.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = id + ".9x.json";
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 2000);
    avis(t("org.exportedFull"));
  } catch (err) {
    orgError = orgErrorText(err);
    pintaDialegOrganismes();
  }
}

async function exportaPlantilla(id) {
  orgError = "";
  try {
    const r = await fetch("/api/organismes/exporta?id=" + encodeURIComponent(id));
    if (!r.ok) {
      const j = await r.json().catch(() => ({}));
      const err = new Error(j.error || "error"); err.codi = j.codi || ""; err.status = r.status;
      throw err;
    }
    const blob = await r.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = id + ".9x-template.json";
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 2000);
    avis(t("org.exported"));
  } catch (err) {
    orgError = orgErrorText(err);
    pintaDialegOrganismes();
  }
}

function obreDialegOrganismes() {
  orgDialegObert = true;
  orgDialegTorna = document.activeElement;
  orgError = "";
  orgEsborra = "";
  $("org-dialeg").hidden = false;
  if (!orgDades) void carregaOrganismes();
  pintaDialegOrganismes();
  $("org-dialeg-titol").focus();
}

function tancaDialegOrganismes() {
  orgDialegObert = false;
  $("org-dialeg").hidden = true;
  if (orgDialegTorna && orgDialegTorna.focus) orgDialegTorna.focus();
}

// ---------- Regles humanes (read-only per a la IA) dins la pestanya Memòria ----------
function pintaReglesHumanes() {
  const fm = $("f-memoria");
  if (!fm) return;
  const antic = fm.querySelector(".regles-humanes");
  const o = orgActiu();
  if (!o) { if (antic) antic.remove(); return; }
  const act = document.activeElement;
  const dins = antic && act && antic.contains(act) ? act.id : "";
  const vals = {};
  if (antic) for (const id of ["regla-titol", "regla-text", "regla-excepcio"]) { const c = document.getElementById(id); if (c) vals[id] = c.value; }
  const card = el("section", null, "regles-humanes");
  card.setAttribute("aria-labelledby", "regles-titol");
  const h = te("h3", "rules.title"); h.id = "regles-titol";
  card.append(h, te("p", "rules.sub", "sub"));
  if (o.estat !== "actiu") card.append(te("p", "org.pausedNote", "sub"));
  const regles = o.regles_humanes || [];
  if (!regles.length) card.append(te("p", "rules.empty", "suau"));
  else {
    const ul = el("ul", null, "regles-llista");
    for (const r of regles) {
      const li = el("li", null, "regla-humana");
      const tx = el("div", null, "regla-text");
      tx.setAttribute("data-notr", "");
      if (r.titol) tx.append(el("span", r.titol, "regla-titol"));
      tx.append(document.createTextNode(r.regla));
      if (r.excepcio) tx.append(el("span", t("rules.except") + r.excepcio, "regla-exc"));
      li.append(tx);
      if (orgReglaEsborra === r.id) {
        const g = el("div", null, "org-accions");
        g.append(te("span", "rules.removeConfirm"));
        g.append(botoOrg("rules.remove", "rebutja vora petit", () => { orgReglaEsborra = ""; void accioOrganisme(() => api("/api/organismes/regles", { organisme: o.id, accio: "esborra", id: r.id }), t("rules.removed")); }));
        g.append(botoOrg("org.cancel", "vora petit", () => { orgReglaEsborra = ""; pintaReglesHumanes(); }));
        li.append(g);
      } else {
        const b = botoOrg("rules.remove", "discret petit", () => { orgReglaEsborra = r.id; pintaReglesHumanes(); });
        b.setAttribute("aria-label", t("rules.remove") + ": " + (r.titol || r.regla));
        li.append(b);
      }
      ul.append(li);
    }
    card.append(ul);
  }
  if (orgReglaForm) {
    const f = el("form", null, "regla-form");
    f.noValidate = true;
    const camps = [["regla-titol", "rules.titleField", 80, false], ["regla-text", "rules.ruleField", 500, true], ["regla-excepcio", "rules.excField", 300, false]];
    for (const [id, key, max, area] of camps) {
      const c = el("div", null, "org-camp");
      const l = te("label", key); l.htmlFor = id;
      const i = el(area ? "textarea" : "input"); i.id = id; i.maxLength = max; if (!area) i.type = "text"; if (area) i.rows = 2;
      i.autocomplete = "off";
      if (vals[id]) i.value = vals[id];
      c.append(l, i);
      f.append(c);
    }
    const g = el("div", null, "org-accions");
    const desa = te("button", "rules.save", "boto petit"); desa.type = "submit";
    g.append(desa, botoOrg("org.cancel", "vora petit", () => { orgReglaForm = false; pintaReglesHumanes(); }));
    f.append(g);
    f.onsubmit = (ev) => {
      ev.preventDefault();
      const regla = ($("regla-text").value || "").trim();
      if (!regla) { $("regla-text").focus(); return; }
      orgReglaForm = false;
      void accioOrganisme(() => api("/api/organismes/regles", { organisme: o.id, accio: "crea", titol: ($("regla-titol").value || "").trim(), regla, excepcio: ($("regla-excepcio").value || "").trim() }), t("rules.saved"));
    };
    card.append(f);
  } else {
    const g = el("div", null, "org-accions");
    g.append(botoOrg("rules.add", "vora petit", () => { orgReglaForm = true; orgReglaEsborra = ""; pintaReglesHumanes(); const i = $("regla-text"); if (i) i.focus(); }));
    card.append(g);
  }
  if (antic) antic.replaceWith(card); else fm.prepend(card);
  if (dins && document.getElementById(dins)) document.getElementById(dins).focus();
}

const pintaMemoriaOrg = pintaMemoriaNova;
pintaMemoriaNova = function () {
  // v0.03.1: si es repinta la memòria, la targeta de regles humanes es
  // treu amb ella; conserva el que s'hi estava escrivint i el focus.
  const fm = $("f-memoria");
  const card = fm && fm.querySelector(".regles-humanes");
  const desat = {};
  let focus = "";
  if (card) {
    for (const id of ["regla-titol", "regla-text", "regla-excepcio"]) { const c = document.getElementById(id); if (c && card.contains(c)) desat[id] = c.value; }
    const act = document.activeElement;
    if (act && card.contains(act)) focus = act.id;
  }
  pintaMemoriaOrg();
  pintaReglesHumanes();
  if (card && fm) {
    for (const [id, v] of Object.entries(desat)) { const c = document.getElementById(id); if (c && !c.value) c.value = v; }
    if (focus && document.getElementById(focus)) document.getElementById(focus).focus();
  }
};

const pintaOrg = pinta;
pinta = function () {
  pintaOrg();
  pintaBarraOrganismes();
  // v0.03.1: el refresc periòdic no repinta el diàleg d'organismes ni les
  // regles humanes mentre la persona hi interactua (focus, formulari,
  // confirmació). Les accions de la persona repinten directament.
  if (orgDades && organismeInteraccioOberta()) {
    if (canviPendentInteraccio()) orgPendentPintar = true;
    return;
  }
  if (orgDialegObert) pintaDialegOrganismes();
  pintaReglesHumanes();
};

function canviPendentInteraccio() { return orgDialegObert || orgReglaForm || !!orgReglaEsborra; }

window.addEventListener("DOMContentLoaded", () => {
  const tria = $("org-tria");
  if (tria) tria.onchange = () => { const id = tria.value; void accioOrganisme(() => api("/api/organismes/actiu", { id })); };
  const b = $("b-organismes");
  if (b) b.onclick = () => obreDialegOrganismes();
  const c = $("org-tanca");
  if (c) c.onclick = () => tancaDialegOrganismes();
  const d = $("org-dialeg");
  if (d) d.addEventListener("click", (ev) => { if (ev.target === d) tancaDialegOrganismes(); });
  document.addEventListener("keydown", (ev) => { if (ev.key === "Escape" && orgDialegObert) tancaDialegOrganismes(); });
  void carregaOrganismes();
});
