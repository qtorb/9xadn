// La pàgina de l'organisme que viu en aquesta màquina. Només parla amb el
// programa que la serveix. El «Sí» obre github.com amb l'issue preomplert;
// el desa la persona.
"use strict";
(() => {
  const $ = (id) => document.getElementById(id);
  const ERR = {
    repos: "Escriu d’1 a 3 repositoris, com ara propietari/repositori.",
    no_trobat: "GitHub no troba un d’aquests repositoris: no existeix o és privat. Aquesta versió només llegeix els públics.",
    limit: "GitHub no deixa llegir més durant una estona. Ho tornarà a provar sol.",
    xarxa: "No he pogut arribar a GitHub. Ho tornarà a provar sol.",
    ja_hi_es: "Ja n’hi viu un, aquí.",
    despert: "Aquest organisme encara és viu a l’altre lloc. Allà, tria «Porta’l a una altra màquina» i fes servir aquell fitxer.",
    altre: "Aquí hi viu un organisme diferent. No l’he tocat.",
    camins: "Tots dos han viscut coses diferents des que es van separar, i no es poden ajuntar. No he canviat res.",
    aqui_despert: "El d’aquí també és despert. Atura’l abans de rebre l’altre.",
    fitxer: "Aquest fitxer no és un organisme que pugui viure aquí.",
    frase_dolenta: "La frase no és aquesta, o el fitxer s’ha fet malbé.",
    frase_curta: "La frase ha de tenir 12 caràcters o més.",
    ocupat: "Està mirant els teus projectes. Torna-ho a provar d’aquí a un moment.",
    ja_fet: "Això ja estava fet.",
    ja_aturat: "Ja estava aturat.",
  };
  const falla = (e) => ERR[e] || "Alguna cosa ha fallat, i no he canviat res. Torna-ho a provar.";

  function el(tag, attrs, ...kids) {
    const n = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) k === "click" ? n.addEventListener(k, v) : n.setAttribute(k, v);
    n.append(...kids.filter((k) => k !== null));
    return n;
  }
  function avis(t) {
    $("avis").textContent = t || "";
    $("avis").hidden = !t;
  }
  function github(u) {
    try {
      const x = new URL(u);
      return x.protocol === "https:" && x.hostname === "github.com" && !x.username && !x.password ? x.href : null;
    } catch { return null; }
  }
  async function crida(cami, cos) {
    let r;
    try {
      r = await fetch(cami, cos === undefined ? {} : { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(cos) });
    } catch { throw Error("El programa no respon. És oberta, la seva finestra?"); }
    if (r.ok) return r;
    let e = {};
    try { e = await r.json(); } catch {}
    throw Error(falla(e.error));
  }
  // fes desactiva els botons mentre dura, i ensenya l'error si n'hi ha.
  async function fes(f, espera) {
    const tots = [...document.querySelectorAll("button:not(:disabled)")];
    tots.forEach((b) => (b.disabled = true));
    avis(espera);
    try { await f(); } catch (e) { avis(e.message); } finally { tots.forEach((b) => (b.disabled = false)); }
  }
  function mostra(nom) {
    for (const p of ["buit", "avui", "marxa", "arriba"]) $(p).hidden = p !== nom;
    for (const i of ["m-frase", "m-frase2", "a-frase"]) $(i).value = "";
  }

  function troballa(f) {
    const url = f.accio && f.accio.url ? github(f.accio.url) : null;
    const di = (resposta) => fes(async () => { await crida("/api/resposta", { proposta: f.seq, resposta }); await carrega(); });
    let peu;
    if (f.resposta === "pendent" && !f.fet && !f.issue) {
      peu = el("div", { class: "dos" },
        el("button", { class: "b1", type: "button", click: () => {
          if (url) window.open(url, "_blank", "noopener,noreferrer");
          else navigator.clipboard.writeText(f.accio.text).catch(() => {});
          di("si");
        } }, url ? "Sí, obre l’issue" : "Sí, copia l’encàrrec"),
        el("button", { class: "b2", type: "button", click: () => di("no_ara") }, "No"));
    } else if (f.resposta === "si" && !url && !f.fet) {
      peu = el("button", { class: "b2", type: "button", click: () => fes(async () => { await crida("/api/fet", { proposta: f.seq }); await carrega(); }) }, "Ja està fet");
    } else {
      peu = el("p", { class: "note" }, f.fet || f.issue ? "Fet" : f.resposta === "si" ? "Has dit que sí" : "Has dit que no");
    }
    const enll = (f.enllacos || []).map(github).filter(Boolean).map((u, i, a) => el("a", { href: u, target: "_blank", rel: "noopener noreferrer" }, a.length > 1 ? `obre la ${i + 1} ` : "obre-la"));
    return el("article", {}, el("p", { class: "note" }, `${f.repo} · ${f.tipus}`), el("h2", {}, f.titol),
      f.perque ? el("p", {}, f.perque) : null,
      el("p", { class: "note" }, `Prova: ${f.prova || ""} `, ...enll), peu);
  }

  function pinta(e) {
    if (!e.viu) {
      $("lloc").textContent = "";
      return mostra("buit");
    }
    mostra("avui");
    $("repos").textContent = e.repos.join(", ");
    $("carpeta").textContent = e.carpeta;
    $("pausa").hidden = !e.en_pausa;
    $("b-atura").hidden = e.en_pausa;
    $("lloc").textContent = e.en_pausa ? "Aturat en aquesta màquina" : "Viu en aquesta màquina";
    if (e.en_pausa) {
      $("pausa-ttl").textContent = e.fora ? `Ha marxat en un fitxer el ${e.fora}` : "Està aturat";
      $("pausa-text").textContent = e.fora
        ? "Aquí en queda l’última còpia, i no mira res. Si ja viu en una altra màquina, no el despertis aquí: tindries dos organismes que ja no es podrien ajuntar."
        : "No mira res fins que el despertis.";
      $("b-desperta").textContent = e.fora ? "No ha arribat enlloc: desperta’l aquí" : "Desperta’l";
    }
    const v = e.vista;
    const cos = $("cos");
    cos.replaceChildren();
    $("mirat").replaceChildren();
    $("agenda").hidden = !v;
    if (!v) {
      $("cap").textContent = "";
      $("ttl").textContent = "Encara no ha mirat res.";
      return;
    }
    $("cap").textContent = `Dia ${v.data} (hora universal) · cicle ${e.cicles}${e.avui_fet || e.en_pausa ? "" : " · avui encara no ha mirat"}`;
    const n = (v.troballes || []).length;
    $("ttl").textContent = n ? (v.per_fer === 1 ? "1 cosa per fer" : `${v.per_fer} coses per fer`) : "No ha trobat res per proposar-te.";
    const l = v.llegit;
    if (l) cos.append(el("p", { class: "note" }, `Ha llegit ${l.commits} commits, ${l.issues} issues, ${l.pr} PR i ${l.execucions} execucions del CI.`));
    // Les alertes de seguretat demanen permís del propietari: aquí no se'n llegeixen mai.
    const f = [...new Set((v.fallides || []).map((x) => x.repo))].filter(Boolean);
    if (f.length) cos.append(el("p", { class: "note" }, `D’algunes coses de ${f.join(", ")} GitHub no n’ha donat resposta. Les alertes de dependències només les veu qui n’és propietari.`));
    (v.troballes || []).forEach((x) => cos.append(troballa(x)));
    for (const x of (v.agenda && v.agenda.mirat) || []) $("mirat").append(el("div", { class: "fila" }, el("b", {}, x.que), el("p", { class: "note" }, x.perque)));
  }

  async function carrega() {
    pinta(await (await crida("/api/estat")).json());
  }
  async function pintaResposta(r) {
    const e = await r.json();
    pinta(e);
    avis(e.avis ? falla(e.avis) : "");
  }

  document.addEventListener("DOMContentLoaded", () => {
    $("f-neix").addEventListener("submit", (ev) => {
      ev.preventDefault();
      const repos = [...ev.target.querySelectorAll("[name=r]")].map((i) => i.value).filter((x) => x.trim());
      fes(async () => pintaResposta(await crida("/api/neix", { repos })), "Neix, i fa la primera mirada…");
    });
    $("f-marxa").addEventListener("submit", (ev) => {
      ev.preventDefault();
      const frase = $("m-frase").value;
      if (frase !== $("m-frase2").value) return avis("Les dues frases no coincideixen.");
      fes(async () => {
        const dades = await (await crida("/api/marxa", { frase })).blob();
        const url = URL.createObjectURL(dades);
        const a = el("a", { href: url, download: `organisme-${new Date().toISOString().slice(0, 10)}.9x` });
        document.body.append(a);
        a.click();
        a.remove();
        setTimeout(() => URL.revokeObjectURL(url), 60000);
        await carrega();
        avis("El fitxer és a la carpeta de baixades.");
      }, "Preparant el fitxer…");
    });
    $("f-arriba").addEventListener("submit", (ev) => {
      ev.preventDefault();
      const f = $("a-fitxer").files[0];
      if (!f) return avis("Tria el fitxer .9x.");
      fes(async () => {
        const url = await new Promise((be, mal) => {
          const l = new FileReader();
          l.onload = () => be(l.result);
          l.onerror = () => mal(Error("No he pogut llegir el fitxer."));
          l.readAsDataURL(f);
        });
        await pintaResposta(await crida("/api/arriba", { frase: $("a-frase").value, fitxer: url.slice(url.indexOf(",") + 1) }));
      }, "Comprovant que és ell, sencer…");
    });
    $("b-porta").addEventListener("click", () => mostra("arriba"));
    $("b-torna").addEventListener("click", () => mostra("arriba"));
    $("b-marxa").addEventListener("click", () => mostra("marxa"));
    document.querySelectorAll(".enrere").forEach((b) => b.addEventListener("click", () => fes(carrega)));
    $("b-atura").addEventListener("click", () => fes(async () => { await crida("/api/atura", {}); await carrega(); }));
    $("b-desperta").addEventListener("click", () => fes(async () => {
      await crida("/api/desperta", {});
      await pintaResposta(await crida("/api/cicle", {}));
    }));
    fes(carrega);
  });
})();
