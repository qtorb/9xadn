// 9xADN v0.06.11 · panel local. Habla solo con la API de este binario.
// Todo el texto entra con nodos de texto: las notas las escriben las IA.
'use strict';
{
const $ = s => document.querySelector(s);
const IDX = { en: 0, ca: 1, es: 2 }, CLAU_LANG = '9xadn_lang';
const LANGS = new Set(['en', 'ca', 'es']);
const langOk = v => LANGS.has(v);
const desat = () => { try { return localStorage.getItem(CLAU_LANG); } catch (_) { return null; } };
const paramsIni = new URLSearchParams(location.search);
const langQ = paramsIni.get('lang');
let L = langOk(langQ) ? langQ : (langOk(desat()) ? desat() : 'en');
if (langOk(langQ)) { try { localStorage.setItem(CLAU_LANG, L); } catch (_) { /* sense localStorage */ } }
const IDS_ACTIVA = ['integral-defense', 'digital-defense-explorer', 'seo-technical-guardian', 'google-ads-performance', 'geo-entity-authority', 'multi-llm-context', 'personal'];
let activaId = IDS_ACTIVA.includes(paramsIni.get('activa')) ? paramsIni.get('activa') : '';
const t = (k, v = {}) => (TEXTOS[k] ? TEXTOS[k][IDX[L]] : k).replace(/\{(\w+)\}/g, (_, x) => v[x] ?? '');

function h(nom, atributs, ...fills) {
  const e = document.createElement(nom);
  for (const [k, v] of Object.entries(atributs || {})) {
    if (v === undefined || v === null || (v === false && !k.startsWith('aria-'))) continue;
    if (k === 'value') e.value = v; else e.setAttribute(k, v === true && !k.startsWith('aria-') ? '' : String(v));
  }
  e.append(...fills.flat(Infinity).filter(x => x !== null && x !== undefined && x !== false && x !== ''));
  return e;
}
const SVG_NS = 'http://www.w3.org/2000/svg';
function nodeSVG(nom, atributs, ...fills) {
  const e = document.createElementNS(SVG_NS, nom);
  for (const [k, v] of Object.entries(atributs || {})) e.setAttribute(k, v);
  e.append(...fills);
  return e;
}
const ic = (d, gran) => nodeSVG('svg', { class: gran ? 'ic ic-lg' : 'ic', viewBox: '0 0 20 20', 'aria-hidden': 'true' }, nodeSVG('path', { d }));
const ICO = {
  home: 'M3 9.5 10 3.5l7 6V16.5H3z',
  organisms: 'M3.5 3.5h5v5h-5zM11.5 3.5h5v5h-5zM3.5 11.5h5v5h-5zM11.5 11.5h5v5h-5z',
  templates: 'M4 3.5h9l3 3v10H4zM13 3.5v3h3M7 10h6M7 13h4',
  memory: 'M5 3.5h10v13H5zM8 7h4M8 10h4M8 13h3',
  explore: 'M8.5 8.5a4.5 4.5 0 1 1 0 .01M12.2 12.2 16.5 16.5',
  ai: 'M4 14.5c.6-2.6 2.4-4 6-4s5.4 1.4 6 4M10 8.2A2.4 2.4 0 1 0 10 3.4a2.4 2.4 0 0 0 0 4.8',
  settings: 'M3 6h6M13 6h4M3 14h3M10 14h7M11 6a2 2 0 1 0 0 .01M8 14a2 2 0 1 0 0 .01',
};
const icClaude = () => nodeSVG('svg', { class: 'ic ic-lg', viewBox: '0 0 28 28', 'aria-hidden': 'true' },
  nodeSVG('rect', { x: '4', y: '4', width: '20', height: '20', rx: '4', fill: 'none', stroke: 'currentColor', 'stroke-width': '1.8' }),
  nodeSVG('path', { d: 'M9 18 14 9l5 9', fill: 'none', stroke: 'currentColor', 'stroke-width': '1.8', 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }));
const icGrok = () => nodeSVG('svg', { class: 'ic ic-lg', viewBox: '0 0 28 28', 'aria-hidden': 'true' },
  nodeSVG('circle', { cx: '14', cy: '14', r: '9', fill: 'none', stroke: 'currentColor', 'stroke-width': '1.8' }),
  nodeSVG('path', { d: 'M9 14h10M14 9v10', fill: 'none', stroke: 'currentColor', 'stroke-width': '1.8', 'stroke-linecap': 'round' }));

let off = false, err = null;
async function api(ruta, cos, cru, metode) {
  let r;
  try {
    const method = metode || (cos === undefined ? undefined : 'POST');
    r = await fetch(ruta, method ? { method, headers: cos === undefined ? {} : { 'Content-Type': 'application/json' }, body: cos === undefined ? undefined : (cru ? cos : JSON.stringify(cos)) } : { cache: 'no-store' });
  } catch (_) { off = true; throw { xarxa: true }; }
  off = false;
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw { estat: r.status, codi: j.codi || '', client: j };
  return j;
}

const IAS = ['claude', 'cursor'], CLAU = { claude: 'claude-desktop', cursor: 'grok-build' }, NOM = { claude: 'Claude Desktop', cursor: 'Grok Build' };
let S = null, signatura = '', torn = 0;
const nomIA = agent => { const a = String(agent || '').toLowerCase(); return a.includes('claude') ? NOM.claude : a.includes('grok') || a.includes('cursor') ? NOM.cursor : a.includes('xen-node') || a.includes('explor') ? t('fmt.explore') : a ? t('x.otherAI') : t('fmt.explore'); };
const nomReg = agent => { const a = String(agent || '').toLowerCase(); return a === 'diversos' ? t('x.someAI') : a.includes('claude') ? 'Claude' : a.includes('grok') || a.includes('cursor') ? 'Grok Build' : a.includes('xen-node') || a.includes('explor') ? t('fmt.explore') : nomIA(a); };
const nomMem = agent => { const a = String(agent || '').toLowerCase(); return !a || a === 'huma' ? t('mem.you') : a.includes('claude') ? 'Claude' : a.includes('grok') || a.includes('cursor') ? 'Grok Build' : a.includes('xen-node') || a.includes('explor') ? t('fmt.explore') : nomIA(a); };

function titol(clau) {
  const net = String(clau).replace(/9x_/gi, '');
  const x = /\s/.test(net.trim()) ? net : net.replace(/[_\-/.:|]+/g, ' ');
  const y = x.trim() || net;
  return y.charAt(0).toUpperCase() + y.slice(1);
}

const textPla = s => String(s || '')
  .replace(/\[EVIDENCE\]|\[EVIDÈNCIA\]|\[EVIDENCIA\]/g, L === 'ca' ? 'fet comprovat' : L === 'es' ? 'hecho comprobado' : 'checked fact')
  .replace(/\[HYPOTHESIS\]|\[HIPÒTESI\]|\[HIPÓTESIS\]/g, L === 'ca' ? 'suposició' : L === 'es' ? 'suposición' : 'guess');
function reglaVista(r) {
  const tit = textPla(r.titol), reg = textPla(r.regla);
  for (const s of REGLES_SERIE) {
    if (s.titols.includes(tit) || s.regles.includes(reg) || s.titols.includes(reg)) {
      return { titol: s.titols[IDX[L]], regla: s.regles[IDX[L]], excepcio: textPla(r.excepcio) };
    }
  }
  return { titol: tit, regla: reg, excepcio: textPla(r.excepcio) };
}

async function refresca(pinta1 = true) {
  const meu = ++torn;
  try {
    const orgs = await api('/api/organismes'), est = await api('/api/estat'), mem = await api('/api/memoria');
    const cli = await api('/api/mcp/clients'), com = await api('/api/comptadors'), met = await api('/api/telemetria');
    const onb = await api('/api/onboarding');
    let ws = { actiu_id: 'personal', workspaces: [{ id: 'personal', nom: 'Personal', organismes: 0 }] };
    try { ws = await api('/api/workspaces'); } catch (_) { /* sense workspaces */ }
    try { await api('/api/idioma', { lang: L }); } catch (_) { /* opcional */ }
    let expl = null, repl = null, defensa = null;
    try { expl = await api('/api/explora'); } catch (_) { expl = null; }
    try { repl = await api('/api/replica'); } catch (_) { repl = null; }
    try { defensa = await api('/api/defensa'); } catch (_) { defensa = null; }
    let claudeProc = null;
    try { claudeProc = await api('/api/proces-claude'); } catch (_) { claudeProc = null; }
    let win = { windows: false };
    try { win = await api('/api/windows'); } catch (_) { win = { windows: false }; }
    let avisL = { organisme_id: '', ultima_modificacio: '', clients: {} };
    try { avisL = await api('/api/avis-lectura'); } catch (_) { avisL = { organisme_id: '', ultima_modificacio: '', clients: {} }; }
    const dec = await api('/api/harness-decisions?limit=300&organisme=' + encodeURIComponent(orgs.actiu_id || ''));
    if (meu !== torn) return;
    const wsId = ws.actiu_id || 'personal';
    const delWs = (orgs.organismes || []).filter(x => (x.workspace_id || 'personal') === wsId);
    const o = delWs.find(x => x.id === orgs.actiu_id) || delWs[0], c = Object.fromEntries((cli.clients || []).map(x => [x.id, x]));
    const de = f => Object.fromEntries(IAS.map(i => [i, f(c[i] || {})]));
    const notesTotes = (mem.notes || []).map(n => ({ cru: n, id: n.clau, ti: titol(n.clau), x: n.valor, p: n.projecte || '', meva: n.autor === 'huma', a: n.autor, ll: n.nomes_lectura, arx: n.tier === 'archive', q: n.actualitzat || '' }));
    const notes = notesTotes.filter(n => !FORMAT.esEvidencia(n.cru) && !FORMAT.esEvidencia(n));
    const evid = notesTotes.filter(n => FORMAT.esEvidencia(n.cru) || FORMAT.esEvidencia(n));
    if (!o || orgs.primera_vegada) {
      const capOrg = !(orgs.organismes || []).length;
      S = { primera: !!orgs.primera_vegada || capOrg, org: '', nom: '', estat: 'actiu', aturat: est.aturat, pausa: !!est.aturat, regles: [], notes: [], evid: [], altres: [], quantes: {},
        lim: {}, con: de(x => !!x.configurat || !!x.te_entrada), inst: de(x => !!x.instalat), hiHa: de(x => !!x.config_existeix), invalid: de(x => !!x.config_invalida),
        calRe: de(x => !!x.cal_reconnectar), llegit: de(x => x.ultima_lectura_memoria || ''), verif: de(x => x.estat === 'verificada'), copia: de(x => x.ultima_copia || ''),
        act: de(x => x.ultima_activitat || ''), parlat: com.assistents_verificats > 0, met, decisions: [],
        pendents: [], propostes: [], casa: est.connexio_mcp.casa, con0: est.connexio_mcp, versio: est.versio, repos: [], execucio: null, execActives: false,
        onb, re: onb.reconnectar || [], claude: claudeProc, notesN: 0, expl: null, repl: null, defensa: null, ws, wsId, wsBuit: !capOrg && delWs.length === 0, tots: orgs.organismes || [], win, avisL };
    } else {
      S = {
        primera: orgs.primera_vegada, org: o.id, nom: o.nom, estat: o.estat, aturat: est.aturat, pausa: est.aturat || o.estat !== 'actiu',
        regles: orgs.primera_vegada ? [] : (o.regles_humanes || []),
        notes, evid, altres: delWs.filter(x => x.id !== o.id), quantes: orgs.notes || {}, ws, wsId, wsBuit: delWs.length === 0, tots: orgs.organismes || [],
        lim: (o.governanca && o.governanca.acces_assistents) || {},
        con: de(x => !!x.configurat || !!x.te_entrada), inst: de(x => !!x.instalat), hiHa: de(x => !!x.config_existeix), invalid: de(x => !!x.config_invalida),
        calRe: de(x => !!x.cal_reconnectar),
        llegit: de(x => x.ultima_lectura_memoria || ''), verif: de(x => x.estat === 'verificada'), copia: de(x => x.ultima_copia || ''),
        act: de(x => x.ultima_activitat || ''),
        parlat: com.assistents_verificats > 0, met, decisions: dec.decisions || [],
        pendents: (est.aprovacions_pendents || []).filter(x => !x.aprovada), propostes: est.mcp ? [...(est.mcp.propostes_pendents || []), ...(est.mcp.propostes_recents || [])] : [],
        casa: est.connexio_mcp.casa, con0: est.connexio_mcp, versio: est.versio, repos: ((est.auditoria || {}).repos || []).map(r => r.repo),
        execucio: o.execucio || null, execActives: !!(orgs.execucio_actives && orgs.execucio_actives[o.id]),
        onb, re: onb.reconnectar || [], claude: claudeProc, notesN: notes.length,
        expl, repl, defensa, win, avisL,
      };
    }
  } catch (e) {
    if (meu !== torn) return;
    if (!e.xarxa && !S) err = { on: 'tot', x: t('x.err') };
  }
  sincronitza();
  if (S && S.org) avisCopiat = llegeixCopiat(S.org);
  const ara = JSON.stringify([S, cam, off, err, Math.floor(Date.now() / 60000), L, obPas, filtreNotes, setObert, avisCopiat, avisAjorna, avisFrag, avisSel, avisDesat, edita, regla, notaEsborrada, winError, menu]);
  if (ara !== signatura) { signatura = ara; if (pinta1) pinta(); }
}
const connectades = () => IAS.filter(i => S.con[i]);
const notesHumanes = () => (S.notes || []).length;
const notesTotals = () => notesHumanes();
const textNotes = T => T === 1 ? t('see.notes1') : T ? t('see.notesN', { n: T }) : t('see.zeroX');

const CLAU_ONB = '9xadn_onboarding_completed';
const onbDesat = () => { try { return localStorage.getItem(CLAU_ONB) === '1'; } catch (_) { return false; } };
const desaOnbFet = () => { try { localStorage.setItem(CLAU_ONB, '1'); } catch (_) { /* sense localStorage */ } };
const esborraOnbFet = () => { try { localStorage.removeItem(CLAU_ONB); } catch (_) { /* sense localStorage */ } };
const CLAU_VIA = '9xadn_journey_hidden';
const viaAmagat = () => { try { return localStorage.getItem(CLAU_VIA) === '1'; } catch (_) { return false; } };
const desaViaAmagat = v => { try { if (v) localStorage.setItem(CLAU_VIA, '1'); else localStorage.removeItem(CLAU_VIA); } catch (_) { /* sense localStorage */ } };
let cam = null, obPas = '', obTria = '', obCopiat = false, obWifi = null;
const apexDom = s => {
  s = String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '');
  const i = s.search(/[/:?#]/); if (i >= 0) s = s.slice(0, i);
  return s.replace(/\.$/, '').replace(/^www\./, '');
};
const enOnboarding = () => !!obPas || location.hash.slice(1) === 'primera-vegada';
function sincronitza() {
  if (!S) return;
  if (S.onb && (S.onb.estat === 'completed' || S.onb.estat === 'skipped') && !enOnboarding()) desaOnbFet();
  const mapa = { tria: 'organisme', web: 'organisme', regla: 'organisme', permis: 'organisme', connecta: 'prova_ia', reinicia: 'prova_ia', prova: 'prova_ia', prova_ia: 'prova_ia', llegit: 'explora', organisme: 'organisme', explora: 'explora' };
  const onbTancat = S.onb && (S.onb.estat === 'completed' || S.onb.estat === 'skipped');
  if (!onbTancat && (enOnboarding() || (S.onb && S.onb.obrir === 'onboarding' && !onbDesat()) || (S.onb && S.onb.estat === 'in_progress'))) {
    const p = (S.onb && S.onb.pas) || 'organisme';
    if (!obPas) obPas = mapa[p] || 'organisme';
    if (S.onb && S.onb.estat === 'in_progress' && S.onb.pas && !obPas) obPas = mapa[S.onb.pas] || S.onb.pas;
    if (!['organisme', 'prova_ia', 'explora'].includes(obPas)) obPas = 'organisme';
    if (!obTria) obTria = S.org || 'multi-llm-context';
  } else obPas = '';
}
const pendentOnb = () => enOnboarding() || (S && S.onb && ((S.onb.obrir === 'onboarding' && !onbDesat()) || S.onb.estat === 'in_progress'));
const promptProva = () => t('ob.promptRead');
const llegitOnb = () => IAS.some(i => S.verif[i] || S.llegit[i]);
const pasGran = p => ({ organisme: 1, prova_ia: 2, explora: 3 }[p] || 1);

const politica = ia => ACCES.politica(S.lim, CLAU[ia]);
const com = (n, ia) => ia === 'tu' ? 'veu' : ACCES.lectura(n.cru, politica(ia));
const textCom = (x, ia) => ia === 'tu' ? [x] : ACCES.trossos(x, politica(ia)).map(q => q.tapa ? h('span', { class: 'tap' }, t(q.tapa === 'correu' ? 'see.email1' : 'see.amount1')) : q.x);
const linies = ia => S.notes.map(n => ia !== 'tu' && !S.con[ia] ? 'amaga' : com(n, ia));

const dataHora = q => new Date(q);
function fa(q) {
  if (!q) return '';
  const min = Math.floor((Date.now() - dataHora(q)) / 60000);
  if (min < 1) return t('t.now');
  const [v, u] = min < 60 ? [min, 'minute'] : min < 1440 ? [Math.floor(min / 60), 'hour'] : [Math.floor(min / 1440), 'day'];
  return new Intl.RelativeTimeFormat(L, { style: 'short' }).format(-v, u);
}
const hora = q => dataHora(q).toLocaleTimeString(L, { hour: '2-digit', minute: '2-digit' });
const dia = q => { const d = dataHora(q); d.setHours(0, 0, 0, 0); return d.getTime(); };
function nomDia(d) {
  const avui = dia(Date.now()), ahir = new Date(avui); ahir.setDate(ahir.getDate() - 1);
  return d === avui ? t('act.today') : d === ahir.getTime() ? t('act.yesterday') : new Date(d).toLocaleDateString(L, { weekday: 'long', day: 'numeric', month: 'long' });
}

let menu = '', ob = '', edita = null, regla = '', filtreNotes = 'all', tancat = false, canviar = '', resultatExec = null, setObert = '', filtre = 'all', menuMob = false, viaObert = false;
let avisCopiat = false, avisAjorna = false, avisFrag = '', avisSel = null, avisDesat = false, notaEsborrada = '';
// avisCopiat es recorda al navegador (per organisme) perquè recarregar el
// panell no torni l'usuari al pas 4. Només desa l'id de l'organisme.
const CLAU_COPIAT = '9xadn_pregunta_copiada';
const llegeixCopiat = org => { try { return !!org && localStorage.getItem(CLAU_COPIAT) === org; } catch (_) { return false; } };
const desaCopiat = v => { avisCopiat = v; try { if (v && S && S.org) localStorage.setItem(CLAU_COPIAT, S.org); else localStorage.removeItem(CLAU_COPIAT); } catch (_) { /* sense localStorage */ } };
let copiaFallida = '', tascaCopiada = '', tascaText = '';
const teclaEnganxa = () => (S && S.win && S.win.plataforma === 'darwin') ? 'Cmd+V' : 'Ctrl+V';
const teclaCopia = () => (S && S.win && S.win.plataforma === 'darwin') ? 'Cmd+C' : 'Ctrl+C';
let canviAjornat = null;
const avis = on => err && err.on === on ? h('p', { class: 'avis', role: 'alert' }, err.x) : null;
const barraOff = () => off ? h('div', { class: 'falta', role: 'alert' }, t('e.off')) : null;
const boto = (classe, accio, x, v, mes) => h('button', { type: 'button', class: classe, 'data-a': accio, 'data-v': v, ...mes }, x);
const accions = (...x) => h('div', { class: 'accions' }, ...x);
const p = (classe, ...x) => h('p', classe ? { class: classe } : null, ...x);
const h1 = (x, id) => h('h1', { tabindex: '-1', id }, x);

const NAV = [['inici', 'home'], ['organismes', 'organisms'], ['plantilles', 'templates'], ['memoria', 'memory'], ['explora', 'explore'], ['assistents', 'ai'], ['configuracio', 'settings']];
const versioPeu = () => h('p', { class: 'versio-peu' }, t('foot.version', { v: S.versio || '0.06.11' }));
const marcaMot = () => h('span', { class: 'marca' }, h('span', { class: 'marca-9x' }, '9x'), 'ADN');
const marcaEnllac = () => h('button', { type: 'button', class: 'marca-enllac', 'data-a': 'ves', 'data-v': 'inici', 'aria-label': '9xADN' }, marcaMot());
const ajuda = (tit, ...xs) => h('details', { class: 'ajuda' }, h('summary', null, tit || t('gui.how')), ...xs);
const introPag = (lead, why, next, cta) => h('div', { class: 'intro' }, p('petit', lead), why ? p('petit suau', why) : null, next ? p('petit', t('gui.next') + ': ' + next) : null, cta || null);
const wsNom = () => ((S.ws && S.ws.workspaces) || []).find(w => w.id === S.wsId) || { id: 'personal', nom: t('ws.personal') };
const nOrgWs = () => (S.tots || []).filter(x => (x.workspace_id || 'personal') === S.wsId).length;
const triaWs = () => h('div', { class: 'menu' }, p('petit menu-ajuda', t('pas.menuNothing')), ((S.ws && S.ws.workspaces) || []).map(w => boto(null, 'wsusa', w.nom, w.id)), boto(null, 'wsnou', t('ws.new')), boto(null, 'wsren', t('ws.rename')), S.wsId === 'personal' ? null : boto('per', 'wsdel', t('ws.delete')), p('petit suau menu-ajuda', t('pas.menuWs')));
const triaOrg = () => h('div', { class: 'menu' }, p('petit menu-ajuda', t('pas.menuNothing')), (S.altres || []).map(o => boto(null, 'orgusa', o.nom, o.id)), boto(null, 'orgnou', t('org.new')), S.org && ((S.ws && S.ws.workspaces) || []).length > 1 ? boto(null, 'wsmou', t('ws.move')) : null, boto(null, 'ves', t('set.manage'), 'configuracio'), p('petit suau menu-ajuda', t('pas.menuOrg')));
const iasNom = () => { const n = connectades().map(i => i === 'claude' ? 'Claude' : 'Grok Build'); return n.length ? n.join(' · ') : t('foot.noAI'); };

const nomIACurt = ia => ia === 'claude' ? 'Claude' : ia === 'cursor' ? 'Grok Build' : '';
const iaAvis = () => {
  const c = connectades();
  if (!c.length) return 'claude';
  const pendent = c.find(i => !lecturaOrgVigent(i));
  return pendent || c[0];
};
const textCompteAvis = () => {
  const n = notesHumanes(), r = (S.regles || []).length;
  const ns = n === 1 ? t('avis.note1') : t('avis.noteN', { n });
  const rs = r === 1 ? t('avis.rule1') : t('avis.ruleN', { n: r });
  if (!n && !r) return '';
  if (!n) return rs + '.';
  if (!r) return ns + '.';
  return t('avis.counts', { n: ns, r: rs });
};
// La IA a qui demana la pregunta el pas 4/5 (la mateixa que surt al text).
const iaDemanada = () => { const c = connectades(); if (c.length === 1) return c[0]; return iaPasId(); };
// Una lectura d'una altra IA no completa el pas que demanava aquesta.
const lecturaDemanada = () => connectades().includes(iaDemanada()) && lecturaOrgVigent(iaDemanada());
// L'assistent fa servir un 9xADN anterior a la 0.06.7: ha llegit, però no
// queda registrat per organisme. No es dona per llegit.
const versioAntigaIA = ia => !!(S && S.avisL && S.org && S.avisL.organisme_id === S.org && ((S.avisL.clients || {})[ia] || {}).versio_antiga);
function lecturaOrgVigent(ia) {
  if (!S || !S.avisL || !S.org || S.avisL.organisme_id !== S.org) return false;
  const org = (S.tots || []).find(x => x.id === S.org);
  if (!org || (org.workspace_id || 'personal') !== S.wsId) return false;
  const lec = (S.avisL.clients || {})[ia] || {};
  if (!lec.conegut || !lec.completa || !lec.quan) return false;
  const mod = S.avisL.ultima_modificacio || '';
  if (!mod) return false;
  const tq = dataHora(lec.quan).getTime(), tm = dataHora(mod).getTime();
  if (!Number.isFinite(tq) || !Number.isFinite(tm)) return false;
  return tq >= tm;
}
const potTancarFinestra = () => !!(S && S.win && S.win.finestra_propia);
function tipusPendent(pet) {
  if (!pet) return 'unknown';
  if (pet.fitxers) return 'file';
  const m = pet.mcp;
  if (!m) return 'unknown';
  const ex = m.execucio || {};
  if (ex.tipus === 'exporta_artefacte') return 'file';
  if (ex.tipus === 'aplica_nota') return notaDe(m) ? 'note' : 'unknown';
  const text = `${m.accio || ''} ${m.resum || ''}`.toLowerCase();
  if (/\b(regla|règle|rule)\b/.test(text)) return 'rule';
  if (/\b(objectiu|objetivo|goal|missio|missió|misión|mission)\b/.test(text)) return 'goal';
  if (m.recurs && notaDe(m)) return 'note';
  if (m.accio) return 'action';
  return 'unknown';
}
const textTipusPendent = tip => t(({ note: 'avis.wantsNote', rule: 'avis.wantsRule', goal: 'avis.wantsGoal', file: 'avis.wantsFile', action: 'avis.wantsOther', unknown: 'avis.wantsUnknown' })[tip] || 'avis.wantsUnknown');
function avisEstat() {
  if (!S) return { id: 'off' };
  if (err && err.e && err.e.codi === 'secret_detectat' && (err.on === 'nota' || err.on === 'regla')) return { id: 'D' };
  if (off) return { id: 'off' };
  if (S.aturat) return { id: 'H' };
  if (S.estat && S.estat !== 'actiu') return { id: 'Hp' };
  const pets = typeof peticions === 'function' ? peticions() : [];
  if (pets.length) return { id: 'G', pets };
  if (!notesHumanes() && !(S.regles || []).length) return { id: 'E' };
  if (!connectades().length) return { id: 'F' };
  const ia = iaAvis();
  if (lecturaDemanada()) return { id: 'C', ia: iaDemanada() };
  if (avisCopiat) return { id: 'B', ia };
  return { id: 'A', ia };
}
function avisEstatCurt() {
  const a = avisEstat(), ia = nomIACurt(a.ia || iaAvis());
  if (a.id === 'D') return t(err && err.on === 'regla' ? 'avis.st.rule' : 'avis.st.note');
  if (a.id === 'off') return t('avis.st.off');
  if (a.id === 'H' || a.id === 'Hp') return t('avis.st.stop');
  if (a.id === 'G') return a.pets.length === 1 ? t('avis.st.pend1') : t('avis.st.pendN', { n: a.pets.length });
  if (a.id === 'B') return t('avis.st.wait', { ia });
  if (a.id === 'C') return t('avis.st.ok');
  if (a.id === 'F') return t(vist() === 'memoria' ? 'avis.st.memory' : 'avis.st.home') + ' · ' + t('foot.noAI');
  return t(vist() === 'memoria' ? 'avis.st.memory' : 'avis.st.home');
}
function filesAvis() { return null; }
function iaPas() {
  const c = connectades();
  if (c.length === 1) return nomIACurt(c[0]);
  if (c.includes('claude')) return 'Claude';
  if (c.includes('cursor')) return 'Grok Build';
  return (!S.inst || S.inst.claude || !S.inst.cursor) ? 'Claude' : 'Grok Build';
}
function iaPasId() {
  const c = connectades();
  if (c.length === 1) return c[0];
  if (c.includes('claude')) return 'claude';
  if (c.includes('cursor')) return 'cursor';
  return (!S.inst || S.inst.claude || !S.inst.cursor) ? 'claude' : 'cursor';
}
const esWindows = () => !!(S && S.win && S.win.windows);
const winInstallat = () => !!(S && S.win && S.win.installat);
function textTanca(clau, vals) {
  return t(clau, vals);
}
function viatge() {
  const ia = iaPas();
  const items = [];
  if (S.win && (S.win.windows || S.win.plataforma === 'darwin' || S.win.plataforma === 'linux')) items.push({ nom: t('pas.install'), estat: winInstallat() ? 'fet' : (S.win.mostrar_benvinguda ? 'pendent' : 'opcional') });
  const orgFet = !!(S && S.org && !S.primera && !S.wsBuit);
  items.push({ nom: t('pas.pick'), estat: orgFet ? 'fet' : 'pendent' });
  items.push({ nom: t('pas.connect', { ia }), estat: connectades().length ? 'fet' : 'pendent' });
  const llegit = lecturaDemanada();
  items.push({ nom: t('pas.copy'), estat: (avisCopiat || llegit) ? 'fet' : 'pendent' });
  items.push({ nom: t('pas.paste', { ia }), estat: llegit ? 'fet' : 'pendent' });
  const tots = llegit;
  if (!tots) {
    const i = items.findIndex(x => x.estat === 'pendent');
    if (i >= 0) items[i].estat = 'ara';
  }
  return { items, tots, total: items.length, ara: items.findIndex(x => x.estat === 'ara') };
}
function tiraItems(items, id, mena) {
  const tots = items.every(x => x.estat === 'fet' || x.estat === 'opcional') && !items.some(x => x.estat === 'ara');
  const ara = items.findIndex(x => x.estat === 'ara');
  const resta = items.map((it, i) => {
    if (!tots && it.estat === 'ara') return '';
    if (it.estat === 'fet') return '✓ ' + it.nom;
    if (it.estat === 'opcional') return (i + 1) + ' ' + it.nom + ': ' + t('pas.optional');
    return (i + 1) + ' ' + it.nom;
  }).filter(Boolean).join(' · ');
  const compact = mena === 'viatge' ? h('div', { class: 'pas-compact' },
    tots ? h('p', { class: 'pas-fets' }, t('pas.allDone')) : h('p', { class: 'pas-n' }, t('pas.nOf', { n: ara + 1, t: items.length })),
    !tots && ara >= 0 ? h('p', { class: 'pas-ara' }, h('span', { class: 'pas-nro', 'aria-hidden': 'true' }, String(ara + 1)), items[ara].nom) : null,
    h('p', { class: 'pas-resta' }, resta)) : null;
  const cls = 'avis-passos ' + (items.length === 5 ? 'cinc' : items.length === 4 ? 'quatre' : items.length === 2 ? 'dos' : items.length === 3 ? 'tres' : '');
  const strip = h('ol', { class: cls, id: id || 'avis-passos', 'aria-label': t('avis.steps') },
    items.map((it, i) => {
      const estat = it.estat === 'ara' ? 'ara' : it.estat === 'fet' ? 'fet' : it.estat === 'opcional' ? 'opcional' : 'pendent';
      const marca = estat === 'fet'
        ? h('span', { class: 'avis-pas-nro' }, h('span', { 'aria-hidden': 'true' }, '✓'), h('span', { class: 'sr' }, t('avis.stepTick')))
        : h('span', { class: 'avis-pas-nro', 'aria-hidden': 'true' }, String(i + 1));
      const etiq = estat === 'fet' ? t('avis.stepDone') : estat === 'ara' ? t('avis.stepNow') : estat === 'opcional' ? t('pas.optional') : '';
      return h('li', { class: 'avis-pas-item ' + estat, 'aria-current': estat === 'ara' ? 'step' : null },
        marca, h('span', { class: 'avis-pas-nom' }, it.nom), h('span', { class: 'avis-pas-etiq' }, etiq));
    }));
  return h('div', { class: 'pas-bloc' + (mena === 'viatge' ? '' : ' pas-curt') }, compact, tots && mena === 'viatge' ? h('p', { class: 'pas-fets pas-fets-d' }, t('pas.allDone')) : null, strip);
}
function tiraPassos() {
  if (!S) return null;
  // A partir del segon organisme, la tira global de primers passos no surt.
  if ((S.tots || []).length > 1) return null;
  const v = viatge();
  return tiraItems(v.items, 'avis-passos', 'viatge');
}
function cartaGuia(tit, linies, next, pri, sec, tanca) {
  return h('section', { class: 'avis-estat', id: 'avis-estat', role: 'status' },
    tit ? h('p', { class: 'avis-tit' }, tit) : null,
    ...(linies || []).map(x => typeof x === 'string' ? p('', x) : x),
    next || pri || sec ? h('div', { class: 'avis-pas' },
      next ? h('p', null, h('b', null, t('avis.next')), ' ', next) : null,
      pri || sec ? h('div', { class: 'avis-acc' }, pri || null, sec || null) : null) : null,
    tanca ? p('petit suau', tanca) : null);
}
function cartaRes(quiet) {
  return h('section', { class: 'avis-estat', id: 'avis-estat', role: 'status' },
    h('p', { class: 'avis-tit' }, t(potTancarFinestra() ? 'pas.nothingWin' : 'pas.nothing')),
    quiet || null);
}
function cartaEsborrada() {
  if (!(notaEsborrada && desfe)) return null;
  return h('section', { class: 'avis-estat', id: 'avis-desfet', role: 'status' },
    h('p', { class: 'avis-tit' }, t('pas.deleted', { n: notaEsborrada })),
    h('div', { class: 'avis-acc' }, boto('txt', 'desfes', t('undo'))),
    p('petit suau', textTanca('pas.closeSaved')));
}
function cartaAvis() {
  if (!S || S.primera || S.wsBuit) return null;
  if (edita !== null || regla) return null;
  const a = avisEstat(), ia = nomIACurt(a.ia || iaAvis()) || iaPas();
  if (a.id === 'off') return cartaGuia(t('avis.offline'), [t('avis.offlineX')], t('avis.offlineX'), boto('pri', 'avisretry', t('avis.retry')));
  if (a.id === 'H' || a.id === 'Hp') {
    return h('section', { class: 'avis-estat', id: 'avis-estat', role: 'status' },
      h('p', { class: 'avis-tit' }, t('pas.stopped')),
      boto('txt', 'pausa', t('avis.resume')));
  }
  if (a.id === 'G') {
    const pets = a.pets, pet = pets[0], n = pets.length;
    const iaPendent = pet => {
      const ag = String((pet.mcp && pet.mcp.agent) || '').toLowerCase();
      if (ag.includes('claude')) return 'Claude';
      if (ag.includes('grok') || ag.includes('cursor')) return 'Grok Build';
      return '';
    };
    const ias = [...new Set(pets.map(iaPendent))];
    const nom = ias.length === 1 && ias[0] ? ias[0] : t('avis.yourAIs');
    const cap = n === 1 ? t('avis.asks1', { ia: nom }) : (ias.length === 1 && ias[0] ? t('avis.asksN', { ia: nom, n }) : t('avis.asksSome', { n }));
    const tip = n > 1 ? t('avis.wantsMany', { n }) : textTipusPendent(tipusPendent(pet));
    return h('div', null,
      tiraItems([{ nom: t('pas.lookReq'), estat: 'ara' }, { nom: t('pas.decide'), estat: 'pendent' }], 'avis-passos', 'curt'),
      cartaGuia(cap, [tip], t('avis.review'), boto('pri', 'avisrevisa', t('avis.reviewBtn'), pet.id), avisAjorna ? null : boto('txt', 'avislater', t('avis.later')), textTanca('pas.closePending')));
  }
  const v = viatge();
  if (v.tots) {
    if (avisCopiat) desaCopiat(false);
    const tancar = potTancarFinestra();
    const iaT = nomIACurt(iaDemanada()) || ia;
    if (tascaCopiada === 'ok') {
      return h('div', null, tiraPassos(),
        h('section', { class: 'avis-estat avis-pas5', id: 'avis-estat', role: 'status' },
          h('p', { class: 'avis-tit' }, t('pas.readOk', { ia })),
          h('p', { class: 'avis-tit pas5-tasca' }, t('pas5.taskCopied', { ia: iaT })),
          p('petit suau avis-engancha', t('pas5.clipTask', { tecla: teclaEnganxa() })),
          h('div', { class: 'avis-acc' },
            boto('sec', 'aviscopiatasca', t('pas5.copyAgainTask')),
            tancar ? boto('txt', 'avistanca', t('avis.close')) : null),
          p('petit suau avis-espera', t(tancar ? 'avis.nothing' : 'avis.nothingTab'))));
    }
    return h('div', null, tiraPassos(),
      h('section', { class: 'avis-estat', id: 'avis-estat', role: 'status' },
        h('p', { class: 'avis-tit' }, t('pas.readOk', { ia })),
        tascaCopiada === 'error' ? p('avis', t('pas5.copyFailTask', { tecla: teclaCopia() })) : null,
        tascaCopiada === 'error' ? h('p', { class: 'cita', id: 'pas5-text' }, tascaText) : null,
        h('div', { class: 'avis-acc' },
          tancar ? boto('pri', 'avistanca', t('avis.close')) : null,
          boto(tancar ? 'txt' : 'pri', 'aviscopiatasca', t('avis.copyTask'))),
        p('petit suau', t(tancar ? 'avis.nothing' : 'avis.nothingTab'))));
  }
  if (!connectades().length) {
    const tria = iaPasId();
    return h('div', null, tiraPassos(),
      cartaGuia(t('pas.orgCreated', { n: (S.regles || []).length }), [t('pas.noAIRead')], t('pas.connectNext', { ia: nomIACurt(tria) }),
        boto('pri', 'obcon', t('avis.connect', { ia: nomIACurt(tria) }), tria), boto('txt', 'ves', t('avis.otherAI'), 'assistents'), textTanca('pas.closeSaved')));
  }
  const iaD = iaDemanada();
  if (versioAntigaIA(iaD)) {
    const nom = nomIACurt(iaD) || ia;
    return h('div', null, tiraPassos(),
      h('section', { class: 'avis-estat avis-antic', id: 'avis-estat', role: 'status' },
        h('p', { class: 'avis-tit' }, t(iaD === 'claude' ? 'pas5.oldClaude' : 'pas5.oldGrok')),
        iaD === 'claude' && esWindows() ? p('', t('pas5.oldClaudeWin')) : null,
        p('petit suau', t('pas5.oldClaudeX')),
        h('div', { class: 'avis-acc' }, boto('pri', 'avisretry', t('pas5.checkAgain')))));
  }
  if (avisCopiat) {
    const nom = nomIACurt(iaD) || ia;
    return h('div', null, tiraPassos(),
      h('section', { class: 'avis-estat avis-pas5', id: 'avis-estat', role: 'status' },
        h('p', { class: 'avis-tit' }, t('pas5.title', { ia: nom })),
        copiaFallida ? p('avis', t('pas5.copyFail', { tecla: teclaCopia() })) : p('petit suau avis-engancha', t('pas5.clip', { tecla: teclaEnganxa() })),
        copiaFallida ? h('p', { class: 'cita', id: 'pas5-text' }, promptProva()) : null,
        h('div', { class: 'avis-pas' },
          h('div', { class: 'avis-acc' }, boto('pri', 'aviscopy', t('pas5.copyAgain')), boto('txt', 'avisajuda', t('avis.noReply', { ia: nom })))),
        p('petit suau avis-espera', t('pas5.status', { ia: nom }))));
  }
  if (copiaFallida === 'pregunta') {
    return h('div', null, tiraPassos(),
      h('section', { class: 'avis-estat', id: 'avis-estat', role: 'status' },
        h('p', { class: 'avis-tit' }, t('pas.iaOn', { ia })),
        h('p', { class: 'avis', role: 'alert' }, t('pas5.copyFail', { tecla: teclaCopia() })),
        h('p', { class: 'cita', id: 'pas5-text' }, promptProva()),
        h('div', { class: 'avis-acc' }, boto('pri', 'aviscopy', t('avis.copyQ', { ia })))));
  }
  return h('div', null, tiraPassos(),
    cartaGuia(t('pas.iaOn', { ia }), [t('pas.iaUnread')], t('pas.copyNext', { ia }),
      avisAjorna ? null : boto('pri', 'aviscopy', t('avis.copyQ', { ia })), avisAjorna ? null : boto('txt', 'avislater', t('avis.later')), textTanca('pas.closeSaved')));
}
function blocFormulari() {
  const secret = !!(err && err.e && err.e.codi === 'secret_detectat' && (err.on === 'nota' || err.on === 'regla'));
  const edicio = (edita && edita !== NOVA) || (regla && regla !== NOVA);
  const passos = regla
    ? [{ nom: t(edicio ? 'pas.changeRule' : 'pas.writeRule'), estat: secret ? 'fet' : 'ara' }, { nom: t(edicio ? 'pas.saveChange' : 'pas.saveIt'), estat: secret ? 'ara' : 'pendent' }]
    : [{ nom: t(edicio ? 'pas.changeText' : 'pas.writeNote'), estat: secret ? 'fet' : 'ara' }, { nom: t(edicio ? 'pas.saveChange' : 'pas.saveIt'), estat: secret ? 'ara' : 'pendent' }];
  const n = edita && edita !== NOVA ? nota(edita) : null;
  const tit = secret ? t('pas.secret') : regla ? (edicio ? t('pas.ruleEdit') : t('pas.ruleNew')) : (edicio && n ? t('pas.noteEdit', { n: n.ti }) : t('pas.noteNew'));
  const form = regla ? formRegla(regla === NOVA ? { id: NOVA, regla: '' } : (S.regles.find(r => r.id === regla) || { id: regla, regla: '' }))
    : formNota(edita === NOVA ? { id: NOVA, ti: '', x: '' } : (nota(edita) || { id: edita, ti: '', x: '', p: '' }));
  return h('section', { class: 'form-bloc' },
    tiraItems(passos, 'avis-passos', 'curt'),
    h('div', { id: 'avis-estat', role: 'status' }, h('h2', { class: 'avis-tit' }, tit),
      secret ? p('', t('pas.secretKeep')) : null,
      secret && avisFrag ? h('p', { class: 'avis-frag' }, avisFrag) : null),
    secret && edicio && n ? p('petit suau', t('pas.notePrev')) : null,
    !secret && edicio && !regla ? p('petit suau', t('pas.notePrev')) : null,
    form,
    p('petit suau', secret ? t('pas.formCancel') : t('pas.formLost')));
}

function capçalera(onb) {
  const langs = h('div', { class: 'lang-q', role: 'group', 'aria-label': t('set.lang') },
    ['en', 'ca', 'es'].flatMap((l, i) => [i ? h('span', { class: 'lang-sep', 'aria-hidden': 'true' }, '·') : null, boto(L === l ? 'on' : null, 'llengua', l.toUpperCase(), l, { lang: l, 'aria-pressed': L === l })]));
  if (onb) {
    return h('header', { class: 'capçalera' }, marcaMot(), h('div', { class: 'cap-dreta' }, langs, boto('salta', 'obsalta', t('ob.skipTop'))));
  }
  if (activaId || (S && S.primera) || (S && S.win && S.win.mostrar_benvinguda)) {
    return h('header', { class: 'capçalera' }, marcaMot(), h('div', { class: 'cap-dreta' }, langs));
  }
  const tit = { inici: 'nav.home', memoria: 'nav.memory', explora: 'nav.explore', assistents: 'nav.ai', configuracio: 'nav.settings', replica: 'nav.replica', activitat: 'nav.activity', 'nou-organisme': 'fx.createTitle', organismes: 'fx.orgsTitle', plantilles: 'fx.tplTitle', 'plantilla-previa': 'fx.tplTitle', 'plantilla-confirma': 'fx.tplTitle', 'plantilla-feta': 'fx.tplTitle', 'organisme-creat': 'fx.orgsTitle' }[vist()] || 'nav.home';
  if (vist() === 'inici' || vist() === 'memoria') {
    // Les IA connectades surten una sola vegada, al costat del punt.
    return h('header', { class: 'capçalera' }, h('div', { class: 'vista-ws' }, t('avis.ws', { n: wsNom().nom })), h('div', { class: 'cap-dreta' }, langs, h('span', { class: 'ia-punt' + (connectades().length ? '' : ' off') }, h('i'), iasNom())));
  }
  return h('header', { class: 'capçalera' }, h('div', { class: 'vista-tit' }, t(tit)), h('div', { class: 'cap-dreta' }, langs, h('span', { class: 'ia-punt' + (connectades().length ? '' : ' off') }, h('i'), iasNom())));
}

function barra() {
  const on = vist();
  return h('aside', { class: 'barra' },
    marcaEnllac(),
    h('div', { class: 'sw-bloc' }, h('p', { class: 'etiq' }, t('ws.label')), h('button', { type: 'button', class: 'ws-lab', 'data-a': 'menu', 'data-v': 'ws', 'aria-expanded': menu === 'ws' }, h('span', { class: 'sr' }, t('ws.label') + ': '), wsNom().nom, h('span', { 'aria-hidden': 'true' }, ' ⌄')), menu === 'ws' ? triaWs() : null),
    h('div', { class: 'sw-bloc' }, h('p', { class: 'etiq' }, t('org.label')), h('button', { type: 'button', class: 'org-sw', 'data-a': 'menu', 'data-v': 'org', 'aria-expanded': menu === 'org' }, h('span', { class: 'sr' }, t('org.label') + ': '), h('b', null, S.nom || t('ws.empty')), h('span', { 'aria-hidden': 'true' }, ' ⌄')), menu === 'org' ? triaOrg() : null),
    boto('sec org-nou', 'orgnou', t('org.new')),
    h('button', { type: 'button', class: 'sec menu-mob', 'data-a': 'menumob', 'aria-expanded': menuMob ? 'true' : 'false', 'aria-controls': 'nav-princ' }, t(menuMob ? 'nav.hide' : 'nav.menu')),
    h('nav', { class: 'nav', id: 'nav-princ', 'aria-label': '9xADN' }, NAV.map(([v, k]) => h('button', { type: 'button', 'data-a': 'ves', 'data-v': v, 'aria-current': (v === 'configuracio' ? ['configuracio', 'replica', 'activitat'].includes(on) : on === v) ? 'page' : null }, ic(ICO[k]), h('span', null, t('nav.' + k))))),
    h('div', { class: 'peu' }, versioPeu()));
}

const pag = (on, ...cos) => h('div', { class: menuMob ? 'menu-obert' : null }, capçalera(false), h('div', { class: 'marc' }, barra(), h('main', { class: 'pag', id: 'cont' }, barraOff(), avis('barra'), h('div', { class: on === 'inici' ? 'llen' : FX_VISTES.includes(on) || on === 'nou-organisme' ? 'pag-ample fx-ample' : 'pag-ample' }, cos))));

let defFiltre = 'all';
function cartaDefensa(parsed) {
  const d = parsed.defensa || parsed;
  const niv = d.nivell || 'unchecked';
  const tit = d.tipus === 'ai_ports' ? t('def.ports') : d.tipus === 'ai_connections' ? t('def.conn') : t('def.apps');
  return h('article', { class: 'carta evid ' + (niv === 'alert' ? 'def-alert' : niv === 'warn' ? 'def-warn' : niv === 'ok' ? 'def-ok' : '') },
    h('h3', null, tit),
    h('p', { class: 'niv ' + FORMAT.classeNivell(niv) }, FORMAT.etiquetaNivell(niv, t)),
    d.coverage === 'partial' || niv === 'partial' ? p('petit suau', t('def.partialNote')) : null,
    d.observades !== undefined ? p('evid-fila', t('def.apps') + ': ' + String(d.observades)) : null,
    d.alertes ? p('evid-avis', t('def.alert') + ': ' + String(d.alertes)) : null,
    d.connexions !== undefined ? p('evid-fila', t('def.conn') + ': ' + String(d.connexions)) : null);
}
function cartesDefensaDetall() {
  const d = S.defensa || {};
  const blocs = [];
  const passa = (mena) => defFiltre === 'all' || defFiltre === mena;
  if (passa('apps') && d.processos) {
    const apps = [...(d.processos.apps || [])].sort((a, b) => Number(a.aprovada) - Number(b.aprovada));
    const cartes = apps.map(a => h('article', { class: 'carta evid ' + (a.aprovada ? 'def-ok' : 'def-warn') },
      h('h3', null, a.servei || a.nom || t('def.apps')),
      p('evid-fila', a.cami || a.nom || ''),
      h('p', { class: 'niv ' + (a.aprovada ? 'niv-ok' : 'niv-warn') }, a.aprovada ? t('def.ok') : t('def.unapproved')),
      !a.aprovada && a.coneguda && a.cami ? accions(boto('pri', 'defaprova', t('def.authorize'), a.cami + '\t' + (a.nom || '') + '\t' + (a.servei || ''))) : null));
    blocs.push(h('section', { class: 'bloc' }, h('h2', null, t('def.apps')), cartes.length ? cartes : p('petit suau', t('def.noneApps'))));
  }
  if (passa('ports') && d.ports) {
    const ordre = { alert: 0, warn: 1, partial: 2, ok: 3 };
    const ports = [...(d.ports.ports || [])].sort((a, b) => (ordre[a.nivell] ?? 4) - (ordre[b.nivell] ?? 4));
    const cartes = ports.map(x => h('article', { class: 'carta evid ' + (x.nivell === 'alert' ? 'def-alert' : x.nivell === 'warn' ? 'def-warn' : x.nivell === 'ok' ? 'def-ok' : '') },
      h('h3', null, (x.servei || t('def.ports')) + ' · ' + String(x.port)),
      h('p', { class: 'niv ' + FORMAT.classeNivell(x.nivell) }, FORMAT.etiquetaNivell(x.nivell, t)),
      p('evid-fila', x.exposat ? t('def.exposed') : t('def.knownOnly')),
      motiuPort(x) ? p('petit suau', motiuPort(x)) : null));
    blocs.push(h('section', { class: 'bloc' }, h('h2', null, t('def.ports')), cartes.length ? cartes : p('petit suau', t('def.nonePorts'))));
  }
  if (passa('conn') && d.connexions) {
    const conns = d.connexions.connexions || [];
    const cartes = conns.map(c => h('article', { class: 'carta evid ' + (c.nivell === 'alert' ? 'def-alert' : c.nivell === 'warn' ? 'def-warn' : 'def-ok') },
      h('h3', null, c.domini || t('def.conn')),
      h('p', { class: 'niv ' + FORMAT.classeNivell(c.nivell) }, FORMAT.etiquetaNivell(c.nivell, t)),
      p('evid-fila', c.cami || c.proces || ''),
      c.probable ? p('petit suau', t('def.probable')) : null));
    blocs.push(h('section', { class: 'bloc' }, h('h2', null, t('def.conn')), cartes.length ? cartes : p('petit suau', t('def.noneConn'))));
  }
  if (passa('configs') && d.connexions) {
    const cfgs = (d.connexions.configs || []).filter(c => c.existeix);
    const cartes = cfgs.map(c => h('article', { class: 'carta evid ' + (c.nivell === 'warn' ? 'def-warn' : 'def-ok') },
      h('h3', null, c.nom),
      h('p', { class: 'niv ' + FORMAT.classeNivell(c.nivell) }, FORMAT.etiquetaNivell(c.nivell, t)),
      p('evid-fila', t('def.configMeta', { n: c.nom, p: c.permisos || '', s: String(c.mida || 0) })),
      c.llegible_altres ? p('evid-avis', t('def.readable')) : null));
    blocs.push(h('section', { class: 'bloc' }, h('h2', null, t('def.configs')), cartes.length ? cartes : p('petit suau', t('def.noneConfigs'))));
  }
  return blocs;
}
function motiuPort(x) {
  const mapa = {
    'service to review': 'def.reviewPort',
    'AI console reachable beyond this computer': 'def.motiuConsola',
    'service to review, reachable beyond this computer': 'def.motiuRevisioExposat',
    'unidentified service reachable beyond this computer': 'def.motiuDesconegut',
    'known service on this computer only': 'def.motiuConegut',
    'listening on this computer only': 'def.motiuLocal',
    'listening address needs review': 'def.motiuRevisaAdreca',
  };
  if (x && x.motiu && mapa[x.motiu]) return t(mapa[x.motiu]);
  if (x && x.servei === 'service to review') return t('def.reviewPort');
  return '';
}
function compteNivellDefensa(d, niv) {
  let n = 0;
  for (const a of ((d.processos && d.processos.apps) || [])) if (niv === 'warn' && !a.aprovada) n++;
  for (const p of ((d.ports && d.ports.ports) || [])) if (p.nivell === niv) n++;
  for (const c of ((d.connexions && d.connexions.connexions) || [])) if (c.nivell === niv) n++;
  for (const f of ((d.connexions && d.connexions.configs) || [])) if (f.nivell === niv) n++;
  return n;
}
function cartaDefensaInici() {
  const d = S.defensa;
  if (!d || (!d.processos && !d.ports && !d.connexions)) return null;
  const niv = d.coverage === 'partial' && d.nivell === 'ok' ? 'partial' : (d.nivell || 'unchecked');
  let resum = t('def.homeOk');
  if (niv === 'alert') resum = t('def.homeAlerts', { n: compteNivellDefensa(d, 'alert') || 1 });
  else if (niv === 'warn') resum = t('def.homeWarns', { n: compteNivellDefensa(d, 'warn') || 1 });
  else if (niv === 'partial' || d.coverage === 'partial') resum = t('def.homePartial');
  else if (niv === 'unchecked') resum = t('def.unchecked');
  return h('section', { class: 'carta expl-ult ' + (niv === 'alert' ? 'def-alert' : niv === 'warn' ? 'def-warn' : niv === 'ok' ? 'def-ok' : '') },
    h('div', { class: 'expl-ult-cap' }, p('kicker', t('def.title')), h('span', { class: 'niv ' + FORMAT.classeNivell(niv) }, FORMAT.etiquetaNivell(niv, t))),
    p('expl-ult-resum', resum),
    boto('txt', 'ves', t('home.viewExpl'), 'explora'));
}
function programaPort(entrada) {
  const s = String(entrada || '');
  const m = /:(\d+)\s*$/.exec(s);
  const port = m ? Number(m[1]) : Number(s);
  const trobat = ((S.defensa && S.defensa.ports && S.defensa.ports.ports) || []).find(x => Number(x.port) === port);
  const prog = trobat && (trobat.proces || trobat.servei || '');
  return prog ? `${s} · ${prog}` : `${s} · ${t('expl.portUnk')}`;
}
function cartaEvidencia(parsed, cru) {
  if (parsed.tipus === 'defensa' || parsed.defensa) return cartaDefensa(parsed);
  if (parsed.tipus === 'wifi' || (parsed.wifi && parsed.tipus !== 'web')) {
    const w = parsed.wifi, avisos = FORMAT.avisosWifi(w, t);
    const xarxa = w.ssid ? `${w.ssid}${w.seguretat ? ' (' + w.seguretat + ')' : ''}` : t('fmt.wifiUnknownNet');
    const vpn = w.vpn_activa ? (FORMAT.vpnNom(w) ? t('fmt.vpnOnNamed', { n: FORMAT.vpnNom(w) }) : t('fmt.vpnOn')) : t('fmt.vpnOff');
    const ports = FORMAT.portsN(w);
    const llista = (w && w.ports_exposats) || [];
    const obert = avisos.some(a => a === t('fmt.wifiOpen') || a === t('fmt.wifiWep'));
    return h('article', { class: 'carta evid' }, h('h3', null, t('fmt.wifiTitle')),
      p('evid-fila', t('fmt.network', { n: xarxa })), p('evid-fila', vpn),
      avisos.map(a => p('evid-avis', a)),
      ports ? p('petit', t('expl.portsWhy')) : null,
      ports ? p('petit suau', t('expl.portsNext')) : null,
      ports ? accions(boto('sec', 'defports', t('expl.portsGo'))) : null,
      ports && llista.length ? h('details', { class: 'ajuda ports-llista' }, h('summary', null, t('expl.portsSee')), llista.map(x => p('petit', programaPort(x)))) : null,
      obert ? p('petit suau', t('expl.wifiOpenNext')) : null,
      !ports && !obert && avisos.length ? p('petit suau', t('expl.findNext')) : null);
  }
  if (parsed.web) {
    const w = parsed.web, host = FORMAT.hostDe(w.url_final || w.url || '');
    const punts = (w.punts || []).filter(x => x.estat && x.estat !== 'pass' && x.estat !== 'na');
    return h('article', { class: 'carta evid' }, h('h3', null, t('fmt.webTitle', { h: host || t('fmt.webUnknown') })),
      p('evid-fila', t('fmt.webCounts', { p: w.pass || 0, w: (w.warn || 0) + (w.fail || 0) })),
      punts.slice(0, 12).map(x => p('petit', t('fmt.finding', { id: x.id, d: x.detall || x.estat }))),
      punts.length ? p('petit suau', t('expl.webWarnNext')) : p('petit suau', t('expl.findNext')));
  }
  if (parsed.tipus === 'mix') {
    return h('div', { class: 'bloc' },
      parsed.defensa ? cartaEvidencia({ ...parsed, tipus: 'defensa', wifi: null, web: null }, cru) : null,
      parsed.wifi ? cartaEvidencia({ ...parsed, tipus: 'wifi', web: null, defensa: null }, cru) : null,
      parsed.web ? cartaEvidencia({ ...parsed, tipus: 'web', wifi: null, defensa: null }, cru) : null);
  }
  return h('article', { class: 'carta evid' }, h('h3', null, t('fmt.explore')), p('petit suau', t('expl.findNext')));
}

function cartesEvidencia() {
  const notes = [...(S.evid || [])].sort((a, b) => dataHora(b.q || 0) - dataHora(a.q || 0));
  if (!notes.length) return p('petit suau', t('expl.empty'));
  const parsed = notes.map(n => ({ n, p: FORMAT.parseNota(n.cru || n) }));
  const wifi = parsed.filter(x => x.p.tipus === 'wifi' || (x.p.wifi && x.p.tipus !== 'web' && x.p.tipus !== 'mix'));
  const altres = parsed.filter(x => !wifi.includes(x));
  const out = [];
  if (wifi.length) {
    out.push(cartaEvidencia(wifi[0].p, wifi[0].n.x));
    if (wifi.length > 1) out.push(h('details', { class: 'ajuda hist' }, h('summary', null, t('expl.hist', { n: wifi.length - 1 })), wifi.slice(1, 6).map(x => cartaEvidencia(x.p, x.n.x))));
  }
  altres.slice(0, 8).forEach(x => out.push(cartaEvidencia(x.p, x.n.x)));
  return out;
}

// v0.06.7: una proposta d'un organisme només surt a l'inici d'aquell organisme.
const pendentDelOrg = x => !x.mcp || (x.mcp.organisme_id || 'multi-llm-context') === S.org;
function peticions() {
  const ia = S.pendents.filter(x => x.mcp && pendentDelOrg(x)).sort((a, b) => dataHora(a.mcp.creada) - dataHora(b.mcp.creada));
  return [...ia, ...S.pendents.filter(x => !x.mcp && pendentDelOrg(x))];
}
const notaDe = m => (m.organisme_id || 'multi-llm-context') === S.org && m.recurs ? S.notes.find(n => n.id === m.recurs) : undefined;
const motiuExec = e => {
  const c = (e && (e.error || e.estat)) || '';
  return t(({ obsoleta: 'x.errObsolete', capacitats_inactives: 'x.errInactive', sha256_no_coincideix: 'x.errHash', contradiccio_detectada: 'x.errGuardian', secret_detectat: 'x.errSecret', formula_csv: 'x.errFormula', organisme_no_actiu: 'x.errPaused', aturat_pel_propietari: 'x.errStop', execucio_interrompuda: 'x.errInterrupted', fallida_interrompuda: 'x.errInterrupted' })[c] || (e && e.estat === 'obsoleta' ? 'x.errObsolete' : 'x.errGeneric'));
};
const fmtExec = f => t(({ google_ads_negatives_csv: 'x.fmtNeg', google_ads_bid_changes_csv: 'x.fmtBid', seo_redirect_map_csv: 'x.fmtSEO', json_evidencia: 'x.fmtJSON' })[f] || 'x.fmtJSON');
function detallExec(ex) {
  if (!ex) return null;
  const hash = ex.sha256_curt || (ex.sha256 || '').slice(0, 12);
  if (ex.tipus === 'aplica_nota' && ex.diff) {
    return h('div', { class: 'diff' },
      h('p', { class: 'insig' }, t('home.badgeNote', { k: ex.diff.clau })),
      h('dl', null, h('div', null, h('dt', null, t('home.now')), h('dd', null, ex.diff.ara || t('home.emptyNote'))), h('div', null, h('dt', null, t('home.after')), h('dd', null, ex.diff.despres))),
      ex.diff.canviada ? p('petit', t('home.noteChanged')) : null,
      hash ? p('petit suau', t('home.hash', { h: hash })) : null);
  }
  if (ex.tipus === 'exporta_artefacte' && ex.preview) {
    const files = ex.preview.files || [];
    return h('div', { class: 'prev' },
      h('p', { class: 'insig' }, t(ex.format === 'json_evidencia' || ex.preview.format === 'json_evidencia' ? 'home.badgeJSON' : 'home.badgeCSV')),
      p('petit', `${fmtExec(ex.preview.format || ex.format)} · ${t('home.rows', { n: ex.preview.files_total || 0 })}`),
      files.length ? h('ol', { class: 'prev-f' }, files.map(f => h('li', null, Object.keys(f).sort().map(k => `${k}: ${f[k]}`).join(' · ')))) : null,
      hash ? p('petit suau', t('home.hash', { h: hash })) : null);
  }
  return hash ? p('petit suau', t('home.hash', { h: hash })) : null;
}
function campDecideixPendent() {
  const pets = peticions(), pet = pets[0];
  if (!pet) return null;
  if (!pet.mcp) return h('div', null, h('h2', { id: 'dlg-t', tabindex: '-1' }, pet.fitxers ? t('x.files', { n: pet.fitxers.fitxers }) : t('x.tec')), accions(boto('pri', 'tecnic', t('x.openTec'))));
  const m = pet.mcp, ia = nomIA(m.agent), n = notaDe(m), ev = m.evidencies || [], ex = m.execucio;
  const proposat = ex ? detallExec(ex) : (n ? h('div', null, p('petit suau', t('home.now')), p('decideix-cont', n.x)) : (m.recurs ? h('div', null, p('petit suau', t('x.about')), p('decideix-cont', m.recurs)) : null));
  return h('div', { class: 'camp decideix' },
    h('h2', { id: 'dlg-t', tabindex: '-1' }, t('home.asks', { ia }) + ' ' + m.resum),
    proposat,
    ev.length ? h('div', null, p('petit suau', t('home.why')), p('petit suau', t('x.looked', { x: ev.join(' · ') }))) : null,
    p('', t('pas.unchanged')),
    h('p', null, h('b', null, t('avis.next')), ' ', t('pas.decideNext')),
    h('p', { class: 'petit', id: 'q-si' }, h('b', null, t('pas.ifApprove')), ' ', t(ex ? 'x.yesExec' : n && n.ll ? 'x.yesNote' : 'x.yes', { ia })),
    h('p', { class: 'petit', id: 'q-no' }, h('b', null, t('pas.ifReject')), ' ', t(n && !ex ? 'home.ifNo' : 'x.no', { ia })),
    h('div', { class: 'accions decideix-acc' },
      boto('pri', 'aprova', t('home.approve'), pet.id, { 'aria-describedby': 'q-si' }),
      boto('sec', 'rebutja', t('home.reject'), pet.id, { 'aria-describedby': 'q-no' })),
    h('details', { class: 'mes', id: 'q-tot' }, h('summary', null, t('x.full')), h('dl', null, [['x.fullA', m.accio], ['x.fullR', m.recurs], ['x.fullT', m.creada && `${nomDia(dia(m.creada))}, ${hora(m.creada)}`]].map(([k, v]) => v ? h('div', null, h('dt', null, t(k)), h('dd', null, v)) : null))),
    h('label', { class: 'recons' }, t('x.reconsider'), h('input', { id: 'q-re', maxlength: 300, 'data-per': pet.id, autocomplete: 'off', placeholder: t('x.reconsiderX') })),
    avis('camp'));
}
function cartaPendent() {
  const pets = peticions(), pet = pets[0];
  if (!pet) return null;
  const tit = pet.mcp ? pet.mcp.resum : (pet.fitxers ? t('x.files', { n: pet.fitxers.fitxers }) : t('x.tec'));
  return h('section', { class: 'carta pend', id: 'aprov' },
    p('petit suau', t('home.pending')), h('h2', null, tit),     p('petit suau', t('home.pendingX')),
    h('div', { class: 'accions' },
      pet.mcp ? boto('sec', 'aprova', t('home.approve'), pet.id) : boto('sec', 'tecnic', t('x.openTec')),
      pet.mcp ? boto('sec', 'rebutja', t('home.reject'), pet.id) : null,
      boto('txt detall-petit', 'detallp', t('home.details'), pet.id)));
}
function subInici() {
  const r = S.regles.length, n = notesHumanes();
  const rs = r === 1 ? t('home.rule1') : t('home.rulesC', { r });
  const ns = n === 1 ? t('home.note1') : n ? t('home.notesC', { n }) : t('home.notes0');
  return t('home.sub', { s: t(S.pausa ? 'org.off' : 'org.on'), r: rs, n: ns });
}
function darreraExploracio() {
  const notes = [...(S.evid || [])].sort((a, b) => dataHora(b.q || 0) - dataHora(a.q || 0));
  if (!notes.length) return null;
  const parsed = FORMAT.parseNota(notes[0].cru || notes[0]);
  let resum = '';
  if (parsed.defensa) {
    resum = FORMAT.resumDefensa(parsed.defensa, t);
  } else if (parsed.wifi) {
    const w = parsed.wifi, n = FORMAT.avisosWifi(w, t).length;
    const xarxa = w.ssid ? `${w.ssid}${w.seguretat ? ' (' + w.seguretat + ')' : ''}` : t('fmt.wifiUnknownNet');
    const vpn = w.vpn_activa ? (FORMAT.vpnNom(w) ? t('fmt.vpnOnNamed', { n: FORMAT.vpnNom(w) }) : t('fmt.vpnOn')) : t('fmt.vpnOff');
    resum = [t('fmt.wifiTitle'), xarxa, vpn, n === 1 ? t('fmt.warn1') : n ? t('fmt.warnN', { n }) : t('fmt.noWarn')].join(' · ');
  } else if (parsed.web) resum = FORMAT.resumWeb(parsed.web, t);
  else resum = t('fmt.explore');
  return h('section', { class: 'carta expl-ult' },
    h('div', { class: 'expl-ult-cap' }, p('kicker', t('home.latestExpl')), h('span', { class: 'estat-pill' }, h('i'), t('home.explOk'))),
    p('expl-ult-resum', resum),
    boto('txt', 'ves', t('home.viewExpl'), 'explora'));
}
function buitWs() {
  return pag(vist() === 'explora' ? 'explora' : 'memoria',
    tiraItems([{ nom: t('pas.wsMade'), estat: 'fet' }, { nom: t('pas.wsFirst'), estat: 'ara' }], 'avis-passos', 'curt'),
    cartaGuia(t('pas.wsCreated', { n: wsNom().nom }), [t('pas.wsEmpty')], t('pas.wsNext'), boto('pri', 'orgnou', t('ws.createHere')), null, textTanca('pas.closeWs')),
    h1(t('ws.emptyTitle')), p('', t('ws.emptyText')));
}
const teExploracio = () => (S.evid || []).length > 0 || !!(S.expl && S.expl.darrera_execucio);
const teReplica = () => {
  const r = S.repl || {};
  const disp = r.dispositius || r.dispositius_vistos || [];
  return !!(r.carpeta && String(r.carpeta).trim()) || disp.some(d => d && d.autoritzat);
};
function cartaVia() { return null; }
const META_PLANTILLA = {
  'multi-llm-context': ['ob.pickMulti', 'ob.pickMultiX'],
  'personal': ['org.blank', 'org.blankX'],
  'integral-defense': ['ob.pickInt', 'ob.pickIntX'],
  'seo-technical-guardian': ['org.seo', 'org.seoX'],
  'digital-defense-explorer': ['ob.pickDef', 'ob.pickDefX'],
  'google-ads-performance': ['ob.pickAds', 'ob.pickAdsX'],
  'geo-entity-authority': ['org.geo', 'org.geoX'],
};
const VISTA_ORG = {
  'multi-llm-context': { img: 'shared-memory', color: 'lime', start: 'org.startMemory', alt: 'org.altMemory' },
  'integral-defense': { img: 'integral-defense', color: 'blue', start: 'org.startIntDef', alt: 'org.altDefense' },
  'digital-defense-explorer': { img: 'digital-defense-explorer', color: 'teal', start: 'org.startDigDef', alt: 'org.altDigDef' },
  'seo-technical-guardian': { img: 'seo-technical-guardian', color: 'amber', start: 'org.startSEO', alt: 'org.altSEO' },
  'google-ads-performance': { img: 'google-ads-performance', color: 'rose', start: 'org.startAds', alt: 'org.altAds' },
  'geo-entity-authority': { img: 'geo-entity-authority', color: 'violet', start: 'org.startGEO', alt: 'org.altGEO' },
  'personal': { img: 'start-blank', color: 'graphite', start: 'org.startBlank', alt: 'org.altBlank' },
};
const PRIMERES = [
  ['multi-llm-context', 'ob.pickMulti', 'ob.pickMultiX'],
  ['integral-defense', 'ob.pickInt', 'ob.pickIntX'],
  ['seo-technical-guardian', 'org.seo', 'org.seoX'],
];
function imgOrg(id) {
  const v = VISTA_ORG[id] || VISTA_ORG.personal;
  return h('img', { src: '/nou/img/' + v.img + '.webp', alt: t(v.alt), width: '360', height: '480' });
}
function cartaPlantilla(id, nom) {
  const v = VISTA_ORG[id] || VISTA_ORG.personal;
  return h('article', { class: 'plantilla-carta org-card ' + v.color },
    imgOrg(id),
    h('button', { type: 'button', class: 'org-card-boto', 'data-a': 'creara1', 'data-v': id },
      h('h2', null, nom),
      h('span', { class: 'org-start' }, t(v.start)),
      h('span', { class: 'org-go' }, t('home.createThis'))));
}
function iniciPlantilles() {
  return h('div', null, capçalera(false), h('main', { class: 'onb onb-ample', id: 'cont' }, barraOff(),
    tiraPassos(),
    cartaGuia(t('pas.noOrg'), [], t('pas.pickCard'), null, null, textTanca('pas.closePick')),
    h('section', { class: 'onb-carta onb-ample-c' },
      h1(t('home.pickTitle'), 'c-t'),
      p('suau', t('pas.pickLead')),
      h('div', { class: 'graella-plantilles' },
        PRIMERES.map(([id, n]) => cartaPlantilla(id, t(n))),
        h('article', { class: 'carta plantilla-carta org-veure' },
          h('h2', null, t('home.seeAll')),
          p('petit suau', t('pas.seeAllLead')),
          accions(boto('sec', 'ves', t('home.seeAll'), 'nou-organisme')))),
      avis('crea'))));
}
function activaPlantilla() {
  const meta = META_PLANTILLA[activaId] || ['org.blank', 'org.blankX'];
  return h('div', null, capçalera(false), h('main', { class: 'onb', id: 'cont' }, barraOff(),
    tiraPassos(),
    cartaGuia(t('act.title'), [t('pas.actLead')], t('pas.actNext'), boto('pri', 'creara1', t('org.create'), activaId), boto('txt', 'activacancel', t('act.cancel')), textTanca('pas.closeConfirm')),
    h('section', { class: 'onb-carta', 'aria-live': 'polite' },
      h1(t(meta[0]), 'c-t'),
      h('h3', null, t('act.does')), p('petit', t(meta[1])),
      h('h3', null, t('act.reads')), p('petit', t('act.readsX')),
      p('petit', t('act.ro')),
      avis('crea'))));
}
let winEngegada = false, winError = false, winIcona = true, macMoure = true;
function avisNavegador() {
  return S && S.win && S.win.avis_navegador ? h('p', { class: 'avis-nav', role: 'status' }, t('win.browser')) : null;
}
function filaIcona(accio, checked) {
  return h('div', { class: 'w-start' },
    h('div', null, h('b', null, t('desk.icon')), p('petit suau', t('desk.iconX'))),
    h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': !!checked, 'aria-label': t('desk.icon'), 'data-a': accio }, h('i')));
}
function benvingudaWindows() {
  const w = S.win || {};
  return h('div', null, capçalera(false), avisNavegador(), h('main', { class: 'onb', id: 'cont' },
    tiraPassos(),
    winError
      ? cartaGuia(t('win.errTitle'), [t('win.errX')], t('pas.retryNext'), boto('pri w-btn', 'winretry', t('win.retry')), boto('sec w-btn', 'winskip', t('win.skip')), t('pas.errExit'))
      : cartaGuia(t('win.title'), [t('win.lead')], t('pas.installNext'), boto('pri w-btn', 'wininst', t('win.install')), boto('sec w-btn', 'winskip', t('win.skip')), t('pas.closeWelcome')),
    h('section', { class: 'onb-carta wcard' },
      filaIcona('winicona', winIcona),
      h('div', { class: 'w-does' },
        h('p', { class: 'etiq' }, t('win.does')),
        h('ul', null, ['win.p1', 'win.p2', 'win.p3', 'win.p4'].map(k => h('li', null, h('span', { class: 'ck-ok' }, '✓'), h('span', null, t(k))))),
        w.carpeta ? h('p', { class: 'w-path mono' }, t('win.folder', { path: w.carpeta })) : null),
      h('div', { class: 'w-start' },
        h('div', null, h('b', null, t('win.start')), p('petit suau', t('win.startX'))),
        h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': winEngegada, 'data-a': 'winstart' }, h('i'))))));
}
function benvingudaLocal() {
  const w = S.win || {};
  const mac = w.plataforma === 'darwin';
  const punts = mac ? ['desk.macP1', 'desk.macP2'] : ['desk.linuxP1', 'desk.linuxP2'];
  return h('div', null, capçalera(false), h('main', { class: 'onb', id: 'cont' },
    tiraPassos(),
    winError
      ? cartaGuia(t('win.errTitle'), [t('win.errX')], t('pas.retryNext'), boto('pri w-btn', 'locretry', t('win.retry')), boto('sec w-btn', 'locskip', t('desk.skip')), t('pas.errExit'))
      : cartaGuia(t('win.title'), [t(mac ? 'desk.macLead' : 'desk.linuxLead')], t('pas.installNext'), boto('pri w-btn', 'locinst', t('desk.continue')), boto('sec w-btn', 'locskip', t('desk.skip')), t('pas.closeWelcome')),
    h('section', { class: 'onb-carta wcard' },
      h('div', { class: 'w-does' },
        h('p', { class: 'etiq' }, t('desk.macDoes')),
        h('ul', null, punts.map(k => h('li', null, h('span', { class: 'ck-ok' }, '✓'), h('span', null, t(k))))),
        w.carpeta ? h('p', { class: 'w-path mono' }, t('win.folder', { path: w.carpeta })) : null,
        mac ? p('petit suau', t('desk.dock')) : p('petit suau', t('desk.linuxMenu'))),
      mac && w.cal_moure_app ? h('div', { class: 'w-start' },
        h('div', null, h('b', null, t('desk.macMove')), p('petit suau', t('desk.macMoveX'))),
        h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': macMoure, 'aria-label': t('desk.macMove'), 'data-a': 'macmoure' }, h('i'))) : null,
      filaIcona('winicona', winIcona))));
}
function inici() {
  if (S.win && S.win.mostrar_benvinguda) return S.win.windows ? benvingudaWindows() : benvingudaLocal();
  if (activaId) return activaPlantilla();
  if (S.wsBuit) return buitWs();
  if (S.primera) return iniciPlantilles();
  if (resultatExec) {
    const e = resultatExec, fet = e && e.estat === 'feta';
    return pag('inici', h1(fet ? (e.clau ? t('home.doneNote', { k: e.clau }) : t('home.doneFile', { p: e.fitxer || '' })) : (e && e.estat === 'obsoleta' ? t('home.obsolete') : t('home.failed'))),
      !fet ? p('', motiuExec(e)) : null, accions(boto('pri', 'segueix', t('home.continue')), fet && (e.fitxer_complet || e.fitxer) ? boto('sec', 'copiacami', t('home.copyPath'), e.fitxer_complet || e.fitxer) : null));
  }
  if (canviar && S.notes.some(n => n.id === canviar)) return pag('inici', cartaAvis(), h1(t('home.yes')), p('', t('home.yesText')), accions(boto('pri', 'obrenota', t('home.openNote'), canviar)));
  const recents = [...S.notes].sort((a, b) => dataHora(b.q || 0) - dataHora(a.q || 0)).slice(0, 6);
  return pag('inici',
    cartaEsborrada(),
    cartaAvis(),
    h('p', { class: 'petit inici-intro' }, t('home.intro')),
    h('div', { class: 'cap-i' }, h('div', null, p('kicker', t('org.label')), h1(S.nom), p('petit suau sub-pag', subInici())), boto('sec explora-ara', 'explara', t('home.exploreNow'))),
    avis('expl'),
    cartaPendent(),
    S.execucio && !S.execActives && sessionStorage.getItem('9xadn_exec_later') !== S.org ? h('section', { class: 'carta' }, h('h2', null, t('home.exAsk')), p('', t('home.exOn')), accions(boto('sec', 'execact', t('home.activate')), boto('txt', 'execlater', t('home.later')))) : null,
    cartaDefensaInici(),
    darreraExploracio(),
    h('section', { class: 'carta notes-rec bloc' }, p('kicker', t('home.recentMem')),
      recents.length ? recents.map(n => h('div', { class: 'nota-f' }, h('p', null, n.x || n.ti), h('span', { class: 'petit suau' }, `${nomMem(n.a)}${n.q ? ' · ' + fa(n.q) : ''}`))) : p('petit suau', t('home.addNote')),
      h('p', null, boto('txt', 'ves', t('home.viewAllMem'), 'memoria'))));
}

function onboarding() {
  const n = pasGran(obPas);
  const guia = obPas === 'organisme'
    ? h('div', null, tiraPassos(), cartaGuia(t('pas.guideUnread'), [], t('pas.guideNext'), boto('pri', 'obcontinua', t('ob.cont')), boto('txt', 'obsalta', t('ob.skipTop')), t('pas.closeGuide1')))
    : obPas === 'prova_ia' && lecturaDemanada()
      ? h('div', null, tiraPassos(), cartaGuia(t('pas.guideRead'), [], t('pas.guideCont'), boto('pri', 'obpas3', t('ob.next')), boto('txt', 'obsalta', t('ob.skipTop')), t('pas.closeGuide')))
    : obPas === 'prova_ia'
      ? cartaAvis()
      : obPas === 'explora'
        ? h('div', null, tiraPassos(), cartaGuia(t('pas.guideRead'), [t('pas.guideWifi')], t('pas.guideHome'), boto('pri', 'obfi', t('ob.goHome')), boto('sec', 'obwifi', t('ob.wifiNow')), t('pas.closeGuide3')))
        : h('div', null, tiraPassos());
  const existents = (S.tots || []).filter(o => (o.workspace_id || 'personal') === (S.wsId || 'personal'));
  const tria = (id, nom, desc) => h('button', { type: 'button', class: 'tria-o' + (obTria === id ? ' on' : ''), 'data-a': 'obmarca', 'data-v': id, 'aria-pressed': obTria === id }, h('b', null, nom), desc ? h('span', { class: 'petit suau' }, desc) : null);
  const nomMeta = o => {
    const pl = o.plantilla_origen || o.id;
    if (pl === 'multi-llm-context' || o.id === 'multi-llm-context') return [t('ob.pickMulti'), t('ob.pickMultiX')];
    if (pl === 'digital-defense-explorer') return [t('ob.pickDef'), t('ob.pickDefX')];
    if (pl === 'integral-defense') return [t('ob.pickInt'), t('ob.pickIntX')];
    if (pl === 'google-ads-performance') return [t('ob.pickAds'), t('ob.pickAdsX')];
    return [o.nom, ''];
  };
  const capConnectada = !connectades().length;
  const connectaBtns = IAS.map(i => {
    const on = S.con[i] && !S.calRe[i];
    return h('div', { class: 'carta ia-carta' },
      h('div', { class: 'ia-ico' }, i === 'claude' ? icClaude() : icGrok()),
      h('div', null, h('b', null, NOM[i]), p('petit ' + (on ? 'estat-ok' : 'suau'), on ? '✓ ' + t('ai.connected') : t('see.off'))),
      on ? null : boto('sec', 'obcon', t('see.connect') + ' ' + NOM[i], i));
  });
  const cos = {
    organisme: () => [h1(t('ob.s1'), 'c-t'), p('suau', t('ob.s1X')),
      h('div', { class: 'tries' },
        existents.length ? existents.map(o => { const [n, d] = nomMeta(o); return tria(o.id, n, d); }) : null,
        existents.some(o => o.id === 'multi-llm-context' || o.plantilla_origen === 'multi-llm-context') ? null : tria('multi-llm-context', t('ob.pickMulti'), t('ob.pickMultiX')),
        existents.some(o => o.plantilla_origen === 'digital-defense-explorer') ? null : tria('digital-defense-explorer', t('ob.pickDef'), t('ob.pickDefX')),
        existents.some(o => o.plantilla_origen === 'integral-defense') ? null : tria('integral-defense', t('ob.pickInt'), t('ob.pickIntX')),
        existents.some(o => o.plantilla_origen === 'google-ads-performance') ? null : tria('google-ads-performance', t('ob.pickAds'), t('ob.pickAdsX'))),
      avis('c1')],
    prova_ia: () => [h1(t('ob.s2'), 'c-t'), p('suau', t('ob.s2X')),
      h('div', { class: 'con-fila' }, connectaBtns),
      h('div', { class: 'prompt-c' }, h('div', { class: 'prompt-fila' }, h('p', { class: 'cita', id: 'c-q' }, promptProva()), boto('sec', 'obcopia', obCopiat ? t('copied') : t('ob.copyNow')))),
      h('p', { class: 'espera' + (llegitOnb() ? ' ok' : ''), role: 'status' }, llegitOnb() ? ('✓ ' + t('ob.readOk')) : t('ob.waitRead'))],
    explora: () => [h1(t('ob.s3'), 'c-t'), p('suau', t('ob.s3X')),
      avis('expl'),
      h('form', { class: 'ob-web', 'data-web': '1' }, h('label', null, t('expl.webUrl'), h('div', { class: 'fila-url' }, h('input', { id: 'e-web', maxlength: 253, placeholder: t('ob.webPh'), autocomplete: 'off', spellcheck: 'false' }), h('button', { class: 'sec' }, t('ob.webNow'))))),
      obWifi ? cartaEvidencia(obWifi, obWifi.text) : (S.evid && S.evid[0] ? cartaEvidencia(FORMAT.parseNota(S.evid[0].cru || S.evid[0]), S.evid[0].x) : null)],
  }[obPas] || (() => [h1(t('ob.s1'), 'c-t')]);
  return h('div', null, capçalera(true), h('main', { class: 'onb', id: 'cont' }, barraOff(), guia, h('section', { class: 'onb-carta', 'aria-live': 'polite' }, cos()), h('p', { class: 'sr' }, t('ob.stepOf', { n }))));
}

const camp = (id, per, etiqueta, valor, files, mesA) => h('label', null, etiqueta, files ? h('textarea', { id, rows: files, required: true, 'data-per': per, value: valor, ...mesA }) : h('input', { id, required: true, 'data-per': per, value: valor, ...mesA }));
function formRegla(r) {
  const secret = err && err.on === 'regla' && err.e && err.e.codi === 'secret_detectat';
  return h('form', { class: 'edit', 'data-r': r.id }, camp('e-r', r.id, t('mem.ruleText'), r.regla, 2, { maxlength: 500, placeholder: t('mem.rulePh') }), secret ? null : avis('regla'),
    accions(secret ? boto('pri', 'avisedita', t('avis.editFrag')) : h('button', { class: 'pri' }, t('mem.save')), boto('txt', 'cancel', t('mem.cancel')), r.regla ? boto('txt perill', 'treuregla', t('pas.delRule'), r.id) : null));
}
function formNota(n) {
  const secret = err && err.on === 'nota' && err.e && err.e.codi === 'secret_detectat';
  return h('form', { class: 'edit', 'data-f': n.id }, camp('e-ti', n.id, t('mem.newTitle'), n.ti, 0, { maxlength: 100 }), camp('e-x', n.id, t('mem.newText'), n.x, 3, { placeholder: t('mem.notePh') }),
    h('label', null, t('x.proj'), h('input', { id: 'e-pr', 'data-per': n.id, value: n.p || '', maxlength: 100, autocomplete: 'off' })), secret ? null : avis('nota'),
    accions(secret ? boto('pri', 'avisedita', t('avis.editFrag')) : h('button', { class: 'pri' }, t('mem.save')), boto('txt', 'cancel', t('mem.cancel'))));
}
const NOVA = ' nova';
const CLAU_HINT_DEMO = '9xadn_hint_example_notes';
const hintDemoAmagat = () => { try { return localStorage.getItem(CLAU_HINT_DEMO) === '1'; } catch (_) { return false; } };
const NOTES_EXEMPLE = [
  'The demo project is called Tramuntana.', 'The demo project is called Tramuntana',
  'El proyecto de demostración se llama Tramuntana.', 'El proyecto de demostración se llama Tramuntana',
  'El projecte de demostració es diu Tramuntana.', 'El projecte de demostració es diu Tramuntana',
];
const teNotesExemple = () => (S.notes || []).some(n => NOTES_EXEMPLE.includes(n.x) || NOTES_EXEMPLE.includes(n.ti) || NOTES_EXEMPLE.includes(n.id));
function memoria() {
  if (S.wsBuit) return buitWs();
  const notes = S.notes.filter(n => {
    if (filtreNotes === 'all') return true;
    if (filtreNotes === 'you') return n.meva;
    if (filtreNotes === 'claude') return String(n.a || '').toLowerCase().includes('claude');
    if (filtreNotes === 'grok') { const a = String(n.a || '').toLowerCase(); return a.includes('grok') || a.includes('cursor'); }
    return true;
  });
  const formObert = edita !== null || !!regla;
  const undo = formObert ? null : cartaEsborrada();
    const avisMem = formObert ? h('div', null, avisEstat().id === 'G' ? boto('sec', 'avisrevisa', t('avis.reviewBtn'), avisEstat().pets[0].id) : null, blocFormulari()) : undo && avisEstat().id === 'G' ? h('div', null, undo, cartaAvis()) : undo ? undo : !notesHumanes() ? cartaRes(boto('txt', 'nova', t('home.write'))) : cartaAvis();
  const llegit = lecturaDemanada();
  return pag('memoria',
    avisMem,
    h('div', { class: 'cap' }, h('div', null, h1(t('h.memory')), p('suau sub-pag', t('sub.memory'))), boto('sec', 'nova', t('home.write'))),
    p('petit suau', t('mem.exRule')),
    teNotesExemple() && !hintDemoAmagat() ? h('section', { class: 'carta' }, p('', t('mem.hintDemo')), accions(boto('txt', 'hintdemo', t('mem.hintDemoX')))) : null,
    h('section', { class: 'carta bloc', id: 'regles' }, h('h2', null, t('mem.rules')), p('petit suau', t('mem.rulesSub')),
      S.regles.length ? S.regles.map(r => {
        const v = reglaVista(r);
        return h('div', { class: 'regla-f' }, h('div', null, v.titol ? h('b', null, v.titol) : null, p('', v.regla), v.excepcio ? p('petit suau', v.excepcio) : null), boto('txt', 'regla', t('mem.edit'), r.id));
      }) : p('petit suau', t('mem.emptyRule')),
      regla ? null : boto('txt', 'novaregla', t('mem.addRule'))),
    h('section', { class: 'carta bloc', id: 'notes' }, h('div', { class: 'cap' }, h('div', null, h('h2', null, t('mem.notes')), p('petit suau', t('mem.notesSub')), p('petit suau', t('mem.hintActs'))),
      h('div', { class: 'filtres', role: 'group' }, [['all', 'mem.filterAll'], ['you', 'mem.you'], ['claude', 'Claude'], ['grok', 'Grok Build']].map(([id, k]) => boto(null, 'filtreNotes', k.includes('.') ? t(k) : k, id, { 'aria-pressed': filtreNotes === id })))),
      avis('notes'),
      notes.length ? notes.map(n => h('article', { class: 'nota-f' }, h('p', null, n.x || n.ti), h('span', { class: 'petit suau' }, `${nomMem(n.a)}${n.q ? ' · ' + fa(n.q) : ''}${n.ll ? ' · ' + t('mem.lockedNow') : ''}`),
        h('div', { class: 'accions' }, boto('txt', 'edita', t('mem.edit'), n.id), n.ll ? null : boto('txt', 'protegeix', t('mem.lock'), n.id, { title: t('mem.lockHelp') }), boto('txt', 'versions', t('mem.history'), n.id, { title: t('mem.histHelp') }), boto('txt per', 'esborra', t('mem.delete'), n.id)))) : h('div', null, p('petit suau', t('mem.zero')), p('petit suau', t('mem.exNote')), accions(boto('sec', 'nova', t('home.write'))))));
}

function fraseIA(ia) {
  const T = notesTotals(), l = politica(ia);
  const n = linies(ia).filter(e => e !== 'amaga').length;
  if (S.calRe[ia] || S.re.includes(ia)) return { gran: t('see.reconnect'), petit: t('see.reconnectX') };
  if (!S.con[ia]) return { gran: t(S.inst[ia] ? 'see.off' : 'x.absent'), petit: '' };
  if (!S.verif[ia]) return { gran: t('see.zeroWait'), petit: textNotes(T) };
  if (!T) return { gran: t('see.zero'), petit: t('see.zeroX') };
  return { gran: n === T && T === 1 ? t('see.one') : n === T ? t('see.all', { t: T }) : n ? t('see.some', { n, t: T }) : t('see.none'), petit: t('see.nothingHidden') };
}
function assistents() {
  const llegit = lecturaDemanada();
  const cap = !connectades().length
    ? h('div', null, tiraPassos(), cartaGuia(t('pas.noIA'), [], t('pas.connectNext', { ia: NOM[iaPasId()] }), boto('pri', 'obcon', t('pas.connectDesk', { ia: NOM[iaPasId()] }), iaPasId()), null, textTanca('pas.closeSaved')))
    : !llegit
      ? h('div', null, tiraPassos(), cartaGuia(t('pas.iaOn', { ia: NOM[connectades()[0]] }), [t('pas.iaUnread')], t('pas.copyNext', { ia: iaPas() }), boto('pri', 'aviscopy', t('pas.copy')), null, textTanca('pas.closeSaved')))
      : cartaRes(boto('txt', 'ves', t('pas.goHome'), 'inici'));
  return pag('assistents', cap, h('div', { class: 'cap' }, h('div', null, h1(t('h.ai')), p('suau sub-pag', t('sub.ai')))),
    IAS.map(ia => {
      const f = fraseIA(ia), on = S.con[ia] && !S.calRe[ia], re = S.calRe[ia] || S.re.includes(ia), l = politica(ia);
      const T = notesTotals(), n = linies(ia).filter(e => e !== 'amaga').length;
      return h('section', { class: 'carta' },
        h('div', { class: 'ia-carta' }, h('div', { class: 'ia-ico' }, ia === 'claude' ? icClaude() : icGrok()),
          h('div', null, h('h2', null, NOM[ia]), p(on ? 'estat-ok' : 'suau', f.gran),
            on ? p('petit', T ? t('ai.sees', { o: S.nom, n, t: T }) : t('ai.sees0', { o: S.nom })) : null,
            on && !S.verif[ia] ? p('petit suau', t('ai.waitWhy')) : null,
            S.llegit[ia] ? p('petit suau', t('ai.last', { q: fa(S.llegit[ia]) })) : on ? p('petit suau', t('ai.never')) : null),
          h('div', { class: 'accions' }, re ? boto('sec', 'reconn', t('see.reB'), ia) : on ? boto('sec', 'desconnecta', t('ai.off'), ia) : boto('sec', 'obcon', t('see.connect'), ia))),
        avis('ia-' + ia),
        on ? h('div', { class: 'bloc' }, h('h3', null, t('ai.limits')),
          h('div', { class: 'limit-f' }, h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': !!l.amaga_imports, 'data-a': 'lim', 'data-i': ia, 'data-v': 'amaga_imports' }, h('span', null, t('ai.hideAmounts')), h('i')), p('petit suau', t('ai.hideAmountsX'))),
          h('div', { class: 'limit-f' }, h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': !!l.amaga_correus, 'data-a': 'lim', 'data-i': ia, 'data-v': 'amaga_correus' }, h('span', null, t('ai.hideEmails')), h('i')), p('petit suau', t('ai.hideEmailsX'))),
          h('div', { class: 'limit-f' }, h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': l.nivell_maxim === 'core', 'data-a': 'lim', 'data-i': ia, 'data-v': 'nivell_maxim' }, h('span', null, t('ai.hideArchive')), h('i')), p('petit suau', t('ai.hideArchiveX')))) : null);
    }),
    h('div', { class: 'prompt-c bloc' }, p('petit suau', t('ai.prompt')), h('div', { class: 'prompt-fila' }, h('p', { class: 'cita', id: 'c-q' }, promptProva()), boto('sec', 'obcopia', t('ob.copyNow'))), p('petit', t('ai.promptHow'))),
    p('petit suau', t('ai.always')));
}

function explora() {
  if (S.wsBuit) return buitWs();
  const x = S.expl || {};
  const teTroballa = !!(S.defensa && (S.defensa.processos || S.defensa.ports || S.defensa.connexions)) || (S.evid || []).length;
  const cap = teTroballa
    ? cartaRes(boto('txt', 'defara', t('def.now')))
    : h('div', null,
      tiraItems([{ nom: t('pas.expl1'), estat: 'ara' }, { nom: t('pas.expl2'), estat: 'pendent' }, { nom: t('pas.expl3'), estat: 'pendent' }], 'avis-passos', 'curt'),
      cartaGuia(t('pas.explNone'), [t('pas.explLook')], t('pas.explNext'), boto('pri', 'defara', t('def.now')), null, textTanca('pas.closeExplore')));
  return pag('explora', cap, h('div', { class: 'cap' }, h('div', null, h1(t('h.explore')), p('suau sub-pag', t('expl.sub')))),
    introPag(t('expl.intro'), t('expl.introWhy'), t('expl.step1')),
    h('section', { class: 'carta expl-accions', id: 'expl-prep' },
      h('div', { class: 'pas-expl' }, h('h2', null, t('expl.step1')), p('petit suau', t('expl.step1X')), accions(boto('sec', 'defara', t('def.now')))),
      h('div', { class: 'pas-expl' }, h('h2', null, t('expl.step2')), p('petit suau', t('expl.step2X')), accions(boto('sec', 'explwifi', t('expl.wifiNow')))),
      h('form', { class: 'pas-expl', 'data-web': '1' }, h('h2', null, t('expl.step3')), p('petit suau', t('expl.step3X')), h('label', null, t('expl.webUrl'), h('div', { class: 'fila-url' }, h('input', { id: 'e-web', maxlength: 253, placeholder: t('ob.webPh'), autocomplete: 'off', spellcheck: 'false' }), h('button', { class: 'sec' }, t('expl.webNow'))))),
      h('div', { class: 'accio-sec' }, h('div', null, h('h2', null, t('expl.sched')), p('petit suau', t('expl.schedOn'))),
        h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': !!x.activa, 'data-a': 'explsw', 'aria-label': t('expl.sched') }, h('i'))),
      avis('expl'),
      Number(x.canvis_pendents) > 0 ? h('div', null, accions(boto('txt', 'explvist', t('set.exploreSeen'))), p('petit suau', t('expl.seenX'))) : null),
    (S.defensa && (S.defensa.processos || S.defensa.ports || S.defensa.connexions)) ? h('section', { class: 'bloc', id: 'expl-pas1' },
      p('petit suau', t('expl.filtresX')),
      h('div', { class: 'def-filtres' }, [['all', 'def.filterAll'], ['apps', 'def.apps'], ['ports', 'def.ports'], ['conn', 'def.conn'], ['configs', 'def.configs']].map(([id, k]) => h('button', { type: 'button', 'data-a': 'defiltre', 'data-v': id, 'aria-pressed': defFiltre === id }, t(k)))),
      ...cartesDefensaDetall()) : null,
    h('section', { class: 'bloc' }, h('h2', null, t('expl.findings')), cartesEvidencia()));
}

function fets() {
  const r = [];
  for (const d of S.decisions || []) {
    const ia = nomReg(d.agent);
    if (d.eina === '9x_memoria_llegeix' && d.resultat === 'permes' && d.agent) r.push({ quan: d.quan, t: t(d.regla === 'lectura_filtrada' ? 'act.readLimited' : 'act.read', { ia }) });
    if (d.eina === '9x_memoria_desa' && d.resultat === 'permes') r.push({ quan: d.quan, t: t('act.saved', { ia }), sub: d.detall });
    if (d.eina === '9x_memoria_desa' && d.regla === 'regla_read_only') r.push({ quan: d.quan, t: t('act.blocked', { ia }), sub: t('act.blockedSub') });
    if (d.eina === '9x_memoria_desa' && d.regla === 'secret_detectat') r.push({ quan: d.quan, t: t('act.secret', { ia }), sub: t('act.secretSub') });
  }
  for (const x of S.propostes || []) {
    if ((x.organisme_id || 'multi-llm-context') !== S.org || !x.creada) continue;
    const ia = nomReg(x.agent), decidit = { aprovada: 'act.approved', feta: 'act.approved', denegada: 'act.rejected', caducada: 'x.denied' }[x.estat];
    if (decidit) r.push({ quan: x.creada, t: t(decidit, { ia }), sub: x.resum });
    r.push({ quan: x.creada, t: t('act.asked', { ia }), sub: x.resum });
  }
  r.sort((a, b) => dataHora(b.quan) - dataHora(a.quan));
  return r;
}
function activitatCos() {
  const tots = fets(), dies = new Map();
  tots.forEach(x => { const d = dia(x.quan); if (!dies.has(d)) dies.set(d, []); dies.get(d).push(x); });
  return dies.size ? [...dies].map(([d, l]) => h('section', null, h('h3', null, nomDia(d)), l.map(x => h('article', { class: 'fet-a' }, h('div', null, h('b', null, x.t), x.sub ? p('petit suau', FORMAT.esEvidencia({ valor: x.sub }) ? t('fmt.explore') : x.sub) : null), h('time', { datetime: x.quan }, hora(x.quan)))))) : p('', t('act.none'));
}

// v0.06.7: una fila per dispositiu, sense aquest ordinador.
function dispositiusReplica() {
  const r = S.repl || {}, vist = new Set(r.device_id ? [r.device_id] : []), out = [];
  for (const d of (r.dispositius_vistos || r.dispositius || [])) {
    if (!d || !d.device_id || vist.has(d.device_id)) continue;
    vist.add(d.device_id);
    out.push(d);
  }
  return out;
}
// v0.06.7: el text del canvi pendent, no el seu identificador.
function textConflicteReplica(c) {
  const remot = String(c.remot || '').trim(), local = String(c.local || '').trim();
  return remot || local || (c.mena + ': ' + c.clau);
}
function replicaCos() {
  const r = S.repl || {}, disp = dispositiusReplica();
  return [
    p('petit', t('set.replicaE2E')),
    r.avis_legacy ? p('avis', t('set.replicaLegacy')) : null,
    r.avis_reaparellar ? p('avis', t('set.replicaRepair')) : null,
    p('petit', `${t('set.replicaId')}: ${r.device_name || ''} · ${r.device_id || ''}`),
    r.parell ? h('div', null, p('petit suau', t('set.replicaPair')), h('code', null, r.parell), boto('txt', 'copia', t('ob.copyNow'), 'parell')) : null,
    h('form', { class: 'edit', 'data-rpl': '1' }, h('label', { for: 'e-rpl', id: 'l-rpl' }, t('set.replicaFolder')), h('input', { id: 'e-rpl', value: r.carpeta || '', spellcheck: 'false', 'aria-invalid': err && err.on === 'repl' ? 'true' : null, 'aria-describedby': err && err.on === 'repl' ? 'e-rpl-err' : null }), err && err.on === 'repl' ? h('p', { class: 'avis', id: 'e-rpl-err', role: 'alert' }, err.x) : null, accions(h('button', { class: setObert === 'repl' && !(r.carpeta && String(r.carpeta).trim()) ? 'sec' : 'pri' }, t('set.replicaSave')))),
    h('form', { class: 'edit', 'data-pair': '1' }, h('input', { id: 'e-pair', 'aria-label': t('set.replicaPaste'), spellcheck: 'false', placeholder: t('set.replicaPaste') }), accions(h('button', { class: 'sec' }, t('set.replicaAuth')))),
    avis('repl'),
    accions(boto('sec', 'replara', t('set.replicaNow'))),
    disp.length ? h('ul', null, disp.map(d => h('li', { class: 'org-f' }, h('span', null, d.device_name || d.device_id), d.autoritzat ? boto('txt', 'replrev', t('set.replicaRev'), d.device_id) : null))) : p('petit suau', t('set.replicaNone')),
    (r.conflictes || []).length ? h('div', null, p('avis', t('set.replicaConflict')), (r.conflictes || []).map(c => h('div', { class: 'org-f' }, h('span', { class: 'repl-conflicte-text' }, textConflicteReplica(c)), h('div', { class: 'accions' }, boto('txt', 'replloc', t('set.replicaKeep'), c.id), boto('txt', 'replacc', t('set.replicaAccept'), c.id))))) : null,
  ];
}

function orgsCos() {
  const fila = (o, viu) => h('div', { class: 'org-f' }, h('div', null, h('b', null, o.nom), p('petit suau', t(viu ? 'set.inuse' : 'set.' + (o.estat || 'actiu')))),
    h('div', { class: 'accions' }, viu ? null : boto('txt', 'orgusa', t('set.use'), o.id), boto('txt', 'baixa', t('set.export'), o.id), viu ? null : boto('txt per', 'orgdel', t('mem.delete'), o.id)));
  return [
    fila({ id: S.org, nom: S.nom, estat: S.estat }, true),
    ...(S.altres || []).map(o => fila(o, false)),
    accions(boto('sec', 'orgnou', t('org.new')), boto('txt', 'importa', t('set.import'))),
    h('h3', null, t('set.bak')), p('petit suau', t('set.bakX')),
    ...IAS.map(i => h('div', { class: 'org-f' }, h('span', null, NOM[i]), S.copia[i] ? boto('txt', 'copia', t('set.path'), 'bak-' + i) : p('petit suau', t('set.bakNo')))),
    h('div', { class: 'org-f' }, h('span', null, t('set.folder')), boto('txt', 'copia', t('set.path'), 'casa')),
    S.execucio ? h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': S.execActives, 'data-a': 'execsw' }, h('span', null, t(S.execActives ? 'set.execOn' : 'set.execOff')), h('i')) : null,
  ];
}

function setCarta(id, tit, desc, dreta) {
  return h('div', { class: 'set-carta' },
    h('button', { type: 'button', class: 'set-obrir', 'data-a': 'setob', 'data-v': id }, h('div', null, h('h2', null, tit), p('petit suau', desc))),
    dreta || h('span', { class: 'chev', 'aria-hidden': 'true' }, setObert === id ? '⌃' : '›'));
}
function configuracio() {
  const met = h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': S.met.activa, 'data-a': 'met', 'data-v': 'app', title: t('foot.metricsHelp'), disabled: S.met.bloquejada_env }, h('i'));
  const r = S.repl || {};
  const cap = setObert === 'repl' && !(r.carpeta && String(r.carpeta).trim())
    ? h('div', null,
      tiraItems([{ nom: t('pas.repl1'), estat: 'ara' }, { nom: t('pas.repl2'), estat: 'pendent' }, { nom: t('pas.repl3'), estat: 'pendent' }], 'avis-passos', 'curt'),
      cartaGuia(t('pas.replNone'), [], t('pas.replNext'), boto('pri', 'replfocus', t('set.replicaSave')), null, textTanca('pas.closeReplica')))
      : cartaRes(setObert === 'orgs' ? boto('txt', 'baixa', t('set.export'), S.org) : boto('txt', 'ves', t('pas.goHome'), 'inici'));
  return pag('configuracio', cap, h('div', { class: 'cap' }, h('div', null, h1(t('h.settings')), p('suau sub-pag', t('sub.settings')))),
    h('div', { class: 'set-carta' }, h('div', null, h('h2', null, t('foot.metrics')), p('petit suau', t('set.metricsX'))), met),
    setCarta('repl', t('set.repl'), t('set.replWhy')),
    setObert === 'repl' ? h('div', { class: 'set-obert' }, replicaCos()) : null,
    setCarta('act', t('set.act'), t('set.actWhy'), h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': S.pausa, 'data-a': 'pausa', 'aria-label': t(S.pausa ? 'resume' : 'pause') }, h('i'))),
    setObert === 'act' ? h('div', { class: 'set-obert' }, activitatCos()) : null,
    setCarta('orgs', t('set.orgs'), t('set.orgsWhy')),
    setObert === 'orgs' ? h('div', { class: 'set-obert' }, orgsCos()) : null,
    setCarta('apps', t('set.apps'), t('set.appsWhy')),
    setObert === 'apps' ? h('div', { class: 'set-obert' },
      p('petit suau', t('def.approvedX')),
      ((S.defensa && S.defensa.aprovades) || []).length
        ? (S.defensa.aprovades || []).map(a => h('div', { class: 'org-f' }, h('span', null, (a.nom || '') + ' · ' + (a.cami || '')), boto('txt', 'defrevoca', t('def.revoke'), a.cami)))
        : p('petit suau', t('def.noneApproved'))) : null,
    S.win && S.win.windows ? h('div', { class: 'set-carta s-win', id: 'win-windows' }, h('div', null, h('h2', null, t('win.sec')), p('petit suau', t(S.win.botiga ? 'win.storeX' : (S.win.installat ? 'win.secOn' : 'win.notInstalled')))), S.win.installat ? h('span', { class: 'estat-pill' }, h('i'), t('win.installed')) : null) : null,
    S.win && S.win.windows ? h('div', { class: 'set-obert s-win-open' },
      h('div', { class: 's-row' }, h('div', null, h('b', null, t('win.start')), p('petit suau', t('win.startSetX'))), h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': !!S.win.engegada, 'data-a': 'winsetstart', disabled: !S.win.installat }, h('i'))),
      h('div', { class: 's-row' }, h('div', null, h('b', null, t('desk.icon')), p('petit suau', t('desk.iconSetX'))), h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': !!S.win.icona_escriptori, 'aria-label': t('desk.icon'), 'data-a': 'winseticona', disabled: !S.win.installat }, h('i'))),
      h('div', { class: 's-row' }, h('div', null, h('b', null, t('win.taskbar')), p('petit suau', t('win.taskbarX')))),
      !S.win.installat ? h('div', { class: 's-row' }, h('div', null, h('b', null, t('win.installLater')), p('petit suau', t('win.notInstalled'))), boto('sec', 'wininst', t('win.install'))) : null,
      h('div', { class: 's-row' }, h('div', null, h('b', null, t('win.uninst')), p('petit suau', t(S.win.botiga ? 'win.storeUninstX' : 'win.uninstX'))))) : null,
    S.win && !S.win.windows && (S.win.plataforma === 'darwin' || S.win.plataforma === 'linux') ? h('div', { class: 'set-carta s-win', id: 'win-windows' }, h('div', null, h('h2', null, t(S.win.plataforma === 'darwin' ? 'desk.macSec' : 'desk.linuxSec')), p('petit suau', t('desk.secOn')))) : null,
    S.win && !S.win.windows && (S.win.plataforma === 'darwin' || S.win.plataforma === 'linux') ? h('div', { class: 's-win-open' },
      h('div', { class: 's-row' }, h('div', null, h('b', null, t('desk.icon')), p('petit suau', t('desk.iconSetX'))), h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': !!S.win.icona_escriptori, 'aria-label': t('desk.icon'), 'data-a': 'winseticona' }, h('i'))),
      S.win.consell_dock ? h('div', { class: 's-row' }, h('div', null, h('b', null, t('win.taskbar')), p('petit suau', t('desk.dock')))) : null,
      S.win.consell_menu ? h('div', { class: 's-row' }, h('div', null, p('petit suau', t('desk.linuxMenu')))) : null) : null,
    setCarta('app', t('set.app'), t('set.appWhy')),
    setObert === 'app' ? h('div', { class: 'set-obert' }, accions(boto('sec', 'repeteix', t('set.redo')), boto('txt', 'com', t('set.help')), boto('txt', 'surt', t('set.quit'))), p('petit suau', t('set.quitX'))) : null);
}

let creaTria = 'personal', creaNom = '';
const PLANTILLES_CREA = [
  ['multi-llm-context', 'ob.pickMulti', 'ob.pickMultiX'],
  ['integral-defense', 'ob.pickInt', 'ob.pickIntX'],
  ['digital-defense-explorer', 'ob.pickDef', 'ob.pickDefX'],
  ['google-ads-performance', 'ob.pickAds', 'ob.pickAdsX'],
  ['seo-technical-guardian', 'org.seo', 'org.seoX'],
  ['geo-entity-authority', 'org.geo', 'org.geoX'],
  ['personal', 'org.blank', 'org.blankX'],
];
function nouOrganisme() {
  const tria = (id, nom) => {
    const v = VISTA_ORG[id] || VISTA_ORG.personal;
    return h('button', { type: 'button', class: 'tria-o org-card ' + v.color + (creaTria === id ? ' on' : ''), 'data-a': 'creamarc', 'data-v': id, 'aria-pressed': creaTria === id },
      imgOrg(id),
      h('span', { class: 'org-card-boto' }, h('b', null, nom), h('span', { class: 'org-start' }, t(v.start))));
  };
  const campNom = h('div', { class: 'org-nom-camp' },
    h('label', { for: 'e-org-nom' }, t('org.nameLabel'),
      h('input', { id: 'e-org-nom', type: 'text', maxlength: 80, value: creaNom, placeholder: t('org.namePh'), autocomplete: 'off' })));
  const cap = h('div', null,
    S.primera ? tiraPassos() : tiraItems([{ nom: t('pas.orgTpl'), estat: 'ara' }, { nom: t('pas.orgMake'), estat: 'pendent' }], 'avis-passos', 'curt'),
    cartaGuia(S.primera ? t('pas.tplMarked') : t('pas.orgNone'), [], S.primera ? t('pas.tplNext') : t('pas.orgNext'),
      boto('pri', 'creara', t('org.create')), boto('txt', 'ves', t('org.cancel'), 'inici'), textTanca('pas.closeConfirm')));
  if (S.primera) {
    return h('div', null, capçalera(false), h('main', { class: 'onb onb-ample', id: 'cont' }, barraOff(), cap,
      h('section', { class: 'onb-carta onb-ample-c' },
        h1(t('org.pickTitle'), 'c-t'),
        p('suau', t('org.pickLead')),
        campNom,
        h('div', { class: 'graella-plantilles' }, PLANTILLES_CREA.map(([id, n]) => tria(id, t(n)))),
        avis('crea'))));
  }
  return pag('nou-organisme', cap,
    h1(t('org.pickTitle')),
    introPag(t('org.pickLead'), t('org.pickWhy'), t('org.newHint')),
    campNom,
    h('div', { class: 'graella-plantilles' }, PLANTILLES_CREA.map(([id, n]) => tria(id, t(n)))),
    avis('crea'));
}

let tt, desfe, ocupat = false;
function toast(x, undo) {
  clearTimeout(tt); desfe = undo; const e = $('#toast');
  e.replaceChildren(h('span', null, x), ...(undo ? [boto(null, 'desfes', t('undo'))] : [])); e.hidden = false;
  tt = setTimeout(() => { e.hidden = true; desfe = null; if (notaEsborrada) { notaEsborrada = ''; pinta(); } }, undo ? 6000 : 3000);
}
const calla = () => { clearTimeout(tt); $('#toast').hidden = true; desfe = null; };
async function fes(on, fn, desa) {
  if (ocupat) return false;
  ocupat = true; err = null; torn++;
  try { await fn(); } catch (e) {
    if (e instanceof Error) console.error(e);
    err = { on, x: t(e.codi === 'secret_detectat' ? 'e.secret' : desa ? 'e.save' : 'x.err'), e };
    const frag = e.codi === 'secret_detectat' ? fragmentSecret(e.client) : null;
    avisFrag = frag ? frag.text : '';
    avisSel = frag;
    ocupat = false; await refresca(false); pinta(); return false;
  }
  ocupat = false; avisFrag = ''; avisSel = null; await refresca(false); return true;
}
const canvia = async (on, fn, msg, undo) => { if (await fes(on, fn)) { if (msg) toast(msg, undo && (() => canvia(on, undo))); pinta(); } };
const comenca = regla => api('/api/organismes/comenca', { nom: t('tpln.multi-llm-context'), regla });
const assenta = async () => { if (S.primera) await comenca(); };
const mem = cos => api('/api/memoria', cos);
const rg = cos => api('/api/organismes/regles', { organisme: S.org, ...cos });
const explLlest = () => !!(S && S.expl && S.expl.llest);
const vist = () => { const brut = location.hash.slice(1); const v = brut === 'configuracio-windows' ? 'configuracio' : brut; if (activaId && (!v || v === 'inici')) return 'inici'; return V[v] ? v : pendentOnb() ? 'primera-vegada' : 'inici'; };
const ves = v => { if (vist() === v) pinta(); else location.hash = v; };
const nota = id => S.notes.find(n => n.id === id);
const ACCIO_ESTAT = new Set(['aprova', 'rebutja', 'esborra', 'descon1', 'orgdel1', 'wsdel1', 'wscrea', 'wsdesa', 'wsmoua', 'restaura', 'pausa', 'defaprova', 'tecnic', 'draftfora']);
function canviaEstat(el) {
  if (!el || el.matches('input, textarea, select, h1, h2')) return false;
  const a = el.dataset.a || '';
  if (a === 'dlgx' || a === 'draftqueda') return false;
  if (ACCIO_ESTAT.has(a) || el.classList.contains('perill')) return true;
  if (el.matches('button[type="submit"]')) return true;
  return el.classList.contains('pri');
}
function focusDialeg(d) {
  const marcat = d.querySelector('[data-focus]');
  if (marcat && !canviaEstat(marcat)) { marcat.focus(); return; }
  const tit = d.querySelector('#dlg-t') || d.querySelector('h2');
  const decideix = [...d.querySelectorAll('button, a')].some(el => {
    const a = el.dataset.a || '';
    return ['aprova', 'rebutja', 'descon1', 'orgdel1', 'wsdel1', 'pausa', 'defaprova', 'wsmoua', 'restaura', 'draftfora'].includes(a) || el.classList.contains('perill');
  });
  if (tit && decideix) { tit.setAttribute('tabindex', '-1'); tit.focus(); return; }
  const camp = d.querySelector('input:not([type="hidden"]):not([disabled]), textarea:not([disabled]), select:not([disabled])');
  if (camp) { camp.focus(); return; }
  if (tit) { tit.setAttribute('tabindex', '-1'); tit.focus(); return; }
  if (!d.hasAttribute('tabindex')) d.setAttribute('tabindex', '-1');
  d.focus();
}
const dlg = (...x) => { const d = $('#dlg'); d.replaceChildren(...x.flat()); if (!d.open) d.showModal(); focusDialeg(d); };
function valorCamp(id) { const e = document.getElementById(id); return e ? e.value : ''; }
function esborranyBrut() {
  if (regla) {
    const actual = valorCamp('e-r').trim();
    if (regla === NOVA) return !!actual;
    const r = (S.regles || []).find(x => x.id === regla);
    return !r || actual !== String(r.regla || '').trim();
  }
  if (edita === null) return false;
  const ti = valorCamp('e-ti').trim(), x = valorCamp('e-x').trim(), pr = valorCamp('e-pr').trim();
  if (edita === NOVA) return !!(ti || x || pr);
  const n = nota(edita);
  if (!n) return !!(ti || x || pr);
  return ti !== String(n.ti || '').trim() || x !== String(n.x || '').trim() || pr !== String(n.p || '').trim();
}
function ambEsborrany(fn) {
  if (!esborranyBrut()) return fn();
  if ($('#dlg') && $('#dlg').open && canviAjornat) return;
  canviAjornat = fn;
  dlg(h('h2', { id: 'dlg-t', tabindex: '-1' }, t('pas.draftAsk')), p('', t('pas.draftAskX')),
    accions(boto('pri', 'draftqueda', t('pas.draftKeep'), null, { 'data-focus': '1' }), boto('sec', 'draftfora', t('pas.draftDrop'))));
}
async function orgusaAra(v) {
  const o = (S.altres || []).find(x => x.id === v) || (S.tots || []).find(x => x.id === v);
  if (!o) return;
  if (await fes('orgs', async () => { await assenta(); await api('/api/organismes/actiu', { id: v }); if (o.estat !== 'actiu') await api('/api/organismes/estat', { id: v, estat: 'actiu' }); })) {
    edita = null; regla = ''; canviar = ''; resultatExec = null; desaCopiat(false); copiaFallida = ''; tascaCopiada = ''; avisAjorna = false; avisDesat = false; pinta(); toast(o.nom);
  }
}
const amunt = () => { pinta(); scrollTo(0, 0); $('#c-t')?.focus({ preventScroll: true }); };
async function porta(x) { try { await navigator.clipboard.writeText(x); return true; } catch (_) { return false; } }
function baixaFitxer(nom, text) {
  const u = URL.createObjectURL(new Blob([text], { type: 'application/json' })), a = h('a', { href: u, download: nom });
  document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(u), 10000); toast(t('saved.down'));
}
async function restaura(n, versio) {
  await api('/api/memoria/restaura', { clau: n.id, versio });
  const c = n.cru, cos = { accio: 'edita', clau: n.id };
  if (n.arx) cos.tier = 'archive';
  for (const k of ['valid_from', 'valid_until', 'superseded_by']) if (c[k]) cos[k] = c[k];
  if (Object.keys(cos).length > 2) await mem(cos);
}
const historial = async clau => (await api('/api/memoria/historial?clau=' + encodeURIComponent(clau))).historial;
const limits = m => api('/api/organismes/edita', { id: S.org, acces_assistents: m });
function canviaLimit(ia, fn) {
  const abans = structuredClone(S.lim), m = structuredClone(S.lim), l = structuredClone(politica(ia));
  fn(l); m[CLAU[ia]] = l;
  return canvia('ia-' + ia, () => limits(m), t('ai.changed', { ia: NOM[ia] }), () => limits(abans));
}
function clauNova(ti) {
  const mida = s => new TextEncoder().encode(s).length, talla = (s, n) => { while (mida(s) > n) s = [...s].slice(0, -1).join(''); return s.trim(); };
  const base = talla(ti.replace(/\s+/g, ' ').trim(), 128); let k = base;
  for (let i = 2; nota(k); i++) k = `${talla(base, 124)} ${i}`;
  return k;
}
function fragmentSecret(j) {
  if (!j || typeof j.fragment !== 'string' || !j.fragment) return null;
  if (typeof j.fragment_camp !== 'string' || !j.fragment_camp) return null;
  if (!Number.isInteger(j.fragment_inici) || !Number.isInteger(j.fragment_llargada)) return null;
  if (j.fragment_inici < 0 || j.fragment_llargada < 1) return null;
  return { text: j.fragment, camp: j.fragment_camp, inici: j.fragment_inici, llargada: j.fragment_llargada };
}
function campSecret(nom) {
  const camps = { valor: 'e-x', clau: 'e-ti', projecte: 'e-pr', regla: 'e-r', nom: 'e-org-nom' };
  const id = Object.hasOwn(camps, nom) ? camps[nom] : '';
  if (id) return document.getElementById(id);
  return document.getElementById('e-x') || document.getElementById('e-r') || document.getElementById('e-ti');
}
function mapaTrim(raw) {
  const s = String(raw || ''), lead = s.length - s.trimStart().length, fi = s.trimEnd().length;
  return { llarg: Math.max(0, fi - lead), a: i => lead + i, b: i => lead + i };
}
function mapaClau(raw) {
  const s = String(raw || ''), lead = s.length - s.trimStart().length, trimmed = s.trim();
  const orig = [], fins = [];
  let i = 0, collapsed = '';
  while (i < trimmed.length) {
    if (/\s/.test(trimmed.charAt(i))) {
      const start = i;
      while (i < trimmed.length && /\s/.test(trimmed.charAt(i))) i++;
      orig.push(lead + start); fins.push(lead + i); collapsed += ' ';
    } else {
      orig.push(lead + i); fins.push(lead + i + 1); collapsed += trimmed.charAt(i); i++;
    }
  }
  const mida = x => new TextEncoder().encode(x).length;
  let tall = collapsed;
  while (mida(tall) > 128) tall = [...tall].slice(0, -1).join('');
  const net = tall.trim();
  const drop = tall.length - tall.trimStart().length;
  const keep = net.length;
  const a = idx => idx <= 0 ? (orig[drop] ?? lead) : idx >= keep ? (fins[drop + keep - 1] ?? s.length) : orig[drop + idx];
  const b = idx => idx <= 0 ? (orig[drop] ?? lead) : fins[Math.min(drop + idx, orig.length) - 1] ?? s.length;
  return { llarg: keep, a, b, enviat: net };
}
function rangSecret(camp, sel) {
  if (!camp || !sel) return null;
  let mapa = sel.camp === 'clau' ? mapaClau(camp.value) : mapaTrim(camp.value);
  if (sel.camp === 'clau' && sel.inici + sel.llargada > mapa.llarg) {
    const trim = mapaTrim(camp.value);
    if (sel.inici + sel.llargada <= trim.llarg) mapa = trim;
  }
  if (sel.inici + sel.llargada > mapa.llarg) return null;
  const a = mapa.a(sel.inici), fi = sel.inici + sel.llargada;
  const b = mapa.b(fi);
  if (!(a >= 0 && b >= a && b <= camp.value.length)) return null;
  return [a, b];
}
async function desaNota(id, ti, x, pr) {
  if (id === NOVA) { await assenta(); return mem({ accio: 'crea', clau: clauNova(ti), valor: x, ...(pr ? { projecte: pr } : {}) }); }
  const n = nota(id), c = n.cru;
  if (ti === n.ti) return mem({ accio: 'edita', clau: id, nomes_lectura: true, ...(x === n.x ? {} : { valor: x }), ...(pr === n.p ? {} : { projecte: pr }) });
  const clau = clauNova(ti), cos = { accio: 'crea', clau, valor: x, nomes_lectura: true };
  for (const [k, v] of Object.entries({ projecte: pr, tier: c.tier, valid_from: c.valid_from, valid_until: c.valid_until, superseded_by: c.superseded_by })) if (v) cos[k] = v;
  await mem(cos);
  try { await mem({ accio: 'esborra', clau: id }); } catch (e) { await mem({ accio: 'esborra', clau }).catch(() => {}); throw e; }
}

const A = {
  mostra: v => { ob = ob === v ? '' : v; menu = ''; err = null; pinta(); }, menu: v => { menu = menu === v ? '' : v; pinta(); }, tanca: () => { menu = ''; pinta(); },
  ves: v => { menu = ''; menuMob = false; ves(v); }, vesrepl: () => { menu = ''; setObert = 'repl'; ves('configuracio'); },
  viaamaga: () => { desaViaAmagat(true); viaObert = false; pinta(); }, viamostra: () => { desaViaAmagat(false); ves('inici'); },
  viaobre: () => { viaObert = true; pinta(); },
  menumob: () => { menuMob = !menuMob; pinta(); },
  vesmem: v => { ves('memoria'); setTimeout(() => document.getElementById(v)?.scrollIntoView({ block: 'start' }), 0); },
  tecnic: () => { location.href = '/tecnic'; }, dlgx: () => { canviAjornat = null; $('#dlg').close(); },
  com: () => dlg(h('p', { class: 'petit' }, t('pas.nothingWin')), h('h2', { id: 'dlg-t' }, t('how')), h('ol', { class: 'ajuda-passos' }, [1, 2, 3].map(i => h('li', null, t('how.' + i)))), accions(boto('sec', 'dlgx', t('close')))),
  llengua: v => { if (!langOk(v)) return; L = v; try { localStorage.setItem(CLAU_LANG, v); } catch (_) { /* sense localStorage */ } if (edita === null && !regla) { err = null; avisFrag = ''; avisSel = null; } api('/api/idioma', { lang: L }).catch(() => {}); pinta(); },
  wsusa: v => { menu = ''; if (!v || v === S.wsId) { pinta(); return; } return ambEsborrany(() => canvia('barra', () => api('/api/workspaces/' + encodeURIComponent(v), { actiu: true }, false, 'PATCH'))); },
  wsnou: () => ambEsborrany(() => dlg(tiraItems([{ nom: t('pas.wsName'), estat: 'ara' }, { nom: t('pas.wsFirst'), estat: 'pendent' }], null, 'curt'), h('h2', { id: 'dlg-t' }, t('ws.new')), h('label', null, t('ws.name'), h('input', { id: 'e-ws', maxlength: 80, autocomplete: 'off' })), accions(boto('pri', 'wscrea', t('mem.save')), boto('txt', 'dlgx', t('mem.cancel'))), p('petit suau', t('pas.wsCancel')))),
  wscrea: async () => { const nom = ($('#e-ws') && $('#e-ws').value.trim()) || ''; if (!nom) return $('#e-ws') && $('#e-ws').focus(); if (esborranyBrut()) { $('#dlg').close(); return ambEsborrany(() => canvia('barra', () => api('/api/workspaces', { nom }))); } $('#dlg').close(); menu = ''; await canvia('barra', () => api('/api/workspaces', { nom })); },
  wsren: () => dlg(h('h2', { id: 'dlg-t' }, t('ws.rename')), p('', t('pas.renNext')), h('label', null, t('ws.name'), h('input', { id: 'e-ws', maxlength: 80, value: wsNom().nom, autocomplete: 'off' })), accions(boto('pri', 'wsdesa', t('mem.save')), boto('txt', 'dlgx', t('mem.cancel'))), p('petit suau', t('pas.renCancel'))),
  wsdesa: async () => { const nom = ($('#e-ws') && $('#e-ws').value.trim()) || ''; if (!nom) return; $('#dlg').close(); await canvia('barra', () => api('/api/workspaces/' + encodeURIComponent(S.wsId), { nom }, false, 'PATCH')); },
  wsdel: () => ambEsborrany(() => {
    const n = nOrgWs();
    if (!n) return canvia('barra', () => api('/api/workspaces/' + encodeURIComponent(S.wsId), undefined, false, 'DELETE'));
    dlg(h('h2', { id: 'dlg-t' }, t('pas.delWs', { n: wsNom().nom })), p('', t('ws.deleteAsk', { n: wsNom().nom })), accions(boto('pri', 'dlgx', t('mem.cancel'), null, { 'data-focus': '1' }), boto('perill', 'wsdel1', t('pas.delWsBtn'))), p('petit suau', t('pas.cancelDel')));
  }),
  wsdel1: async () => { $('#dlg').close(); await canvia('barra', () => api('/api/workspaces/' + encodeURIComponent(S.wsId) + '?confirma=1', undefined, false, 'DELETE')); },
  wsmou: () => ambEsborrany(() => dlg(h('h2', { id: 'dlg-t' }, t('ws.move')), p('', t('pas.moveAsk', { n: S.nom })), h('div', { class: 'menu' }, ((S.ws && S.ws.workspaces) || []).filter(w => w.id !== S.wsId).map(w => boto('sec', 'wsmoua', w.nom, w.id))), accions(boto('sec', 'dlgx', t('mem.cancel'), null, { 'data-focus': '1' })), p('petit suau', t('pas.moveCancel')))),
  wsmoua: async v => { $('#dlg').close(); await canvia('barra', () => api('/api/organismes/' + encodeURIComponent(S.org) + '/workspace', { workspace_id: v })); },
  met: () => canvia('app', () => api('/api/telemetria', { activa: !S.met.activa })),
  winstart: () => { winEngegada = !winEngegada; pinta(); },
  winicona: () => { winIcona = !winIcona; pinta(); },
  macmoure: () => { macMoure = !macMoure; pinta(); },
  wininst: async () => { try { await api('/api/windows/install', { engegada: winEngegada, icona_escriptori: winIcona }); winError = false; await refresca(); } catch (_) { winError = true; pinta(); } },
  winretry: async () => { try { await api('/api/windows/install', { engegada: winEngegada, icona_escriptori: winIcona }); winError = false; await refresca(); } catch (_) { winError = true; pinta(); } },
  winskip: async () => { await api('/api/windows/sense-installar', {}); winError = false; await refresca(); },
  locinst: async () => { try { await api('/api/installacio', { icona_escriptori: winIcona, moure_app: macMoure }); winError = false; await refresca(); } catch (_) { winError = true; pinta(); } },
  locretry: async () => { try { await api('/api/installacio', { icona_escriptori: winIcona, moure_app: macMoure }); winError = false; await refresca(); } catch (_) { winError = true; pinta(); } },
  locskip: async () => { await api('/api/installacio/sense', {}); winError = false; await refresca(); },
  winsetstart: () => canvia('app', () => api('/api/windows/engegada', { activa: !S.win.engegada })),
  winseticona: () => canvia('app', () => api('/api/installacio/icona', { activa: !S.win.icona_escriptori }), t(S.win.icona_escriptori ? 'desk.iconOff' : 'desk.iconOn')),
  setob: v => { setObert = setObert === v ? '' : v; pinta(); },
  pausa: v => {
    menu = ''; const repren = S.pausa;
    if (!repren && v !== 'si' && S.pendents.length) { pinta(); return dlg(h('h2', { id: 'dlg-t' }, t('x.pq')), p('', t('pas.pauseX')), accions(boto('pri', 'dlgx', t('mem.cancel'), null, { 'data-focus': '1' }), boto('perill', 'pausa', t('pas.pauseAll'), 'si')), p('petit suau', t('pas.cancelPause'))); }
    if ($('#dlg').open) $('#dlg').close();
    return canvia('barra', async () => {
      if (!repren) return api('/api/atura-tot', {});
      if (S.aturat) await api('/api/repren', {});
      if (S.estat !== 'actiu') await api('/api/organismes/estat', { id: S.org, estat: 'actiu' });
    });
  },
  obmarca: v => { obTria = v; pinta(); },
  obcontinua: async () => {
    const tria = obTria || S.org || 'multi-llm-context';
    const existent = !S.primera && (S.tots || []).find(o => o.id === tria);
    if (existent) {
      if (!await fes('c1', async () => { if (existent.id !== S.org) await api('/api/organismes/actiu', { id: existent.id });       const pl = ['multi-llm-context', 'digital-defense-explorer', 'integral-defense', 'google-ads-performance', 'seo-technical-guardian', 'geo-entity-authority', 'personal'].includes(existent.plantilla_origen) ? existent.plantilla_origen : ''; await api('/api/onboarding', { accio: 'pas', pas: 'prova_ia', idioma: L, organisme: existent.id, ...(pl ? { plantilla: pl } : {}) }); })) return;
    } else {
      const plantilla = ['multi-llm-context', 'digital-defense-explorer', 'integral-defense', 'google-ads-performance'].includes(tria) ? tria : 'multi-llm-context';
      if (!await fes('c1', () => api('/api/onboarding', { accio: 'crea', plantilla, idioma: L, sense_web: true }))) return;
      await api('/api/onboarding', { accio: 'pas', pas: 'prova_ia', plantilla, idioma: L });
    }
    obPas = 'prova_ia'; amunt();
  },
  obpas3: async () => { await api('/api/onboarding', { accio: 'pas', pas: 'explora', idioma: L }); obPas = 'explora'; amunt(); },
  obwifi: async () => {
    if (!await fes('expl', async () => { await api('/api/explora/prepara', { organisme: S.org }); await api('/api/explora', { organisme: S.org }); })) { pinta(); return; }
    await refresca(false);
    if (S.evid && S.evid[0]) obWifi = FORMAT.parseNota(S.evid[0].cru || S.evid[0]);
    pinta();
  },
  obcon: async v => {
    if (v === 'claude') await api('/api/onboarding', { accio: 'claude' }).catch(() => {});
    if (!await fes('c2', () => api('/api/mcp/connecta', { client: v }))) return;
    await api('/api/onboarding', { accio: 'pas', pas: 'prova_ia', ia: v });
    obPas = 'prova_ia'; amunt();
  },
  obcopia: async () => { if (await porta(promptProva())) { obCopiat = true; toast(t('copied')); pinta(); } else if ($('#c-q')) getSelection().selectAllChildren($('#c-q')); },
  obsalta: async () => { await api('/api/onboarding', { accio: 'salta' }); desaOnbFet(); obPas = ''; location.hash = 'inici'; await refresca(false); ves('inici'); },
  obfi: async () => { await api('/api/onboarding', { accio: 'completa' }); desaOnbFet(); obPas = ''; await refresca(false); ves('inici'); },
  reconn: v => canvia('camp', () => api('/api/mcp/connecta', { client: v })),
  repeteix: async () => { esborraOnbFet(); await api('/api/onboarding', { accio: 'repeteix' }); obPas = 'organisme'; obTria = S.org || 'multi-llm-context'; obCopiat = false; obWifi = null; await refresca(false); ves('primera-vegada'); },
  aprova: async v => {
    const m = S.pendents.find(x => x.id === v).mcp, n = notaDe(m), ex = m.execucio;
    let res;
    if (!await fes('camp', async () => { res = await api('/api/aprova', { solicitud: v, decisio: 'aprova' }); })) return;
    if (ex) {
      const vista = (res && res.execucio) || {};
      resultatExec = { estat: vista.estat, error: vista.error, tipus: vista.tipus || ex.tipus, clau: vista.clau || (ex.diff && ex.diff.clau) || '', fitxer: vista.fitxer || (vista.resultat && vista.resultat.fitxer) || '', fitxer_complet: vista.fitxer_complet || '' };
      canviar = '';
    } else if (n && n.ll) canviar = n.id; else toast(t('act.approved', { ia: nomIA(m.agent) }));
    if ($('#dlg').open) $('#dlg').close();
    pinta();
  },
  rebutja: async v => {
    const m = S.pendents.find(x => x.id === v).mcp, cond = ($('#q-re') && $('#q-re').value.trim()) || '';
    const cos = { solicitud: v, decisio: 'denega' }; if (cond) cos.reconsiderar_si = cond;
    await canvia('camp', () => api('/api/aprova', cos), t('act.rejected', { ia: nomIA(m.agent) }));
    if ($('#dlg').open) $('#dlg').close();
  },
  segueix: () => { resultatExec = null; pinta(); },
  execact: () => canvia('exec', () => api('/api/organismes/execucio', { id: S.org, actives: true }), t('set.execOn')),
  execlater: () => { try { sessionStorage.setItem('9xadn_exec_later', S.org); } catch (_) { /* sense sessionStorage */ } api('/api/onboarding', { accio: 'amaga_exec' }).catch(() => {}); pinta(); },
  execsw: () => canvia('orgs', () => api('/api/organismes/execucio', { id: S.org, actives: !S.execActives })),
  copiacami: async v => { if (await porta(v)) toast(t('copied')); },
  explsw: () => S.wsBuit || !S.org ? null : canvia('expl', () => api('/api/explora/config', { organisme: S.org, activa: !(S.expl && S.expl.activa) })),
  explara: async () => {
    if (S.wsBuit || !S.org) return;
    if (!explLlest()) { ves('explora'); setTimeout(() => $('#expl-prep .pri, #e-web')?.focus(), 0); return; }
    if (!await fes('expl', () => api('/api/explora', { organisme: S.org }))) { pinta(); return; }
    toast(t('expl.done')); pinta();
  },
  explwifi: async () => {
    if (S.wsBuit || !S.org) return;
    if (!await fes('expl', async () => { await api('/api/explora/prepara', { organisme: S.org }); await api('/api/explora', { organisme: S.org }); })) { pinta(); return; }
    toast(t('expl.done')); pinta();
  },
  detallp: v => { const pet = S.pendents.find(x => x.id === v); if (!pet) return; dlg(tiraItems([{ nom: t('pas.lookReq'), estat: 'fet' }, { nom: t('pas.decide'), estat: 'ara' }], null, 'curt'), campDecideixPendent(), p('petit suau', t('pas.exitDecide')), accions(boto('sec', 'dlgx', t('close')))); },
  explvist: () => canvia('expl', () => api('/api/explora/vist', { organisme: S.org })),
  defiltre: v => { defFiltre = v; pinta(); },
  defports: async () => {
    defFiltre = 'ports';
    if (!(S.defensa && S.defensa.ports)) {
      if (!await fes('expl', async () => { await api('/api/explora/prepara', { organisme: S.org }); await api('/api/explora', { organisme: S.org }); })) { pinta(); return; }
    }
    pinta();
    setTimeout(() => $('#expl-pas1')?.scrollIntoView({ block: 'start' }), 0);
  },
  defara: async () => {
    if (S.wsBuit || !S.org) return;
    if (!await fes('expl', async () => { await api('/api/explora/prepara', { organisme: S.org }); await api('/api/explora', { organisme: S.org }); })) { pinta(); return; }
    pinta(); toast(t('expl.done'));
  },
  defaprova: async v => {
    const [cami, nom, servei] = String(v || '').split('\t');
    await canvia('expl', () => api('/api/defensa/aprova', { cami, nom, serveis: servei ? [servei] : [] }), t('def.authorized'), () => api('/api/defensa/revoca', { cami }));
  },
  defrevoca: v => canvia('expl', () => api('/api/defensa/revoca', { cami: v })),
  replara: () => canvia('repl', () => api('/api/replica/sync', {})),
  replrev: v => canvia('repl', () => api('/api/replica/dispositiu', { device_id: v, autoritza: false })),
  replloc: v => canvia('repl', () => api('/api/replica/conflicte', { id: v, decisio: 'local' })),
  replacc: v => canvia('repl', () => api('/api/replica/conflicte', { id: v, decisio: 'replica' })),
  obrenota: v => { canviar = ''; ves('memoria'); setTimeout(() => A.edita(v)); },
  novaregla: () => { if (S.wsBuit || !S.org) return; edita = null; regla = NOVA; err = null; pinta(); $('#e-r')?.focus(); },
  regla: v => { edita = null; regla = v; err = null; pinta(); $('#e-r')?.focus(); },
  treuregla: v => { const r = S.regles.find(x => x.id === v); regla = ''; return canvia('regla', () => rg({ accio: 'esborra', id: v }), t('mem.delete'), () => rg({ accio: 'crea', titol: r.titol || '', regla: r.regla, excepcio: r.excepcio || '' })); },
  nova: () => { if (S.wsBuit || !S.org) return; ves('memoria'); setTimeout(() => { regla = ''; edita = NOVA; err = null; pinta(); $('#e-ti')?.focus(); }); },
  cancel: () => { edita = null; regla = ''; err = null; avisFrag = ''; avisSel = null; pinta(); },
  edita: v => { if (!nota(v)) return; edita = v; regla = ''; err = null; pinta(); $('#e-x')?.focus(); },
  versions: async v => {
    const n = nota(v); let hi; if (!await fes('n:' + v, async () => { hi = await historial(v); })) return; pinta();
    dlg(h('p', { class: 'petit' }, t('pas.nothingWin')), h('h2', { id: 'dlg-t' }, t('mem.history')), h('div', null, h('b', null, t('mem.histNow')), p('', n.x)),
      hi.length ? hi.map(x => h('div', null, h('b', null, `${nomDia(dia(x.modificat || x.quan))}, ${hora(x.modificat || x.quan)}`), p('', x.valor), boto('txt', 'restaura', t('x.restore'), v, { 'data-i': x.versio }))) : p('suau', t('mem.histNone')), accions(boto('sec', 'dlgx', t('close'))));
  },
  restaura: (v, i) => { const n = nota(v); $('#dlg').close(); return canvia('n:' + v, () => restaura(n, +i), t('mem.saved')); },
  protegeix: v => canvia('n:' + v, () => mem({ accio: 'edita', clau: v, nomes_lectura: true }), t('mem.locked'), () => mem({ accio: 'edita', clau: v, nomes_lectura: false })),
  esborra: v => { const n = nota(v); notaEsborrada = n.ti; return canvia('n:' + v, () => mem({ accio: 'esborra', clau: v }), t('pas.deleted', { n: n.ti }), async () => { notaEsborrada = ''; return restaura(n, (await historial(v))[0].versio); }); },
  hintdemo: () => { try { localStorage.setItem(CLAU_HINT_DEMO, '1'); } catch (_) { /* sense localStorage */ } pinta(); },
  aviscopy: async () => {
    if (await porta(promptProva())) { desaCopiat(true); copiaFallida = ''; toast(t('copied')); pinta(); return; }
    // La còpia ha fallat: es diu, i el text queda visible per seleccionar-lo i copiar-lo.
    copiaFallida = 'pregunta'; pinta();
    const e = $('#pas5-text'); if (e) getSelection().selectAllChildren(e);
  },
  aviscopiatasca: async () => {
    tascaText = t('avis.promptTask');
    if (await porta(tascaText)) { tascaCopiada = 'ok'; toast(t('copied')); pinta(); return; }
    tascaCopiada = 'error'; pinta();
    const e = $('#pas5-text'); if (e) getSelection().selectAllChildren(e);
  },
  avislater: () => { avisAjorna = true; pinta(); },
  avisajuda: () => dlg(h('h2', { id: 'dlg-t' }, t('avis.helpT')), p('', t('avis.help1')), p('', t('avis.help2')), accions(boto('pri', 'dlgx', t('close'))), p('petit suau', t('pas.helpClose'))),
  avisretry: () => { off = false; refresca(); },
  avisedita: () => {
    const camp = campSecret(avisSel && avisSel.camp);
    if (!camp) { if (edita === null && !regla) A.nova(); return; }
    camp.focus();
    if (!avisSel) return;
    const rang = rangSecret(camp, avisSel);
    if (!rang) return;
    try { camp.setSelectionRange(rang[0], rang[1]); } catch (_) { /* el camp no admet selecció */ }
  },
  avisrevisa: v => ambEsborrany(() => { ves('inici'); setTimeout(() => { if (vist() !== 'inici') return; const el = document.getElementById('aprov'); if (el) el.scrollIntoView({ block: 'start' }); A.detallp(v); }, 0); }),
  avistanca: async () => {
    if (!potTancarFinestra()) return;
    try { await api('/api/finestra/amaga', {}); } catch (_) { /* la finestra pot no existir en aquest sistema */ }
  },
  filtreNotes: v => { filtreNotes = v; pinta(); }, filtre: v => { filtre = v; pinta(); },
  lim: (v, i) => canviaLimit(i, l => { if (v === 'nivell_maxim') l.nivell_maxim = l.nivell_maxim === 'core' ? '' : 'core'; else l[v] = !l[v]; }),
  desconnecta: v => dlg(h('h2', { id: 'dlg-t' }, t('pas.offAsk', { ia: NOM[v] })), p('', t('pas.offX', { ia: NOM[v] })), accions(boto('pri', 'dlgx', t('mem.cancel'), null, { 'data-focus': '1' }), boto('perill', 'descon1', t('ai.off'), v)), p('petit suau', t('pas.cancelSafe'))),
  descon1: v => { $('#dlg').close(); return canvia('ia-' + v, () => api('/api/mcp/desconnecta', { client: v }), t('ai.offDone', { ia: NOM[v] }), () => api('/api/mcp/connecta', { client: v })); },
  orgnou: () => ambEsborrany(() => { menu = ''; creaTria = 'personal'; creaNom = ''; ves('nou-organisme'); }),
  creamarc: v => { creaNom = valorCamp('e-org-nom'); creaTria = v; pinta(); },
  creara1: async v => { creaTria = IDS_ACTIVA.includes(v) ? v : creaTria; await A.creara(); },
  activacancel: () => { activaId = ''; history.replaceState(null, '', location.pathname + location.hash); pinta(); },
  creara: async () => {
    if (esborranyBrut()) return ambEsborrany(() => A.creara());
    const plantilla = PLANTILLES_CREA.some(x => x[0] === creaTria) ? creaTria : 'multi-llm-context';
    const nomInput = valorCamp('e-org-nom').trim();
    creaNom = nomInput;
    let nom = '';
    const cos = { plantilla_id: plantilla, idioma: L, ...(nomInput ? { nom: nomInput } : {}) };
    if (!await fes('crea', async () => { const r = await api('/api/organismes', cos); nom = ((r.organismes || []).find(o => o.id === r.id) || {}).nom || r.id || ''; })) { pinta(); return; }
    creaNom = '';
    activaId = '';
    const q = new URLSearchParams(location.search); q.delete('activa');
    const qs = q.toString();
    history.replaceState(null, '', location.pathname + (qs ? '?' + qs : '') + '#inici');
    hashMem = '#inici';
    desaOnbFet();
    toast(t('org.created', { n: nom }));
    ves('inici');
  },
  orgusa: async v => { menu = ''; if (!v || v === S.org) { pinta(); return; } return ambEsborrany(() => orgusaAra(v)); },
  draftqueda: () => { canviAjornat = null; $('#dlg').close(); ($('#e-x') || $('#e-r') || $('#e-ti'))?.focus(); },
  draftfora: () => { const fn = canviAjornat; canviAjornat = null; $('#dlg').close(); edita = null; regla = ''; err = null; avisFrag = ''; avisSel = null; return fn && fn(); },
  orgdel: v => { const o = S.altres.find(x => x.id === v); dlg(h('h2', { id: 'dlg-t' }, t('set.del', { n: o.nom })), p('', t('set.delX')), accions(boto('pri', 'dlgx', t('mem.cancel'), null, { 'data-focus': '1' }), boto('perill', 'orgdel1', t('pas.delOrg'), v)), p('petit suau', t('pas.cancelDel'))); },
  replfocus: () => { const e = $('#e-rpl'); if (!e) return; if (!e.value.trim()) { err = { on: 'repl', x: t('set.replicaEmpty') }; pinta(); $('#e-rpl')?.focus(); return; } e.focus(); e.form && e.form.requestSubmit(); },
  orgdel1: v => { $('#dlg').close(); return canvia('orgs', () => api('/api/organismes/elimina', { id: v })); },
  importa: () => ambEsborrany(() => {
    const f = h('input', { type: 'file', accept: '.9x,.json,application/json' });
    f.addEventListener('change', async () => {
      const x = f.files[0]; if (!x) return; const abans = S.org; let id;
      await canvia(pendentOnb() ? 'c1' : 'orgs', async () => { const text = await x.text(); if (!pendentOnb()) await assenta(); id = (await api('/api/organismes/importa', text, true)).id; if (!pendentOnb()) await api('/api/organismes/actiu', { id: abans }); }, t('set.imported', { n: x.name }), () => api('/api/organismes/elimina', { id }));
    });
    f.click();
  }),
  baixa: async v => { let j; if (!await fes('orgs', async () => { await assenta(); j = await api('/api/organismes/exporta-complet?id=' + encodeURIComponent(v)); })) return; pinta(); baixaFitxer(v + '.9x.json', JSON.stringify(j, null, 2) + '\n'); },
  copia: async v => { const x = v === 'casa' ? S.casa : v === 'parell' ? (S.repl && S.repl.parell) : S.copia[v.slice(4)]; if (await porta(x)) toast(t('copied')); },
  surt: async () => { if (await fes('app', async () => { await api('/api/tanca', {}); tancat = true; })) pinta(); },
  desfes: () => { const f = desfe; calla(); f?.(); },
};

document.addEventListener('click', e => {
  const sw = e.target.closest('.set-carta .int, .set-carta [data-a="pausa"], .set-carta [data-a="met"]');
  if (sw) { e.stopPropagation(); }
  const b = e.target.closest('[data-a]');
  if (b) A[b.dataset.a](b.dataset.v, b.dataset.i);
  else if (menu && !e.target.closest('.menu')) A.tanca();
  else if (e.target.id === 'dlg') $('#dlg').close();
});
document.addEventListener('keydown', e => { if (e.key === 'Escape' && !$('#dlg').open) { if (menu) A.tanca(); else if (edita !== null || regla) A.cancel(); } });
$('#dlg').addEventListener('close', () => { canviAjornat = null; });
document.addEventListener('submit', async e => {
  e.preventDefault(); const f = e.target.dataset;
  if (f.r) {
    const x = $('#e-r').value.trim(), r = S.regles.find(y => y.id === f.r); if (!x) return;
    if (await fes('regla', () => r ? rg({ accio: 'edita', id: r.id, titol: r.titol || '', regla: x, excepcio: r.excepcio || '' }) : S.primera ? comenca(x) : rg({ accio: 'crea', regla: x }), true)) { regla = ''; avisDesat = true; desaCopiat(false); avisAjorna = false; pinta(); toast(t('mem.ruleSaved')); }
  } else if (f.web) {
    const d = apexDom($('#e-web') && $('#e-web').value);
    if (!d) { err = { on: 'expl', x: t('ob.domBad') }; pinta(); return; }
    if (!await fes('expl', async () => { await api('/api/explora/prepara', { organisme: S.org, domini: d }); await api('/api/explora', { organisme: S.org }); })) { pinta(); return; }
    await refresca(false);
    if (enOnboarding() && S.evid && S.evid[0]) obWifi = FORMAT.parseNota(S.evid[0].cru || S.evid[0]);
    toast(t('expl.done')); pinta();
  } else if (f.rpl) {
    const carpeta = ($('#e-rpl') && $('#e-rpl').value.trim()) || '';
    if (!carpeta) { err = { on: 'repl', x: t('set.replicaEmpty') }; pinta(); $('#e-rpl')?.focus(); return; }
    if (await fes('repl', () => api('/api/replica', { carpeta }))) { err = null; pinta(); }
  } else if (f.pair) {
    if (await fes('repl', () => api('/api/replica/dispositiu', { parell: $('#e-pair').value.trim(), autoritza: true }))) pinta();
  } else if (f.f) {
    const ti = $('#e-ti').value.trim(), x = $('#e-x').value.trim(); if (!ti || !x) return;
    if (await fes('nota', () => desaNota(f.f, ti, x, $('#e-pr') ? $('#e-pr').value.trim() : (nota(f.f) && nota(f.f).p) || ''), true)) { edita = null; avisDesat = true; desaCopiat(false); avisAjorna = false; pinta(); toast(t('mem.saved')); }
  }
});

const V = { 'primera-vegada': onboarding, inici, memoria, explora, assistents, configuracio, replica: configuracio, activitat: configuracio, 'nou-organisme': nouOrganisme };
let ultima = '';
function clauFocus(f) {
  if (!f || !f.closest('#arrel')) return '';
  if (f.id) return '#' + CSS.escape(f.id);
  return f.dataset.a ? `[data-a="${f.dataset.a}"]` + ['v', 'i'].map(k => f.dataset[k] === undefined ? '' : `[data-${k}="${CSS.escape(f.dataset[k])}"]`).join('') : '';
}
function titolPestanya() {
  if (tancat || !S) return '9xADN';
  if (activaId) return '9xADN · ' + t('act.title');
  if (S && S.primera) return '9xADN · ' + t('home.pickTitle');
  if (pendentOnb() || vist() === 'primera-vegada') return '9xADN · ' + t('ob.firstSteps');
  const mapa = { inici: 'nav.home', memoria: 'nav.memory', explora: 'nav.explore', assistents: 'nav.ai', configuracio: 'nav.settings', replica: 'nav.settings', activitat: 'nav.settings', 'nou-organisme': 'org.pickTitle' };
  return '9xADN · ' + t(mapa[vist()] || 'nav.home');
}
function pinta() {
  const arrel = $('#arrel');
  document.documentElement.lang = L;
  document.title = titolPestanya();
  if (tancat) { arrel.replaceChildren(h('main', { class: 'onb' }, h1(t('set.bye')), p('suau', t('set.byeX')))); document.title = '9xADN'; return; }
  if (!S) { arrel.replaceChildren(h('main', { class: 'onb' }, barraOff(), avis('tot'))); return; }
  const v = vist(), nova = v !== ultima, primerCop = !ultima;
  if (nova) { edita = null; regla = ''; menu = ''; err = null; avisFrag = ''; avisSel = null; }
  const clau = clauFocus(document.activeElement), escrits = nova ? [] : [...arrel.querySelectorAll('input[id], textarea[id]')].map(e => [e.id, e.dataset.per, e.value, e.selectionStart, e.selectionEnd]), oberts = [...arrel.querySelectorAll('details[open]')].map(e => e.id);
  arrel.replaceChildren(V[v]());
  for (const [id, per, valor, a, b] of escrits) { const e = document.getElementById(id); if (e && (!per || e.dataset.per === per)) { e.value = valor; try { e.setSelectionRange(a, b); } catch (_) { /* no text */ } } }
  for (const id of oberts) { const e = document.getElementById(id); if (e) e.open = true; }
  if (nova) { scrollTo(0, 0); if (!primerCop) arrel.querySelector('h1')?.focus({ preventScroll: true }); }
  else if (clau) arrel.querySelector(clau)?.focus({ preventScroll: true });
  if (location.hash.slice(1) === 'configuracio-windows') document.getElementById('win-windows')?.scrollIntoView({ block: 'center' });
  marcaCampSecret();
  if (nova && v === 'nou-organisme') $('#fx-nom')?.focus({ preventScroll: true });
  if (nova && v === 'plantilla-confirma') $('#fx-tpl-nom')?.focus({ preventScroll: true });
  ultima = v;
}
function marcaCampSecret() {
  if (!avisSel) return;
  const camp = campSecret(avisSel.camp);
  if (!camp) return;
  camp.classList.add('malament');
  const rang = rangSecret(camp, avisSel);
  if (!rang) return;
  const lab = camp.closest('label');
  if (!lab) return;
  lab.classList.add('camp-marca');
  const vista = h('div', { class: 'camp-vista', 'aria-hidden': 'true' }, camp.value.slice(0, rang[0]), h('mark', { class: 'frag2' }, camp.value.slice(rang[0], rang[1])), camp.value.slice(rang[1]));
  lab.append(vista);
}
let hashMem = location.hash || '', restaurantHash = false;
addEventListener('hashchange', () => {
  if (!S || restaurantHash) return;
  const nou = location.hash || '';
  if (esborranyBrut() && nou !== hashMem) {
    restaurantHash = true;
    history.replaceState(null, '', location.pathname + location.search + hashMem);
    restaurantHash = false;
    if ($('#dlg') && $('#dlg').open) return;
    ambEsborrany(() => { hashMem = nou; if ((location.hash || '') !== nou) location.hash = nou ? nou.slice(1) : ''; else pinta(); });
    return;
  }
  hashMem = nou;
  pinta();
});

let rel;
async function vigila() {
  clearTimeout(rel);
  if (tancat) return;
  if (!ocupat && document.visibilityState === 'visible') await refresca();
  const esperaAvis = S && (vist() === 'inici' || vist() === 'memoria') && ['A', 'B'].includes((avisEstat() || {}).id);
  rel = setTimeout(vigila, (pendentOnb() && obPas === 'prova_ia') || esperaAvis ? 2000 : 5000);
}
document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'visible') vigila(); });
vigila();

// ---- fluxos: crear organisme, plantilles, graella ----
// Fluxos aprovats: crear un organisme, galeria de plantilles i graella d'Organismes.
// Cap organisme es crea sense una confirmació explícita.

const FX = {
  det: null, detLang: '', detErr: false,
  tria: 'personal', nom: '',
  tpl: 'integral-defense', tplNom: '', incloses: null,
  creat: null, filtre: 'tots', nouId: '', menuOrg: '',
  imp: null, torna: 'organismes', editantRegla: '', reglaText: '',
};
const FX_ORDRE = ['integral-defense', 'multi-llm-context', 'seo-technical-guardian', 'geo-entity-authority', 'google-ads-performance', 'digital-defense-explorer', 'personal'];
const FX_DESTACADES = ['personal', 'multi-llm-context', 'integral-defense', 'seo-technical-guardian'];
const FX_VISTES = ['organismes', 'plantilles', 'plantilla-previa', 'plantilla-confirma', 'plantilla-feta', 'organisme-creat'];

async function fxCarregaDetalls() {
  if (FX.det && FX.detLang === L) return;
  try {
    const r = await api('/api/plantilles/detall?idioma=' + encodeURIComponent(L));
    FX.det = Object.fromEntries((r.plantilles || []).map(d => [d.id, d]));
    FX.detLang = L; FX.detErr = false;
  } catch (_) { FX.detErr = true; }
}
const fxDet = id => (FX.det && FX.det[id]) || null;
const fxNomTpl = id => { if (id === 'personal') return t('fx.n.personal'); const d = fxDet(id); return d ? d.nom : id; };
const fxNRegles = id => { const d = fxDet(id); return d ? d.regles.length : 0; };
const fxPlural = (n, k1, kn) => n + ' ' + t(n === 1 ? k1 : kn);
const fxOrganismes = () => (S.tots || []).filter(x => (x.workspace_id || 'personal') === (S.wsId || 'personal'));

function fxPas(n, nom, estat) {
  return h('li', { class: 'fx-pas ' + estat, 'aria-current': estat === 'ara' ? 'step' : null },
    h('span', { class: 'fx-num', 'aria-hidden': 'true' }, estat === 'fet' ? '✓' : String(n)),
    h('span', null, nom));
}
function fxStepper(mena, actual) {
  const noms = mena === 'crea' ? ['fx.s1', 'fx.s2', 'fx.s3'] : ['fx.t1', 'fx.t2', 'fx.t3', 'fx.t4'];
  const items = [];
  noms.forEach((k, i) => {
    if (i) items.push(h('li', { class: 'fx-linia' + (i < actual ? ' fet' : ''), 'aria-hidden': 'true' }));
    items.push(fxPas(i + 1, t(k), i + 1 < actual ? 'fet' : i + 1 === actual ? 'ara' : ''));
  });
  return h('ol', { class: 'fx-stepper', 'aria-label': t(mena === 'crea' ? 'fx.stepsCreate' : 'fx.stepsTpl') }, items);
}
function fxPeu(...botons) {
  return h('footer', { class: 'fx-peu' }, h('p', { class: 'fx-peu-nota' }, t('fx.escHint')), h('div', { class: 'fx-peu-btns' }, botons));
}
function fxPeuConfirmacio(...botons) {
  return h('footer', { class: 'fx-peu fx-peu-fix' }, h('p', { class: 'fx-peu-nota' }, t('fx.confirmFoot')), h('div', { class: 'fx-peu-btns' }, botons));
}
function fxEtiqueta(id) {
  const d = fxDet(id);
  const llegeix = d && d.comprovacions.length;
  return h('span', { class: 'fx-tags' },
    h('span', { class: 'fx-tag' + (llegeix ? ' pc' : '') }, t(id === 'digital-defense-explorer' ? 'fx.tagWifi' : llegeix ? 'fx.tagPC' : 'fx.tagLocal')),
    d ? h('span', { class: 'fx-tag gris' }, fxPlural(d.regles.length, 'fx.rule1', 'fx.rulesN')) : null);
}
function fxImatge(id) {
  const v = VISTA_ORG[id] || VISTA_ORG.personal;
  return h('img', { class: 'fx-img', src: '/nou/img/' + v.img + '.webp', alt: '', width: '360', height: '200', loading: 'lazy' });
}
function fxImatgeOrg(o) {
  const org = o.plantilla_origen || '';
  if (VISTA_ORG[org] && org !== 'custom') return fxImatge(org);
  const tipus = ((o.execucio && o.execucio.comprovacions) || []).map(c => c.tipus);
  if (o.plantilla_origen === 'integral-defense' || tipus.includes('ai_ports') || tipus.includes('ai_processes')) return fxImatge('integral-defense');
  if (tipus.includes('wifi_posture')) return fxImatge('digital-defense-explorer');
  const n = String(o.nom || '').toLowerCase();
  if (/\bseo\b/.test(n)) return fxImatge('seo-technical-guardian');
  if (/\bgeo\b/.test(n)) return fxImatge('geo-entity-authority');
  if (/ads/.test(n)) return fxImatge('google-ads-performance');
  if (/memoria|memòria|memory|multi-llm/.test(n)) return fxImatge('multi-llm-context');
  return fxImatge('personal');
}

// ---------- Pantalla 1: nom i plantilla ----------
function fxNomProposat() {
  const n = FX.nom.trim();
  if (n) return n;
  return fxNomTpl(FX.tria);
}
function vistaNouOrganisme() {
  if (!FX.det || FX.detLang !== L) fxCarregaDetalls().then(() => { if (vist() === 'nou-organisme') pinta(); });
  const nom = FX.nom;
  const camp = h('div', { class: 'fx-camp' },
    h('div', { class: 'fx-camp-cap' }, h('label', { for: 'fx-nom' }, t('fx.nameQ')), h('span', { class: 'fx-cnt', id: 'fx-cnt' }, t('fx.chars', { n: nom.length }))),
    h('input', { id: 'fx-nom', type: 'text', maxlength: 80, value: nom, autocomplete: 'off', placeholder: t('fx.namePh'), 'aria-describedby': 'fx-nom-ajuda' }));
  const dup = nom.trim() && fxOrganismes().some(o => o.nom.trim().toLowerCase() === nom.trim().toLowerCase());
  const cartes = FX_DESTACADES.map(id => h('button', { type: 'button', class: 'fx-card' + (FX.tria === id ? ' on' : ''), 'data-a': 'fxtria', 'data-v': id, 'aria-pressed': FX.tria === id ? 'true' : 'false' },
    fxImatge(id),
    FX.tria === id ? h('span', { class: 'fx-sel' }, '✓ ' + t('fx.selected')) : null,
    h('span', { class: 'fx-card-cos' },
      h('b', null, t('fx.n.' + id)),
      h('span', { class: 'fx-desc' }, t('fx.d.' + id)),
      fxEtiqueta(id))));
  return pag('nou-organisme',
    fxStepper('crea', 1),
    h('div', { class: 'fx-cap' },
      h('div', null, h('h1', { tabindex: '-1' }, t('fx.createTitle')), p('fx-lead', t('fx.whatIs'))),
      boto('sec fx-sm', 'fximporta', t('fx.importFile'))),
    h('section', { class: 'fx-nom-bloc' },
      camp,
      h('div', { class: 'fx-ajuda', id: 'fx-nom-ajuda' },
        p('', h('b', null, t('fx.nameHelpB')), ' ', t('fx.nameHelp')),
        dup ? p('fx-dup', t('fx.nameDup')) : null,
        avis('crea'))),
    FX.imp ? fxImportPrevia() : null,
    h('div', { class: 'fx-sec-tit' }, h('h2', null, t('fx.chooseStart')), h('p', { class: 'fx-sec-nota' }, t('fx.clickSelects'), ' · ', boto('txt', 'fxplantilles', t('fx.seeAll7')))),
    FX.detErr ? p('avis', t('fx.detErr')) : null,
    h('div', { class: 'fx-cards quatre' }, cartes),
    fxPeu(boto('sec', 'fxcancella', t('fx.cancel')), boto('pri', 'fxcrea', t('fx.createNamed', { n: fxNomProposat() }))));
}

// ---------- Pantalla 2: creat ----------
function fxCreat() {
  const c = FX.creat;
  if (!c) return vistaOrganismes();
  const o = (S.tots || []).find(x => x.id === c.id);
  const nom = o ? o.nom : c.nom;
  const regles = o ? (o.regles_humanes || []).length : 0;
  const notes = (S.quantes && S.quantes[c.id]) || 0;
  const expl = o && o.execucio && o.execucio.exploracio && o.execucio.exploracio.activa;
  const potDesfer = (S.tots || []).length > 1;
  return pag('organisme-creat',
    fxStepper('crea', 2),
    h('div', { class: 'fx-cap' },
      h('div', null, h('h1', { tabindex: '-1' }, t('fx.createdTitle', { n: nom })), p('fx-lead', t('fx.createdLead'))),
      potDesfer ? boto('txt', 'fxdesfer', t('fx.undo')) : null),
    h('div', { class: 'fx-creat-graella' },
      h('section', { class: 'fx-creat-carta' },
        h('span', { class: 'fx-pill' }, '✓ ' + t('fx.savedReady')),
        h('div', { class: 'fx-creat-org' }, fxImatgeOrg(o || { plantilla_origen: c.plantilla, nom }),
          h('div', null, h('h2', null, nom),
            p('petit suau', t('fx.baseLine', { b: fxNomTpl(c.plantilla), r: fxPlural(regles, 'fx.ruleActive1', 'fx.rulesActiveN'), n: notes, e: t(expl ? 'fx.explOn' : 'fx.explOff') })),
            h('div', { class: 'fx-tags' }, h('span', { class: 'fx-tag' }, t('fx.localOnly')), h('span', { class: 'fx-tag gris' }, 'ID: ' + c.id)))),
        h('div', { class: 'fx-seguent' },
          h('p', { class: 'fx-kicker' }, t('fx.onlyNext')),
          h('h3', null, t(regles <= 1 ? 'fx.nextRule' : 'fx.nextReview', { n: nom })),
          p('', t('fx.nextRuleX')),
          h('div', { class: 'fx-acc' }, boto('pri', 'fxobre', t('fx.openNamed', { n: nom }), c.id), boto('sec', 'fxorganismes', t('fx.goAll'))))),
      h('aside', { class: 'fx-lateral' },
        h('h3', null, t('fx.canClose')),
        p('', t('fx.canCloseX', { n: nom })),
        h('ul', { class: 'fx-checks' },
          h('li', null, t('fx.chkName')),
          h('li', null, t('fx.chkExpl')),
          connectades().length ? h('li', null, t('fx.chkAI', { ia: connectades().map(i => NOM[i]).join(', ') })) : null))),
    h('footer', { class: 'fx-peu' }, h('span'), h('div', { class: 'fx-peu-btns' }, boto('sec', 'fxnou', t('fx.createAnother')), boto('sec', 'fxorganismes', t('fx.backOrgs')))));
}

// ---------- Pantalla 3: graella ----------
function fxPendents(o) {
  const props = (S.propostes || []).filter(x => x.organisme_id === o.id && (!x.estat || x.estat === 'pendent')).length;
  const canvis = (o.execucio && o.execucio.exploracio && o.execucio.exploracio.canvis_pendents) || 0;
  return props + canvis;
}
function fxClasse(o) {
  if (o.estat !== 'actiu') return 'pausat';
  if (fxPendents(o)) return 'atencio';
  if (o.execucio && o.execucio.exploracio && o.execucio.exploracio.activa) return 'funciona';
  return 'preparat';
}
function fxHora(iso) {
  const d = new Date(iso);
  if (isNaN(d)) return '';
  const avui = new Date(), ahir = new Date(Date.now() - 86400000);
  const hm = d.toLocaleTimeString(L, { hour: '2-digit', minute: '2-digit' });
  if (d.toDateString() === avui.toDateString()) return hm;
  if (d.toDateString() === ahir.toDateString()) return t('fx.yesterday', { h: hm });
  return d.toLocaleDateString(L, { day: 'numeric', month: 'short' }) + ' ' + hm;
}
function fxLinia(o, cl) {
  const regles = (o.regles_humanes || []).length;
  const notes = (S.quantes && S.quantes[o.id]) || 0;
  const x = o.execucio && o.execucio.exploracio;
  if (cl === 'pausat') return t('fx.pausedBy', { r: fxPlural(regles, 'fx.rule1', 'fx.rulesN') });
  if (x && x.darrera_execucio) {
    let s = t('fx.last', { h: fxHora(x.darrera_execucio) });
    if (x.activa && o.estat === 'actiu' && x.interval_minuts) {
      const prox = new Date(new Date(x.darrera_execucio).getTime() + x.interval_minuts * 60000);
      if (!isNaN(prox)) s += ' · ' + t('fx.next', { h: fxHora(prox.toISOString()) });
    }
    return s;
  }
  if (o.id === FX.nouId) return fxPlural(regles, 'fx.rule1', 'fx.rulesN') + ' · ' + fxPlural(notes, 'fx.note1', 'fx.notesN') + ' · ' + t('fx.noRuns');
  return fxPlural(regles, 'fx.rule1', 'fx.rulesN') + ' · ' + fxPlural(notes, 'fx.note1', 'fx.notesN');
}
function vistaOrganismes() {
  const tots = fxOrganismes();
  const cl = Object.fromEntries(tots.map(o => [o.id, fxClasse(o)]));
  const compte = k => tots.filter(o => cl[o.id] === k).length;
  const pend = tots.reduce((a, o) => a + fxPendents(o), 0);
  const kpi = (n, tit, sub, cls) => h('div', { class: 'fx-kpi' + (cls ? ' ' + cls : '') }, h('b', null, String(n)), h('div', null, h('span', null, tit), h('small', null, sub)));
  const filtres = [['tots', 'fx.fAll'], ['funciona', 'fx.fRunning'], ['preparat', 'fx.fReady'], ['pausat', 'fx.fPaused']];
  const visibles = tots.filter(o => FX.filtre === 'tots' || cl[o.id] === FX.filtre || (FX.filtre === 'atencio' && cl[o.id] === 'atencio'))
    .sort((a, b) => (b.id === FX.nouId) - (a.id === FX.nouId));
  const etiqueta = { atencio: 'fx.stAttention', funciona: 'fx.stRunning', preparat: 'fx.stReady', pausat: 'fx.stPaused' };
  const cartes = visibles.map(o => {
    const c = cl[o.id], nou = o.id === FX.nouId;
    const pendO = fxPendents(o);
    let accio;
    if (c === 'pausat') accio = boto('fx-card-cta', 'fxrepren', t('fx.resume'), o.id);
    else if (pendO) accio = boto('fx-card-cta ple', 'fxobre', t('fx.reviewPending'), o.id);
    else if (nou && (o.regles_humanes || []).length <= 1) accio = boto('fx-card-cta ple', 'fxregla', t('fx.addFirstRule'), o.id);
    else accio = boto('fx-card-cta', 'fxobre', t('fx.openOrg'), o.id);
    const menu = FX.menuOrg === o.id ? h('div', { class: 'fx-menu', role: 'menu' },
      boto(null, 'fxobre', t('fx.openOrg'), o.id),
      boto(null, 'fxrenomena', t('fx.rename'), o.id),
      boto(null, 'fxexporta', t('fx.export'), o.id),
      o.estat === 'actiu' ? boto(null, 'fxpausa', t('fx.pause'), o.id) : boto(null, 'fxrepren', t('fx.resume'), o.id),
      tots.length > 1 && o.id !== S.org ? boto('per', 'fxelimina', t('fx.delete'), o.id) : null) : null;
    return h('article', { class: 'fx-org' + (nou ? ' nou' : '') + (o.id === S.org ? ' actiu' : '') },
      h('div', { class: 'fx-org-img' }, fxImatgeOrg(o),
        nou ? h('span', { class: 'fx-bandera' }, t('fx.createdNow')) : null,
        o.id === S.org ? h('span', { class: 'fx-en-us' }, t('fx.inUse')) : null,
        h('span', { class: 'fx-estat ' + c }, '● ' + (nou ? t('fx.stNew') + ' · ' : '') + t(etiqueta[c]))),
      h('div', { class: 'fx-org-cos' },
        h('h2', null, o.nom),
        p('fx-org-linia', fxLinia(o, c) + (pendO ? ' · ' + fxPlural(pendO, 'fx.pending1', 'fx.pendingN') : '')),
        h('div', { class: 'fx-org-acc' }, accio, h('button', { type: 'button', class: 'fx-mes', 'data-a': 'fxmenu', 'data-v': o.id, 'aria-expanded': FX.menuOrg === o.id ? 'true' : 'false', 'aria-label': t('fx.more', { n: o.nom }) }, '⋯'), menu)));
  });
  const nou = FX.nouId && tots.find(o => o.id === FX.nouId);
  return pag('organismes',
    h('div', { class: 'fx-cap' }, h('h1', { tabindex: '-1' }, t('fx.orgsTitle')), boto('pri', 'fxnou', t('fx.newOrg'))),
    h('div', { class: 'fx-kpis' },
      kpi(pend, t('fx.kAttention'), pend ? fxPlural(pend, 'fx.kAttention1', 'fx.kAttentionN') : t('fx.kAttention0'), pend ? 'alerta' : ''),
      kpi(compte('funciona'), t('fx.stRunning'), t('fx.kRunningX')),
      kpi(compte('preparat') + compte('atencio'), t('fx.kReady'), t('fx.kReadyX')),
      kpi(compte('pausat'), t('fx.stPaused'), t('fx.kPausedX'))),
    h('div', { class: 'fx-filtres', role: 'group', 'aria-label': t('fx.filter') },
      filtres.map(([k, key]) => h('button', { type: 'button', class: 'fx-filtre' + (FX.filtre === k ? ' on' : ''), 'data-a': 'fxfiltre', 'data-v': k, 'aria-pressed': FX.filtre === k ? 'true' : 'false' },
        k === 'tots' ? t(key, { n: tots.length }) : t(key))),
      nou ? h('span', { class: 'fx-afegit' }, '✓ ' + t('fx.addedNow', { n: nou.nom })) : null),
    visibles.length ? null : p('fx-buit', t('fx.emptyFilter')),
    h('div', { class: 'fx-graella' }, cartes,
      h('button', { type: 'button', class: 'fx-org fx-org-nou', 'data-a': 'fxnou' }, h('span', { class: 'fx-mes-gran', 'aria-hidden': 'true' }, '+'), h('b', null, t('fx.newOrgTile')), h('span', null, t('fx.newOrgTileX')))));
}

// ---------- Plantilles 1: explora ----------
function vistaPlantilles() {
  if (!FX.det || FX.detLang !== L) fxCarregaDetalls().then(() => { if (vist() === 'plantilles') pinta(); });
  const cartes = FX_ORDRE.map(id => h('button', { type: 'button', class: 'fx-card' + (FX.tpl === id ? ' on' : ''), 'data-a': 'fxtpl', 'data-v': id, 'aria-pressed': FX.tpl === id ? 'true' : 'false' },
    fxImatge(id),
    id === 'integral-defense' ? h('span', { class: 'fx-recom' }, t('fx.recommended')) : null,
    h('span', { class: 'fx-card-cos' }, h('b', null, t('fx.n.' + id)), h('span', { class: 'fx-desc' }, t('fx.g.' + id)), fxEtiqueta(id))));
  return pag('plantilles',
    fxStepper('tpl', 1),
    h('div', { class: 'fx-cap' },
      h('div', null, h('h1', { tabindex: '-1' }, t('fx.tplTitle')), p('fx-lead', t('fx.tplLead'))),
      boto('sec fx-sm', 'fximporta', t('fx.importTpl'))),
    FX.detErr ? p('avis', t('fx.detErr')) : null,
    FX.imp ? fxImportPrevia() : null,
    h('div', { class: 'fx-cards quatre' }, cartes,
      h('button', { type: 'button', class: 'fx-card fx-import-card', 'data-a': 'fximporta' }, h('span', { class: 'fx-fletxa', 'aria-hidden': 'true' }, '↓'), h('b', null, t('fx.importFile')), h('span', { class: 'fx-desc' }, t('fx.importPreview')))),
    fxPeu(h('span', { class: 'fx-peu-esq' }, t('fx.tplFoot')), boto('pri', 'fxtplprev', t('fx.previewNamed', { n: t('fx.n.' + FX.tpl) }), FX.tpl)));
}

// ---------- Plantilles 2: previsualitza ----------
function fxReglaFila(r, i, extra) {
  return h('li', { class: 'fx-regla' },
    h('div', null, h('b', null, (i + 1) + '. ' + (r.titol || r.regla)), r.titol ? h('span', null, r.regla) : null, r.excepcio ? h('span', { class: 'fx-exc' }, r.excepcio) : null),
    extra || null);
}
function vistaPlantillaPrevia() {
  const id = FX.tpl, d = fxDet(id);
  if (!d) { fxCarregaDetalls().then(() => pinta()); }
  const comps = d ? d.comprovacions : [];
  const fa = {
    'integral-defense': ['fx.do.int1', 'fx.do.int2', 'fx.do.int3'],
    'digital-defense-explorer': ['fx.do.wifi'],
    'multi-llm-context': ['fx.do.mem'],
  }[id] || ['fx.do.mem'];
  const noFa = ['fx.not1', 'fx.not2', comps.length ? 'fx.not3' : 'fx.not3b'];
  return pag('plantilla-previa',
    fxStepper('tpl', 2),
    h('div', { class: 'fx-prev' },
      h('section', { class: 'fx-prev-esq' },
        h('div', { class: 'fx-prev-hero' }, fxImatge(id), h('div', { class: 'fx-prev-hero-txt' }, h('h1', { tabindex: '-1' }, t('fx.n.' + id)), p('', d ? d.missio : ''))),
        h('div', { class: 'fx-dofa' },
          h('div', { class: 'fx-do' }, h('b', null, '✓ ' + t('fx.willDo')), h('ul', null, (comps.length ? fa : ['fx.do.mem']).map(k => h('li', null, '• ' + t(k))))),
          h('div', { class: 'fx-nofa' }, h('b', null, '✕ ' + t('fx.wontDo')), h('ul', null, noFa.map(k => h('li', null, '• ' + t(k)))))),
        h('div', { class: 'fx-metrics' },
          h('div', null, h('b', null, String(d ? d.regles.length : '–')), h('span', null, t('fx.mRules'))),
          h('div', null, h('b', null, String(comps.length)), h('span', null, t('fx.mChecks'))),
          h('div', null, h('b', null, '0'), h('span', null, t('fx.mAuto')))),
        d && d.dominis_exemple ? p('petit suau fx-dom', t('fx.domainNote')) : null,
        p('fx-peraqui', h('b', null, t('fx.forWhom')), ' ', t('fx.w.' + id))),
      h('section', { class: 'fx-prev-dreta' },
        h('div', { class: 'fx-prev-cap' }, h('h2', null, t('fx.rulesIncluded', { n: d ? d.regles.length : '' })), h('span', { class: 'fx-tag' }, t('fx.roAI'))),
        p('petit suau', t('fx.rulesIncludedX')),
        h('ol', { class: 'fx-regles' }, d ? d.regles.map((r, i) => fxReglaFila(r, i)) : null))),
    fxPeu(h('span', { class: 'fx-peu-esq' }, t('fx.prevFoot')), boto('sec', 'fxplantilles', '← ' + t('fx.allTpl')), boto('pri', 'fxusa', t('fx.useTpl'))));
}

// ---------- Plantilles 3: nom i confirma ----------
function fxIncloses() {
  const d = fxDet(FX.tpl);
  if (!d) return [];
  if (!FX.incloses || FX.incloses.id !== FX.tpl) FX.incloses = { id: FX.tpl, set: new Set(d.regles.map((_, i) => i)) };
  return d.regles;
}
function vistaPlantillaConfirma() {
  const id = FX.tpl, d = fxDet(id);
  if (!d) fxCarregaDetalls().then(() => pinta());
  const regles = fxIncloses();
  const n = FX.incloses ? FX.incloses.set.size : regles.length;
  if (!FX.tplNom && d) FX.tplNom = d.nom;
  const nom = FX.tplNom;
  const nomFinal = nom.trim() || fxNomTpl(id);
  const altres = fxOrganismes().map(o => o.nom);
  return pag('plantilla-confirma',
    fxStepper('tpl', 3),
    h('div', { class: 'fx-cap' }, h('div', null, h('h1', { tabindex: '-1' }, t('fx.confirmTitle')), p('fx-lead', t('fx.confirmLead', { n: t('fx.n.' + id) })))),
    h('div', { class: 'fx-conf' },
      h('div', { class: 'fx-conf-esq' },
        h('section', { class: 'fx-caixa' },
          h('div', { class: 'fx-camp-cap' }, h('label', { for: 'fx-tpl-nom' }, t('fx.orgName')), h('span', { class: 'fx-cnt', id: 'fx-cnt' }, t('fx.chars', { n: nom.length }))),
          h('input', { id: 'fx-tpl-nom', type: 'text', maxlength: 80, value: nom, autocomplete: 'off' }),
          p('petit suau', t('fx.renameLater')),
          avis('crea')),
        h('section', { class: 'fx-caixa' },
          h('h2', null, t('fx.whatHappens', { b: t('fx.createActivate', { n: nomFinal }) })),
          h('ul', { class: 'fx-checks' },
            h('li', null, t('fx.wh1', { n: nomFinal, w: wsNom().nom })),
            h('li', { id: 'fx-wh2' }, t(n === 1 ? 'fx.wh2one' : 'fx.wh2', { n })),
            h('li', null, t(d && d.comprovacions.length ? 'fx.wh3checks' : 'fx.wh3')),
            h('li', null, altres.length ? t('fx.wh4', { l: altres.slice(0, 4).join(', ') }) : t('fx.wh4none'))))),
      h('section', { class: 'fx-caixa fx-conf-dreta', tabindex: '0', role: 'region', 'aria-labelledby': 'fx-incl-tit' },
        h('div', { class: 'fx-prev-cap' }, h('h2', { id: 'fx-incl-tit' }, t('fx.rulesToInclude', { n, t: regles.length })), h('span', { class: 'fx-tag gris' }, t('fx.beforeCreate'))),
        h('ul', { class: 'fx-regles' }, regles.map((r, i) => {
          const on = FX.incloses.set.has(i);
          return h('li', { class: 'fx-regla' + (on ? '' : ' fora') },
            h('div', null, h('b', null, r.titol || r.regla), r.titol ? h('span', null, r.regla) : null),
            h('button', { type: 'button', class: 'fx-sw', role: 'switch', 'aria-checked': on ? 'true' : 'false', 'data-a': 'fxinclou', 'data-v': String(i), 'aria-label': r.titol || r.regla }, h('i')));
        })))),
    fxPeuConfirmacio(boto('sec', 'fxtplprev', '← ' + t('fx.back'), id), boto('sec', 'fxcancella', t('fx.cancel')), boto('pri', 'fxcreaactiva', t('fx.createActivate', { n: nomFinal }))));
}

// ---------- Plantilles 4: revisa i ajusta ----------
function vistaPlantillaFeta() {
  const c = FX.creat;
  if (!c) return vistaOrganismes();
  const o = (S.tots || []).find(x => x.id === c.id);
  if (!o) return vistaOrganismes();
  const regles = o.regles_humanes || [];
  const comps = (o.execucio && o.execucio.comprovacions) || [];
  const actiu = S.org === o.id;
  const fila = r => {
    if (actiu && FX.editantRegla === r.id) {
      return h('li', { class: 'fx-regla edit' },
        h('textarea', { id: 'fx-regla-txt', rows: 3, maxlength: 500, 'aria-label': t('fx.edit') }, r.regla),
        h('div', { class: 'fx-acc' }, boto('sec fx-sm', 'fxreglacanc', t('fx.cancel')), boto('pri fx-sm', 'fxregladesa', t('fx.save'), r.id)),
        avis('regla'));
    }
    return h('li', { class: 'fx-regla' },
      h('div', null, h('b', null, r.titol || r.regla), h('span', null, (r.titol ? r.regla + ' · ' : '') + t('fx.ruleActive'))),
      actiu ? boto('sec fx-sm', 'fxreglaed', t('fx.edit'), r.id) : null);
  };
  const nova = actiu && FX.editantRegla === 'nova' ? h('li', { class: 'fx-regla edit' },
    h('textarea', { id: 'fx-regla-txt', rows: 3, maxlength: 500, 'aria-label': t('fx.addRule'), placeholder: t('fx.rulePh') }),
    h('div', { class: 'fx-acc' }, boto('sec fx-sm', 'fxreglacanc', t('fx.cancel')), boto('pri fx-sm', 'fxregladesa', t('fx.save'), 'nova')),
    avis('regla')) : null;
  return pag('plantilla-feta',
    fxStepper('tpl', 4),
    h('div', { class: 'fx-cap' },
      h('div', null, h('h1', { tabindex: '-1' }, t('fx.readyTitle', { n: o.nom }), h('span', { class: 'fx-tag gris fx-resum' }, fxPlural(regles.length, 'fx.rule1', 'fx.rulesN') + (comps.length ? ' · ' + fxPlural(comps.length, 'fx.checkReady1', 'fx.checksReadyN') : ''))),
        p('fx-lead', t('fx.readyLead'))),
      h('div', { class: 'fx-acc' }, boto('sec fx-sm', 'fxrenomena', t('fx.rename'), o.id), boto('sec fx-sm', 'fxexporta', t('fx.export'), o.id))),
    h('div', { class: 'fx-feta' },
      h('section', { class: 'fx-caixa' },
        h('div', { class: 'fx-prev-cap' }, h('h2', null, t('fx.activeRules')), actiu && !nova ? boto('sec fx-sm', 'fxreglanova', '+ ' + t('fx.addRule')) : null),
        regles.length ? h('ul', { class: 'fx-regles' }, regles.map(fila), nova) : h('div', null, p('petit suau', t('fx.noRules')), nova)),
      h('section', { class: 'fx-caixa fx-feta-dreta' },
        comps.length ? h('div', null, h('h2', null, t('fx.checksReady')),
          h('ul', { class: 'fx-regles' }, comps.map(cp => h('li', { class: 'fx-regla' }, h('div', null, h('b', null, t('fx.c.' + cp.tipus)), h('span', null, t('fx.checkPrepared'))), h('span', { class: 'fx-tag' }, t('fx.readOnly')))))) : null,
        h('div', { class: 'fx-seguent' },
          h('p', { class: 'fx-kicker' }, t('fx.nextReco')),
          h('h3', null, t(comps.length ? 'fx.runFirst' : regles.length <= 1 ? 'fx.nextRule' : 'fx.reviewRules', { n: o.nom })),
          p('', t(comps.length ? 'fx.runFirstX' : 'fx.nextRuleX')),
          h('div', { class: 'fx-acc' },
            comps.length ? boto('pri', 'fxcomprova', t('fx.runFirstBtn'), o.id) : boto('pri', 'fxobre', t('fx.openNamed', { n: o.nom }), o.id),
            boto('sec', 'fxorganismes', t('fx.later')))))),
    h('footer', { class: 'fx-peu' }, h('p', { class: 'fx-peu-nota' }, t('fx.closeSafe', { n: o.nom })), h('div', { class: 'fx-peu-btns' }, boto('sec', 'fxorganismes', t('fx.backOrgs')))));
}

// ---------- Importació amb previsualització ----------
function fxImportPrevia() {
  const im = FX.imp;
  return h('section', { class: 'fx-caixa fx-import', role: 'region', 'aria-label': t('fx.importPreview') },
    h('h2', null, t('fx.importTitle', { f: im.fitxer })),
    im.error ? p('avis', im.error) : h('div', null,
      p('', h('b', null, im.nom || t('fx.unnamed')), ' · ', fxPlural(im.regles.length, 'fx.rule1', 'fx.rulesN'))),
      !im.error && im.regles.length ? h('ul', { class: 'fx-regles curt' }, im.regles.slice(0, 6).map((r, i) => fxReglaFila(r, i))) : null,
      !im.error && im.regles.length > 6 ? p('petit suau', t('fx.andMore', { n: im.regles.length - 6 })) : null,
    p('petit suau', t('fx.importNothing')),
    h('div', { class: 'fx-acc' }, boto('sec', 'fximpcanc', t('fx.cancel')), im.error ? null : boto('pri', 'fximpok', t('fx.importConfirm'))));
}
function fxLlegeixImport(text, nomFitxer) {
  let j;
  try { j = JSON.parse(text); } catch (_) { return { fitxer: nomFitxer, text, error: t('fx.importBad') }; }
  const o = j && (j.organism || j.organisme) || {};
  const regles = (o.regles_humanes || o.human_rules || []).map(r => typeof r === 'string' ? { regla: r } : { titol: r.titol || r.title || '', regla: r.regla || r.rule || '' });
  if (!j || typeof j !== 'object' || (!o.nom && !o.name && !regles.length)) return { fitxer: nomFitxer, text, error: t('fx.importBad') };
  return { fitxer: nomFitxer, text, nom: o.nom || o.name || '', regles };
}

async function fxCrea(plantilla, nom, incloses, desti) {
  const anterior = S.org;
  let id = '';
  const cos = { plantilla_id: plantilla, idioma: L, ...(nom ? { nom } : {}), ...(incloses ? { regles_incloses: incloses } : {}) };
  if (!await fes('crea', async () => { const r = await api('/api/organismes', cos); id = r.id || ''; })) { pinta(); return; }
  await refresca(false);
  const o = (S.tots || []).find(x => x.id === id);
  FX.creat = { id, nom: o ? o.nom : nom || id, plantilla, anterior };
  FX.nouId = id;
  FX.nom = ''; FX.tplNom = '';
  activaId = '';
  const q = new URLSearchParams(location.search); q.delete('activa');
  const qs = q.toString();
  history.replaceState(null, '', location.pathname + (qs ? '?' + qs : '') + location.hash);
  ves(desti);
  pinta();
}

Object.assign(A, {
  fxnou: () => ambEsborrany(() => { menu = ''; FX.tria = 'personal'; FX.nom = ''; FX.imp = null; FX.torna = vist() === 'plantilles' ? 'plantilles' : 'organismes'; creaTria = 'personal'; creaNom = ''; if (vist() === 'nou-organisme') pinta(); else ves('nou-organisme'); setTimeout(() => $('#fx-nom')?.focus(), 0); }),
  fxtria: v => { FX.nom = $('#fx-nom') ? $('#fx-nom').value : FX.nom; FX.tria = v; creaTria = v; pinta(); },
  fxcancella: () => { FX.nom = ''; FX.imp = null; FX.tplNom = ''; ves(FX.torna === 'plantilles' ? 'plantilles' : 'organismes'); },
  fxorganismes: () => { FX.menuOrg = ''; ves('organismes'); },
  fxplantilles: () => { FX.imp = null; ves('plantilles'); },
  fxcrea: async () => {
    const nom = ($('#fx-nom') ? $('#fx-nom').value : FX.nom).trim();
    FX.nom = nom;
    await fxCrea(FX.tria, nom, null, 'organisme-creat');
  },
  fxdesfer: async () => {
    const c = FX.creat; if (!c) return;
    if (!await fes('crea', async () => { await api('/api/organismes/elimina', { id: c.id }); if (c.anterior) await api('/api/organismes/actiu', { id: c.anterior }); })) { pinta(); return; }
    FX.creat = null; FX.nouId = '';
    toast(t('fx.undone', { n: c.nom }));
    ves('organismes'); pinta();
  },
  fxobre: async v => {
    FX.menuOrg = '';
    const o = (S.tots || []).find(x => x.id === v); if (!o) return;
    if (v !== S.org) { if (!await fes('orgs', () => api('/api/organismes/actiu', { id: v }))) { pinta(); return; } }
    ves('inici'); pinta();
  },
  fxregla: async v => {
    if (v !== S.org && !await fes('orgs', () => api('/api/organismes/actiu', { id: v }))) { pinta(); return; }
    ves('memoria');
    setTimeout(() => { regla = NOVA; edita = null; pinta(); $('#e-r')?.focus(); }, 0);
  },
  fxmenu: v => { FX.menuOrg = FX.menuOrg === v ? '' : v; pinta(); },
  fxfiltre: v => { FX.filtre = v; pinta(); },
  fxpausa: v => { FX.menuOrg = ''; return canvia('orgs', () => api('/api/organismes/estat', { id: v, estat: 'pausat' }), t('fx.pausedDone')); },
  fxrepren: v => { FX.menuOrg = ''; return canvia('orgs', () => api('/api/organismes/estat', { id: v, estat: 'actiu' }), t('fx.resumedDone')); },
  fxrenomena: v => {
    FX.menuOrg = '';
    const o = (S.tots || []).find(x => x.id === v); if (!o) return;
    dlg(h('h2', { id: 'dlg-t' }, t('fx.rename')),
      h('label', { for: 'fx-renom' }, t('fx.orgName'), h('input', { id: 'fx-renom', type: 'text', maxlength: 80, value: o.nom, autocomplete: 'off' })),
      avis('renom'),
      accions(boto('sec', 'dlgx', t('fx.cancel')), boto('pri', 'fxrenomdesa', t('fx.save'), v)));
    setTimeout(() => $('#fx-renom')?.focus(), 0);
  },
  fxrenomdesa: async v => {
    const nom = ($('#fx-renom')?.value || '').trim();
    if (!nom) return;
    if (!await fes('renom', () => api('/api/organismes/edita', { id: v, nom }))) { pinta(); return; }
    $('#dlg').close();
    if (FX.creat && FX.creat.id === v) FX.creat.nom = nom;
    toast(t('fx.renamed')); pinta();
  },
  fxexporta: async v => { FX.menuOrg = ''; await A.baixa(v); },
  fxelimina: v => {
    FX.menuOrg = '';
    const o = (S.tots || []).find(x => x.id === v); if (!o) return;
    dlg(h('h2', { id: 'dlg-t' }, t('set.del', { n: o.nom })), p('', t('set.delX')), accions(boto('pri', 'dlgx', t('fx.cancel'), null, { 'data-focus': '1' }), boto('perill', 'fxelimina1', t('fx.delete'), v)));
  },
  fxelimina1: async v => { $('#dlg').close(); if (FX.nouId === v) FX.nouId = ''; return canvia('orgs', () => api('/api/organismes/elimina', { id: v }), t('fx.deleted')); },
  fxtpl: v => { FX.tpl = v; pinta(); },
  fxtplprev: v => { if (v && IDS_ACTIVA.includes(v)) FX.tpl = v; FX.imp = null; ves('plantilla-previa'); },
  fxusa: () => { const d = fxDet(FX.tpl); FX.tplNom = d ? d.nom : ''; FX.incloses = null; ves('plantilla-confirma'); setTimeout(() => $('#fx-tpl-nom')?.focus(), 0); },
  fxinclou: v => {
    fxIncloses();
    const i = Number(v);
    if (FX.incloses.set.has(i)) FX.incloses.set.delete(i); else FX.incloses.set.add(i);
    FX.tplNom = $('#fx-tpl-nom') ? $('#fx-tpl-nom').value : FX.tplNom;
    pinta();
  },
  fxcreaactiva: async () => {
    const d = fxDet(FX.tpl); if (!d) return;
    fxIncloses();
    const nom = ($('#fx-tpl-nom') ? $('#fx-tpl-nom').value : FX.tplNom).trim();
    const idx = [...FX.incloses.set].sort((a, b) => a - b);
    const totes = idx.length === d.regles.length;
    await fxCrea(FX.tpl, nom, totes ? null : idx, 'plantilla-feta');
  },
  fxreglaed: v => { FX.editantRegla = v; pinta(); setTimeout(() => $('#fx-regla-txt')?.focus(), 0); },
  fxreglanova: () => { FX.editantRegla = 'nova'; pinta(); setTimeout(() => $('#fx-regla-txt')?.focus(), 0); },
  fxreglacanc: () => { FX.editantRegla = ''; err = null; pinta(); },
  fxregladesa: async v => {
    const x = ($('#fx-regla-txt')?.value || '').trim(); if (!x) return;
    const r = (S.regles || []).find(y => y.id === v);
    const cos = v === 'nova' ? { accio: 'crea', regla: x } : { accio: 'edita', id: v, titol: (r && r.titol) || '', regla: x, excepcio: (r && r.excepcio) || '' };
    if (!await fes('regla', () => rg(cos), true)) { pinta(); return; }
    FX.editantRegla = ''; toast(t('fx.ruleSaved')); pinta();
  },
  fxcomprova: async v => {
    if (v !== S.org && !await fes('orgs', () => api('/api/organismes/actiu', { id: v }))) { pinta(); return; }
    ves('explora'); pinta();
  },
  fximporta: () => {
    const f = h('input', { type: 'file', accept: '.9x,.json,application/json' });
    f.addEventListener('change', async () => {
      const x = f.files[0]; if (!x) return;
      const text = await x.text();
      FX.imp = fxLlegeixImport(text, x.name);
      if (vist() !== 'plantilles' && vist() !== 'nou-organisme') ves('plantilles'); else pinta();
    });
    f.click();
  },
  fximpcanc: () => { FX.imp = null; pinta(); },
  fximpok: async () => {
    const im = FX.imp; if (!im || im.error) return;
    const anterior = S.org; let id = '';
    if (!await fes('crea', async () => { id = (await api('/api/organismes/importa', im.text, true)).id; })) { pinta(); return; }
    FX.imp = null;
    await refresca(false);
    const o = (S.tots || []).find(x => x.id === id);
    FX.creat = { id, nom: o ? o.nom : im.nom, plantilla: 'personal', anterior };
    FX.nouId = id;
    ves('organisme-creat'); pinta();
  },
});

// orgnou i creara1: sempre la pantalla de creació o la previsualització; mai crear en un clic.
Object.assign(V, { organismes: vistaOrganismes, plantilles: vistaPlantilles, 'plantilla-previa': vistaPlantillaPrevia, 'plantilla-confirma': vistaPlantillaConfirma, 'plantilla-feta': vistaPlantillaFeta, 'organisme-creat': fxCreat, 'nou-organisme': vistaNouOrganisme });
A.orgnou = A.fxnou;
A.creara1 = async v => { FX.tpl = IDS_ACTIVA.includes(v) ? v : 'integral-defense'; FX.torna = 'plantilles'; ves('plantilla-previa'); };
A.creara = A.fxcrea;

document.addEventListener('input', e => {
  if (e.target.id === 'fx-nom') {
    FX.nom = e.target.value;
    const c = $('#fx-cnt'); if (c) c.textContent = t('fx.chars', { n: FX.nom.length });
    const b = document.querySelector('.fx-peu [data-a="fxcrea"]'); if (b) b.textContent = t('fx.createNamed', { n: fxNomProposat() });
  } else if (e.target.id === 'fx-tpl-nom') {
    FX.tplNom = e.target.value;
    const c = $('#fx-cnt'); if (c) c.textContent = t('fx.chars', { n: FX.tplNom.length });
    const nomFinal = FX.tplNom.trim() || fxNomTpl(FX.tpl);
    const b = document.querySelector('[data-a="fxcreaactiva"]'); if (b) b.textContent = t('fx.createActivate', { n: nomFinal });
  }
});
document.addEventListener('keydown', e => {
  if (e.key === 'Enter' && (e.target.id === 'fx-nom' || e.target.id === 'fx-tpl-nom')) { e.preventDefault(); return; }
  if (e.key !== 'Escape' || ($('#dlg') && $('#dlg').open)) return;
  const v = vist();
  if (FX.menuOrg) { FX.menuOrg = ''; pinta(); return; }
  if (FX.imp && (v === 'plantilles' || v === 'nou-organisme')) { FX.imp = null; pinta(); return; }
  if (FX.editantRegla && v === 'plantilla-feta') { FX.editantRegla = ''; pinta(); return; }
  if (v === 'nou-organisme' || v === 'plantilla-confirma') A.fxcancella();
  else if (v === 'plantilla-previa') ves('plantilles');
  else if (v === 'organisme-creat' || v === 'plantilla-feta' || v === 'plantilles') ves('organismes');
});

}
