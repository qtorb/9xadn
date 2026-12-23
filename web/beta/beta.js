// Beta pública: la pàgina que fa anar el motor (cmd/xen-navegador, WASM).
//
// Només es connecta amb el mateix origen (per baixar el motor) i amb
// api.github.com. El registre es desa a l'IndexedDB d'aquest navegador. Els
// títols dels issues i les PR són text no fiable: entren sempre amb
// textContent, mai com a HTML.
"use strict";

(() => {
  const $ = (id) => document.getElementById(id);
  const MAX = 8; // files de «Què ha mirat» abans de «més»

  function el(tag, attrs, ...kids) {
    const n = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v === undefined || v === null || v === false) continue;
      if (k === "class") n.className = v;
      else if (k === "click") n.addEventListener("click", v);
      else n.setAttribute(k, v === true ? "" : String(v));
    }
    for (const c of kids.flat()) if (c !== undefined && c !== null && c !== false) n.append(c instanceof Node ? c : document.createTextNode(String(c)));
    return n;
  }

  // Només https://github.com.
  function github(u) {
    try {
      const x = new URL(u);
      return x.protocol === "https:" && x.hostname === "github.com" && !x.username && !x.password && !x.port ? x.href : null;
    } catch {
      return null;
    }
  }
  const enllac = (u, text) => {
    const h = github(u);
    return h ? el("a", { href: h, target: "_blank", rel: "noopener noreferrer" }, text) : el("b", {}, text);
  };

  // ---- Idioma ----
  const PAGINES = {
    ca: { inici: "/ca/", com: "/ca/com-funciona/", estat: "/ca/estat/", priv: "/ca/privacitat/" },
    es: { inici: "/es/", com: "/es/como-funciona/", estat: "/es/estado/", priv: "/es/privacidad/" },
    en: { inici: "/en/", com: "/en/how-it-works/", estat: "/en/status/", priv: "/en/privacy/" },
  };
  let lang = "en", T = TEXTOS.en;
  let ocupat = false, desat = null, vista = null, missatge = null, sensePersistir = false, canviat = false;

  function triaIdioma() {
    const q = new URLSearchParams(location.search).get("l");
    let guardat = null;
    try { guardat = localStorage.getItem("9x-beta-l"); } catch {}
    for (const l of [q, guardat, ...(navigator.languages || [])]) {
      const c = String(l || "").slice(0, 2).toLowerCase();
      if (Object.hasOwn(TEXTOS, c)) return c;
    }
    return "en";
  }
  function posaIdioma(l) {
    lang = l;
    T = TEXTOS[l];
    document.documentElement.lang = l;
    for (const n of document.querySelectorAll("[data-t]")) n.textContent = T[n.dataset.t];
    for (const n of document.querySelectorAll("[data-href]")) n.href = PAGINES[l][n.dataset.href];
    for (const n of document.querySelectorAll("[data-l]")) n.setAttribute("aria-pressed", String(n.dataset.l === l));
    $("inici").href = PAGINES[l].inici;
    $("repo").placeholder = T.ph;
    diu(missatge);
    if (vista) pinta();
  }

  // diu escriu l'estat; el missatge és una funció perquè canviï amb l'idioma.
  function diu(f) {
    missatge = f;
    $("estat").textContent = f ? f() : "";
  }
  function diuError(codi, reset) {
    diu(() => {
      if (codi !== "limit") return T.err[codi] || T.err.intern;
      const d = new Date(Number(reset) * 1000);
      return T.err.limit(reset && !Number.isNaN(d.getTime()) ? d.toLocaleTimeString(lang, { hour: "2-digit", minute: "2-digit" }) : "");
    });
  }

  // ---- Registre, a l'IndexedDB ----
  function db() {
    return new Promise((ok, ko) => {
      const r = indexedDB.open("9xadn-beta", 1);
      r.onupgradeneeded = () => r.result.createObjectStore("registre");
      r.onsuccess = () => ok(r.result);
      r.onerror = r.onblocked = () => ko(r.error);
    });
  }
  async function magatzem(mode, fes) {
    const d = await db();
    try {
      return await new Promise((ok, ko) => {
        const tx = d.transaction("registre", mode);
        const r = fes(tx.objectStore("registre"));
        tx.oncomplete = () => ok(r.result);
        tx.onerror = tx.onabort = () => ko(tx.error);
      });
    } finally {
      d.close();
    }
  }
  const llegeix = () => magatzem("readonly", (s) => s.get("actual"));
  // desa escriu només si el registre desat encara és el que tenia aquesta
  // pestanya: si una altra l'ha canviat o esborrat, no el trepitja i torna false.
  async function desa(x) {
    let igual = sensePersistir;
    try {
      await magatzem("readwrite", (s) => {
        const r = s.get("actual");
        r.onsuccess = () => {
          igual ||= (r.result || null) === desat;
          if (igual) s.put(x, "actual");
        };
        return r;
      });
      if (!igual) return false;
      sensePersistir = false;
    } catch {
      sensePersistir = true;
    }
    desat = x;
    return true;
  }

  // ---- Motor ----
  let motorP = null;
  async function bytes() {
    // A la vista prèvia d'un sol fitxer, el motor ve dins de la pàgina.
    const dins = $("motor-b64");
    const raw = dins
      ? Uint8Array.from(atob(dins.textContent.trim()), (c) => c.charCodeAt(0))
      : await fetch("motor.wasm.gz", { credentials: "omit" }).then(async (r) => {
          if (!r.ok) throw new Error("motor");
          return new Uint8Array(await r.arrayBuffer());
        });
    // Alguns servidors ja el donen descomprimit.
    if (raw[0] !== 0x1f || raw[1] !== 0x8b) return raw;
    return new Response(new Blob([raw]).stream().pipeThrough(new DecompressionStream("gzip"))).arrayBuffer();
  }
  function motor() {
    motorP ||= (async () => {
      const go = new Go();
      const { instance } = await WebAssembly.instantiate(await bytes(), go.importObject);
      await new Promise((ok, ko) => {
        window.motorAPunt = ok;
        go.run(instance).then(() => { motorP = null; ko(new Error("motor")); }, ko);
      });
      return window.motor;
    })().catch((e) => {
      motorP = null;
      throw e;
    });
    return motorP;
  }

  // crida fa una operació del motor, desa el registre nou i pinta.
  async function crida(nom, args, text, persisteix) {
    if (ocupat || canviat) return false;
    ocupat = true;
    $("b-mira").disabled = $("b-continua").disabled = true;
    try {
      diu(() => T.carregant);
      let m;
      try {
        m = await motor();
      } catch {
        diuError("motor");
        return false;
      }
      diu(text);
      const r = JSON.parse(await m[nom](...args));
      if (r.error) {
        diuError(r.error, r.reset);
        return false;
      }
      if (persisteix && !(await desa(r.desat))) {
        canviat = true;
        diu(() => T.err.pestanya);
        $("b-recarrega").hidden = false;
        return false;
      }
      vista = r.vista;
      diu(null);
      pinta();
      return true;
    } catch {
      diuError("intern");
      return false;
    } finally {
      ocupat = false;
      $("b-mira").disabled = $("b-continua").disabled = false;
    }
  }

  // ---- Resultat ----
  const data = (s) => new Date(s + "T00:00:00Z").toLocaleDateString(lang === "en" ? "en-GB" : lang, { timeZone: "UTC", day: "numeric", month: "long" });
  const dataDia = (n) => data(new Date(Number(n) * 864e5).toISOString().slice(0, 10));
  const num = (id) => String(id || "").split("/").pop();

  function textTroballa(f) {
    const c = f.camps || {};
    switch (f.detector) {
      case "ci_vermell": return [T.ciT(dataDia(c.since_day)), T.ciW, "CI"];
      case "pr_aturada": return [T.prT(num(c.pr), dataDia(c.updated_day)), T.prW, "PR"];
      case "issue_fitxer_canviat": return [T.isT(num(c.issue), f.fitxer || T.unFitxer), T.isW, "Issue"];
      default: return [T.alT, T.alW, T.tipus.alert];
    }
  }

  async function respon(f, r) {
    const fet = await crida("respon", [desat, f.seq, r], null, true);
    if (fet) $("resultat").focus({ preventScroll: true });
    return fet;
  }

  function troballa(f, i) {
    const [titol, why, tipus] = textTroballa(f);
    const links = (f.enllacos || []).filter(github);
    let accio;
    if (f.resposta) {
      accio = el("span", { class: "b-chip" }, f.resposta === "si" ? T.respSi : T.respNo);
    } else {
      const text = [why, "", `${T.prova}`, ...links, "", T.preparat].join("\n");
      const issue = f.plantilla === "issue";
      const si = el("button", { type: "button", class: "b1", click: async () => {
        if (ocupat) return;
        if (issue) {
          window.open(`https://github.com/${vista.repo}/issues/new?title=${encodeURIComponent(titol)}&body=${encodeURIComponent(text)}`, "_blank", "noopener,noreferrer");
          respon(f, "si");
          return;
        }
        let copiat = true;
        try { await navigator.clipboard.writeText(`${vista.repo}: ${titol}.\n${text}`); } catch { copiat = false; }
        if (await respon(f, "si")) diu(() => (copiat ? T.copiat : T.noCopiat));
      } }, issue ? T.siIssue : T.siCopia);
      accio = [el("div", { class: "b-yn" }, si, el("button", { type: "button", class: "b2", click: () => respon(f, "no_ara") }, T.no)),
        issue ? el("p", { class: "b-nota" }, T.notaIssue) : null];
    }
    return el("article", { class: i === 0 ? "b-fd hot" : "b-fd" },
      el("p", { class: "b-src" }, tipus),
      el("h3", {}, titol),
      f.titol ? el("p", { class: "b-nom" }, `«${f.titol}»`) : null,
      el("p", { class: "b-why" }, why),
      links.length ? el("p", { class: "b-prova" }, el("span", {}, T.prova), links.slice(0, 5).map((u, k) => enllac(u, links.length === 1 ? T.obre : T.obreN(k + 1)))) : null,
      accio);
  }

  const nom = (x) => (x.tipus === "file" ? T.tipus.file : x.tipus === "commit" || x.tipus === "repo" ? x.ref : `#${x.ref}`);
  function fila(x, nota) {
    return el("div", { class: "b-row" }, el("span", {}, T.tipus[x.tipus] || x.tipus),
      el("div", {}, enllac(x.url, x.titol || nom(x)), x.titol && nom(x) !== x.titol && x.tipus !== "run" ? el("small", {}, nom(x)) : null, nota ? el("small", {}, nota) : null));
  }
  function llista(cos, files) {
    cos.replaceChildren(...files.slice(0, MAX));
    if (files.length > MAX) {
      const b = el("button", { type: "button", class: "b-mes", click: () => { b.remove(); cos.append(...files.slice(MAX)); } }, T.mes(files.length - MAX));
      cos.append(b);
    }
  }

  const ORDRE = { pr: 0, issue: 1, run: 2, commit: 3, alert: 4 };
  function pinta() {
    const v = vista;
    $("resultat").hidden = false;
    $("r-dt").textContent = T.dt(v.repo, data(v.dia), v.cicle);
    $("r-ttl").textContent = v.troballes.length ? T.ttlTroballes(v.troballes.length) : T.ttlRes;
    $("r-llegit").textContent = T.llegit(v.llegit, v.peticions);
    $("r-troballes").replaceChildren(...v.troballes.map(troballa));

    const altres = v.fallides.filter((x) => x !== "dependabot");
    $("r-avisos").replaceChildren(...[
      altres.length ? T.fallida(altres.join(", ")) : null,
      v.fallides.includes("dependabot") ? T.alertes : null,
      sensePersistir ? T.noDesat : null,
    ].filter(Boolean).map((t) => el("p", { class: "b-avis" }, t)));

    const cami = $("r-cami");
    cami.replaceChildren();
    if (v.passos.length) {
      const cos = el("div");
      llista(cos, v.passos.map((p) => fila(p.a, p.torna ? T.torna : T.pas(T.grups[p.grup] || p.grup))));
      cami.append(el("h3", { class: "b-h3" }, T.cami), cos);
    }
    // Primer dues coses de cada tipus, perquè es vegi tot el que ha mirat.
    const vistos = {};
    const files = v.mirat
      .map((x) => ({ x, tanda: (vistos[x.tipus] = (vistos[x.tipus] || 0) + 1) > 2 ? 1 : 0 }))
      .sort((a, b) => a.tanda - b.tanda || (ORDRE[a.x.tipus] ?? 9) - (ORDRE[b.x.tipus] ?? 9))
      .map((y) => fila(y.x));
    if (files.length) llista($("r-mirat"), files);
    else $("r-mirat").replaceChildren(el("p", { class: "b-llegit" }, T.res));

    $("r-dema").textContent = v.avui ? T.dema : T.ja;
    $("b-continua").hidden = v.avui;
    desarma();
  }

  // ---- Esborrar: dos tocs, sense diàleg ----
  let armat = 0;
  function desarma() {
    clearTimeout(armat);
    armat = 0;
    $("b-esborra").textContent = T.esborra;
  }
  async function esborra() {
    if (ocupat) return;
    if (!armat) {
      $("b-esborra").textContent = T.confirma;
      armat = setTimeout(desarma, 6000);
      return;
    }
    desarma();
    try {
      await magatzem("readwrite", (s) => s.clear());
    } catch {
      diuError("intern");
      return;
    }
    desat = vista = null;
    $("resultat").hidden = true;
    $("f").hidden = false;
    $("repo").value = "";
    diu(() => T.esborrat);
    $("repo").focus();
  }

  async function comenca(e) {
    e.preventDefault();
    const repo = $("repo").value.trim();
    if (!repo) {
      diuError("repo");
      $("repo").focus();
      return;
    }
    if (await crida("comenca", [repo], () => T.mirant(repo), true)) {
      $("f").hidden = true; // un organisme, un repositori
      $("resultat").scrollIntoView({ behavior: "smooth" });
      $("resultat").focus({ preventScroll: true });
    }
  }

  document.addEventListener("DOMContentLoaded", async () => {
    posaIdioma(triaIdioma());
    for (const b of document.querySelectorAll("[data-l]")) b.addEventListener("click", () => {
      try { localStorage.setItem("9x-beta-l", b.dataset.l); } catch {}
      posaIdioma(b.dataset.l);
    });
    $("f").addEventListener("submit", comenca);
    $("b-continua").addEventListener("click", () => crida("continua", [desat], () => T.mirant(vista.repo), true));
    $("b-esborra").addEventListener("click", esborra);
    $("b-recarrega").addEventListener("click", () => location.reload());
    try { desat = (await llegeix()) || null; } catch { sensePersistir = true; }
    if (desat) {
      $("f").hidden = true;
      if (!(await crida("mostra", [desat], null, false))) {
        // Un registre que no es pot llegir s'ha de poder esborrar.
        $("resultat").hidden = false;
        for (const id of ["r-dt", "r-ttl", "r-llegit", "m-ttl", "r-dema"]) $(id).textContent = "";
        $("b-continua").hidden = true;
      }
    } else {
      motor().catch(() => {}); // es va baixant mentre la persona escriu
    }
  });
})();
