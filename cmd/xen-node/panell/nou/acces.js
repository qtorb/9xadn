// Què llegeix cada IA. Les mateixes regles que p3_acces_assistents.go:
// TestAccesIgualQueElMotor compara els dos resultats amb les mateixes notes.
// En Go, \s només són els espais ASCII; per això aquí tampoc no es fa servir \s.
const ACCES = (() => {
  const E = '[\\t\\n\\f\\r ]';
  const IMPORT = new RegExp(`[$€£]${E}?\\d(?:[\\d.,]*\\d)?|\\d(?:[\\d.,]*\\d)?${E}?(?:[$€£]|(?:EUR|USD|GBP)\\b(?:${E}?/${E}?(?:EUR|USD|GBP)\\b)?)|\\b(?:EUR|USD|GBP)${E}?\\d(?:[\\d.,]*\\d)?`, 'gi');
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
