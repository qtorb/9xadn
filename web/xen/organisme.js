// Empremta: el dibuix de l'organisme (lliurament 19 de Marca, v0.2).
//   una empremta   un projecte
//   una línia      un canvi (un commit); la vora de cada banda també en compta un
//   una banda      un dia, del centre cap a fora; blanca només si és avui
//   el contorn     els nou trets de l'organisme, sempre els mateixos
//   l'etiqueta     el projecte i què hi passa: es toca per veure'l de prop
//   la negra       on hi ha la pregunta
//   la taca        l'organisme, que ho envolta tot; no representa cap dada
// Mateixes dades i mateixa mida, mateix dibuix: res d'atzar. Sense estils en
// línia (CSP): els colors i el moviment són a organisme.css. Els noms són text
// de fora: només entren amb textContent.
"use strict";

window.Organisme = (() => {
  const VOLTA = Math.PI * 2, NS = "http://www.w3.org/2000/svg";
  const n1 = (n) => Math.round(n * 10) / 10;

  function svg(tag, attrs, ...fills) {
    const e = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v);
    e.append(...fills.filter(Boolean));
    return e;
  }

  // contorn: nou punts, un cada 40°, units per una corba periòdica suau.
  function contorn(trets, amp = 0.21) {
    const n = trets.length, a = trets.map((v) => 1 + (v - 50) / 50 * amp);
    return (t) => {
      const u = ((t / VOLTA) % 1 + 1) % 1 * n, i = Math.floor(u), f = u - i, p = (j) => a[(i + j + n) % n];
      return 0.5 * (2 * p(0) + (p(1) - p(-1)) * f + (2 * p(-1) - 5 * p(0) + 4 * p(1) - p(2)) * f * f + (3 * p(0) - p(-1) - 3 * p(1) + p(2)) * f * f * f);
    };
  }

  // tancat passa una corba suau i tancada per tots els punts.
  function tancat(p) {
    const q = (i) => p[(i + p.length) % p.length];
    return p.reduce((d, b, i) => {
      const a = q(i - 1), c = q(i + 1), e = q(i + 2);
      return d + `C${n1(b[0] + (c[0] - a[0]) / 6)} ${n1(b[1] + (c[1] - a[1]) / 6)} ${n1(c[0] - (e[0] - b[0]) / 6)} ${n1(c[1] - (e[1] - b[1]) / 6)} ${n1(c[0])} ${n1(c[1])}`;
    }, `M${n1(p[0][0])} ${n1(p[0][1])}`) + "Z";
  }

  // radi és on cau la línia de radi r en l'angle t: com més a prop del centre,
  // més rodona.
  const radi = (f, r, t) => r * (1 + (f(t) - 1) * Math.min(1, 0.35 + r / 110));
  function anell(f, r) {
    const o = [];
    for (let i = 0; i < 36; i++) {
      const t = i / 36 * VOLTA, m = radi(f, r, t);
      o.push([Math.cos(t) * m, Math.sin(t) * m]);
    }
    return tancat(o);
  }

  // iguals reparteix els punts d'una corba a distàncies iguals.
  function iguals(l, pas) {
    const n = l.length, ac = [0], o = [];
    l.forEach((a, i) => { const b = l[(i + 1) % n]; ac.push(ac[i] + Math.hypot(b[0] - a[0], b[1] - a[1])); });
    const N = Math.max(8, Math.round(ac[n] / pas));
    for (let j = 0, i = 0; j < N; j++) {
      const s = j * ac[n] / N;
      while (ac[i + 1] < s) i++;
      const a = l[i], b = l[(i + 1) % n], u = (s - ac[i]) / ((ac[i + 1] - ac[i]) || 1);
      o.push([a[0] + (b[0] - a[0]) * u, a[1] + (b[1] - a[1]) * u]);
    }
    return o;
  }

  // membrana: corbes de nivell que envolten totes les empremtes.
  function membrana(ps, f, nivells, k) {
    const m = nivells[0] + 60, g = 10;
    const x0 = Math.min(...ps.map((p) => p.x - p.R * 1.3)) - m, y0 = Math.min(...ps.map((p) => p.y - p.R * 1.3)) - m;
    const nx = Math.ceil((Math.max(...ps.map((p) => p.x + p.R * 1.3)) + m - x0) / g);
    const ny = Math.ceil((Math.max(...ps.map((p) => p.y + p.R * 1.3)) + m - y0) / g);
    const v = [];
    for (let j = 0; j <= ny; j++) {
      v.push([]);
      for (let i = 0; i <= nx; i++) {
        let s = 0;
        for (const p of ps) {
          const dx = x0 + i * g - p.x, dy = y0 + j * g - p.y;
          s += Math.exp(-(Math.hypot(dx, dy) - p.R * (1 + (f(Math.atan2(dy, dx)) - 1) * 0.8)) / k);
        }
        v[j].push(-k * Math.log(s));
      }
    }
    // Cada aresta té una clau pròpia: dues cel·les veïnes hi troben el mateix punt.
    const w = (nx + 2) * 2, clau = (i, j, e) => [j * w + i * 2, j * w + (i + 1) * 2 + 1, (j + 1) * w + i * 2, j * w + i * 2 + 1][e];
    return nivells.map((L) => {
      const seg = new Map(), E = (c) => {
        const h = c % 2 === 0, b = Math.floor(c / w), a = Math.floor((c % w) / 2), c2 = a + (h ? 1 : 0), d2 = b + (h ? 0 : 1);
        const t = (L - v[b][a]) / (v[d2][c2] - v[b][a]);
        return [(a + (c2 - a) * t) * g + x0, (b + (d2 - b) * t) * g + y0];
      };
      for (let j = 0; j < ny; j++) for (let i = 0; i < nx; i++) {
        const s = [v[j][i], v[j][i + 1], v[j + 1][i + 1], v[j + 1][i]].map((z) => z < L), surt = [], entra = [];
        for (let e = 0; e < 4; e++) {
          if (s[e] && !s[(e + 1) % 4]) surt.push(e);
          if (!s[e] && s[(e + 1) % 4]) entra.push(e);
        }
        surt.forEach((e, n) => seg.set(clau(i, j, e), clau(i, j, entra[n])));
      }
      let d = "";
      while (seg.size) {
        const l = [];
        let c = seg.keys().next().value;
        while (seg.has(c)) {
          const b = seg.get(c);
          l.push(E(c));
          seg.delete(c);
          c = b;
        }
        if (l.length > 8) d += tancat(iguals(l, 26));
      }
      return d;
    });
  }

  // ---- On va cada empremta ----

  // mides posa a cada projecte el nucli, el radi i la capsa per a e píxels per
  // commit. El mateix e per a tots: la més gran és la que té més commits.
  function mides(pr, f, e, costat, gran) {
    return pr.map((p) => {
      const nucli = Math.min(28, Math.max(7, 4.2 * e)), R = nucli + e * p.dies.reduce((a, d) => a + d.n, 0);
      const c = { nucli, R, e: 0, o: 0, s: 0, n: 0 };
      for (let i = 0; i < 36; i++) {
        const t = i / 36 * VOLTA, r = radi(f, R, t);
        c.e = Math.max(c.e, Math.cos(t) * r);
        c.o = Math.max(c.o, -Math.cos(t) * r);
        c.s = Math.max(c.s, Math.sin(t) * r);
        c.n = Math.max(c.n, -Math.sin(t) * r);
      }
      // L'anell de «sense llegir» no toca cap text ni surt de la pantalla.
      if (p.fallida) for (const k of ["e", "o", "s", "n"]) c[k] += costat ? 48 : 30;
      return { ...p, ...c, fins: R + (p.fallida ? (costat ? 44 : 28) : 0), pas: e, alt: gran ? 58 : 52, ample: (p.text || 0) + 54 };
    });
  }

  // caixa és on va l'etiqueta: damunt de la vora de baix, o a sota si és petita.
  const caixa = (p) => ({ x: p.x, y: p.y + p.s + (p.s > 60 ? p.alt / 2 - 22 : p.alt / 2 + 6), w: p.ample, h: p.alt });
  const aprop = (c, x, y) => Math.hypot(Math.max(0, Math.abs(x - c.x) - c.w / 2), Math.max(0, Math.abs(y - c.y) - c.h / 2));

  // colloca busca l'escala més gran en què tot hi cap. La de la pregunta va al
  // costat de la pregunta (a baix al mòbil, a la dreta a l'ordinador) i les
  // altres, de gran a petita, on queden més lliures.
  function colloca(pr, f, W, H, guia, costat, frase, retols) {
    const sola = pr.length === 1, marge = sola ? (costat ? 0 : -W * 0.03) : costat ? 40 : 14, max = costat ? 12.4 : 8;
    const dalt = costat ? 72 : retols ? 52 : 14; // a l'ordinador, el menú passa per damunt
    // On va la frase de dalt: cap empremta ni cap etiqueta no hi passa.
    const text = frase && { x: frase[0] / 2, y: frase[2] + frase[1] / 2, w: frase[0], h: frase[1] };
    const toquen = (a, b) => {
      const t = Math.atan2(b.y - a.y, b.x - a.x), d = Math.hypot(b.x - a.x, b.y - a.y);
      if (d < radi(f, a.fins, t) + radi(f, b.fins, t + Math.PI) + 12) return true;
      if (!retols) return false;
      // L'etiqueta tampoc no pot tocar res de l'altra.
      const [p, q] = [caixa(a), caixa(b)];
      return aprop(p, b.x, b.y) < b.fins * 1.12 + 6 || aprop(q, a.x, a.y) < a.fins * 1.12 + 6 ||
        (Math.abs(p.x - q.x) < (p.w + q.w) / 2 + 8 && Math.abs(p.y - q.y) < (p.h + q.h) / 2 + 8);
    };
    let ps;
    // Amb molts canvis, l'escala més petita és la que encara deixa l'empremta dins l'ample.
    const min = Math.min(0.4, W * 0.12 / Math.max(1, ...pr.map((p) => p.dies.reduce((a, d) => a + d.n, 0))));
    for (let e = max; e >= min; e *= 0.95) {
      ps = mides(pr, f, e, costat, costat && H > 500);
      const cap = (p) => {
        const c = retols ? caixa(p) : { x: W / 2, y: H / 2, w: 0, h: 0 };
        if (!retols && text && !costat) {
          const x = text.w, y = text.y + text.h / 2, t = Math.atan2(y - p.y, x - p.x);
          if (Math.hypot(x - p.x, y - p.y) < radi(f, p.fins, t) + 12) return false;
        }
        if (retols && text && (aprop(text, p.x, p.y) < p.fins * 1.2 + 4 || (c.y - c.h / 2 < text.y + text.h / 2 + 8 && c.x - c.w / 2 < text.w))) return false;
        return c.x - c.w / 2 >= 8 && c.x + c.w / 2 <= W - 8 && c.y + c.h / 2 <= H - 6 &&
          p.x - p.o >= marge && p.x + p.e <= W - marge && p.y - p.n >= dalt && p.y + p.s <= H - (sola && !costat ? 0 : 8);
      };
      const g = guia >= 0 ? ps[guia] : null;
      if (sola) {
        const p = ps[0];
        p.x = (W + p.o - p.e) / 2;
        p.y = retols && !costat ? H - p.s - (p.s > 60 ? 40 : 66) : (H + dalt - (retols ? 40 : 0) + p.n - p.s) / 2;
        // Al mòbil es pot apartar una mica del botó de tornar.
        for (const x0 = p.x; p.x <= x0 + (costat ? 0 : 36); p.x += 6) if (cap(p)) return ps;
        continue;
      }
      const posades = [];
      if (g) {
        g.x = costat ? W - Math.max(g.e + 40, g.ample / 2 + 12) : Math.max(g.o + 32, caixa({ ...g, x: 0, y: 0 }).w / 2 + 12);
        g.y = costat ? Math.min(H - g.s - 70, Math.max(H * 0.5, g.n + dalt)) : H - g.s - (g.s > 60 ? 44 : 66);
        if (!cap(g)) continue;
        posades.push(g);
      }
      let be = true;
      for (const p of ps.filter((x) => x !== g).sort((a, b) => b.R - a.R)) {
        let millor = -Infinity, on = null;
        for (let y = dalt + p.n; y <= H - p.s; y += 12) for (let x = marge + p.o; x <= W - marge - p.e; x += 12) {
          Object.assign(p, { x, y });
          if (!cap(p) || posades.some((q) => toquen(p, q))) continue;
          const vora = Math.min(x - p.o, W - x - p.e, y - p.n - dalt + 14, H - y - p.s - 48);
          const lliure = Math.min(vora * 1.5, ...posades.map((q) => Math.hypot(q.x - x, q.y - y) - q.R - p.R));
          if (lliure > millor) millor = lliure, on = { x, y };
        }
        if (!on) { be = false; break; }
        Object.assign(p, on);
        posades.push(p);
      }
      if (be) return ps;
    }
    return null;
  }

  // bandes són els dies d'un projecte, del més gran (avui) al centre.
  function bandes(p, f, gruix) {
    const fons = [];
    let r = p.nucli;
    for (const { n, fa } of p.dies) {
      if (!n) continue;
      const dins = r;
      r += p.pas * n;
      let l = "";
      for (let c = 1; c < n; c++) l += anell(f, dins + c * p.pas);
      fons.unshift(svg("g", { class: `banda b${6 - Math.min(6, fa)}` }, svg("path", { class: "fons", d: anell(f, r) }),
        l && svg("path", { class: "linies", d: l, "stroke-width": Math.round(Math.min(2.2, p.pas * gruix) * 100) / 100 })));
    }
    return [...fons, svg("path", { class: "nucli", d: anell(f, p.nucli) })];
  }

  // pinta dibuixa dades = {trets, nom, guia, sola, frase: [ample, alt, dalt] del text
  // de dalt, projectes: [{nom, que, diu, dies: [{n, fa}], fallida}]}. fa és quants dies fa d'aquell
  // dia: 0 és avui. guia és l'índex del projecte de la pregunta, o -1. costat
  // diu si la pregunta és a la dreta (i no a sota). toca(i) rep el que es toca.
  function pinta(arrel, dades, W, H, costat, toca) {
    const mida = (classe, t) => {
      const e = svg("text", { class: classe }, t);
      arrel.append(e);
      const w = e.getComputedTextLength();
      e.remove();
      return w;
    };
    const pr = dades.projectes.map((p) => ({ ...p, text: Math.ceil(Math.max(mida("nom", p.nom), mida("que", p.que))) }));
    const f = contorn(dades.trets), ps = colloca(pr, f, W, H, dades.guia, costat, dades.frase, !dades.sola);
    if (!ps) return false;
    const gran = costat ? 1.5 : 1, fora = [];
    membrana(ps, f, costat ? [74, 42] : [40, 24], costat ? 80 : 54).forEach((d, i) => fora.push(svg("path", { class: `mem m${i}`, d })));
    ps.forEach((p, i) => {
      const cos = svg("g", { class: "cos-e" }, ...bandes(p, f, costat ? 0.24 : 0.3));
      const g = svg("g", { class: "empremta" + (i === dades.guia ? " troballa" : ""), transform: `translate(${n1(p.x)} ${n1(p.y)})` },
        svg("path", { class: "zona", d: anell(f, Math.max(24, p.R + 6)) }), cos,
        p.fallida && svg("path", { class: "fallida", d: anell(f, p.R + (costat ? 44 : 28)) }));
      if (!dades.sola) {
        const c = caixa({ ...p, x: 0, y: 0 }), x = c.w / 2 - 20;
        g.append(svg("g", { class: "etiqueta", transform: `translate(0 ${n1(c.y)})` },
          svg("rect", { x: n1(-c.w / 2), y: -c.h / 2, width: n1(c.w), height: c.h, rx: c.h / 2 }),
          svg("text", { class: "nom", x: n1(18 - c.w / 2), y: p.alt > 52 ? -4 : -3 }, p.nom),
          svg("text", { class: "que", x: n1(18 - c.w / 2), y: p.alt > 52 ? 18 : 15 }, p.que),
          svg("path", { class: "fletxa", d: `M${n1(x - 3)} -5L${n1(x + 2)} 0L${n1(x - 3)} 5` })));
      }
      if (!dades.sola) {
        for (const [k, v] of Object.entries({ role: "button", tabindex: "0", "aria-label": p.diu })) g.setAttribute(k, v);
        g.addEventListener("click", () => toca(i));
        g.addEventListener("keydown", (ev) => {
          if (ev.key !== "Enter" && ev.key !== " ") return;
          ev.preventDefault();
          toca(i);
        });
      }
      fora.push(g);
    });
    arrel.setAttribute("viewBox", `0 0 ${W} ${H}`);
    arrel.setAttribute("role", dades.sola ? "img" : "group");
    arrel.setAttribute("aria-label", dades.nom);
    arrel.replaceChildren(...fora);
    return true;
  }

  // fitxa és una empremta sola per a una fitxa, amb el centre a [dreta, dalt] de
  // la cantonada. L'element fa just el que ocupa: cap text no li va a sobre.
  function fitxa(trets, dies, pas, [dreta, dalt], gran) {
    const f = contorn(trets), [p] = mides([{ nom: "", que: "", dies }], f, pas, gran, gran);
    return svg("svg", { class: "traç", "aria-hidden": "true", width: Math.ceil(dreta + p.o), height: Math.ceil(dalt + p.s) },
      svg("g", { transform: `translate(${n1(p.o)} ${dalt})` }, ...bandes(p, f, 0.34)));
  }

  // paper és la mateixa empremta amb línies i prou, per imprimir.
  function paper(trets, dies, pas) {
    const f = contorn(trets), [p] = mides([{ nom: "", que: "", dies }], f, pas), n = dies.reduce((a, d) => a + d.n, 0);
    let d = "";
    for (let c = 1; c <= n; c++) d += anell(f, p.nucli + c * pas);
    return svg("svg", { class: "traç-paper", "aria-hidden": "true", viewBox: "-92 -96 184 196", width: 184, height: 196 },
      d && svg("path", { d }), svg("path", { class: "centre-paper", d: anell(f, p.nucli) }));
  }

  return { pinta, fitxa, paper };
})();
