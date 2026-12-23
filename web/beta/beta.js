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
  // desats: el registre de cada projecte. vista és el resultat obert; exemple,
  // l'exemple obert, que no és cap registre. pantalla: «inici» (el camp),
  // «resultat», «exemple» o «illegible» (un registre que no es pot llegir).
  const desats = new Map();
  let ocupat = false, vista = null, exemple = null, pantalla = "inici", triat = null;
  let missatge = null, ajuda = null, copia = null, sensePersistir = false, canviat = false;
  let vellDolent = false; // hi ha un registre de la primera versió que no es pot llegir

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
    diu(missatge, ajuda);
    mostraPantalla();
  }

  // diu escriu l'estat i, a sota, com continuar. Tots dos són funcions perquè
  // canviïn amb l'idioma.
  function diu(f, g) {
    missatge = f;
    ajuda = g || null;
    $("estat").textContent = f ? f() : "";
    $("ajuda").replaceChildren(...(ajuda ? ajuda() : []).filter(Boolean));
  }
  const botoExemple = () => (pantalla === "exemple" ? null : el("button", { type: "button", class: "b2", click: obreExemple }, T.exemple));
  const USUARI = /^[a-z0-9][a-z0-9-]{0,38}$/i;
  function diuError(codi, reset, escrit) {
    if (codi === "repo" && USUARI.test(escrit || "")) {
      diu(() => T.err.usuari(escrit), () => [
        el("p", {}, T.noRecordes, " ", enllac(`https://github.com/${escrit}?tab=repositories`, T.obreProjectes(escrit))), botoExemple()]);
      return;
    }
    const d = new Date(Number(reset) * 1000);
    const hora = () => (reset && !Number.isNaN(d.getTime()) ? d.toLocaleTimeString(lang, { hour: "2-digit", minute: "2-digit" }) : "");
    const sota = { limit: () => T.limitSota, no_trobat: () => T.privatSota }[codi];
    diu(() => (codi === "limit" ? T.err.limit(hora()) : T.err[codi] || T.err.intern),
      () => [sota ? el("p", {}, sota()) : null, codi === "pestanya" || codi === "exemple" ? null : botoExemple()]);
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
  // Una clau per projecte, «r:propietari/projecte», i «ultim» amb l'últim obert.
  // «actual» és la clau de la primera versió, amb un sol registre.
  async function llegeix() {
    // En una sola transacció: si una altra pestanya esborra entremig, cap
    // registre no surt amb el nom d'un altre.
    const [claus, valors] = await magatzem("readonly", (s) => {
      const k = s.getAllKeys(), v = s.getAll();
      return { get result() { return [k.result, v.result]; } };
    });
    const x = { ultim: null, vell: null };
    claus.forEach((k, i) => {
      if (k === "ultim") x.ultim = valors[i];
      else if (k === "actual") x.vell = valors[i];
      else if (String(k).startsWith("r:")) desats.set(k.slice(2), valors[i]);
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
        diuError(r.error, r.reset, nom === "comenca" ? args[0] : "");
        return false;
      }
      if (persisteix && !(await desa(r.vista.repo, r.desat))) {
        canviat = true;
        diuError("pestanya");
        $("b-recarrega").hidden = false;
        return false;
      }
      vista = r.vista;
      copia = null;
      pantalla = "resultat";
      diu(null);
      mostraPantalla();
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
    if (fet) $("r-ttl").focus({ preventScroll: true });
    else aLaVista();
    return fet;
  }

  // «Copiat» surt a la targeta, al costat del que s'ha tocat.
  const avisCopia = (f) => (copia && copia.seq === f.seq ? el("p", { class: "b-nota", role: "status" }, copia.be ? T.copiat : T.noCopiat) : null);

  function troballa(f, i) {
    const [titol, why, tipus] = textTroballa(f);
    const links = (f.enllacos || []).filter(github);
    let accio;
    if (exemple) {
      accio = null; // no és un projecte de qui el mira: ni «Sí» ni «No»
    } else if (f.resposta) {
      accio = [el("span", { class: "b-chip" }, f.resposta === "si" ? T.respSi : T.respNo), avisCopia(f)];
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
        if (!(await respon(f, "si"))) return;
        copia = { seq: f.seq, be: copiat };
        pinta();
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

  // ---- Què ha comprovat, quan no hi ha troballes ----
  // Cada frase només diu el que el cicle ha llegit, amb els llindars dels
  // detectors (detect.TableV1: PR 7 dies, CI 1 dia, issues 7 dies). Les
  // condicions són les del lliurament 17 de Marca. Retorna [icona, tema, text].
  const ha = (v, x) => v.fallides.includes(x);
  function comprovat(v) {
    const avui = Date.parse(v.dia + "T00:00:00Z") / 864e5;
    const de = (t) => v.mirat.filter((x) => x.tipus === t && x.atrs);
    return [
      ["PR", ...compPR(v, de("pr"), avui)],
      ["CI", ...compCI(v, de("run"), avui)],
      ["Issues", ...compIssues(v, de("issue").filter((x) => x.atrs.open === 1).length)],
      [T.dependencies, "–", T.noDependencies],
    ];
  }
  function compPR(v, totes, avui) {
    if (ha(v, "pulls")) return ["!", T.cNoLlegides];
    const obertes = totes.filter((x) => x.atrs.open === 1);
    const prs = obertes.filter((x) => x.atrs.draft === 0);
    const esborranys = prs.length < obertes.length;
    const quietes = prs.filter((x) => avui - x.atrs.updated_day >= 7);
    if (quietes.length === 1) return ["!", T.cPR1quieta(quietes[0].ref, dataDia(quietes[0].atrs.updated_day))];
    if (quietes.length) return ["!", T.cPRquietes(quietes.length)];
    const plena = totes.length >= 30; // una pàgina: n'hi pot haver més
    if (!prs.length && !plena) return ["–", esborranys ? T.cPResborranys : T.cPRcap];
    const text = plena ? T.cPR30 : prs.length === 1 ? T.cPR1 : T.cPRs(prs.length);
    return ["✓", esborranys ? `${text} ${T.cSenseEsborranys}` : text];
  }
  function compCI(v, runs, avui) {
    if (ha(v, "actions")) return ["!", T.cNoLlegit];
    const fluxos = new Map();
    for (const x of runs) {
      if (x.atrs.default_branch !== 1 || !(x.atrs.conclusion <= 3)) continue;
      fluxos.set(x.atrs.workflow, [...(fluxos.get(x.atrs.workflow) || []), x]);
    }
    if (!fluxos.size) return ["–", T.cCIcap];
    let falla = false, dAbans = false;
    for (const f of fluxos.values()) {
      f.sort((a, b) => b.atrs.created_day - a.atrs.created_day || Number(b.ref) - Number(a.ref));
      const fi = f.findIndex((x) => x.atrs.conclusion !== 1);
      const seguides = fi < 0 ? f : f.slice(0, fi);
      if (!seguides.length) continue;
      falla = true;
      if (avui - seguides.at(-1).atrs.created_day >= 1) dAbans = true;
    }
    if (dAbans) return ["!", T.cCIfalla];
    if (falla) return ["!", v.avui ? T.cCIavui : T.cCIaquellDia(data(v.dia))];
    return ["✓", fluxos.size === 1 ? T.cCI1 : T.cCIs(fluxos.size)];
  }
  function compIssues(v, n) {
    if (ha(v, "issues") || ha(v, "commits")) return ["!", T.cIssuesNo];
    if (!n) return ["–", T.cIssuesCap];
    if (v.cicle > 1) return ["–", T.cIssuesRes(n)];
    return ["✓", n === 1 ? T.cIssue1 : T.cIssues(n)];
  }
  const CLASSE = { "✓": "be", "!": "ull", "–": "res" };
  const linia = ([tema, icona, text]) => el("div", {}, el("span", { class: "b-ic " + CLASSE[icona], "aria-hidden": "true" }, icona), el("div", {}, el("b", {}, tema), el("p", {}, text)));
  function titol(v) {
    if (v.troballes.length) return T.ttlTroballes(v.troballes.length);
    if (["pulls", "actions", "issues", "commits"].some((x) => ha(v, x))) return T.ttlPart;
    return v.cicle > 1 ? T.ttlResDeNou : T.ttlRes;
  }

  // ---- Pantalles ----
  function mostraPantalla() {
    const inici = pantalla === "inici";
    for (const n of document.querySelectorAll("[data-p]")) n.hidden = !n.dataset.p.split(" ").includes(pantalla);
    document.querySelector(".hero").classList.toggle("curt", !inici);
    pintaProjectes();
    if (pantalla === "resultat" || pantalla === "exemple") pinta();
    if (pantalla === "illegible") {
      $("r-dt").textContent = triat || "";
      $("r-ttl").textContent = T.ttlIllegible;
    }
    desarma();
  }
  // aLaVista porta l'estat a la pantalla: en un mòbil pot quedar amunt.
  const suau = () => (matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth");
  const aLaVista = () => $("estat").scrollIntoView({ behavior: suau(), block: "center" });
  function alTitol() {
    window.scrollTo(0, 0);
    $("r-ttl").focus({ preventScroll: true });
  }

  function pintaProjectes() {
    const noms = pantalla === "exemple" ? [] : [...desats.keys()].sort();
    const inici = pantalla === "inici";
    // Amb un sol projecte obert, el seu nom ja és a sobre del títol.
    const cal = inici ? noms.length > 0 : noms.length > 1;
    $("projectes").hidden = !cal;
    $("p-ttl").hidden = $("p-nota").hidden = !inici;
    $("p-llista").replaceChildren(...(cal ? noms : []).map((repo) =>
      el("button", { type: "button", class: "b-proj", "aria-pressed": inici ? null : String(repo === triat), click: () => obre(repo) }, repo)));
  }

  const ORDRE = { pr: 0, issue: 1, run: 2, commit: 3, alert: 4 };
  function pinta() {
    const v = exemple || vista;
    const buit = !v.troballes.length;
    $("e-text").textContent = exemple ? T.exempleDe(v.repo, data(v.dia)) : "";
    $("r-dt").textContent = exemple ? "" : v.cicle > 1 ? T.dt(v.repo, data(v.dia), v.cicle) : `${v.repo} · ${data(v.dia)}`;
    $("r-ttl").textContent = titol(v);
    $("r-comprovat").replaceChildren(...(buit ? comprovat(v).map(linia) : []));
    $("r-troballes").replaceChildren(...v.troballes.map(troballa));
    if (exemple) return;

    const altres = v.fallides.filter((x) => x !== "dependabot");
    $("r-avisos").replaceChildren(...[
      !buit && altres.length ? T.fallida(altres.join(", ")) : null,
      sensePersistir ? T.noDesat : null,
    ].filter(Boolean).map((t) => el("p", { class: "b-avis" }, t)));
    $("r-ja").hidden = $("b-continua").hidden = v.avui;
    $("r-nota").hidden = !v.avui || sensePersistir;
    $("b-exemple").hidden = $("r-llista").hidden = !buit;

    $("r-llegit").textContent = T.llegit(v.llegit, v.peticions);
    $("r-deps").hidden = buit;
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
  }

  // neteja escriu el nom com NetejaRepo del motor, que és qui decideix; aquí
  // només serveix per saber si aquest projecte ja té registre.
  const neteja = (s) => s.trim().toLowerCase().replace(/^https?:\/\//, "").replace(/^www\./, "").replace(/^github\.com\//, "").split(/[?#]/)[0].split("/").filter(Boolean).slice(0, 2).join("/").replace(/\.git$/, "");

  // obre ensenya un projecte ja mirat, sense cap petició a GitHub.
  async function obre(repo) {
    if (ocupat || canviat) return;
    if (await crida("mostra", [desats.get(repo)], null, false)) {
      triat = repo;
      mostraPantalla();
      alTitol();
      if (!sensePersistir) magatzem("readwrite", (s) => s.put(repo, "ultim")).catch(() => {});
    } else if (motorP) {
      // El motor va, però el registre no es pot llegir: s'ha de poder esborrar.
      triat = repo;
      vista = null;
      pantalla = "illegible";
      mostraPantalla();
    }
  }

  function altre() {
    if (ocupat) return;
    exemple = null;
    pantalla = "inici";
    $("repo").value = "";
    diu(null);
    mostraPantalla();
    window.scrollTo(0, 0);
    $("repo").focus({ preventScroll: true });
  }

  // ---- Exemple ----
  // exemple.json és la vista que el motor va donar per a un projecte públic,
  // sense les llistes (passos i mirat), que l'exemple no ensenya
  // (vegeu build.sh): no gasta peticions, no necessita el motor i no s'escriu a
  // cap registre.
  let abans = "inici";
  async function obreExemple() {
    if (ocupat) return;
    let v;
    try {
      const dins = $("exemple-json");
      v = dins ? JSON.parse(dins.textContent) : await fetch("exemple.json", { credentials: "omit" }).then((r) => {
        if (!r.ok) throw new Error("exemple");
        return r.json();
      });
    } catch {
      diuError("exemple");
      aLaVista();
      return;
    }
    if (ocupat) return;
    if (pantalla !== "exemple") abans = pantalla;
    exemple = v;
    pantalla = "exemple";
    $("estat").hidden = $("ajuda").hidden = true; // hi torna a ser en sortir-ne
    mostraPantalla();
    alTitol();
  }
  function tancaExemple() {
    exemple = null;
    pantalla = abans;
    $("estat").hidden = $("ajuda").hidden = false;
    mostraPantalla();
    window.scrollTo(0, 0);
    if (pantalla === "inici") $("repo").focus({ preventScroll: true });
    else $("r-ttl").focus({ preventScroll: true });
  }

  // ---- Esborrar: dos tocs, sense diàleg ----
  let armat = null, rellotge = 0;
  function desarma() {
    clearTimeout(rellotge);
    armat = null;
    const un = desats.size + (vellDolent ? 1 : 0) < 2;
    $("b-esborra-un").hidden = un;
    $("b-esborra-un").textContent = triat ? T.esborraUn : T.esborraSol;
    $("b-esborra").textContent = un ? T.esborraSol : T.esborra;
  }
  async function esborra(e) {
    const boto = e.currentTarget, un = boto.id === "b-esborra-un";
    if (ocupat) return;
    if (armat !== boto) {
      desarma();
      armat = boto;
      boto.textContent = un ? T.confirmaUn(triat || T.registreVell) : T.confirma;
      rellotge = setTimeout(desarma, 6000);
      return;
    }
    const repo = triat;
    try {
      await magatzem("readwrite", (s) => (un ? s.delete(repo ? "r:" + repo : "actual") : s.clear()));
    } catch {
      desarma();
      diuError("intern");
      aLaVista();
      return;
    }
    if (canviat) {
      location.reload();
      return;
    }
    if (!un) desats.clear();
    else if (repo) desats.delete(repo);
    if (!un || !repo) vellDolent = false;
    vista = triat = null;
    altre();
    diu(() => (un ? T.esborratUn(repo || T.registreVell) : T.esborrat));
  }

  async function comenca(e) {
    e.preventDefault();
    const repo = $("repo").value.trim();
    if (!repo) {
      diuError("repo");
      $("repo").focus();
      return;
    }
    const n = neteja(repo);
    if (desats.has(n)) {
      await obre(n);
      return;
    }
    if (await crida("comenca", [repo], () => T.mirant(repo), true)) {
      triat = vista.repo;
      mostraPantalla();
      alTitol();
    }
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
    triat = repo;
  }

  document.addEventListener("DOMContentLoaded", async () => {
    posaIdioma(triaIdioma());
    for (const b of document.querySelectorAll("[data-l]")) b.addEventListener("click", () => {
      try { localStorage.setItem("9x-beta-l", b.dataset.l); } catch {}
      posaIdioma(b.dataset.l);
    });
    $("f").addEventListener("submit", comenca);
    $("b-continua").addEventListener("click", async () => {
      if (await crida("continua", [desats.get(vista.repo)], () => T.mirant(vista.repo), true)) alTitol();
      else aLaVista();
    });
    $("b-altre").addEventListener("click", altre);
    $("b-teu").addEventListener("click", () => {
      const eraInici = abans === "inici"; // el que havia escrit es queda al camp
      tancaExemple();
      if (!eraInici) altre();
    });
    $("b-exemple").addEventListener("click", obreExemple);
    $("b-torna").addEventListener("click", tancaExemple);
    for (const id of ["b-esborra", "b-esborra-un"]) $(id).addEventListener("click", esborra);
    $("b-recarrega").addEventListener("click", () => location.reload());
    let x = { ultim: null, vell: null };
    try { x = await llegeix(); } catch { sensePersistir = true; }
    if (x.vell) {
      await migra(x.vell);
      if (!vista && motorP) {
        vellDolent = true;
        pantalla = "illegible";
        mostraPantalla();
      } else if (vista) mostraPantalla();
      return;
    }
    const primer = desats.has(x.ultim) ? x.ultim : [...desats.keys()][0];
    if (primer) await obre(primer);
    else motor().catch(() => {}); // es va baixant mentre la persona escriu
  });
})();
