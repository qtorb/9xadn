const $ = i => document.getElementById(i);
let font = null, E0 = null, quants = 25, tot = false, publics = false, segur = null;
const TREBALL = ["mira", "troba", "missatge"];
const enviant = new Set();
const VERB = { mira: "Ha mirat", troba: "Ha trobat", neix: "Neix un fill", missatge: "Ha avisat", obre_issue: "Ha obert una incidència", obre_pr: "Ha proposat un canvi", canvia_model: "Ha canviat de model", relleu: "Ha agafat el relleu", desfa: "Ha desfet" };
const ORD = { crea: "Activar l'organisme", porta: "Canviar una porta", permis: "Canviar un permís", pausa: "Pausar", repren: "Reprendre", retira: "Retirar", desfes: "Desfer" };

function el(t, c, txt) { const n = document.createElement(t); if (c) n.className = c; if (txt != null) n.textContent = String(txt); return n; }
function enllac(u, txt) { if (typeof u !== "string" || !u.startsWith("https://")) return null; const a = el("a", "", txt); a.href = u; a.target = "_blank"; a.rel = "noopener noreferrer"; return a; }
function quan(s) { const d = new Date(s); return isNaN(d) ? "" : d.toLocaleString("ca", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" }); }
function boto(txt, fer, cl) { const b = el("button", cl || "t", txt); b.type = "button"; b.addEventListener("click", fer); return b; }

// «qtorb/x», «github.com/qtorb/x», «domini.com» → identificador del territori
function lloc(s) {
  s = s.trim().replace(/^https?:\/\//i, "").replace(/^www\./i, "").replace(/[/?#]+$/, "");
  const g = s.replace(/^github\.com\//i, "").replace(/\.git$/, "");
  if (/^github\.com\//i.test(s) || !/^[^/]*\./.test(s)) return /^[\w-]+\/[\w.-]+$/.test(g) ? "github:" + g : null;
  return /^[a-z0-9-]+(\.[a-z0-9-]+)+$/i.test(s) ? "web:" + s.toLowerCase() : null;
}
const pendent = (tipus, obj) => E0 && E0.ordres.find(o => o.estat === "pendent" && [].concat(tipus).includes(o.tipus) && (obj == null || o.objectiu === obj));

async function ordre(tipus, objectiu, dades, on) {
  const clau = tipus + objectiu; if (enviant.has(clau) || pendent(tipus, objectiu)) return false;
  enviant.add(clau); $(on).textContent = "";
  try {
    await font.ordre({ id: Date.now().toString(36) + "-" + Math.random().toString(36).slice(2, 8), quan: new Date().toISOString(), tipus, objectiu, dades: dades || {}, estat: "pendent", resposta: "" });
    return true;
  } catch (x) { $(on).textContent = "No s'ha pogut desar l'ordre. Torna-ho a provar."; return false; }
  finally { enviant.delete(clau); }
}
// Els passos que no es desfan demanen un segon toc.
function dosTocs(clau, txt, conf, fer) {
  return boto(segur === clau ? conf : txt, () => { if (segur === clau) { segur = null; fer(); } else { segur = clau; pinta(); } });
}
function buit(n, txt) { n.append(el("div", "buit", txt)); }

function pinta() {
  const e = E0; if (!e) return;
  const c = e.colonia, crea = pendent("crea");
  $("espera").hidden = true; $("neix").hidden = !!(c || crea); $("col").hidden = !(c || crea);
  $("noticia").textContent = c && c.actualitzat ? "Última notícia: " + quan(c.actualitzat) : "";
  if (!c && !crea) {
    const r = e.ordres[0]; if (r && r.tipus === "crea" && r.estat === "refusada") $("ecrea").textContent = "No s'ha pogut activar: " + (r.resposta || "sense motiu");
    return;
  }
  const nom = id => { const m = e.membres.find(x => x.id === id); return !m ? id || "" : m.mare ? m.nom : "Principal"; };
  const on = id => (e.territori.find(t => t.id === id) || {}).nom || String(id || "").replace(/^\w+:/, "");
  const curt = r => String(r).replace(/^[^/]*\//, "");
  const viva = c && c.estat === "activa", pp = c && pendent(["pausa", "repren"], c.id);
  $("estat").className = "xip" + (viva ? " viu" : "");
  $("estat").textContent = !c ? "Activació demanada" : pp ? (pp.tipus === "pausa" ? "Pausa demanada" : "Represa demanada") : viva ? "Activa" : "En pausa";
  $("proposit").textContent = c ? c.proposit : crea.dades.proposit;
  const vius = e.membres.filter(m => m.estat !== "retirat").length, obre = e.fets.filter(f => f.tipus === "obre_issue" || f.tipus === "obre_pr").length;
  $("resum").textContent = c ? [vius + (vius === 1 ? " membre" : " membres"), e.territori.length + (e.territori.length === 1 ? " lloc" : " llocs"), obre + (obre === 1 ? " acció oberta" : " accions obertes")].join(" · ") : "Comença per " + on(crea.objectiu) + ". Encara no ha arrencat.";
  $("sol").hidden = !c || e.membres.some(m => m.seguent);
  $("bpausa").hidden = !c; $("bpausa").disabled = !!pp;
  $("bpausa").textContent = viva ? "Pausa-ho tot" : "Reprèn";

  const F = $("fets"); F.replaceChildren();
  if (!e.fets.length) buit(F, "Encara no ha fet res.");
  const fets = e.fets.filter(f => tot || !TREBALL.includes(f.tipus)).sort((a, b) => a.quan < b.quan ? 1 : a.quan > b.quan ? -1 : 0);
  $("btot").hidden = !e.fets.some(f => TREBALL.includes(f.tipus)); $("btot").textContent = tot ? "Amaga les troballes i els avisos" : "Mostra també què ha trobat i s'han dit";
  for (const f of fets.slice(0, quants)) {
    const n = el("article", "it"), cap = el("div", "cap");
    cap.append(el("span", "", quan(f.quan)), el("span", "", nom(f.membre)), el("span", "", f.tipus === "neix" && c && f.membre === c.id ? "S'ha activat" : (VERB[f.tipus] || f.tipus) + (f.per_a ? " " + nom(f.per_a) : "")));
    n.append(cap, el("h3", "", f.tipus === "neix" && c && f.membre !== c.id ? "Cuida " + String(f.titol).split(" ").map(curt).join(", ") : f.titol)); if (/\s/.test(f.motiu || "")) n.append(el("p", "", f.motiu));
    const l = el("div", "links"), a = enllac(f.url, "Obre-ho"); if (a) l.append(a);
    (f.proves || []).filter(u => u !== f.url).forEach((u, i) => { const p = enllac(u, "Prova " + (i + 1)); if (p) l.append(p); });
    if (f.desfer === "fet") l.append(el("span", "s", "Desfet"));
    else if (f.desfer === "demanat" || pendent("desfes", f.id)) l.append(el("span", "s", "Desfer demanat"));
    else if (f.desfer === "disponible") l.append(dosTocs("d" + f.id, "Desfés", "Segur? Desfés-ho", () => ordre("desfes", f.id, {}, "eg")));
    else if (["obre_issue", "obre_pr"].includes(f.tipus)) l.append(el("span", "s", "No es pot desfer"));
    if (l.childNodes.length) n.append(l); F.append(n);
  }
  $("mes").hidden = fets.length <= quants;

  const M = $("membres"); M.replaceChildren();
  if (!e.membres.length) buit(M, "Encara no n'hi ha cap.");
  for (const m of [...e.membres].sort((a, b) => (a.mare ? 1 : 0) - (b.mare ? 1 : 0) || (a.estat === "retirat") - (b.estat === "retirat"))) {
    const n = el("article", "it" + (m.mare ? " fill" : "")), cap = el("div", "cap");
    cap.append(el("span", "", m.mare ? "Fill" : "Cobreix tot el territori"), el("span", "", { actiu: "Actiu", pausat: "En pausa", retirat: "Retirat" }[m.estat] || m.estat));
    n.append(cap, el("h3", "", nom(m.id))); if (m.habitat && m.habitat.length) n.append(el("p", "", "Cuida " + [].concat(m.habitat).map(curt).join(", ")));
    if (m.criteri && !(c && m.criteri === c.proposit)) n.append(el("p", "", m.criteri));
    const d = [m.maquina, m.model, m.ultim && "últim cop " + quan(m.ultim), m.estat === "actiu" && m.seguent && "torna " + quan(m.seguent)].filter(Boolean).join(" · ");
    if (d) n.append(el("p", "s", d));
    if (m.mare && m.estat !== "retirat") {
      const l = el("div", "links"), p = pendent(["pausa", "repren", "retira"], m.id);
      if (p) l.append(el("span", "s", ORD[p.tipus] + ": demanat"));
      else l.append(boto(m.estat === "pausat" ? "Reprèn" : "Pausa", () => ordre(m.estat === "pausat" ? "repren" : "pausa", m.id, {}, "eg")), dosTocs("r" + m.id, "Retira'l", "Segur? Retira'l", () => ordre("retira", m.id, {}, "eg")));
      n.append(l);
    }
    M.append(n);
  }

  const T = $("territori"); T.replaceChildren();
  const decidir = t => t.porta === "trobada" && t.public === false, rang = t => decidir(t) ? 0 : { oberta: 1, trobada: 2, tancada: 3 }[t.porta];
  if (!e.territori.length) buit(T, "Encara no ha explorat res.");
  const nomes = t => t.porta === "trobada" && !decidir(t), np = e.territori.filter(nomes).length;
  $("bpub").hidden = !np; $("bpub").textContent = publics ? "Amaga els públics" : "Mostra " + np + " llocs públics que només llegeix";
  for (const t of e.territori.filter(t => publics || !nomes(t)).sort((a, b) => rang(a) - rang(b) || String(a.nom).localeCompare(b.nom))) {
    const n = el("article", "it"), cap = el("div", "cap"), actua = t.porta === "oberta" && t.permis === "actuar";
    cap.append(el("span", "", t.tipus), el("span", "", t.porta === "oberta" ? (actua ? "Hi pot actuar" : t.public ? "Públic: només hi llegeix" : "Només hi llegeix") : t.porta === "tancada" ? "Porta tancada" : decidir(t) ? "Privat: decideix tu" : "Públic: només hi llegeix"));
    const h = el("h3"), a = enllac(t.url, t.nom); h.append(a || t.nom); n.append(cap, h); if (t.motiu) n.append(el("p", "s", t.motiu));
    const l = el("div", "links"), p = pendent(["porta", "permis"], t.id);
    if (p) l.append(el("span", "s", "Canvi demanat"));
    else {
      if (decidir(t) || t.porta === "tancada") l.append(boto(t.public === false ? "Obre i deixa'l actuar" : "Obre la porta", () => ordre("porta", t.id, { porta: "oberta" }, "eg")));
      if (t.porta !== "tancada") l.append(boto("Tanca", () => ordre("porta", t.id, { porta: "tancada" }, "eg")));
    }
    n.append(l); T.append(n);
  }

  const O = $("ordres"); O.replaceChildren(); $("sord").hidden = !e.ordres.length;
  for (const o of e.ordres.slice(0, 8)) {
    const n = el("div", "it"), cap = el("div", "cap");
    cap.append(el("span", "", quan(o.quan)), el("span", "", { pendent: "Pendent", feta: "Feta", refusada: "Refusada" }[o.estat] || o.estat));
    const f = e.fets.find(x => x.id === o.objectiu), m = e.membres.find(x => x.id === o.objectiu);
    n.append(cap, el("div", "", ORD[o.tipus] + (c && o.objectiu === c.id ? " tota la colònia" : ": " + (f ? f.titol : m ? m.nom : on(o.objectiu)))));
    if (o.resposta) n.append(el("p", "s", o.resposta)); O.append(n);
  }
}

$("fcrea").addEventListener("submit", async ev => {
  ev.preventDefault(); const id = lloc($("ini").value), p = $("prop").value.trim();
  if (!p) { $("ecrea").textContent = "Falta el propòsit."; return; }
  if (!id) { $("ecrea").textContent = "Escriu el repositori així: qtorb/masover_lite"; return; }
  $("bcrea").disabled = true; await ordre("crea", id, { proposit: p, inici: id }, "ecrea"); $("bcrea").disabled = false;
});
$("fporta").addEventListener("submit", async ev => {
  ev.preventDefault(); const id = lloc($("nova").value);
  if (!id) { $("eporta").textContent = "Escriu usuari/repo o un domini."; return; }
  if (await ordre("porta", id, { porta: "oberta" }, "eporta")) $("nova").value = "";
});
$("bpausa").addEventListener("click", () => ordre(E0.colonia.estat === "activa" ? "pausa" : "repren", E0.colonia.id, {}, "eg"));
$("btot").addEventListener("click", () => { tot = !tot; pinta(); });
$("bpub").addEventListener("click", () => { publics = !publics; pinta(); });
$("mes").addEventListener("click", () => { quants += 25; pinta(); });

const mort = txt => { if (!E0) $("espera").firstElementChild.textContent = txt; else $("noticia").textContent = "Sense connexió amb la colònia"; };
const rellotge = setTimeout(() => mort("La colònia no respon. Torna a obrir la pàgina."), 12000);
obreFont(e => { clearTimeout(rellotge); E0 = e; pinta(); }, () => { clearTimeout(rellotge); mort("No s'ha pogut llegir la colònia."); })
  .then(f => { font = f; if (!f) { clearTimeout(rellotge); mort("Cal entrar amb el teu compte per veure la colònia."); } })
  .catch(() => { clearTimeout(rellotge); mort("No s'ha pogut obrir la colònia."); });
