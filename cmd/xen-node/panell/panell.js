"use strict";
const $ = (id) => document.getElementById(id);

function el(tag, text, cls) {
  const e = document.createElement(tag);
  if (text !== undefined && text !== null) e.textContent = String(text);
  if (cls) e.className = cls;
  return e;
}

async function api(path, body) {
  const opt = body === undefined ? {} : { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) };
  const r = await fetch(path, opt);
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || ("error " + r.status));
  return j;
}

function mida(b) {
  b = Number(b) || 0;
  if (b < 1024) return b + " B";
  if (b < 1024 * 1024) return (b / 1024).toFixed(1) + " KB";
  return (b / (1024 * 1024)).toFixed(1) + " MB";
}

function missatge(t) { $("missatge").textContent = t; }

function pinta(e) {
  $("subtitol").textContent = "Protocol de Brots .9x · " + e.node;
  $("c-node").textContent = e.node;
  $("c-prop").textContent = e.propietari;
  const c = $("c-cadena");
  c.textContent = e.cadena;
  c.className = "badge " + e.cadena;
  $("c-entrades").textContent = e.entrades_registre;
  $("c-pols").textContent = e.darrer_pols || "cap encara";
  $("aturada").hidden = !e.aturat;
  $("b-atura").hidden = !!e.aturat;

  const nodes = $("nodes");
  nodes.replaceChildren();
  for (const n of e.nodes || []) {
    const li = el("li");
    li.append(el("strong", n.id + (n.local ? " (aquest node)" : "")), el("span", " · " + n.classe, "meta"));
    if (n.organs && n.organs.length) li.append(el("div", "òrgans: " + n.organs.join(", "), "meta"));
    nodes.append(li);
  }
  if (!nodes.children.length) nodes.append(el("li", "cap node", "meta"));

  const p = $("pendents");
  p.replaceChildren();
  for (const s of e.aprovacions_pendents || []) {
    const li = el("li");
    li.append(el("div", s.cuc_id + " demana " + s.tipus + " a " + s.desti_id));
    li.append(el("div", s.id + " · caduca el dia " + s.caducitat_dia + (s.aprovada ? " · aprovada, pendent d'executar" : ""), "meta"));
    if (s.fitxers) {
      const f = s.fitxers;
      li.append(el("div", "Còpia de fitxers: " + f.fitxers + (f.fitxers === 1 ? " fitxer" : " fitxers") + ", " + mida(f.bytes) + ". No es copia res fins que ho aprovis."));
      const ul = el("ul", null, "rutes");
      for (const x of f.mostra || []) ul.append(el("li", x.ruta + " · " + mida(x.mida) + (x.substitueix ? " · substitueix la versió del destí" : " · nou")));
      if (f.fitxers > (f.mostra || []).length) ul.append(el("li", "… i " + (f.fitxers - f.mostra.length) + " més", "meta"));
      li.append(ul);
    }
    if (!s.aprovada) {
      const a = el("button", "Aprova");
      a.onclick = () => accio(() => api("/api/aprova", { solicitud: s.id, decisio: "aprova" }), "Sol·licitud aprovada");
      const d = el("button", "Denega", "secundari");
      d.onclick = () => accio(() => api("/api/aprova", { solicitud: s.id, decisio: "denega" }), "Sol·licitud denegada");
      li.append(a, d);
    }
    p.append(li);
  }
  if (!p.children.length) p.append(el("li", "cap aprovació pendent", "meta"));

  const fx = e.fitxers;
  $("sec-fitxers").hidden = !fx;
  if (fx) {
    $("f-origen").textContent = fx.origen;
    $("f-desti").textContent = fx.desti;
    $("f-brot").textContent = e.aturat ? "cap: la colònia està aturada" : (fx.brot_actiu || "cap encara");
    const c = $("f-copies");
    c.replaceChildren();
    for (const k of fx.ultimes_copies || []) {
      const li = el("li");
      li.append(el("div", k.copiats + (k.copiats === 1 ? " fitxer copiat" : " fitxers copiats") + (k.saltats ? ", " + k.saltats + " saltats perquè havien canviat" : "") + " · " + mida(k.bytes)));
      li.append(el("div", k.quan + " · brot " + k.brot, "meta"));
      if (k.rutes && k.rutes.length) li.append(el("div", k.rutes.join(", "), "meta"));
      c.append(li);
    }
    if (!c.children.length) c.append(el("li", "cap còpia encara", "meta"));
  }

  const parts = Object.entries(e.brots_per_estat || {}).map(([k, v]) => k + ": " + v);
  $("per-estat").textContent = parts.join(" · ");
  const b = $("brots");
  b.replaceChildren();
  for (const br of e.brots || []) {
    const li = el("li");
    const badge = el("span", br.estat, "badge " + br.estat);
    li.append(badge, document.createTextNode(" "), el("strong", br.proposit));
    li.append(el("div", br.id + " · pare " + br.pare_id + " · profunditat " + br.profunditat + " · " + br.direccio, "meta"));
    li.append(el("div", br.node_origen + " → " + br.node_desti + " · TTL " + br.ttl_dies + " dies (caduca el dia " + br.caduca_dia + ")", "meta"));
    if (br.coneixement && br.coneixement.length) {
      li.append(el("div", "memòria: " + br.coneixement.map((k) => k.desti_id + " = " + k.resum_estat).join("; "), "meta"));
    }
    if (br.motiu) li.append(el("div", br.motiu, "meta"));
    b.append(li);
  }
  if (!b.children.length) b.append(el("li", "cap brot", "meta"));
}

async function refresca() {
  try { pinta(await api("/api/estat")); } catch (err) { missatge("No s'ha pogut llegir l'estat: " + err.message); }
}

async function accio(fn, ok) {
  try { await fn(); missatge(ok); } catch (err) { missatge("Error: " + err.message); }
  await refresca();
}

window.addEventListener("DOMContentLoaded", () => {
  $("b-pols").onclick = () => accio(() => api("/api/pols", {}), "Pols fet");
  $("b-atura").onclick = () => {
    if (confirm("Aturar tota la colònia a tots els nodes personals?")) accio(() => api("/api/atura-tot", {}), "Ordre d'aturada global publicada");
  };
  $("b-repren").onclick = () => {
    if (confirm("Reprendre la colònia? Els brots aturats no es reactiven.")) accio(() => api("/api/repren", {}), "Colònia represa");
  };
  refresca();
  setInterval(refresca, 5000);
});
