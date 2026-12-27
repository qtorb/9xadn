{
const $ = s => document.querySelector(s), esc = s => String(s).replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`);
const IDX = { en: 0, ca: 1, es: 2 };
let L = 'en';
const t = (k, v = {}) => TEXTOS[k][IDX[L]].replace(/\{(\w+)\}/g, (_, x) => v[x] ?? '');
const ic = n => `<svg class="ic" aria-hidden="true"><use href="#i-${n}"/></svg>`;
const NOM = { claude: 'Claude Desktop', grok: 'Grok Build' };

// ---------- dades d'exemple ----------
const loc = v => (Array.isArray(v) ? v[IDX[L]] : v).replaceAll('{w}', t('o.webS'));            // el text d'exemple surt en l'idioma triat; el que escriu la persona, tal com és
const llista = a => a.join(({ en: ' and ', ca: ' i ', es: ' y ' })[L]);
const IAS = Object.keys(NOM);
const reglesDe = org => REGLES[org].map((x, i) => ({ id: 'r' + i, x }));
const lims = () => Object.fromEntries(IAS.map(i => [i, { projectes: [], imports: false, correus: false, arxiu: false }]));
const meva = n => ({ id: 'meva', x: TEXTOS['ext.' + n] });
// Zero: res creat, cap IA. «pend» és la pantalla del recorregut on som.
let trobades = ['claude', 'grok'];   // només al prototip: quines IA hi ha a l'ordinador
const cam = o => ({ v: 'tria', tipus: 'nou', k: '', d: '', ex: 0, text: null, ia: '', cap: false, copiat: false, mal: '', ...o });
const zero = o => ({ dia: 1, org: 'nou', nom: '', k: '', d: '', cap: false, pausa: false, metriques: true, peticio: '', regles: [], notes: [], altres: [], con: {}, llegit: {}, vell: {}, lim: lims(), pend: cam(o) });
const fr = (x, d) => loc(x).replaceAll('{d}', d || t('o.webS'));
function creat(k, d, cap, text) {     // el que queda quan s'acaba el pas 1
  const p = PLANTILLES[k];
  return { org: k + (d || '') + S0++, k, d, cap, nom: k === 'buit' ? p.nom : d ? `${d} ${p.curt}` : p.nom, notes: [], peticio: '', lim: lims(),
    regles: k === 'buit' ? [{ id: 'meva', x: text }] : p.regles.map((x, i) => ({ id: 'r' + i, x: x.map(y => y.replaceAll('{d}', d || '{w}')) })) };
}
let S0 = 0;
const dia1 = () => ({ ...zero(), pend: null, ...creat('seo', 'yourbrand.com', true), con: { claude: true }, llegit: { claude: 't.now' } });
const N = (id, ti, x, a) => ({ id, ti, x, p: '', a, ll: a === 'tu' });
const seoViu = () => ({ ...dia1(), dia: 0, con: { claude: true, grok: true }, llegit: { claude: 't.4m', grok: 't.18m' }, notes: [
  N(1, ['Main redirects', 'Redireccions principals', 'Redirecciones principales'], TEXTOS['d.a'], 'claude'), N(2, ['Home page check', 'Comprovació de la portada', 'Comprobación de la portada'], ['Title and canonical are fine. The sitemap is missing 2 pages.', 'El títol i el canonical estan bé. Al sitemap hi falten 2 pàgines.', 'El título y el canonical están bien. Faltan 2 páginas en el sitemap.'], 'claude'), N(3, ['Site owner', 'Responsable del web', 'Responsable de la web'], ['Clara Roca approves every URL change.', 'La Clara Roca aprova cada canvi d’URL.', 'Clara Roca aprueba cada cambio de URL.'], 'tu')] });
// Un dia qualsevol, amb una petició que espera.
const decisio = () => ({
  dia: 0, org: 'project-guardian', nom: TEXTOS['tpln.project-guardian'], pausa: false, metriques: true, peticio: 'espera', pend: null, regles: reglesDe('project-guardian'),
  con: { claude: true, grok: true }, llegit: { claude: 't.4m', grok: 't.18m' },
  notes: [
    { id: 1, ti: ['Final price for Tramuntana', 'Preu final de Tramuntana', 'Precio final de Tramuntana'], x: ['€12,400 without VAT. Valid until 31 January.', '12.400 € sense IVA. Vàlid fins al 31 de gener.', '12.400 € sin IVA. Válido hasta el 31 de enero.'], p: 'Tramuntana', a: 'tu', ll: true },
    { id: 2, ti: ['Tramuntana contact', 'Contacte de Tramuntana', 'Contacto de Tramuntana'], x: ['Clara Roca, clara@tramuntana.example. Replies in the mornings.', 'Clara Roca, clara@tramuntana.example. Respon als matins.', 'Clara Roca, clara@tramuntana.example. Responde por las mañanas.'], p: 'Tramuntana', a: 'claude' },
    { id: 3, ti: ['Tramuntana scope', 'Abast de Tramuntana', 'Alcance de Tramuntana'], x: ['Website and identity. The online shop is out.', 'Web i identitat. La botiga en línia queda fora.', 'Web e identidad. La tienda en línea queda fuera.'], p: 'Tramuntana', a: 'tu', ll: true },
    { id: 4, ti: ['Meeting with Vidal', 'Reunió amb Vidal', 'Reunión con Vidal'], x: ['Tuesday 12 January, at 10.', 'Dimarts 12 de gener, a les 10.', 'Martes 12 de enero, a las 10.'], p: 'Vidal', a: 'grok' },
    { id: 5, ti: ['Vidal rate', 'Tarifa de Vidal', 'Tarifa de Vidal'], x: ['€85 per hour, 4 hours minimum.', '85 € per hora, amb un mínim de 4 hores.', '85 € por hora, con un mínimo de 4 horas.'], p: 'Vidal', a: 'tu', ll: true },
    { id: 6, ti: ['How I write', 'Com escric', 'Cómo escribo'], x: ['Informal, short sentences, no jargon.', 'De tu, amb frases curtes i sense anglicismes.', 'De tú, con frases cortas y sin anglicismos.'], p: '', a: 'tu', ll: true },
  ],
  lim: { ...lims(), claude: { projectes: ['Tramuntana'], imports: false, correus: true, arxiu: false } },
  altres: [
    { org: 'multi-llm-context', nom: TEXTOS['tpln.multi-llm-context'], estat: 'pausat', regles: reglesDe('multi-llm-context'), notes: [{ id: 1, ti: ['How I write', 'Com escric', 'Cómo escribo'], x: ['Short sentences.', 'Frases curtes.', 'Frases cortas.'], p: '', a: 'tu', ll: true }], lim: lims() },
    { org: 'personal-sentinel', nom: ['2025 archive', 'Arxiu 2025', 'Archivo 2025'], estat: 'hibernat', regles: reglesDe('personal-sentinel'), notes: [], lim: lims() }],
});
let S = zero(), lent = 'tu', menu = '', ob = '', edita = 0, regla = '', filtre = 'all', tancat = false;
const connectades = () => IAS.filter(i => S.con[i]);

// ---------- què veu cada IA: la mateixa regla que aplica el motor ----------
const RI = /[$€£]\s?\d(?:[\d.,]*\d)?|\d(?:[\d.,]*\d)?\s?(?:[$€£]|(?:EUR|USD|GBP)\b)/g, RC = /[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}/g;
function com(n, ia) {
  if (ia === 'tu') return 'veu';
  const l = S.lim[ia];
  if ((l.arxiu && n.arx) || (l.projectes.length && !l.projectes.includes(n.p))) return 'amaga';
  return (l.imports && loc(n.x).match(RI)) || (l.correus && loc(n.x).match(RC)) ? 'tapa' : 'veu';
}
function textCom(n, ia) {
  let x = esc(loc(n.x));
  if (ia === 'tu') return x;
  if (S.lim[ia].correus) x = x.replace(RC, () => `<span class="tap">${t('see.email1')}</span>`);
  if (S.lim[ia].imports) x = x.replace(RI, () => `<span class="tap">${t('see.amount1')}</span>`);
  return x;
}
const linies = ia => S.notes.map(n => ia !== 'tu' && !S.con[ia] ? 'amaga' : com(n, ia));
function frase(ia) {
  const n = linies(ia).filter(e => e !== 'amaga').length, T = S.notes.length, l = S.lim[ia];
  const am = [l.imports && t('see.amounts'), l.correus && t('see.emails')].filter(Boolean).join(', ');
  if (S.vell[ia]) return { gran: t('ia.old'), petit: t('see.offX') };
  if (!S.con[ia]) return { gran: t('see.off'), petit: t('see.offX') };
  if (!S.llegit[ia]) return { gran: t('ia.wait'), petit: t('ia.waitX') };
  if (!T) return { gran: t('see.zero'), petit: t('see.zeroX') };
  return { gran: n === T && T === 1 ? t('see.one') : n === T ? t('see.all', { t: T }) : n ? t('see.some', { n, t: T }) : t('see.none'), petit: am ? am[0].toUpperCase() + am.slice(1) : t('see.nothingHidden') };
}
const obert = ia => { const l = S.lim[ia]; return !l.projectes.length && !l.imports && !l.correus && !l.arxiu; };
const dib = (ia, o = {}) => { const f = ia === 'tu' ? { gran: loc(S.nom), petit: '' } : frase(ia); return organismeSVG(S.org, linies(ia), { text: o.mut ? '' : esc(`${ia === 'tu' ? '' : NOM[ia] + '. '}${f.gran}. ${f.petit}`), ...o }); };

// ---------- pantalles ----------
const NAV = [['inici', 'home', 'casa'], ['memoria', 'memory', 'memo'], ['assistents', 'ai', 'lent'], ['activitat', 'activity', 'acti']];
const boto = ([h, k, i], on) => `<button data-a="ves" data-v="${h}" ${on === h ? 'aria-current="page"' : ''}>${ic(i)}<span>${t('nav.' + k)}</span>${h === 'inici' && pendents() ? `<span class="n">1</span>` : ''}</button>`;
const pendents = () => S.peticio === 'nota' || S.peticio === 'csv' || S.peticio === 'espera';
const metr = c => `<button class="int petit ${c}" role="switch" aria-checked="${S.metriques}" data-a="met" title="${t('foot.metricsHelp')}"><span>${t('foot.metrics')}</span><i></i></button>`;
const triaOrg = () => `<div class="menu mq">${S.altres.map((o, i) => `<button data-a="orgusa" data-v="${i}">${esc(loc(o.nom))}</button>`).join('')}<button data-a="orgnou">${t('org.new')}</button><button data-a="ves" data-v="configuracio">${t('set.manage')}</button></div>`;
const barra = on => `<aside class="barra">
  <div class="qui-o">${S.nom ? `<button class="quin" data-a="menu" data-v="org" aria-expanded="${menu === 'org'}"><span>${organismeSVG(S.org, linies('tu'), { cls: 'mini' })}</span><span><span class="sr">${t('org.label')}: </span><b>${esc(loc(S.nom))}</b>${S.pausa ? `<span class="petit suau punt off">${t('org.off')}</span>` : ''}</span>${ic('tria')}</button>${menu === 'org' ? triaOrg() : ''}` : `<button class="quin" data-a="reprèn"><span class="mono">${ic('mesu')}</span><b>${t('org.none')}</b></button>`}</div>
  <nav class="nav" aria-label="9xADN">${NAV.map(n => boto(n, on)).join('')}<span class="mob">${boto(['configuracio', 'settings', 'roda'], on)}</span></nav>
  <div class="peu"><div class="nav sola">${connectades().length ? `<button data-a="pausa">${ic(S.pausa ? 'play' : 'pausa')}<span>${t(S.pausa ? 'resume' : 'pause')}</span></button>` : ''}${boto(['configuracio', 'settings', 'roda'], on)}<button data-a="com">${ic('com')}<span>${t('how')}</span></button></div>${metr('sola')}</div></aside>`;
const pag = (on, cos) => `<div class="app">${barra(on)}<main class="pag" id="cont">${cos}<footer class="mob peu-m"><button class="txt" data-a="com">${ic('com')}${t('how')}</button><button class="txt" data-a="pausa">${ic(S.pausa ? 'play' : 'pausa')}${t(S.pausa ? 'resume' : 'pause')}</button><p class="petit suau">${t('foot.local')}</p>${metr('')}</footer></main></div>`;
const cap = (k, sub, dreta = '') => `<div class="cap"><div><h1>${t('h.' + k)}</h1><p class="suau">${t('sub.' + sub)}</p></div>${dreta}</div>`;

// El model mental, en tres peces. Només surt a «Com funciona 9xADN», quan algú el demana.
function model(on, o = {}) {
  const org = o.org || S.org, lin = o.lin || linies('tu'), p = (k, fig) => `<div class="peca ${on === k ? 'on' : ''}"><div class="fig">${fig}</div><div><b>${t('m.' + k)}</b><span>${t(`m.${k}X`)}</span></div></div>`;
  const nus = k => `<div class="nus"><svg viewBox="0 0 64 16" aria-hidden="true"><path d="M2 8h60M8 2 2 8l6 6M56 2l6 6-6 6"/></svg><span>${t('m.' + k)}</span></div>`;
  return `<div class="model ${o.cls || ''}">${p('ai', `<span class="mono">C</span><span class="mono">G</span>`)}${nus('l1')}${p('org', organismeSVG(org, lin, { cls: 'mini', ajusta: 1 }))}${nus('l2')}${p('you', `<span class="mono tu">${ic('tu')}</span>`)}</div>`;
}

// ---------- inici ----------
const feina = () => { const p = PLANTILLES[S.k]; if (!p || S.k === 'buit') return null; const ia = NOM[IAS.find(i => S.llegit[i])]; return S.cap || (S.k === 'ads') ? { h: fr(p.feinaT, S.d), q: fr(p.feina, S.d) } : { h: t('l.offT', { ia }), q: t('l.offQ', { d: S.d || t('o.webS') }) }; };
// El que falta. Surt del que hi ha, no d'un estat desat. Un sol pas alhora; quan no en falta cap, no surt.
function manca() {
  const ll = IAS.find(i => S.con[i] && S.llegit[i]), con = connectades()[0], vell = IAS.find(i => S.vell[i]);
  if (!S.nom) return { n: 1, h: t('l.0'), b: ['reprèn', t('l.b0')] };
  if (vell && !ll) return { n: 2, h: t('l.re', { ia: NOM[vell] }), x: t('l.reX'), b: ['afegeix', t('l.b3'), vell], sol: true };
  if (!con) return { n: 2, h: t('l.ai'), b: ['afegeix', t('l.b1')] };
  if (!ll) return { n: 2, h: t('l.test', { ia: NOM[con] }), b: ['prova', t('l.b2'), con] };
  if (S.notes.length || S.amagat) return null;
  const f = feina();
  return f ? { n: 3, h: f.h, x: t('l.jobX', { ia: NOM[ll] }), q: f.q, b: ['feina', t('o.copy')], amaga: true } : { n: 3, h: t('l.note'), x: t('l.noteX'), b: ['nova', t('home.write')], amaga: true };
}
const tic = () => `<span class="bolv">${ic('fet')}</span>`;
function campInici() {
  const ia = NOM.claude;
  if (S.pausa) return ['atur', `<h1>${t('home.paused')}</h1><p>${t('home.pausedText')}</p><div class="accions"><button class="pri" data-a="pausa">${t('resume')}</button></div>`];
  if (S.peticio) { const nt = S.peticio === 'nota';
    return ['decideix', `<p class="gran"><b>${t('home.asks', { ia })}</b></p><h1>${t(nt ? 'd.note' : 'd.csv')}</h1>
    ${nt ? `<dl><div><dt>${t('home.now')}</dt><dd>${t('d.a')}</dd></div><div><dt>${t('d.after')}</dt><dd>${t('d.b')}</dd></div><div><dt>${t('home.why')}</dt><dd>${t('d.why')}</dd></div></dl>`
      : `<table class="taula"><thead><tr><th scope="col">${t('d.from')}</th><th scope="col">${t('d.to')}</th></tr></thead><tbody>${[['/shop', '/products'], ['/about-us', '/about'], ['/blog/2019', '/blog']].map(x => `<tr><td>${x[0]}</td><td>${x[1]}</td></tr>`).join('')}</tbody></table>`}
    <div class="dues"><div><button class="pri" data-a="aprova" aria-describedby="q-si">${t('home.approve')}</button><p class="petit" id="q-si">${t(nt ? 'd.noteY' : 'd.csvY')}</p></div><div><button class="sec" data-a="rebutja" aria-describedby="q-no">${t('home.reject')}</button><p class="petit" id="q-no">${t('d.no', { ia })}</p></div></div>`]; }
  const m = manca();
  if (m) { const ll = IAS.find(i => S.llegit[i]), noms = [t('l.d1'), ll ? t('l.d2', { ia: NOM[ll] }) : t('l.d2p'), t('l.d3')];
    return ['calma', `${m.sol ? '' : `<ol class="llista">${noms.map((x, i) => `<li class="${i + 1 === m.n ? 'ara' : ''}" ${i + 1 === m.n ? 'aria-current="step"' : ''}>${i + 1 < m.n ? tic() : '<span class="buida"></span>'}${x}</li>`).join('')}</ol>`}<h1>${m.h}</h1>${m.x ? `<p>${m.x}</p>` : ''}${m.q ? `<p class="cita">${esc(m.q)}</p>` : ''}<div class="accions"><button class="pri" data-a="${m.b[0]}" data-v="${m.b[2] || ''}">${m.b[1]}</button>${m.amaga ? `<button class="txt" data-a="amaga">${t('l.hide')}</button>` : ''}</div>`]; }
  return ['calma', `<h1>${t('home.ok')}</h1><p class="gran">${t('home.okText', { ia: llista(connectades().map(i => NOM[i])) })}</p>`];
}
function inici() {
  const [c, cos] = campInici(), ias = IAS.filter(i => trobades.includes(i) || S.con[i]), act = fets().filter(x => x !== 'AHIR').slice(0, 3);
  return pag('inici', `<section class="camp ${c}"><div class="dib" id="dib">${dib('tu', { espera: c === 'decideix', cls: 'neix' })}</div><div class="diu">${cos}</div></section>
  ${!S.nom || !ias.length ? '' : `<section class="bloc"><h2>${t('home.sees')}</h2>${ias.map(ia => { const f = frase(ia), on = S.con[ia], ll = on && S.llegit[ia];
    const cap = manca()?.b[0] === 'afegeix' ? '' : `<span class="txt">${t(on ? 'see.change' : 'see.connect')}</span>`, cos1 = `${dib(ia, { cls: 'mini', mut: 1 })}<span><h3>${NOM[ia]}</h3><span>${f.gran}</span>${ll && Object.values(S.lim[ia]).some(x => x === true || x.length) ? `<span>. ${f.petit}</span>` : ''}${ll ? `<span class="suau">. ${t('ia.read', { q: t(S.llegit[ia]) })}</span>` : ''}</span>`;
    return cap ? `<button class="fila ${on ? '' : 'off'}" data-a="${on ? 'limita' : 'afegeix'}" data-v="${ia}" ${on ? `data-ull="${ia}"` : ''}>${cos1}${cap}</button>` : `<div class="fila off">${cos1}</div>`; }).join('')}</section>`}
  ${act.length ? `<section class="bloc"><div class="capb"><h2>${t('home.last')}</h2><button class="txt" data-a="ves" data-v="activitat">${t('home.allact')}</button></div>${act.join('')}</section>` : ''}`);
}
function fetsV5(f) {
  const r = [], C = { ia: NOM.claude }, G = { ia: NOM.grok };
  if (S.fets) { const x = t(S.fets[0] === 'nota' ? 'd.note' : 'd.csv'); r.push(S.fets[1] === 'si' ? f('meu', 'fet', t('t.now'), t('act.approved', C), x) : f('meu', 'no', t('t.now'), t('act.rejected', C), x)); }
  if (S.dia) { S.notes.forEach(n => r.push(f(n.a === 'tu' ? 'meu' : '', 'llapis', t('t.now'), n.a === 'tu' ? t('mem.saved') : t('act.saved', { ia: NOM[n.a] }), esc(loc(n.ti)))));
    IAS.filter(i => S.llegit[i]).forEach(i => r.push(f('', 'ull', t('t.now'), t('act.first', { ia: NOM[i] })))); connectades().forEach(i => r.push(f('meu', 'fet', t('t.now'), t('act.connected', { ia: NOM[i] })))); if (S.nom) r.push(f('meu', 'mesu', t('t.now'), t('act.created', { o: esc(loc(S.nom)) }))); return r; }
  if (S.peticio) r.push(f('', 'ma', '9:42', t('act.asked', C), t(S.peticio === 'nota' ? 'd.note' : 'd.csv')));
  return [...r, f('', 'ull', '9:41', t('act.read', C)), f('', 'ull', '9:27', t('act.read', G)), 'AHIR', f('atu', 'pany', '18:03', t('act.blocked', G), t('act.blockedSub')), f('', 'llapis', '17:50', t('act.saved', C), loc(S.notes[1].ti))];
}

// ---------- posada en marxa ----------
const PAS = { tria: 1, web: 1, regla: 1, cap: 1, ia: 2, reinicia: 2, prova: 3, fet: 3 };
const prompt1 = () => S.d ? t('o.q', { d: S.d }) : t('o.q0');
// Una pregunta per pantalla. El botó principal va sempre sota el contingut, a l'esquerra.
function cami() {
  const o = S.pend, ia = NOM[o.ia], p = PLANTILLES[o.k], T = (k, x = {}) => `<h1 id="c-t" tabindex="-1">${t(k, { ia, ...x })}</h1>`, G = (k, x = {}) => `<p class="gran suau">${t(k, { ia, ...x })}</p>`;
  const d = esc(o.d), F = x => `<div class="accions">${x}</div>`, pri = (a, k, v = '') => `<button class="pri" data-a="${a}" data-v="${v}">${t(k)}</button>`, sec = (a, k, v = '') => `<button class="txt" data-a="${a}" data-v="${v}">${t(k)}</button>`;
  const qui = IAS.filter(i => trobades.includes(i) && !S.con[i] && (!o.nomes || o.nomes === i));
  return {
    tria: () => T('o.1') + G('o.1x') + `<div class="quatre">${Object.entries(PLANTILLES).map(([k, x]) => `<button class="targ" data-a="tria" data-v="${k}">${organismeSVG(x.nom, [], { cls: 'mini' })}<span><b>${x.nom}</b><span>${loc(x.fa)}</span></span></button>`).join('')}</div>`,
    web: () => T('o.web') + G('o.webX') + `<form data-w="1" novalidate><label class="camp-w">${t('o.webL')}<input id="c-w" value="${d}" placeholder="${t('o.webP')}" autocomplete="url" inputmode="url" spellcheck="false" ${o.mal ? 'aria-invalid="true" aria-describedby="c-m"' : ''}></label>${o.mal ? `<p class="mal" id="c-m" role="alert">${ic('no')}${t(o.mal)}</p>` : ''}<div class="accions"><button class="pri">${t('o.next')}</button>${sec('webno', 'o.webN')}</div></form>
      <details class="mes"><summary>${t('o.reg')}</summary><ul class="llr">${p.regles.map(x => `<li>${esc(fr(x, ''))}</li>`).join('')}</ul><p class="petit suau">${t('o.regX')}</p></details>`,
    regla: () => T('o.rule') + G('o.ruleX') + `<textarea id="c-x" rows="2" maxlength="500" aria-label="${t('o.rule')}">${esc(o.text ?? t('ext.' + o.ex))}</textarea>` + F(pri('regla1', 'o.next') + sec('exemple', 'c.1o')),
    cap: () => T('o.cap', { d }) + `<ul class="permis">${[['ull', t('o.cap1', { d })], ['fet', t('o.cap2', { f: loc(p.fitxer) })], ['no', t(o.k === 'ads' ? 'o.cap3a' : 'o.cap3')], ...(o.k === 'ads' ? [['pany', t('o.cap4')]] : [])].map(([i, x]) => `<li>${ic(i)}<span>${x}</span></li>`).join('')}</ul>` + F(pri('cap', 'o.capY', 'si') + sec('cap', 'o.capN', 'no') + `<span class="petit suau">${t('o.capF')}</span>`),
    ia: () => !qui.length ? T('e.none') + G('e.noneX') + F(pri('mira', 'e.again') + sec('ma', 'e.manual'))
      : (qui.length > 1 ? T('o.2') : T('o.2one', { ia: NOM[qui[0]] })) + G('o.2x') + `<div class="duesia">${qui.map(i => `<button class="targ ampla" data-a="c2" data-v="${i}"><span class="mono">${NOM[i][0]}</span><span><b>${NOM[i]}</b><span>${t('o.2found')}</span></span><span class="pri">${t('l.b1')}</span></button>`).join('')}</div>`,
    reinicia: () => T('o.2saved') + `<ol class="dos"><li>${t(o.ia === 'claude' ? 'o.2r1' : 'o.2r1g')}</li><li>${t('o.2r2')}</li></ol><p class="espera" role="status">${t('o.2w', { ia })}</p>` + F(sec('reiniciat', 'o.2b')),
    prova: () => T('o.3') + G('o.3x') + `<p class="cita" id="c-q">${esc(prompt1())}</p>` + F(`<button class="${o.copiat ? 'sec' : 'pri'}" data-a="c3" id="c-c">${ic('copia')}${t(o.copiat ? 'o.copied' : 'o.copy')}</button>`) + `<p class="espera" role="status">${t('o.3w', { ia })}</p><details class="mes"><summary>${t('o.stuck')}</summary><p>${t('o.stuckX', { ia })}</p></details>`,
    fet: () => `<h1 id="c-t" tabindex="-1">${tic()}${t('o.ok', { ia })}</h1><div class="verd" role="status"><p>${t('o.okT', { h: o.hora, o: esc(loc(S.nom)) })}</p><p>${t('o.okX')}</p><ul class="llr">${S.regles.map(x => `<li>${esc(loc(x.x))}</li>`).join('')}</ul></div>` + F(pri('acaba', 'o.go')),
  }[o.v]();
}
function primera() {
  if (!S.pend) return inici();
  const o = S.pend, pas = PAS[o.v], fet = o.v === 'fet', dreta = o.v === 'prova' ? 'o.3n' : o.tipus === 'nou' ? 'o.skip' : o.connectat ? 'o.3n' : 'o.cancel';
  const enrere = ['web', 'regla', 'cap'].includes(o.v) || (o.v === 'prova' && o.connectat);
  return `<main class="prim" id="cont"><div class="dalt"><ol class="on">${[1, 2, 3].map(n => { const ok = n < pas || fet; return `<li class="${ok ? 'fet' : n === pas ? 'ara' : ''}" ${n === pas && !fet ? 'aria-current="step"' : ''}><span>${ok ? ic('fet') : n}</span>${t('o.s' + n)}</li>`; }).join('')}</ol>${o.v === 'tria' ? `<div class="llengues" role="group" aria-label="${t('set.lang')}">${[['en', 'English'], ['ca', 'Català'], ['es', 'Español']].map(([l, n]) => `<button data-a="llengua" data-v="${l}" lang="${l}" aria-pressed="${L === l}">${n}</button>`).join('')}</div>` : ''}</div>
  <div class="una"><section class="cosa">${cami()}</section></div>
  ${fet ? '<span></span>' : `<p class="surt">${enrere ? `<button class="txt" data-a="c0">${t('o.back')}</button>` : o.v === 'tria' ? `<button class="txt" data-a="importa">${t('o.imp')}</button>` : ''}<button class="txt" data-a="mestard">${t(dreta)}</button></p>`}</main>`;
}

function memoria() {
  const g = {}; S.notes.forEach(n => (g[n.p] ??= []).push(n));
  const vista1 = r => regla === r.id ? formRegla(r) : `<li><span>${esc(loc(r.x))}</span><button class="txt" data-a="regla" data-v="${r.id}" aria-label="${t('mem.edit')}: ${esc(loc(r.x))}">${t('mem.edit')}</button></li>`;
  const formRegla = r => `<li><form class="edit" data-r="${r.id}"><label>${t('mem.ruleText')}<textarea id="e-r" rows="2" required placeholder="${esc(t('ext.0'))}">${esc(loc(r.x))}</textarea></label><div class="accions"><button class="pri clar">${t('mem.save')}</button><button type="button" class="txt" data-a="cancel">${t('mem.cancel')}</button>${r.x ? `<button type="button" class="txt" data-a="treuregla" data-v="${r.id}">${t('mem.delete')}</button>` : ''}</div></form></li>`;
  const fitxa = n => {
    const e = com(n, lent), meu = n.a === 'tu';
    if (edita === n.id) return `<li class="nota"><form class="edit" data-f="${n.id}"><label>${t('mem.newTitle')}<input id="e-ti" value="${esc(loc(n.ti))}" required></label><label>${t('mem.newText')}<textarea id="e-x" rows="3" required>${esc(loc(n.x))}</textarea></label><div class="accions"><button class="pri">${t('mem.save')}</button><button type="button" class="txt" data-a="cancel">${t('mem.cancel')}</button></div></form></li>`;
    const cos = `<b>${esc(loc(n.ti))}</b><span class="cosn">${e === 'amaga' ? t('mem.hidden', { ia: NOM[lent] }) : textCom(n, lent)}</span>`, k = 'n' + n.id, on = ob === k;
    if (lent !== 'tu') return `<li class="nota ${e === 'amaga' ? 'no' : ''}"><div class="nf">${cos}</div></li>`;
    return `<li class="nota"><button class="nf" data-a="mostra" data-v="${k}" aria-expanded="${on}">${cos}${ic('avall')}</button>${on ? `<div class="detall"><p class="petit suau">${t('mem.by', { q: meu ? t('mem.me') : NOM[n.a] })}. ${t(n.ll ? 'mem.locked' : 'mem.open')}.${n.arx ? ` ${t('mem.archived')}.` : ''}</p>
    <div class="accions"><button class="sec" data-a="edita" data-v="${n.id}">${t('mem.edit')}</button>${n.ll ? '' : `<button class="txt" data-a="protegeix" data-v="${n.id}">${t('mem.lock')}</button>`}<button class="txt" data-a="versions" data-v="${n.id}">${t('mem.history')}</button>${n.arx ? '' : `<button class="txt" data-a="arxiva" data-v="${n.id}">${t('mem.archive')}</button>`}<button class="txt per" data-a="esborra" data-v="${n.id}">${t('mem.delete')}</button></div></div>` : ''}</li>`;
  };
  const lents = ['tu', ...connectades()]; if (!lents.includes(lent)) lent = 'tu';
  return pag('memoria', `${cap('memory', 'memory', `<button class="${edita || regla ? 'sec' : 'pri'}" data-a="nova">${ic('mesu')}${t('home.write')}</button>`)}
  <section class="nucli-r"><h2>${t('mem.rules')}</h2><p class="suau">${t('mem.rulesSub')}</p><ol>${S.regles.map(vista1).join('')}${regla === 'nova' ? formRegla({ id: 'nova', x: '' }) : ''}</ol>${regla ? '' : `<button class="txt" data-a="novaregla">${ic('mesu')}${t('mem.addRule')}</button>`}</section>
  <section class="bloc"><div class="cap"><div><h2>${t('mem.notes')}</h2><p class="suau">${t('mem.notesSub')}</p></div>${lents.length > 1 && S.notes.length ? `<div class="lents"><span class="petit suau" id="lb">${t('mem.as')}</span><div class="seg" role="group" aria-labelledby="lb">${lents.map(i => `<button data-a="lent" data-v="${i}" aria-pressed="${lent === i}">${i === 'tu' ? t('mem.you') : NOM[i]}</button>`).join('')}</div></div>` : ''}</div>
  ${S.notes.length ? '' : `<p class="buit">${t('mem.zero')}</p>`}
  ${Object.entries(g).map(([p, ns]) => `<h3 class="grup">${esc(p) || t('mem.noProject')}</h3><ul>${ns.map(fitxa).join('')}</ul>`).join('')}</section>`);
}

function assistents() {
  const P = [...new Set(S.notes.map(n => n.p).filter(Boolean))];
  return pag('assistents', `${cap('ai', 'ai')}
  ${IAS.map(ia => { const con = S.con[ia], on = con && ob === ia, l = S.lim[ia], f = frase(ia), ex = S.notes.find(n => com(n, ia) === 'tapa');
    const sw = (k, txt) => `<button class="int" role="switch" aria-checked="${l[k]}" data-a="lim" data-i="${ia}" data-v="${k}" id="sw-${ia}-${k}"><span>${t(txt)}</span><i></i></button>`;
    return `<section class="ia" id="ia-${ia}"><button class="fila ${con ? '' : 'off'}" data-a="${con ? 'mostra' : 'afegeix'}" data-v="${ia}" ${con ? `aria-expanded="${on}"` : ''}>${dib(ia, { cls: 'mini', mut: 1 })}<span aria-live="polite"><b class="nom">${NOM[ia]}</b><span>${f.gran}</span><br><span class="suau">${f.petit}</span></span><span class="txt">${t(con ? 'see.change' : 'see.connect')}${con ? ic('avall') : ''}</span></button>
    ${on ? `<div class="lim">${P.length ? `<h2>${t('ai.projects')}</h2><div class="xips"><button class="xip" data-a="proj" data-i="${ia}" data-v="" aria-pressed="${!l.projectes.length}" id="px-${ia}-all">${t('ai.allProjects')}</button>${P.map((p, k) => `<button class="xip" data-a="proj" data-i="${ia}" data-v="${esc(p)}" aria-pressed="${l.projectes.includes(p)}" id="px-${ia}-${k}">${esc(p)}</button>`).join('')}</div>${l.projectes.length ? `<p class="petit suau">${t('ai.noProjectHint')}</p>` : ''}` : ''}
    <h2>${t('ai.hide')}</h2>${sw('imports', 'ai.hideAmounts')}${sw('correus', 'ai.hideEmails')}${sw('arxiu', 'ai.hideArchive')}
    ${ex ? `<div class="exemple"><p class="petit suau">${t('ai.example')}</p><p>${textCom(ex, ia)}</p></div>` : ''}
    <div class="mant"><p class="petit suau punt">${t('ai.connected')}, ${S.llegit[ia] ? t('ai.read', { q: t(S.llegit[ia]) }) : t('ai.never')}</p><button class="txt" data-a="prova" data-v="${ia}">${t('ai.again')}</button><button class="txt" data-a="desconnecta" data-v="${ia}">${t('ai.off')}</button></div></div>` : ''}</section>`; }).join('')}
  <div class="peus"><p class="petit suau">${t('ai.always')}</p><p class="petit suau">${t('ai.scope')}</p>${IAS.every(i => S.con[i]) ? `<button class="txt" data-a="altraia">${ic('mesu')}${t('ai.add')}</button>` : ''}</div>`);
}

function fets() {
  const C = { ia: NOM.claude }, G = { ia: NOM.grok }, f = (tipus, i, h, a, b) => `<article class="fet-a ${tipus}"><span class="bol">${ic(i)}</span><div><h3>${a}</h3>${b ? `<p class="suau">${b}</p>` : ''}</div><time>${h}</time></article>`;
  if (S.org !== 'project-guardian') return fetsV5(f);
  if (S.dia) { const i = connectades(), r = []; for (const x of i) { if (S.llegit[x]) { const v = { ia: NOM[x] }; if (S.notes.some(n => n.a === x)) r.push(f('', 'llapis', t('t.now'), t('act.saved', v), esc(loc(S.notes.find(n => n.a === x).ti)))); r.push(f('', 'ull', t('t.now'), t('act.read', v))); } r.push(f('meu', 'fet', t('t.now'), t('act.connected', { ia: NOM[x] }))); } return r; }
  const r = [];
  if (S.peticio === 'si' || S.peticio === 'fet') r.push(f('meu', 'fet', t('t.now'), t('act.approved', C), t('home.wants')));
  if (S.peticio === 'no') r.push(f('meu', 'no', t('t.now'), t('act.rejected', C), t('home.wants')));
  return [...r,
    f('', 'ma', '9:42', t('act.asked', C), t('home.wants')),
    f('', 'ull', '9:41', t('act.readLimited', C), t('act.readLimitedSub', { o: 3, c: 1 })),
    f('atu', 'pany', '9:27', t('act.blocked', G), t('act.blockedSub')),
    f('', 'llapis', '9:26', t('act.saved', G), loc(['Meeting with Vidal', 'Reunió amb Vidal', 'Reunión con Vidal'])),
    f('', 'ull', '9:26', t('act.read', G), t('act.times', { n: 3 })), 'AHIR',
    f('atu', 'clau', '18:03', t('act.secret', G), t('act.secretSub')),
    f('', 'llapis', '17:50', t('act.saved', C), loc(['Tramuntana contact', 'Contacte de Tramuntana', 'Contacto de Tramuntana']))];
}
function activitat() {
  const tots = fets(), k = tots.includes('AHIR') ? tots.indexOf('AHIR') : tots.length, pas = x => filtre === 'all' || x.includes(filtre === 'stopped' ? 'fet-a atu' : 'fet-a meu');
  const dies = [['act.today', tots.slice(0, k).filter(pas)], ['act.yesterday', tots.slice(k + 1).filter(pas)]].filter(d => d[1].length);
  return pag('activitat', `${cap('activity', 'activity', tots.length < 5 ? '' : `<div class="seg" role="group" aria-label="${t('nav.activity')}">${['all', 'stopped', 'yours'].map(x => `<button data-a="filtre" data-v="${x}" aria-pressed="${filtre === x}">${t('act.' + x)}${x === 'stopped' ? ' ' + tots.filter(f => f.includes('fet-a atu')).length : ''}</button>`).join('')}</div>`)}
  ${dies.length ? dies.map(([d, l]) => `<section><h2 class="grup">${t(d)}</h2>${l.join('')}</section>`).join('') : `<p>${t('act.none')}</p>`}`);
}

function configuracio() {
  const fila = (o, i) => { const viu = i < 0, k = 'o' + i, est = viu ? t('set.inuse') : t('set.' + o.estat);
    return `<li class="org-f">${organismeSVG(o.org, o.notes.map(() => 'veu'), { cls: 'mini', ajusta: 1 })}<div><h3>${esc(loc(o.nom))}</h3><p class="petit suau ${viu ? 'punt' : ''}">${est}</p><p class="petit suau">${t('set.count', { r: (o.regles || []).length, n: o.notes.length })}</p></div>
    ${viu ? '' : `<button class="txt" data-a="orgusa" data-v="${i}">${t('set.use')}</button>`}<div class="amb"><button class="icb" data-a="menu" data-v="${k}" aria-expanded="${menu === k}" aria-label="${t('mem.more')}: ${esc(loc(o.nom))}">${ic('mes')}</button>
    ${menu === k ? `<div class="menu">${viu ? `<button data-a="pausa">${t(S.pausa ? 'resume' : 'set.pause')}</button>` : `${o.estat === 'pausat' ? `<button data-a="orgestat" data-v="${i}" data-i="actiu">${t('resume')}</button>` : o.estat === 'actiu' ? `<button data-a="orgestat" data-v="${i}" data-i="pausat">${t('set.pause')}</button>` : ''}<button data-a="orgestat" data-v="${i}" data-i="${o.estat === 'hibernat' ? 'actiu' : 'hibernat'}">${t(o.estat === 'hibernat' ? 'set.wake' : 'set.hib')}</button>`}<button data-a="baixa">${t('set.export')}</button>${viu ? '' : `<button class="per" data-a="orgdel" data-v="${i}">${t('mem.delete')}</button>`}</div>` : ''}</div></li>`; };
  const ruta = '%LOCALAPPDATA%\\9xADN', opc = (a, b, c) => `<div class="opc"><div><h3>${a}</h3>${b ? `<p class="petit suau">${b}</p>` : ''}</div>${c}</div>`;
  const cop = v => `<button class="txt" data-a="copia" data-v="${v}">${ic('copia')}${t('set.path')}</button>`;
  const grup = (k, h, ara, x, cos) => `<section class="grup-c"><h2><button data-a="mostra" data-v="${k}" aria-expanded="${ob === k}"><span>${t(h)}<small>${ara}</small></span>${ic('avall')}</button></h2>${ob === k ? `<div class="dins">${x ? `<p class="suau">${t(x)}</p>` : ''}${cos}</div>` : ''}</section>`;
  return pag('configuracio', `${cap('settings', 'settings')}
  ${grup('orgs', 'set.orgs', t('set.orgsNow', { n: esc(loc(S.nom)) }), 'set.orgsX', `<ul>${fila(S, -1)}${S.altres.map(fila).join('')}</ul><div class="accions"><button class="txt" data-a="orgnou">${ic('mesu')}${t('org.new')}</button><button class="txt" data-a="importa">${t('set.import')}</button></div>`)}
  ${grup('dades', 'set.data', t('set.dataNow'), 'set.dataX', `${opc(t('set.folder'), `<code>${ruta}</code>`, cop('dades'))}${opc(t('set.full', { n: esc(loc(S.nom)) }), t('set.fullX'), `<button class="txt" data-a="baixa">${t('set.export')}</button>`)}`)}
  ${grup('bak', 'set.bak', t('set.bakNow'), 'set.bakX', `${IAS.map(i => opc(NOM[i], t(S.con[i] ? 'set.bakOf' : 'set.bakNo'), S.con[i] ? cop(i) : '')).join('')}`)}
  ${grup('app', 'set.app', t('set.appNow'), '', `${opc(t('set.lang'), '', `<div class="seg" role="group" aria-label="${t('set.lang')}">${[['en', 'English'], ['ca', 'Català'], ['es', 'Español']].map(([l, n]) => `<button data-a="llengua" data-v="${l}" aria-pressed="${L === l}">${n}</button>`).join('')}</div>`)}
    <button class="int opc" role="switch" aria-checked="${S.metriques}" data-a="met" data-v="c"><span><b>${t('foot.metrics')}</b><span class="petit suau">${t('foot.metricsHelp')}</span></span><i></i></button>
    ${opc(t('set.redo'), t('set.redoX'), `<button class="txt" data-a="orgnou">${t('set.redoB')}</button>`)}${opc(t('set.quit'), t('set.quitX'), `<button class="txt" data-a="surt">${t('close')}</button>`)}`)}
  ${grup('tec', 'set.tech', t('set.techNow'), '', `
    ${opc(t('set.json'), t('set.jsonX'), `<button class="txt" data-a="copia">${ic('copia')}${t('mem.copy')}</button>`)}<pre>{ "mcpServers": { "9xadn": { "command": "…\\\\9xadn.exe", "args": ["mcp"] } } }</pre>
    ${opc(t('set.git'), S.git ? '<code>C:\\Projectes\\tramuntana-web</code>' : t('set.gitX'), S.git ? '' : `<button class="txt" data-a="carpeta">${t('set.gitB')}</button>`)}${opc(t('act.tech'), '', `<button class="txt" data-a="baixa">${t('set.export')}</button>`)}${opc(t('set.ver'), '0.04.5', '')}`)}`);
}

// ---------- accions ----------
let tt, rel, desfe;
function toast(x, undo) { clearTimeout(tt); desfe = undo; const e = $('#toast'); e.innerHTML = `<span>${esc(x)}</span>${undo ? `<button data-a="desfes">${t('undo')}</button>` : ''}`; e.hidden = false; tt = setTimeout(() => e.hidden = true, undo ? 6000 : 3000); }
const canvia = (msg, fn) => { const abans = structuredClone(S); fn(); pinta(); toast(msg, () => { S = abans; pinta(); }); };
const ves = h => { if (location.hash === '#' + h) pinta(); else location.hash = h; };
const nota = v => S.notes.find(n => n.id === +v);
const dlg = x => { const d = $('#dlg'); d.innerHTML = x; d.showModal(); };
const calla = () => { clearTimeout(tt); $('#toast').hidden = true; desfe = 0; };
const guarda = () => { const x = $('#c-x'), w = $('#c-w'), o = S.pend; if (o && x) o.text = x.value === t('ext.' + o.ex) ? null : x.value; if (o && w) o.d = w.value.trim(); };
const ESPERA = { reinicia: 5000, prova: 5000 };   // al prototip, la IA es simula
const espera = () => { const o = S.pend, v = o.v; clearTimeout(rel); rel = setTimeout(() => { if (S.pend !== o || o.v !== v) return; if (v === 'reinicia') { o.v = 'prova'; o.obert = true; } else { o.v = 'fet'; S.llegit[o.ia] = 't.now'; o.hora = new Date().toLocaleTimeString(L, { hour: '2-digit', minute: '2-digit' }); } amunt(); }, ESPERA[v]); };
const passa = v => { S.pend.v = v; S.pend.mal = ''; amunt(); if (v === 'reinicia') espera(); };
// Acabat el pas 1: si ja hi ha una IA que llegeix, no cal connectar ni reiniciar res.
const segona = () => { const l = IAS.find(i => S.llegit[i] && S.con[i]), c = connectades()[0]; S.pend.ia = l || c || ''; passa(l || c ? 'prova' : 'ia'); };
const crea = (k, d, cp, text) => { Object.assign(S, creat(k, d, cp, text)); segona(); };
const domini = x => { try { const h = new URL(/^https?:\/\//i.test(x) ? x : 'https://' + x).hostname.replace(/^www\./, ''); return /^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z0-9-]{2,}$/.test(h) && !/^[\d.]+$/.test(h) ? h : ''; } catch (_) { return ''; } };
// Obrir el camí des de dins (una altra IA, una prova, un altre organisme): es pot cancel·lar i tot queda com estava.
const obre = o => { calla(); const abans = structuredClone(S); menu = ''; S.pend = cam({ ...o, abans }); ves('primera-vegada'); };
const amunt = () => { if (vista() !== 'primera-vegada') { ves('primera-vegada'); return; } pinta(); scrollTo(0, 0); $('#c-t')?.focus({ preventScroll: true }); };
const paquet = o => ({ org: o.org, nom: o.nom, k: o.k || '', d: o.d || '', cap: !!o.cap, regles: o.regles, notes: o.notes, lim: o.lim, peticio: o.peticio || '', fets: o.fets, amagat: o.amagat });
const A = {
  mostra: v => { ob = ob === v ? '' : v; menu = ''; pinta(); },
  ves: v => { menu = ''; ves(v); }, tanca: () => { menu = ''; pinta(); },
  com: () => dlg(`<h2 id="dlg-t">${t('how.t')}</h2>${model('')}<ol class="ordre">${[1, 2, 3].map(i => `<li><div>${t('how.' + i)}</div></li>`).join('')}</ol><dl class="pr">${[1, 2, 3].map(i => `<div><dt>${t('how.q' + i)}</dt><dd>${t('how.a' + i)}</dd></div>`).join('')}</dl><div class="accions"><button class="pri" data-a="dlgx">${t('close')}</button></div>`),
  dlgx: () => $('#dlg').close(),
  exemple: () => { S.pend.ex = (S.pend.ex + 1) % 3; S.pend.text = null; pinta(); },
  'reprèn': () => { S.pend = cam(); ves('primera-vegada'); },
  tria: v => { S.pend.k = v; passa(v === 'buit' ? 'regla' : 'web'); },
  web: () => { guarda(); const o = S.pend, d = domini(o.d); if (!d) { o.mal = 'o.webE'; pinta(); return $('#c-w').focus(); } o.d = d; passa('cap'); },
  webno: () => crea(S.pend.k, '', false),
  regla1: () => { guarda(); const o = S.pend, x = (o.text ?? t('ext.' + o.ex)).trim(); if (!x) return $('#c-x').focus(); crea('buit', '', false, x); },
  cap: v => crea(S.pend.k, S.pend.d, v === 'si'),
  c2: v => { const o = S.pend; o.ia = v; if (PLANTILLES[S.k]?.amagaImports) IAS.forEach(i => { if (i !== v && !S.con[i]) S.lim[i].imports = true; }); S.con[v] = true; delete S.vell[v]; o.connectat = true; passa('reinicia'); },
  reiniciat: () => { clearTimeout(rel); passa('prova'); },
  c3: () => { navigator.clipboard?.writeText(prompt1()).catch(() => {}); S.pend.copiat = true; pinta(); toast(t('copied')); espera(); },
  feina: () => { navigator.clipboard?.writeText(feina().q).catch(() => {}); toast(t('copied')); if (!S.notes.length) { clearTimeout(rel); const o = S; rel = setTimeout(() => { if (S !== o || S.notes.length) return; S.notes.push(N(1, ['First summary', 'Primer resum', 'Primer resumen'], ['Summary saved by Claude Desktop (sample).', 'Resum desat per Claude Desktop (mostra).', 'Resumen guardado por Claude Desktop (muestra).'], S.con.claude ? 'claude' : 'grok')); pinta(); }, 7000); } },
  amaga: () => { S.amagat = true; pinta(); },
  c0: () => { clearTimeout(rel); guarda(); const o = S.pend; passa({ web: 'tria', regla: 'tria', cap: 'web', prova: 'reinicia' }[o.v]); },
  mira: () => { trobades = ['claude']; pinta(); }, ma: () => { S.pend = null; ob = 'tec'; ves('configuracio'); },
  acaba: () => { const v = ['afegeix', 'prova'].includes(S.pend.tipus) ? 'assistents' : 'inici'; clearTimeout(rel); S.pend = null; ves(v); },
  mestard: () => { clearTimeout(rel); const o = S.pend, a = o.abans; if (a && !o.connectat) S = a; else S.pend = null; ves(o.tipus === 'nou' || o.tipus === 'org' ? 'inici' : 'assistents'); },
  acabatest: () => A.prova(connectades()[0]),
  met: () => { S.metriques = !S.metriques; pinta(); }, pausa: () => { menu = ''; S.pausa = !S.pausa; pinta(); }, llengua: v => { guarda(); L = v; pinta(); },
  aprova: () => { const nt = S.peticio === 'nota'; if (nt) nota(1).x = TEXTOS['d.b']; S.fets = [nt ? 'nota' : 'csv', 'si']; S.peticio = ''; pinta(); toast(t(nt ? 'd.done1' : 'd.done2')); }, rebutja: () => { S.fets = [S.peticio, 'no']; S.peticio = ''; pinta(); toast(t('act.rejected', { ia: NOM.claude })); },
  obre1: () => { S.peticio = 'fet'; edita = 1; lent = 'tu'; ves('memoria'); },
  limita: v => { ob = v; ves('assistents'); },
  novaregla: () => { edita = 0; regla = 'nova'; lent = 'tu'; ves('memoria'); setTimeout(() => $('#e-r')?.focus(), 60); },
  regla: v => { edita = 0; regla = v; pinta(); $('#e-r').focus(); },
  treuregla: v => { regla = ''; canvia(t('mem.delete') + ': ' + t('mem.ruleText'), () => S.regles = S.regles.filter(r => r.id !== v)); },
  nova: () => { regla = ''; const id = Math.max(0, ...S.notes.map(n => n.id)) + 1; S.notes.push({ id, ti: '', x: '', p: '', a: 'tu', ll: true, nova: true }); edita = id; lent = 'tu'; ves('memoria'); setTimeout(() => { $('#e-ti')?.scrollIntoView({ block: 'center' }); $('#e-ti')?.focus(); }, 60); },
  cancel: () => { S.notes = S.notes.filter(n => !n.nova); edita = 0; regla = ''; pinta(); },
  edita: v => { edita = +v; regla = menu = ''; pinta(); $('#e-x').focus(); }, menu: v => { menu = menu === v ? '' : v; pinta(); },
  versions: v => { menu = ''; pinta(); const n = nota(v); dlg(`<h2>${t('mem.history')}</h2><div><b>${t('mem.histNow')}</b><p>${esc(loc(n.x))}</p></div><p class="suau">${t('mem.histNone')}</p><div class="accions"><button class="pri" data-a="dlgx">${t('close')}</button></div>`); },
  protegeix: v => { menu = ''; canvia(t('mem.locked'), () => nota(v).ll = true); }, arxiva: v => { menu = ''; canvia(t('mem.archived'), () => nota(v).arx = true); },
  esborra: v => { menu = ''; canvia(t('mem.delete') + ': ' + loc(nota(v).ti), () => S.notes = S.notes.filter(n => n.id !== +v)); }, copia: () => { menu = ''; pinta(); toast(t('copied')); },
  baixa: () => { menu = ''; pinta(); toast(t('saved.down')); }, carpeta: () => { S.git = 1; pinta(); },
  lent: v => { lent = v; menu = ''; edita = 0; pinta(); }, filtre: v => { filtre = v; pinta(); },
  lim: (v, i) => canvia(t('ai.changed', { ia: NOM[i] }), () => S.lim[i][v] = !S.lim[i][v]),
  proj: (v, i) => canvia(t('ai.changed', { ia: NOM[i] }), () => { const l = S.lim[i]; l.projectes = !v ? [] : l.projectes.includes(v) ? l.projectes.filter(p => p !== v) : [...l.projectes, v]; }),
  desconnecta: v => { menu = ''; canvia(t('ai.offDone', { ia: NOM[v] }), () => { S.con[v] = false; delete S.llegit[v]; }); },
  afegeix: v => obre({ tipus: 'afegeix', v: 'ia', nomes: v }), prova: v => obre({ tipus: 'prova', v: 'prova', ia: v }),
  altraia: () => { const v = IAS.find(i => !S.con[i]); if (v) A.afegeix(v); else { ob = 'tec'; ves('configuracio'); } },
  // organismes
  orgnou: () => { obre({ tipus: 'org' }); const a = S.pend.abans; S.altres = [{ ...paquet(a), estat: a.pausa ? 'pausat' : 'actiu' }, ...a.altres]; Object.assign(S, { org: 'nou', nom: t('org.new'), k: '', d: '', regles: [], notes: [], lim: lims(), peticio: '', pausa: false, amagat: false }); pinta(); },
  orgusa: v => { menu = ''; const ara = { ...paquet(S), estat: S.pausa ? 'pausat' : 'actiu' }, o = S.altres[v]; Object.assign(S, paquet(o), { pausa: false }); S.altres[v] = ara; edita = 0; pinta(); toast(loc(S.nom)); },
  orgestat: (v, i) => { menu = ''; canvia(loc(S.altres[v].nom) + ': ' + t('set.' + i), () => S.altres[v].estat = i); },
  orgdel: v => { menu = ''; pinta(); dlg(`<h2>${t('set.del', { n: esc(loc(S.altres[v].nom)) })}</h2><p>${t('set.delX')}</p><div class="accions"><button class="pri per" data-a="orgdel1" data-v="${v}">${t('mem.delete')}</button><button class="txt" data-a="dlgx" autofocus>${t('mem.cancel')}</button></div>`); },
  orgdel1: v => { $('#dlg').close(); S.altres.splice(v, 1); pinta(); },
  importa: () => { if (S.pend) { Object.assign(S, creat('buit', '', false, t('ext.1')), { nom: 'vidal' }); toast(t('set.imported', { n: 'vidal.9x' })); return segona(); } const nom = 'vidal.9x'; canvia(t('set.imported', { n: nom }), () => S.altres.push({ org: 'project-guardian', nom: 'Vidal', estat: 'actiu', regles: reglesDe('project-guardian'), notes: [], lim: lims() })); },
  surt: () => { tancat = true; pinta(); },
  desfes: () => { const f = desfe; $('#toast').hidden = true; f?.(); },
  // només al prototip
  estat: v => { clearTimeout(rel); calla(); S = { dia1, nota: () => ({ ...seoViu(), peticio: 'nota' }), csv: () => ({ ...seoViu(), peticio: 'csv' }), calma: seoViu, salta: () => ({ ...zero(), pend: null }), vell: () => ({ ...seoViu(), con: {}, llegit: {}, vell: { claude: true } }) }[v](); S.estat = v; lent = 'tu'; tancat = false; menu = ''; edita = 0; regla = ''; ves('inici'); },
  trobades: v => { trobades = { 2: ['claude', 'grok'], 1: ['claude'], 0: [] }[v]; pinta(); },
  reinicia: () => { clearTimeout(rel); calla(); tancat = false; S = zero(); menu = regla = ''; edita = 0; scrollTo(0, 0); ves('primera-vegada'); },
};
document.addEventListener('click', e => { const b = e.target.closest('[data-a]'); if (b) A[b.dataset.a](b.dataset.v, b.dataset.i); else if (menu && !e.target.closest('.menu')) A.tanca(); else if (e.target.id === 'dlg') $('#dlg').close(); });
document.addEventListener('keydown', e => { if (e.key === 'Escape') { if (menu) A.tanca(); else if (edita || regla) A.cancel(); } });
document.addEventListener('submit', e => { e.preventDefault(); const f = e.target.dataset; if (f.w) return A.web();
  if (f.r) { const x = $('#e-r').value.trim(); if (!x) return; if (f.r === 'nova') { S.regles.push({ id: 'p' + Date.now(), x }); } else S.regles.find(r => r.id === f.r).x = x; regla = ''; pinta(); return toast(t('mem.ruleSaved')); }
  const n = nota(f.f), ti = $('#e-ti').value.trim(), x = $('#e-x').value.trim(); if (!ti || !x) return; Object.assign(n, { ti, x, a: 'tu', ll: true }); delete n.nova; edita = 0; pinta(); toast(t('mem.saved')); });
document.addEventListener('input', e => { if (e.target.id === 'c-w' && S.pend?.mal) { S.pend.mal = ''; $('#c-m')?.remove(); e.target.removeAttribute('aria-invalid'); } });
// En passar per una IA, l'organisme gran es veu com el veu ella.
const ull = ia => { const d = $('#dib'); if (!d) return; const e = linies(ia); d.querySelectorAll('.lin:not(.espera)').forEach((p, i) => p.setAttribute('class', 'lin ' + e[i])); };
for (const [ev, on] of [['pointerover', 1], ['focusin', 1], ['pointerout', 0], ['focusout', 0]]) document.addEventListener(ev, e => { const f = e.target.closest?.('[data-ull]'); if (f) ull(on ? f.dataset.ull : 'tu'); });

// ---------- pintar ----------
const V = { 'primera-vegada': primera, inici, memoria, assistents, activitat, configuracio };
const vista = () => V[location.hash.slice(1)] ? location.hash.slice(1) : 'primera-vegada';
const PR = { t: ['Prototype only', 'Només al prototip', 'Solo en el prototipo'], r: ['Start from zero', 'Comença de zero', 'Empezar de cero'], h: ['Home:', 'Inici:', 'Inicio:'], i: ['AIs found:', 'IA trobades:', 'IA encontradas:'],
  dia1: ['day 1', 'dia 1', 'día 1'], salta: ['setup skipped', 'guia saltada', 'guía saltada'], vell: ['after an update', 'després d’actualitzar', 'tras actualizar'], calma: ['running', 'en marxa', 'en marcha'], nota: ['approve a note', 'aprova una nota', 'aprobar una nota'], csv: ['approve a CSV', 'aprova un CSV', 'aprobar un CSV'] };
let ultima = '';
function pinta() {
  const v = vista(), nova = v !== ultima, foc = document.activeElement, clau = foc?.id ? '#' + foc.id : foc?.dataset?.a ? `[data-a="${foc.dataset.a}"][data-v="${CSS.escape(foc.dataset.v || '')}"]${foc.dataset.i ? `[data-i="${foc.dataset.i}"]` : ''}` : '';
  if (nova) { if (ob && ultima && !(v === 'assistents' && NOM[ob]) && !(v === 'configuracio' && ob === 'tec')) ob = ''; if (v !== 'memoria') { edita = 0; regla = ''; S.notes = S.notes.filter(n => !n.nova); } }
  document.documentElement.lang = L;
  $('#rev').innerHTML = `<b>${loc(PR.t)}</b><button data-a="reinicia">${loc(PR.r)}</button><span role="group" aria-label="${loc(PR.i)}">${loc(PR.i)} ${[2, 1, 0].map(n => `<button data-a="trobades" data-v="${n}" aria-pressed="${trobades.length === n}">${n}</button>`).join('')}</span><span role="group" aria-label="${loc(PR.h)}">${loc(PR.h)} ${['dia1', 'calma', 'nota', 'csv', 'salta', 'vell'].map(k => `<button data-a="estat" data-v="${k}" aria-pressed="${v === 'inici' && S.estat === k}">${loc(PR[k])}</button>`).join('')}</span><span class="llg" role="group" aria-label="${t('set.lang')}">${['en', 'ca', 'es'].map(l => `<button data-a="llengua" data-v="${l}" aria-pressed="${L === l}">${l.toUpperCase()}</button>`).join('')}</span>`;
  $('#arrel').innerHTML = tancat ? `<main class="benv"><div class="mig"><h1>${t('set.bye')}</h1><p class="gran suau">${t('set.byeX')}</p></div></main>` : V[v]();
  if (!nova) { document.querySelectorAll('#arrel .neix').forEach(e => v === 'primera-vegada' ? 0 : e.classList.remove('neix')); try { clau && $('#arrel ' + clau)?.focus({ preventScroll: true }); } catch (_) {} } else { scrollTo(0, 0); }
  ultima = v;
}
addEventListener('hashchange', pinta);
pinta();
}
