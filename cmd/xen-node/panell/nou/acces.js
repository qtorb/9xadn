// Què llegeix cada IA. Les mateixes regles que p3_acces_assistents.go:
// TestAccesIgualQueElMotor compara els dos resultats amb les mateixes notes.
const ACCES = (() => {
  // Els imports: la mateixa expressió que reImport, muntada amb les mateixes
  // peces (p3_acces_assistents.go). Si se'n canvia una, cal canviar l'altra.
  const IMPORT = (() => {
    const r = String.raw, espai = ' \u00a0\u1680\u2000-\u200b\u202f\u205f\u2060\u3000\ufeff';
    const H = `[${espai}]`, S = r`[\t\n\f\r` + `${espai}]`;
    const milers = r`\d{1,3}(?:[.,'’]\d{3})*(?:` + H + r`\d{3})+(?:[.,]\d+)?`, simple = r`\d(?:[\d.,'’]*\d)?`;
    const num = r`(?:\b` + `${milers}|${simple})(?:[.,][-–—])?`, darrere = `(?:${milers}|${simple})`, guio = `${H}?[-–—]${H}?`;
    const curta = '(?:k|mm?|bn)', llarga = '(?:mil|miles|milers?|milions|millones|thousand|millions?|billions?)', llargaO = '(?:mili[oó]|mill[oó]n)';
    const magnitud = `(?:${llarga}|${llargaO}|${curta})`, magnitudD = `(?:${curta}` + r`\b|` + `${H}?${llarga}` + r`\b|` + `${H}?${llargaO})?`;
    const enllac = `(?:d['’]|de${S})?`, simbol = '[$€£]', codi = '(?:EUR|USD|GBP)';
    const nom = '(?:eur(?:s|os?)?|usd|gbp|d[oòó]lars?|d[oó]lares|dollars?|lliur(?:a|es)|libras?|pounds?)';
    const abans = r`(?:(?:\b[km])?` + simbol + r`|\b` + `${codi})${S}?${darrere}(?:${guio}${darrere}){0,2}${magnitudD}`;
    const despres = `${num}(?:${guio}${num}){0,2}${S}?(?:${magnitud}${S}?)?${enllac}(?:${simbol}(?:${darrere}${magnitudD})?|${nom}` + r`\b(?:` + `${S}?/${S}?${codi}` + r`\b)?)`;
    return new RegExp(`(?:${abans}|${despres})`, 'gi');
  })();
  const CORREU = /[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(?:\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}/g;
  const norma = s => String(s || '').trim().split(/\s+/).join(' ').toLowerCase();

  // La política d'una IA: la seva clau i, si no hi és, la de totes («*»).
  const politica = (mapa, clau) => (mapa && (mapa[clau] || mapa['*'])) || {};

  // Una nota és { clau, valor, projecte, tier }, com a GET /api/memoria.
  const veu = (nota, p) => {
    if (p.nivell_maxim === 'core' && nota.tier === 'archive') return false;
    const ps = p.projectes_permesos || [];
    return !ps.length || (norma(nota.projecte) !== '' && ps.some(x => norma(x) === norma(nota.projecte)));
  };

  // El text en trossos: { x } es llegeix, { tapa: 'correu' | 'import' } no.
  const talla = (trossos, re, tapa) => trossos.flatMap(tr => {
    if (tr.tapa) return [tr];
    const out = []; let i = 0;
    for (const m of tr.x.matchAll(re)) { out.push({ x: tr.x.slice(i, m.index) }, { tapa }); i = m.index + m[0].length; }
    return [...out, { x: tr.x.slice(i) }].filter(q => q.tapa || q.x);
  });
  const trossos = (text, p) => {
    let r = [{ x: String(text) }];
    if (p.amaga_correus) r = talla(r, CORREU, 'correu');
    if (p.amaga_imports) r = talla(r, IMPORT, 'import');
    return r;
  };
  const lectura = (nota, p) => !veu(nota, p) ? 'amaga' : [nota.clau, nota.valor].some(x => trossos(x, p).some(q => q.tapa)) ? 'tapa' : 'veu';
  return { norma, politica, veu, trossos, lectura };
})();
if (typeof module !== 'undefined') module.exports = ACCES;
