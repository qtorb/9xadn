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
    ca: { inici: "/ca/", com: "/ca/com-funciona/", estat: "/ca/estat/", priv: "/ca/privacitat/", llista: "/ca/#llista" },
    es: { inici: "/es/", com: "/es/como-funciona/", estat: "/es/estado/", priv: "/es/privacidad/", llista: "/es/#llista" },
    en: { inici: "/en/", com: "/en/how-it-works/", estat: "/en/status/", priv: "/en/privacy/", llista: "/en/#llista" },
  };
  let lang = "en", T = TEXTOS.en;
  // desats: el registre de cada repositori; el de la pantalla és desats.get(vista.repo).
  const desats = new Map();
  let ocupat = false, vista = null, missatge = null, sensePersistir = false, canviat = false;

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
    else pintaRepos();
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
  // Una clau per repositori, «r:propietari/repo», i «ultim» amb l'últim obert.
  // «actual» és la clau de la primera versió, amb un sol registre.
  async function llegeix() {
    const claus = await magatzem("readonly", (s) => s.getAllKeys());
    const valors = await magatzem("readonly", (s) => s.getAll());
    const x = { ultim: null, vell: null };
    claus.forEach((k, i) => {
      if (k === "ultim") x.ultim = valors[i];
      else if (k === "actual") x.vell = valors[i];
      else if (k.startsWith("r:")) desats.set(k.slice(2), valors[i]);
    });
    return x;
  }
  // desa escriu només si el registre desat encara és el que tenia aquesta
  // pestanya: si una altra l'ha canviat o esborrat, no el trepitja i torna false.
  async function desa(repo, x) {
    let igual = sensePersistir;
    try {
      await magatzem("readwrite", (s) => {
        const r = s.get("r:" + repo);
        r.onsuccess = () => {
          igual ||= (r.result || null) === (desats.get(repo) || null);
          if (!igual) return;
          s.put(x, "r:" + repo);
          s.put(repo, "ultim");
        };
        return r;
      });
      if (!igual) return false;
      sensePersistir = false;
    } catch {
      sensePersistir = true;
    }
    desats.set(repo, x);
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
      if (persisteix && !(await desa(r.vista.repo, r.desat))) {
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
    const fet = await crida("respon", [desats.get(vista.repo), f.seq, r], null, true);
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

  // Què vigila: només compta el que el cicle ha llegit, amb els mateixos
  // llindars dels detectors (package detect: PR 7 dies, CI 1 dia, issues 7).
  function vigila(v) {
    const avui = Date.parse(v.dia + "T00:00:00Z") / 864e5;
    const de = (t) => v.mirat.filter((x) => x.tipus === t && x.atrs);
    const proposat = new Set(v.troballes.map((f) => num((f.camps || {}).pr)));
    const out = [];
    const posa = (etiqueta, ...text) => out.push(el("div", { class: "b-row" }, el("span", {}, etiqueta), el("div", {}, ...text)));

    if (!v.fallides.includes("pulls")) {
      const prs = de("pr").filter((x) => x.atrs.open === 1 && x.atrs.draft === 0 && !proposat.has(x.ref));
      const vives = prs.filter((x) => avui - x.atrs.updated_day < 7).sort((a, b) => a.atrs.updated_day - b.atrs.updated_day);
      for (const x of vives.slice(0, 2)) {
        posa("PR", enllac(x.url, x.titol || nom(x)), el("small", {}, T.vPR(nom(x), Math.max(0, avui - x.atrs.updated_day), dataDia(x.atrs.updated_day + 7))));
      }
      if (!vives.length && !proposat.size && !prs.length) posa("PR", T.vPRcap);
    }
    if (!v.fallides.includes("actions")) {
      const ultima = new Map();
      for (const x of de("run")) {
        if (x.atrs.default_branch !== 1 || !(x.atrs.conclusion <= 3)) continue;
        const y = ultima.get(x.atrs.workflow);
        if (!y || x.atrs.created_day > y.atrs.created_day || (x.atrs.created_day === y.atrs.created_day && Number(x.ref) > Number(y.ref))) ultima.set(x.atrs.workflow, x);
      }
      const fallen = [...ultima.values()].filter((x) => x.atrs.conclusion === 1);
      if (!ultima.size) posa("CI", T.vCIcap);
      else if (!fallen.length) posa("CI", T.vCIbe(ultima.size));
      else if (!v.troballes.some((f) => f.detector === "ci_vermell")) posa("CI", enllac(fallen[0].url, fallen[0].titol || nom(fallen[0])), el("small", {}, T.vCIfalla));
    }
    if (!v.fallides.includes("commits")) {
      const dies = de("commit").map((x) => x.atrs.day).filter((d) => avui - d <= 7);
      posa("Commits", dies.length ? T.vCommits(dies.length, new Set(dies).size, dataDia(Math.max(...dies))) : T.vCommitsCap);
    }
    if (!v.fallides.includes("issues")) {
      const n = de("issue").filter((x) => x.atrs.open === 1).length;
      posa("Issues", n ? T.vIssues(n) : T.vIssuesCap);
    }
    return out;
  }

  const ORDRE = { pr: 0, issue: 1, run: 2, commit: 3, alert: 4 };
  function pinta() {
    const v = vista;
    $("resultat").hidden = false;
    for (const n of $("resultat").querySelectorAll("[hidden]")) n.hidden = false;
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

    $("r-vigila").replaceChildren(...vigila(v));
    pintaRepos();

    const cami = $("r-cami");
    cami.replaceChildren();
    if (v.passos.length) {
      const cos = el("div");
      llista(cos, v.passos.map((p) => fila(p.a, p.torna ? T.torna : T.pas(T.grups[p.grup] || p.grup))));
      cami.append(el("h3", { class: "b-h3" }, T.cami), cos);
    }
    // Primer dues coses de cada tipus, perquè es vegi tot el que ha mirat.
    const vistos = {};
    const commits = v.mirat.filter((x) => x.tipus === "commit");
    const files = v.mirat
      .filter((x) => x.tipus !== "commit")
      .map((x) => ({ x, tanda: (vistos[x.tipus] = (vistos[x.tipus] || 0) + 1) > 2 ? 1 : 0 }))
      .sort((a, b) => a.tanda - b.tanda || (ORDRE[a.x.tipus] ?? 9) - (ORDRE[b.x.tipus] ?? 9))
      .map((y) => fila(y.x));
    if (commits.length) files.splice(Math.min(files.length, MAX - 1), 0, fila({ tipus: "commit", ref: T.nCommits(commits.length), url: `https://github.com/${v.repo}/commits` }));
    if (files.length) llista($("r-mirat"), files);
    else $("r-mirat").replaceChildren(el("p", { class: "b-llegit" }, T.res));

    $("r-dema").textContent = v.avui ? T.dema : T.ja;
    $("b-continua").hidden = v.avui;
    desarma();
  }

  // ---- Més d'un repositori ----
  // Repositoris grans i actius, triats perquè solen tenir coses per dir.
  const EXEMPLES = ["caddyserver/caddy", "gohugoio/hugo", "fastapi/fastapi"];
  function pintaRepos() {
    const boto = (repo) => el("button", { type: "button", class: "b-repo", "aria-pressed": String(!!vista && vista.repo === repo), click: () => mira(repo) }, repo);
    const teus = [...desats.keys()].sort();
    $("teus").replaceChildren(...(teus.length ? [el("span", {}, T.teus), ...teus.map(boto)] : []));
    const ex = EXEMPLES.filter((x) => !desats.has(x));
    $("exemples").replaceChildren(...(ex.length ? [el("span", {}, T.exemples), ...ex.map(boto)] : []));
  }

  // neteja fa el mateix que NetejaRepo del motor, que és qui decideix; aquí
  // només serveix per saber si aquest repositori ja té registre.
  const neteja = (s) => s.trim().toLowerCase().replace(/^https?:\/\//, "").replace(/^www\./, "").replace(/^github\.com\//, "").split(/[?#]/)[0].split("/").filter(Boolean).slice(0, 2).join("/").replace(/\.git$/, "");

  // mira obre el registre del repositori o, si no en té, fa el primer cicle.
  async function mira(repo) {
    const n = neteja(repo);
    const fet = desats.has(n) ? await crida("mostra", [desats.get(n)], null, false) : await crida("comenca", [repo], () => T.mirant(repo), true);
    if (!fet) {
      $("estat").scrollIntoView({ behavior: "smooth", block: "center" });
      return;
    }
    magatzem("readwrite", (s) => s.put(vista.repo, "ultim")).catch(() => {});
    $("repo").value = "";
    $("resultat").scrollIntoView({ behavior: "smooth" });
    $("resultat").focus({ preventScroll: true });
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
    desats.clear();
    vista = null;
    $("resultat").hidden = true;
    pintaRepos();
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
    await mira(repo);
  }

  // migra passa el registre únic de la primera versió a la seva clau.
  async function migra(vell) {
    if (!(await crida("mostra", [vell], null, false))) return;
    const repo = vista.repo;
    if (!desats.has(repo)) desats.set(repo, vell);
    try {
      await magatzem("readwrite", (s) => {
        s.put(desats.get(repo), "r:" + repo);
        s.put(repo, "ultim");
        return s.delete("actual");
      });
    } catch {
      sensePersistir = true;
    }
    pinta();
  }

  document.addEventListener("DOMContentLoaded", async () => {
    posaIdioma(triaIdioma());
    for (const b of document.querySelectorAll("[data-l]")) b.addEventListener("click", () => {
      try { localStorage.setItem("9x-beta-l", b.dataset.l); } catch {}
      posaIdioma(b.dataset.l);
    });
    $("f").addEventListener("submit", comenca);
    $("b-continua").addEventListener("click", () => crida("continua", [desats.get(vista.repo)], () => T.mirant(vista.repo), true));
    $("b-esborra").addEventListener("click", esborra);
    $("b-recarrega").addEventListener("click", () => location.reload());
    $("b-altre").addEventListener("click", () => {
      $("f").scrollIntoView({ behavior: "smooth", block: "center" });
      $("repo").focus({ preventScroll: true });
    });
    let x = { ultim: null, vell: null };
    try { x = await llegeix(); } catch { sensePersistir = true; }
    if (x.vell) await migra(x.vell);
    pintaRepos();
    const primer = desats.has(x.ultim) ? x.ultim : vista ? null : [...desats.keys()][0];
    if (primer || vista || x.vell) {
      if (primer) await crida("mostra", [desats.get(primer)], null, false);
      if (!vista) {
        // Un registre que no es pot llegir s'ha de poder esborrar.
        $("resultat").hidden = false;
        for (const n of $("resultat").querySelectorAll("[data-t], h2, .b-dt, .b-llegit, .b-pas")) if (n.id !== "b-esborra") n.hidden = true;
        $("b-esborra").hidden = false;
      }
    } else {
      motor().catch(() => {}); // es va baixant mentre la persona escriu
    }
  });
})();
