// El dibuix de l'organisme. Cada traç és una dada i no n'hi ha cap d'atzar:
//   cos       els nou trets de l'organisme (0 a 100), un lòbul cadascun
//   sector    un projecte
//   filament  un commit; com més recent el dia, més llarg
//   perla     un workflow del CI que passa
//   antena    una troballa que espera resposta; apunta cap a la pregunta
// Sense estils en línia (CSP): els colors i el moviment són a organisme.css.
"use strict";

const Organisme = (() => {
  const VOLTA = Math.PI * 2, NS = "http://www.w3.org/2000/svg";
  const R = 300, COS = 104, PERLA = 132, ARREL = 158;
  const n1 = (n) => n.toFixed(1);
  const pt = (a, r) => [Math.cos(a) * r, Math.sin(a) * r];
  const xy = (p) => `${n1(p[0])} ${n1(p[1])}`;

  function svg(tag, attrs, ...fills) {
    const e = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v);
    e.append(...fills);
    return e;
  }

  // tancada passa una corba suau i tancada per tots els punts.
  function tancada(p) {
    const n = p.length, q = (i) => p[(i + n) % n];
    let d = `M${xy(p[0])}`;
    for (let i = 0; i < n; i++) {
      const a = q(i - 1), b = q(i), c = q(i + 1), e = q(i + 2);
      d += `C${xy([b[0] + (c[0] - a[0]) / 6, b[1] + (c[1] - a[1]) / 6])} ${xy([c[0] - (e[0] - b[0]) / 6, c[1] - (e[1] - b[1]) / 6])} ${xy(c)}`;
    }
    return d + "Z";
  }

  function cos(trets) {
    const p = [], n = trets.length;
    for (let i = 0; i < n; i++) {
      const a = -Math.PI / 2 + (i / n) * VOLTA, seg = trets[(i + 1) % n];
      p.push(pt(a, COS * (0.72 + 0.4 * trets[i] / 100)));
      p.push(pt(a + VOLTA / n / 2, COS * (0.72 + 0.2 * (trets[i] + seg) / 200)));
    }
    return tancada(p);
  }

  // pinta dibuixa dades = {trets, projectes: [{nom, commits: [7], ci: [bool]}],
  // antenes: [índexs dels projectes amb una troballa pendent]}. La primera antena
  // apunta a l'angle cap, on hi ha la pregunta; les altres, on toqui.
  function pinta(arrel, dades, cap) {
    const pr = dades.projectes, ant = [...new Set(dades.antenes)];
    const buit = pr.length > 1 ? 0.2 : 0.12;
    const pes = pr.map((p) => Math.max(p.commits.reduce((a, b) => a + b, 0), 5) + 5);
    const u = (VOLTA - buit * pr.length) / pes.reduce((a, b) => a + b, 0);
    const ample = pes.map((x) => x * u);
    // L'inici es calcula perquè el mig del sector de la troballa (o el del
    // primer projecte) quedi just a l'angle demanat.
    const guia = ant.length ? ant[0] : 0;
    let a = cap - ample[guia] / 2;
    for (let i = 0; i < guia; i++) a -= ample[i] + buit;

    const fora = [], defs = svg("defs", {});
    const antena = (b, gran) => {
      const c = pt(b, R + (gran ? 38 : 8));
      fora.push(svg("g", { class: "antena" }, svg("path", { d: `M0 0L${xy(c)}`, pathLength: 1 }),
        svg("circle", { cx: n1(c[0]), cy: n1(c[1]), r: gran ? 36 : 18 })));
    };
    pr.forEach((p, i) => {
      const total = p.commits.reduce((x, y) => x + y, 0), forat = ant.includes(i) ? 0.2 : 0;
      const on = (f) => a + (f < 0.5 ? f * (ample[i] - forat) : f * (ample[i] - forat) + forat);
      let k = 0;
      p.commits.forEach((c, dia) => {
        const v = (dia + 1) / p.commits.length, L = ARREL + (R - ARREL) * (0.16 + 0.84 * v);
        const g = svg("g", { class: `dia d${dia}` });
        for (let j = 0; j < c; j++) {
          const b = on((k++ + 0.5) / total), fi = pt(b, L);
          g.append(svg("path", { class: "fil", pathLength: 1, d: `M${xy(pt(b, ARREL))}Q${xy(pt(b + 0.07, (ARREL + L) / 2))} ${xy(fi)}` }),
            svg("circle", { class: "punta", cx: n1(fi[0]), cy: n1(fi[1]), r: n1(3.2 + 4 * v * v) }));
        }
        if (c) fora.push(g);
      });
      const passen = p.ci.filter(Boolean).length;
      for (let j = 0; j < passen; j++) {
        const c = pt(on((j + 0.5) / passen), PERLA);
        fora.push(svg("circle", { class: "perla", cx: n1(c[0]), cy: n1(c[1]), r: 5.5 }));
      }
      // El nom segueix la vora. A la meitat de baix va al revés per no quedar
      // cap per avall, i s'aparta de l'antena.
      const mig = forat ? a + ample[i] * 0.2 : a + ample[i] / 2, baix = Math.sin(mig) > 0;
      const r = R + (baix ? 46 : 30), obre = 1.1, id = `org-n${i}`;
      const [x, y] = baix ? [mig + obre, mig - obre] : [mig - obre, mig + obre];
      defs.append(svg("path", { id, d: `M${xy(pt(x, r))}A${r} ${r} 0 0 ${baix ? 0 : 1} ${xy(pt(y, r))}` }));
      fora.push(svg("text", { class: "nom" }, svg("textPath", { href: "#" + id, startOffset: "50%", "text-anchor": "middle" }, p.nom)));
      if (forat) antena(a + ample[i] / 2, i === ant[0]);
      a += ample[i] + buit;
    });
    fora.push(svg("path", { class: "cos-viu", d: cos(dades.trets) }));
    arrel.setAttribute("viewBox", "-376 -376 752 752");
    arrel.setAttribute("role", "img");
    arrel.setAttribute("aria-label", dades.descripcio);
    arrel.replaceChildren(defs, ...fora);
  }

  // deVista tria de la vista d'Avui el que es dibuixa. Un dia que la lectura no
  // ha pogut comptar sencer es dibuixa amb el que s'ha llegit, i la descripció
  // diu «o més».
  function deVista(v) {
    const f = v.fitxes || [], curt = (r) => r.slice(r.indexOf("/") + 1);
    const pendents = (v.troballes || []).filter((t) => t.resposta === "pendent" && !t.fet && !t.issue);
    const frase = (x) => `${curt(x.repo)}: ${x.commits.n}${x.commits.mes ? " commits o més" : " commits"} en 7 dies` +
      (x.ci.length ? `, ${x.ci.filter((c) => !c.falla).length} de ${x.ci.length} comprovacions passen` : "");
    return {
      trets: v.trets,
      projectes: f.map((x) => ({ nom: curt(x.repo), commits: x.activitat.map((d) => d.n), ci: x.ci.map((c) => !c.falla) })),
      antenes: pendents.map((t) => f.findIndex((x) => x.repo === t.repo)).filter((i) => i >= 0),
      descripcio: `El teu organisme. ${f.map(frase).join(". ")}.`,
    };
  }
  return { pinta, deVista };
})();
