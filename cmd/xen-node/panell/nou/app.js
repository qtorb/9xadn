// 9xADN v0.05.0 · el panell nou. Parla només amb l'API local d'aquest binari.
// Tot el text entra amb nodes de text: les notes les escriuen les IA.
'use strict';
{
const $ = s => document.querySelector(s);
const IDX = { en: 0, ca: 1, es: 2 }, CLAU_LANG = '9xadn_lang';
const desat = () => { try { return localStorage.getItem(CLAU_LANG); } catch (_) { return null; } };
let L = desat() in IDX ? desat() : 'en';
const t = (k, v = {}) => TEXTOS[k][IDX[L]].replace(/\{(\w+)\}/g, (_, x) => v[x] ?? '');
const primeraFrase = s => s.slice(0, s.indexOf('. ') + 1) || s;
const llista = a => a.join({ en: ' and ', ca: ' i ', es: ' y ' }[L]);

// ---------- nodes ----------
function h(nom, atributs, ...fills) {
  const e = document.createElement(nom);
  for (const [k, v] of Object.entries(atributs || {})) {
    if (v === undefined || v === null || (v === false && !k.startsWith('aria-'))) continue;
    if (k === 'value') e.value = v; else e.setAttribute(k, v === true && !k.startsWith('aria-') ? '' : String(v));
  }
  e.append(...fills.flat(Infinity).filter(x => x !== null && x !== undefined && x !== false && x !== ''));
  return e;
}
const ic = n => nodeSVG('svg', { class: 'ic', 'aria-hidden': 'true' }, nodeSVG('use', { href: '#i-' + n }));
const p = (classe, ...x) => h('p', classe ? { class: classe } : null, ...x);
const h1 = (x, id) => h('h1', { tabindex: '-1', id }, x);
const boto = (classe, accio, x, v, mes) => h('button', { type: 'button', class: classe, 'data-a': accio, 'data-v': v, ...mes }, x);
const accions = (...x) => h('div', { class: 'accions' }, ...x);

// ---------- API ----------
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

// ---------- el que se sap, tal com ho diu el motor ----------
const IAS = ['claude', 'cursor'], CLAU = { claude: 'claude-desktop', cursor: 'grok-build' }, NOM = { claude: 'Claude Desktop', cursor: 'Grok Build' };
let S = null, signatura = '', torn = 0;
const nomIA = agent => { const a = String(agent || '').toLowerCase(); return a.includes('claude') ? NOM.claude : a.includes('grok') || a.includes('cursor') ? NOM.cursor : t('x.otherAI'); };
// El registre diu qui ha estat amb un identificador. No es veu mai: en surt el nom.
const nomReg = agent => { const a = String(agent || '').toLowerCase(); return a === 'diversos' ? t('x.someAI') : a.includes('claude') ? 'Claude' : a.includes('grok') || a.includes('cursor') ? 'Grok Build' : nomIA(a); };
const nomMem = agent => { const a = String(agent || '').toLowerCase(); return !a || a === 'huma' ? t('mem.you') : a.includes('claude') ? 'Claude' : a.includes('grok') || a.includes('cursor') ? 'Grok Build' : nomIA(a); };
// La clau d'una nota no es veu mai. Les del panell nou ja són un títol; de les
// que posen les IA (client/preu_final) se'n fan paraules.
function titol(clau) {
  const net = String(clau).replace(/9x_/gi, '');
  const x = /\s/.test(net.trim()) ? net : net.replace(/[_\-/.:|]+/g, ' ');
  const y = x.trim() || net;
  return y.charAt(0).toUpperCase() + y.slice(1);
}

async function refresca(pinta1 = true) {
  const meu = ++torn;
  try {
    const orgs = await api('/api/organismes'), est = await api('/api/estat'), mem = await api('/api/memoria');
    const cli = await api('/api/mcp/clients'), com = await api('/api/comptadors'), met = await api('/api/telemetria');
    const onb = await api('/api/onboarding');
    let ws = { actiu_id: 'personal', workspaces: [{ id: 'personal', nom: 'Personal', organismes: 0 }] };
    try { ws = await api('/api/workspaces'); } catch (_) { /* v0.04.8 sense workspaces */ }
    try { await api('/api/idioma', { lang: L }); } catch (_) { /* telemetria de llengua, opcional */ }
    let expl = null, repl = null;
    try { expl = await api('/api/explora'); } catch (_) { expl = null; }
    try { repl = await api('/api/replica'); } catch (_) { repl = null; }
    let claudeProc = null;
    try { claudeProc = await api('/api/proces-claude'); } catch (_) { claudeProc = null; }
    const dec = await api('/api/harness-decisions?limit=300&organisme=' + encodeURIComponent(orgs.actiu_id));
    if (meu !== torn) return;
    const wsId = ws.actiu_id || 'personal';
    const delWs = orgs.organismes.filter(x => (x.workspace_id || 'personal') === wsId);
    const o = delWs.find(x => x.id === orgs.actiu_id) || delWs[0], c = Object.fromEntries(cli.clients.map(x => [x.id, x]));
    const de = f => Object.fromEntries(IAS.map(i => [i, f(c[i] || {})]));
    if (!o) {
      S = { primera: orgs.primera_vegada, org: '', nom: '', estat: 'actiu', aturat: est.aturat, pausa: !!est.aturat, regles: [], notes: [], altres: [], quantes: {},
        lim: {}, con: de(x => !!x.configurat || !!x.te_entrada), inst: de(x => !!x.instalat), hiHa: de(x => !!x.config_existeix), invalid: de(x => !!x.config_invalida),
        calRe: de(x => !!x.cal_reconnectar), llegit: de(x => x.ultima_lectura_memoria || ''), verif: de(x => x.estat === 'verificada'), copia: de(x => x.ultima_copia || ''),
        act: de(x => x.ultima_activitat || ''), parlat: com.assistents_verificats > 0, met, decisions: [],
        pendents: [], propostes: [], casa: est.connexio_mcp.casa, con0: est.connexio_mcp, versio: est.versio, repos: [], execucio: null, execActives: false,
        onb, re: onb.reconnectar || [], claude: claudeProc, notesN: 0, expl: null, repl: null, ws, wsId, wsBuit: true, tots: orgs.organismes };
    } else {
    S = {
      primera: orgs.primera_vegada, org: o.id, nom: o.nom, estat: o.estat, aturat: est.aturat, pausa: est.aturat || o.estat !== 'actiu',
      // La primera vegada el motor encara ensenya les regles de sèrie, però no s'han desat ni es desaran.
      regles: orgs.primera_vegada ? [] : o.regles_humanes,
      notes: mem.notes.map(n => ({ cru: n, id: n.clau, ti: titol(n.clau), x: n.valor, p: n.projecte || '', meva: n.autor === 'huma', a: n.autor, ll: n.nomes_lectura, arx: n.tier === 'archive', q: n.actualitzat || '' })),
      altres: delWs.filter(x => x.id !== o.id), quantes: orgs.notes || {}, ws, wsId, wsBuit: delWs.length === 0, tots: orgs.organismes,
      lim: (o.governanca && o.governanca.acces_assistents) || {},
      con: de(x => !!x.configurat || !!x.te_entrada), inst: de(x => !!x.instalat), hiHa: de(x => !!x.config_existeix), invalid: de(x => !!x.config_invalida),
      calRe: de(x => !!x.cal_reconnectar),
      llegit: de(x => x.ultima_lectura_memoria || ''), verif: de(x => x.estat === 'verificada'), copia: de(x => x.ultima_copia || ''),
      act: de(x => x.ultima_activitat || ''),
      parlat: com.assistents_verificats > 0, met, decisions: dec.decisions,
      pendents: est.aprovacions_pendents.filter(x => !x.aprovada), propostes: est.mcp ? [...est.mcp.propostes_pendents, ...est.mcp.propostes_recents] : [],
      casa: est.connexio_mcp.casa, con0: est.connexio_mcp, versio: est.versio, repos: ((est.auditoria || {}).repos || []).map(r => r.repo),
      execucio: o.execucio || null, execActives: !!(orgs.execucio_actives && orgs.execucio_actives[o.id]),
      onb, re: onb.reconnectar || [], claude: claudeProc, notesN: Math.max((mem.notes || []).length, (orgs.notes && orgs.notes[o.id]) || 0),
      expl, repl,
    };
    }
  } catch (e) {
    if (meu !== torn) return;
    if (!e.xarxa && !S) err = { on: 'tot', x: t('x.err') };
  }
  sincronitza();
  const ara = JSON.stringify([S, cam, off, err, Math.floor(Date.now() / 60000)]);
  if (ara !== signatura) { signatura = ara; if (pinta1) pinta(); }
}
const connectades = () => IAS.filter(i => S.con[i]);
const buit = () => !S.regles.length && !S.notes.length;

// ---------- onboarding v0.05.0 ----------
const CLAU_ONB = '9xadn_onboarding_completed';
const onbDesat = () => { try { return localStorage.getItem(CLAU_ONB) === '1'; } catch (_) { return false; } };
const desaOnbFet = () => { try { localStorage.setItem(CLAU_ONB, '1'); } catch (_) { /* sense localStorage */ } };
const esborraOnbFet = () => { try { localStorage.removeItem(CLAU_ONB); } catch (_) { /* sense localStorage */ } };
let cam = null, obPas = '', obText = null, obEx = 0, obDom = '', obIA = '', obErr = '', obPlantilla = '', obDiag = 0, obAntic = false, obTria = '', obCopiat = false;
const nou = o => ({ tipus: 'nou', pas: 1, ia: '', ex: 0, text: null, copiat: false, llegit: false, base: '', enrere: false, error: '', ...o });
const apexDom = s => {
  s = String(s || '').trim().toLowerCase().replace(/^https?:\/\//, '');
  const i = s.search(/[/:?#]/); if (i >= 0) s = s.slice(0, i);
  return s.replace(/\.$/, '').replace(/^www\./, '');
};
const enOnboarding = () => !!obPas || location.hash.slice(1) === 'primera-vegada';
function sincronitza() {
  if (!S) return;
  // Només es marca fet quan el motor ho diu i la persona no és dins la guia.
  if (S.onb && (S.onb.estat === 'completed' || S.onb.estat === 'skipped') && !enOnboarding()) desaOnbFet();
  const mapa = { tria: 'organisme', web: 'organisme', regla: 'organisme', permis: 'organisme', connecta: 'prova_ia', reinicia: 'prova_ia', prova: 'prova_ia', prova_ia: 'prova_ia', llegit: 'explora', organisme: 'organisme', explora: 'explora' };
  if (enOnboarding() || (S.onb && S.onb.obrir === 'onboarding' && !onbDesat()) || (S.onb && S.onb.estat === 'in_progress')) {
    const p = (S.onb && S.onb.pas) || 'organisme';
    if (!obPas) obPas = mapa[p] || 'organisme';
    // Una lectura MCP (dades_usades) no treu la persona del pas 2.
    if (S.onb && S.onb.estat === 'in_progress' && S.onb.pas && !obPas) obPas = mapa[S.onb.pas] || S.onb.pas;
    if (!['organisme', 'prova_ia', 'explora'].includes(obPas)) obPas = 'organisme';
    if (S.onb && S.onb.plantilla) obPlantilla = S.onb.plantilla;
    if (S.onb && S.onb.ia) obIA = S.onb.ia;
    if (!obTria) obTria = S.org || obPlantilla || 'multi-llm-context';
  } else obPas = '';
  if (cam && cam.tipus !== 'nou' && cam.pas === 3 && S.con[cam.ia] && S.verif[cam.ia]) cam.llegit = true;
}
const pendent = () => enOnboarding() || (S && S.onb && ((S.onb.obrir === 'onboarding' && !onbDesat()) || S.onb.estat === 'in_progress'));
function dedueix() { return null; }
const perConnectar = () => IAS.filter(i => (S.inst[i] || S.re.includes(i)) && !S.con[i]);
const iaDelPas = () => (obIA && (S.inst[obIA] || S.con[obIA] || S.re.includes(obIA) || (S.onb && S.onb.ia === obIA)) ? obIA : (S.onb && S.onb.ia) || perConnectar()[0] || connectades()[0] || '');
const pasGran = p => ({ organisme: 1, prova_ia: 2, explora: 3, tria: 1, web: 1, regla: 1, permis: 1, connecta: 2, reinicia: 2, prova: 2, llegit: 3 }[p] || 1);
const promptProva = () => t('ob.promptRead');
const llegitOnb = () => IAS.some(i => S.verif[i] || S.llegit[i]);
const promptsCasa = () => {
  const pl = (S.onb && S.onb.plantilla) || '', d = (S.onb && S.onb.domini) || '';
  if (pl === 'personal') return [t('ob.promptP'), t('ob.followP')];
  if (pl === 'google-ads-performance') return [t('ob.promptA'), t('ob.follow3')];
  if (pl === 'geo-entity-authority') return [d ? t('ob.promptG', { d }) : t('ob.prompt0'), t('ob.follow2')];
  return [d ? t('ob.prompt', { d }) : t('ob.prompt0'), t('ob.follow1')];
};

// ---------- què veu cada IA ----------
const politica = ia => ACCES.politica(S.lim, CLAU[ia]);
const com = (n, ia) => ia === 'tu' ? 'veu' : ACCES.lectura(n.cru, politica(ia));
const textCom = (x, ia) => ia === 'tu' ? [x] : ACCES.trossos(x, politica(ia)).map(q => q.tapa ? h('span', { class: 'tap' }, t(q.tapa === 'correu' ? 'see.email1' : 'see.amount1')) : q.x);
const linies = ia => S.notes.map(n => ia !== 'tu' && !S.con[ia] ? 'amaga' : com(n, ia));
const obert = ia => { const l = politica(ia); return !(l.projectes_permesos || []).length && !l.amaga_imports && !l.amaga_correus && l.nivell_maxim !== 'core'; };
const notesTotals = () => Math.max(S.notes.length, S.notesN || 0, (S.quantes && S.quantes[S.org]) || 0);
const textNotes = T => T === 1 ? t('see.notes1') : T ? t('see.notesN', { n: T }) : t('see.zeroX');
function frase(ia) {
  const n = linies(ia).filter(e => e !== 'amaga').length, T = notesTotals(), l = politica(ia);
  const am = [l.amaga_imports && t('see.amounts'), l.amaga_correus && t('see.emails')].filter(Boolean).join(', ');
  if (S.calRe[ia] || S.re.includes(ia)) return { gran: t('see.reconnect'), petit: t('see.reconnectX') };
  if (!S.con[ia]) return { gran: t(S.inst[ia] ? 'see.off' : 'x.absent'), petit: t('see.offX') };
  if (!S.verif[ia]) return { gran: t('see.zeroWait'), petit: textNotes(T) };
  if (!T) return { gran: t('see.zero'), petit: t('see.zeroX') };
  return { gran: n === T && T === 1 ? t('see.one') : n === T ? t('see.all', { t: T }) : n ? t('see.some', { n, t: T }) : t('see.none'), petit: am ? am[0].toUpperCase() + am.slice(1) : t('see.nothingHidden') };
}
const mini = (id, li) => organisme(id, li, { cls: 'mini', ajusta: 1 });
const dibIA = ia => organisme(S.org, linies(ia), { cls: 'mini' });

// ---------- hores ----------
const dataHora = q => new Date(q);
function fa(q) {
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

// ---------- estat de la pantalla ----------
let lent = 'tu', menu = '', ob = '', edita = null, regla = '', filtre = 'all', tancat = false, canviar = '', repo = false, resultatExec = null;
const mesTardExec = () => (S && S.onb && (S.onb.exec_amagat || S.onb.sense_web)) || (() => { try { return sessionStorage.getItem('9xadn_exec_later_' + (S && S.org)) === '1'; } catch (_) { return false; } })();
const desaMesTardExec = () => { try { sessionStorage.setItem('9xadn_exec_later_' + S.org, '1'); } catch (_) { /* sense sessionStorage */ } };
const avis = on => err && err.on === on ? h('p', { class: 'avis', role: 'alert' }, ic('no'), h('span', null, err.x)) : null;
const barraOff = () => off ? h('div', { class: 'falta', role: 'alert' }, p('', t('e.off'))) : null;

// ---------- estructura ----------
const NAV = [['inici', 'home'], ['memoria', 'memory'], ['explora', 'explore'], ['configuracio', 'settings']];
const SET_VISTES = ['configuracio', 'assistents', 'replica', 'activitat'];
const navOn = (v, on) => v === 'configuracio' ? SET_VISTES.includes(on) : on === v;
const nav = ([v, k], on) => h('button', { type: 'button', 'data-a': 'ves', 'data-v': v, 'aria-current': navOn(v, on) ? 'page' : null }, h('span', null, t('nav.' + k)));
const metr = classe => h('button', { type: 'button', class: 'int petit ' + classe, role: 'switch', 'aria-checked': S.met.activa, 'data-a': 'met', 'data-v': 'app', title: t('foot.metricsHelp'), disabled: S.met.bloquejada_env }, h('span', null, t('foot.metrics')), h('i'));
const versioPeu = () => h('p', { class: 'versio-peu petit suau' }, 'v' + (S.versio || '0.05.0'));
const botoPausa = classe => boto(classe, 'pausa', [h('span', null, t(S.pausa ? 'resume' : 'pause'))]);
const wsNom = () => ((S.ws && S.ws.workspaces) || []).find(w => w.id === S.wsId) || { id: 'personal', nom: t('ws.personal') };
const nOrgWs = () => (S.tots || []).filter(x => (x.workspace_id || 'personal') === S.wsId).length;
const triaWs = () => h('div', { class: 'menu mq' }, ((S.ws && S.ws.workspaces) || []).map(w => boto(null, 'wsusa', w.nom, w.id)), boto(null, 'wsnou', t('ws.new')), boto(null, 'wsren', t('ws.rename')), S.wsId === 'personal' ? null : boto('per', 'wsdel', t('ws.delete')));
const triaOrg = () => h('div', { class: 'menu mq' }, S.altres.map(o => boto(null, 'orgusa', o.nom, o.id)), boto(null, 'orgnou', t('org.new')), S.org && ((S.ws && S.ws.workspaces) || []).length > 1 ? boto(null, 'wsmou', t('ws.move')) : null, boto(null, 'ves', t('set.manage'), 'configuracio'));
const iasPeu = () => { const n = connectades().map(i => i === 'claude' ? 'Claude' : 'Grok Build'); return n.length ? n.join(' · ') : t('foot.noAI'); };
const barra = on => h('aside', { class: 'barra' },
  h('div', { class: 'qui-w' }, h('button', { type: 'button', class: 'ws-lab', 'data-a': 'menu', 'data-v': 'ws', 'aria-expanded': menu === 'ws' },
    h('span', { class: 'sr' }, t('ws.label') + ': '), wsNom().nom), menu === 'ws' ? triaWs() : null),
  h('div', { class: 'qui-o' }, h('button', { type: 'button', class: 'org-sw', 'data-a': 'menu', 'data-v': 'org', 'aria-expanded': menu === 'org' },
    h('span', { class: 'sr' }, t('org.label') + ': '), h('b', null, S.nom || t('ws.empty')), h('span', { 'aria-hidden': 'true' }, ' ⌄')), menu === 'org' ? triaOrg() : null),
  h('nav', { class: 'nav', 'aria-label': '9xADN' }, NAV.map(n => nav(n, on))),
  h('div', { class: 'peu' }, h('p', { class: 'peu-ia petit' }, h('span', { class: 'punt' + (connectades().length ? '' : ' off') }), iasPeu()), versioPeu()));
const pag = (on, ...cos) => h('div', { class: 'app' }, barra(on), h('main', { class: 'pag' + (on === 'inici' ? ' inici' : ''), id: 'cont' }, barraOff(), avis('barra'), h('div', { class: on === 'inici' ? 'llen' : 'pag-cos' }, cos)));
const falta = () => null;
const cap = (k, dreta) => [falta(), h('div', { class: 'cap' }, h('div', null, h1(t('h.' + k)), p('suau', t('sub.' + k))), dreta)];

function model() {
  const peca = (k, ...fig) => h('div', { class: 'peca' }, h('div', { class: 'fig' }, fig), h('div', null, h('b', null, t('m.' + k)), h('span', null, t(`m.${k}X`))));
  const nus = k => h('div', { class: 'nus' }, nodeSVG('svg', { viewBox: '0 0 64 16', 'aria-hidden': 'true' }, nodeSVG('path', { d: 'M2 8h60M8 2 2 8l6 6M56 2l6 6-6 6' })), h('span', null, t('m.' + k)));
  return h('div', { class: 'model' }, peca('ai', h('span', { class: 'mono' }, 'C'), h('span', { class: 'mono' }, 'G')), nus('l1'), peca('org', mini(S.org, linies('tu'))), nus('l2'), peca('you', h('span', { class: 'mono tu' }, ic('tu'))));
}

// ---------- inici ----------
// Primer les peticions de les IA, de la més antiga a la més nova; després la resta.
function peticions() {
  const ia = S.pendents.filter(x => x.mcp).sort((a, b) => dataHora(a.mcp.creada) - dataHora(b.mcp.creada));
  return [...ia, ...S.pendents.filter(x => !x.mcp)];
}
// Només si la petició és d'aquest organisme i el recurs és exactament una nota. No s'endevina mai.
const notaDe = m => (m.organisme_id || 'multi-llm-context') === S.org && m.recurs ? S.notes.find(n => n.id === m.recurs) : undefined;
const mes = n => n > 1 ? p('petit', t('e.more', { n: n - 1 })) : null;
const motiuExec = e => {
  const c = (e && (e.error || e.estat)) || '';
  return t(({ obsoleta: 'x.errObsolete', capacitats_inactives: 'x.errInactive', sha256_no_coincideix: 'x.errHash', contradiccio_detectada: 'x.errGuardian', secret_detectat: 'x.errSecret', formula_csv: 'x.errFormula', organisme_no_actiu: 'x.errPaused', aturat_pel_propietari: 'x.errStop', execucio_interrompuda: 'x.errInterrupted', fallida_interrompuda: 'x.errInterrupted' })[c] || (e && e.estat === 'obsoleta' ? 'x.errObsolete' : 'x.errGeneric'));
};
const fmtExec = f => t(({ google_ads_negatives_csv: 'x.fmtNeg', google_ads_bid_changes_csv: 'x.fmtBid', seo_redirect_map_csv: 'x.fmtSEO', json_evidencia: 'x.fmtJSON' })[f] || 'x.fmtJSON');
const insExec = x => t(({ meta: 'x.inMeta', canonical: 'x.inCanon', jsonld: 'x.inJSON', robots: 'x.inRobots', sitemap: 'x.inMap', llms: 'x.inLLMs', redireccions: 'x.inRedir' })[x] || 'x.inMeta');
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
function campResultat() {
  const e = resultatExec, fet = e && e.estat === 'feta';
  const rel = e && e.fitxer, ple = e && (e.fitxer_complet || e.fitxer);
  return ['decideix', h1(fet ? (e.clau ? t('home.doneNote', { k: e.clau }) : t('home.doneFile', { p: rel || '' })) : h1Resultat(e)),
    !fet ? p('', motiuExec(e)) : rel && !e.clau ? p('petit cami', rel) : null,
    accions(ple && fet && !e.clau ? boto('sec', 'copiacami', t('home.copyPath'), ple) : null, boto('pri', 'segueix', t('home.continue')))];
}
const h1Resultat = e => e && e.estat === 'obsoleta' ? t('home.obsolete') : t('home.failed');
function campInici() {
  if (S.wsBuit) return ['calma', h1(t('ws.emptyTitle')), p('', t('ws.emptyText')), accions(boto('pri', 'orgnou', t('ws.createHere')))];
  if (resultatExec) return campResultat();
  if (S.pausa) return ['atur', h1(t('home.paused')), p('', t('home.pausedText')), S.aturat ? p('', t('x.pOld')) : null, accions(boto('pri', 'pausa', t('resume')))];
  if (canviar && S.notes.some(n => n.id === canviar)) return ['', h1(t('home.yes')), p('', t('home.yesText')), accions(boto('pri', 'obrenota', t('home.openNote'), canviar))];
  if (S.onb && S.onb.pas_que_falta && !S.onb.pas_amagat) {
    const falta = S.onb.pas_que_falta;
    return ['calma', h1(t(falta === 'prova' ? 'ob.missT' : 'ob.missC')), accions(boto('pri', 'repren', t('ob.cont')), boto('txt', 'amagapas', t('ob.hide')))];
  }
  const pendent = peticions().length;
  return ['calma', h1(S.nom), p('petit suau punt' + (S.pausa ? ' off' : ''), t(S.pausa ? 'org.off' : 'org.on')),
    accions(pendent ? boto('pri', 'revisa', t('home.review')) : boto('pri', 'explara', t('home.exploreNow')), boto('txt', 'menu', t('home.switch'), 'org'))];
}
function cartaExec(potPri) {
  if (!S.execucio || S.execActives || mesTardExec()) return null;
  const e = S.execucio, pri = potPri;
  return h('section', { class: 'bloc ex-card' }, h('h2', null, t('home.exAsk')), p('', t('home.exOn')),
    e.dominis_autoritzats && e.dominis_autoritzats.length ? p('petit', `${t('set.domains')}: ${e.dominis_autoritzats.join(', ')}`) : null,
    (e.comprovacions || []).length ? p('petit', `${t('set.checks')}: ${(e.comprovacions || []).map(c => `${c.id} (${c.url})`).join(' · ')}`) : null,
    (e.accions || []).length ? p('petit', `${t('set.actions')}: ${(e.accions || []).map(a => a.tipus === 'aplica_nota' ? t('x.actNote') : t('x.actExport')).join(' · ')}`) : null,
    avis('exec'), accions(boto(pri ? 'pri' : 'sec', 'execact', t('home.activate')), boto('txt', 'execlater', t('home.later'))));
}
function cartesResum() {
  const T = notesTotals(), x = S.expl || {}, r = S.repl || {}, disp = (r.dispositius || []).filter(d => d.autoritzat !== false), conf = (r.conflictes || []).length;
  const carta = (ves, tit, ...lin) => h('button', { type: 'button', class: 'resum-c', 'data-a': 'ves', 'data-v': ves }, h('b', null, t(tit)), ...lin);
  return h('div', { class: 'resum' },
    carta('memoria', 'home.cardRules', p('petit', `${S.regles.length === 1 ? t('home.rule1') : t('home.rulesC', { r: S.regles.length })} · ${T === 1 ? t('home.note1') : T ? t('home.notesC', { n: T }) : t('home.notes0')}`)),
    carta('explora', 'home.cardExplore', p('petit', t(x.activa ? 'home.exploreOn' : 'home.exploreOff')),
      p('petit suau', x.darrera_execucio ? t('home.exploreLast', { q: fa(x.darrera_execucio) }) : t('home.exploreNever')),
      x.canvis_pendents ? p('petit', t('set.exploreChanges', { n: x.canvis_pendents })) : null),
    carta('replica', 'home.cardReplica', p('petit', t(r.carpeta ? 'home.replicaOn' : 'home.replicaOff')),
      p('petit suau', disp.length === 1 ? t('home.replicaDev1') : disp.length ? t('home.replicaDev', { n: disp.length }) : t('home.replicaDev0')),
      p('petit suau', conf === 1 ? t('home.replicaConflict1') : conf ? t('home.replicaConflict', { n: conf }) : t('home.replicaOk'))));
}
function subInici() {
  const r = S.regles.length, n = notesTotals();
  const rs = r === 1 ? t('home.rule1') : t('home.rulesC', { r });
  const ns = n === 1 ? t('home.note1') : n ? t('home.notesC', { n }) : t('home.notes0');
  return t('home.sub', { s: t(S.pausa ? 'org.off' : 'org.on'), r: rs, n: ns });
}
function quanMem(q) {
  if (!q) return '';
  const d = dia(q), avui = dia(Date.now()), ahir = new Date(avui); ahir.setDate(ahir.getDate() - 1);
  return d === avui ? hora(q) : d === ahir.getTime() ? t('act.yesterday') : fa(q);
}
function filaMem(n) {
  return h('div', { class: 'mem-f' }, h('p', null, n.x || n.ti), h('span', { class: 'petit suau' }, `${nomMem(n.a)}${n.q ? ' · ' + quanMem(n.q) : ''}`));
}
function cartaPendent() {
  const pets = peticions(), pet = pets[0];
  if (!pet) return null;
  const tit = pet.mcp ? pet.mcp.resum : (pet.fitxers ? t('x.files', { n: pet.fitxers.fitxers }) : t('x.tec'));
  return h('section', { class: 'pend', id: 'aprov' },
    p('petit suau', t('home.pending')),
    h('h2', null, tit),
    p('petit suau', t('home.pendingX')),
    h('div', { class: 'pend-a' },
      pet.mcp ? boto('pri', 'aprova', t('home.approve'), pet.id) : boto('pri', 'tecnic', t('x.openTec')),
      pet.mcp ? boto('txt', 'rebutja', t('home.reject'), pet.id) : null,
      boto('txt quiet', 'detallp', t('home.details'), pet.id)));
}
function inici() {
  if (S.wsBuit) return pag('inici', h1(t('ws.emptyTitle')), p('', t('ws.emptyText')), accions(boto('pri', 'orgnou', t('ws.createHere'))));
  if (resultatExec) { const [, ...cos] = campResultat(); return pag('inici', ...cos); }
  if (S.pausa) return pag('inici', h1(t('home.paused')), p('', t('home.pausedText')), S.aturat ? p('', t('x.pOld')) : null, accions(boto('pri', 'pausa', t('resume'))));
  if (canviar && S.notes.some(n => n.id === canviar)) return pag('inici', h1(t('home.yes')), p('', t('home.yesText')), accions(boto('pri', 'obrenota', t('home.openNote'), canviar)));
  const recents = [...S.notes].sort((a, b) => dataHora(b.q || 0) - dataHora(a.q || 0)).slice(0, 6);
  return pag('inici',
    h('div', { class: 'cap-i' }, h('div', null, h1(S.nom), p('petit suau', subInici())), boto('pri', 'explara', t('home.exploreNow'))),
    avis('expl'),
    cartaPendent(),
    cartaExec(true),
    h('section', { class: 'mem-r' }, h('h2', null, t('home.recentMem')),
      recents.length ? recents.map(filaMem) : p('petit suau', t('home.addNote')),
      h('p', { class: 'mem-all' }, boto('txt quiet', 'ves', t('home.viewAllMem'), 'memoria'))));
}
function campDecideixPendent() {
  const pets = peticions(), pet = pets[0];
  if (!pet) return null;
  if (!pet.mcp) return h('div', null, h1(pet.fitxers ? t('x.files', { n: pet.fitxers.fitxers }) : t('x.tec')), accions(boto('pri', 'tecnic', t('x.openTec'))), mes(pets.length));
  const m = pet.mcp, ia = nomIA(m.agent), n = notaDe(m), ev = m.evidencies || [], ex = m.execucio;
  return h('div', { class: 'camp decideix' }, h('div', { class: 'diu' }, p('gran', h('b', null, t('home.asks', { ia }))), h1(m.resum),
    detallExec(ex),
    !ex && (n || m.recurs || ev.length) ? h('dl', null, n ? h('div', null, h('dt', null, t('home.now')), h('dd', null, n.x)) : m.recurs ? h('div', null, h('dt', null, t('x.about')), h('dd', null, m.recurs)) : null, ev.length ? h('div', null, h('dt', null, t('home.why')), h('dd', null, t('x.looked', { x: ev.join(' · ') }))) : null) : (ev.length ? h('dl', null, h('div', null, h('dt', null, t('home.why')), h('dd', null, t('x.looked', { x: ev.join(' · ') })))) : null),
    h('div', { class: 'dues' },
      h('div', null, boto('pri', 'aprova', t('home.approve'), pet.id, { 'aria-describedby': 'q-si' }), h('p', { class: 'petit', id: 'q-si' }, t(ex ? 'x.yesExec' : n && n.ll ? 'x.yesNote' : 'x.yes', { ia }))),
      h('div', null, boto('sec', 'rebutja', t('home.reject'), pet.id, { 'aria-describedby': 'q-no' }), h('p', { class: 'petit', id: 'q-no' }, t(n && !ex ? 'home.ifNo' : 'x.no', { ia })))),
    h('label', { class: 'recons' }, t('x.reconsider'), h('input', { id: 'q-re', maxlength: 300, 'data-per': pet.id, autocomplete: 'off', placeholder: t('x.reconsiderX') })),
    h('details', { class: 'mes', id: 'q-tot' }, h('summary', null, t('x.full')), h('dl', null, [['x.fullA', m.accio], ['x.fullR', m.recurs], ['x.fullT', m.creada && `${nomDia(dia(m.creada))}, ${hora(m.creada)}`]].map(([k, v]) => v ? h('div', null, h('dt', null, t(k)), h('dd', null, v)) : null))),
    avis('camp'), mes(pets.length)));
}
// La fila d'una IA. Si no hi és ni està connectada, no hi ha res a prémer.
function filaIA(ia, nom, accio, mesA, classe) {
  const f = frase(ia), re = S.calRe[ia] || S.re.includes(ia), on = S.con[ia] && !re, pot = on || re || S.inst[ia];
  const cos = [dibIA(ia), h('span', null, h(nom, nom === 'b' ? { class: 'nom' } : null, NOM[ia]), h('span', null, f.gran), h('br'), h('span', { class: 'suau' }, f.petit))];
  if (!pot) return h('div', { class: 'fila off fixa' }, cos);
  if (re) return h('div', { class: 'fila' }, cos, boto('sec petit-b', 'reconn', t('see.reB'), ia));
  return h('button', { type: 'button', class: 'fila' + (on ? '' : ' off'), 'data-a': on ? accio || 'limita' : 'afegeix', 'data-v': ia, 'data-ull': on && !accio ? ia : null, ...mesA }, cos, h('span', { class: 'txt' }, t(on ? 'see.change' : 'see.connect'), classe));
}

function barraOnb() {
  return h('header', { class: 'onb-cap' },
    h('div', { class: 'marca' }, '9xADN'),
    h('div', { class: 'onb-dreta' },
      h('div', { class: 'lang-q', role: 'group', 'aria-label': t('set.lang') }, ['en', 'ca', 'es'].map(l => boto(L === l ? 'on' : null, 'llengua', l.toUpperCase(), l, { lang: l, 'aria-pressed': L === l }))),
      boto('txt quiet', 'obsalta', t('ob.skipTop'))));
}
function cami() {
  const n = pasGran(obPas), T = (k, v) => h1(t(k, v), 'c-t');
  const tria = (id, nom) => h('button', { type: 'button', class: 'tria-o' + (obTria === id ? ' on' : ''), 'data-a': 'obmarca', 'data-v': id, 'aria-pressed': obTria === id }, nom);
  const existents = (S.tots || []).filter(o => (o.workspace_id || 'personal') === (S.wsId || 'personal'));
  const connectaBtns = IAS.filter(i => S.inst[i] || S.re.includes(i) || S.con[i]).map(i => S.con[i] ? null : boto('sec', 'obcon', t('see.connect') + ' ' + NOM[i], i));
  const cos = {
    organisme: () => [p('petit suau pas-n', t('ob.stepOf', { n: 1 })), T('ob.s1'), p('suau', t('ob.s1X')),
      h('div', { class: 'tries' },
        existents.length ? existents.map(o => tria(o.id, o.nom)) : null,
        existents.some(o => o.id === 'multi-llm-context' || o.plantilla_origen === 'multi-llm-context') ? null : tria('multi-llm-context', t('ob.pickMulti')),
        tria('digital-defense-explorer', t('ob.pickDef')),
        tria('google-ads-performance', t('ob.pickAds'))),
      avis('c1'), accions(boto('pri', 'obcontinua', t('ob.cont')))],
    prova_ia: () => [p('petit suau pas-n', t('ob.stepOf', { n: 2 })), T('ob.s2'),
      connectades().length ? p('suau', t('ob.s2On', { n: S.nom })) : p('suau', t('ob.s2X')),
      !connectades().length ? h('div', { class: 'accions' }, connectaBtns.length ? connectaBtns : [h('a', { href: 'https://claude.ai/download', target: '_blank', rel: 'noopener noreferrer' }, t('ob.dlC')), h('a', { href: 'https://grok.com', target: '_blank', rel: 'noopener noreferrer' }, t('ob.dlG'))]) : (connectaBtns.filter(Boolean).length ? h('div', { class: 'accions' }, connectaBtns) : null),
      h('div', { class: 'prompt-c' }, h('p', { class: 'cita', id: 'c-q' }, promptProva()), boto('pri', 'obcopia', obCopiat ? t('copied') : t('ob.copyNow'))),
      h('div', { class: 'ob-peu' },
        h('p', { class: 'espera' + (llegitOnb() ? ' ok' : ''), role: 'status' }, llegitOnb() ? ('✓ ' + t('ob.readOk')) : t('ob.waitRead')),
        boto('txt quiet', 'obpas3', t('ob.next')))],
    explora: () => [p('petit suau pas-n', t('ob.stepOf', { n: 3 })), T('ob.s3'), p('suau', t('ob.s3X')),
      avis('expl'), accions(boto('pri', 'obexpl', t('ob.exploreNow')), boto('txt quiet', 'obfi', t('ob.goHome')))],
  }[obPas] || (() => [T('ob.s1')]);
  return h('div', { class: 'una' }, barraOnb(), h('section', { class: 'cosa', 'aria-live': 'polite' }, cos()), h('p', { class: 'sr' }, t('ob.stepOf', { n })));
}
function primera() {
  return h('main', { class: 'prim', id: 'cont' }, barraOff(), cami());
}

// ---------- memòria ----------
const camp = (id, per, etiqueta, valor, files, mesA) => h('label', null, etiqueta, files ? h('textarea', { id, rows: files, required: true, 'data-per': per, value: valor, ...mesA }) : h('input', { id, required: true, 'data-per': per, value: valor, ...mesA }));
function formRegla(r) {
  return h('li', null, h('form', { class: 'edit', 'data-r': r.id }, camp('e-r', r.id, t('mem.ruleText'), r.regla, 2, { placeholder: t('ext.0'), maxlength: 500 }), avis('regla'),
    accions(h('button', { class: 'pri clar' }, t('mem.save')), boto('txt', 'cancel', t('mem.cancel')), r.regla ? boto('txt', 'treuregla', t('mem.delete'), r.id) : null)));
}
const textRegla = r => h('span', null, r.titol ? h('b', null, r.titol) : null, r.regla, r.excepcio ? h('small', null, r.excepcio) : null);
function formNota(n) {
  return h('li', { class: 'nota' }, h('form', { class: 'edit', 'data-f': n.id }, camp('e-ti', n.id, t('mem.newTitle'), n.ti, 0, { maxlength: 100 }), camp('e-x', n.id, t('mem.newText'), n.x, 3),
    // Un criteri estructurat ja porta el projecte dins del text, i mana el text.
    /^\s*9xADN criteri/.test(n.x) ? null : h('label', null, t('x.proj'), h('input', { id: 'e-pr', list: 'e-pl', 'data-per': n.id, value: n.p || '', maxlength: 100, 'aria-describedby': 'e-pa', autocomplete: 'off' }), h('small', { id: 'e-pa' }, t('x.projX')), h('datalist', { id: 'e-pl' }, projectes({}).map(x => h('option', { value: x })))), avis('nota'),
    accions(h('button', { class: 'pri' }, t('mem.save')), boto('txt', 'cancel', t('mem.cancel')))));
}
function fitxa(n) {
  if (edita === n.id) return formNota(n);
  const e = com(n, lent), on = ob === n.id;
  const cos = [h('b', null, e === 'amaga' ? n.ti : textCom(n.ti, lent)), h('span', { class: 'cosn' }, e === 'amaga' ? t('mem.hidden', { ia: NOM[lent] }) : textCom(n.x, lent))];
  if (lent !== 'tu') return h('li', { class: 'nota' + (e === 'amaga' ? ' no' : '') }, h('div', { class: 'nf' }, cos));
  return h('li', { class: 'nota' }, h('button', { type: 'button', class: 'nf', 'data-a': 'mostra', 'data-v': n.id, 'aria-expanded': on }, cos, ic('avall')),
    on ? h('div', { class: 'detall' }, p('petit suau', `${t('mem.by', { q: n.meva ? t('mem.me') : nomIA(n.a) })}. ${t(n.ll ? 'mem.locked' : 'mem.open')}.${n.arx ? ` ${t('mem.archived')}.` : ''}`),
      accions(boto('sec', 'edita', t('mem.edit'), n.id), n.ll ? null : boto('txt', 'protegeix', t('mem.lock'), n.id), boto('txt', 'versions', t('mem.history'), n.id), n.arx ? null : boto('txt', 'arxiva', t('mem.archive'), n.id), boto('txt per', 'esborra', t('mem.delete'), n.id)), avis('n:' + n.id)) : null);
}
const NOVA = ' nova'; // cap clau no comença amb un espai
function buitWs() {
  return pag(vist() === 'explora' ? 'explora' : 'memoria', cap(vist() === 'explora' ? 'explore' : 'memory'),
    h('section', { class: 'camp calma' }, h('div', { class: 'diu' }, h1(t('ws.emptyTitle')), p('', t('ws.emptyText')), accions(boto('pri', 'orgnou', t('ws.createHere'))))));
}
function memoria() {
  if (S.wsBuit) return buitWs();
  const lents = ['tu', ...connectades()]; if (!lents.includes(lent)) lent = 'tu';
  const g = new Map();
  S.notes.forEach(n => { const k = ACCES.norma(n.p); if (!g.has(k)) g.set(k, { nom: n.p, ns: [] }); g.get(k).ns.push(n); });
  return pag('memoria', cap('memory', boto(edita !== null || regla ? 'sec' : 'pri', 'nova', t('home.write'))),
    h('section', { class: 'nucli-r' }, h('h2', null, t('mem.rules')), p('suau', t('mem.rulesSub')),
      h('ol', null, S.regles.map(r => regla === r.id ? formRegla(r) : h('li', null, textRegla(r), boto('txt', 'regla', t('mem.edit'), r.id, { 'aria-label': `${t('mem.edit')}: ${r.regla}` }))), regla === NOVA ? formRegla({ id: NOVA, regla: '' }) : null),
      regla ? null : boto('txt', 'novaregla', [ic('mesu'), t('mem.addRule')])),
    h('section', { class: 'bloc' }, h('div', { class: 'cap' }, h('div', null, h('h2', null, t('mem.notes')), p('suau', t('mem.notesSub'))),
      lents.length > 1 && S.notes.length ? h('div', { class: 'lents' }, h('span', { class: 'petit suau', id: 'lb' }, t('mem.as')), h('div', { class: 'seg', role: 'group', 'aria-labelledby': 'lb' }, lents.map(i => boto(null, 'lent', i === 'tu' ? t('mem.you') : NOM[i], i, { 'aria-pressed': lent === i })))) : null),
      avis('notes'), edita === NOVA ? h('ul', null, formNota({ id: NOVA, ti: '', x: '' })) : null,
      S.notes.length || edita === NOVA ? null : p('buit', t('mem.zero')),
      [...g.values()].map(({ nom, ns }) => [h('h3', { class: 'grup' }, nom || t('mem.noProject')), h('ul', null, ns.map(fitxa))])));
}

// ---------- assistents ----------
function projectes(l) {
  const m = new Map();
  for (const x of [...S.notes.map(n => n.p), ...(l.projectes_permesos || [])]) if (ACCES.norma(x) && !m.has(ACCES.norma(x))) m.set(ACCES.norma(x), x);
  return [...m.values()];
}
function assistents() {
  return pag('configuracio', cap('ai'), IAS.map(ia => {
    const con = S.con[ia], on = con && ob === ia, l = politica(ia), triats = (l.projectes_permesos || []).map(ACCES.norma), P = projectes(l), ex = S.notes.find(n => com(n, ia) === 'tapa');
    const sw = (k, txt, v) => h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': v, 'data-a': 'lim', 'data-i': ia, 'data-v': k }, h('span', null, t(txt)), h('i'));
    const xip = (v, x, sel) => h('button', { type: 'button', class: 'xip', 'data-a': 'proj', 'data-i': ia, 'data-v': v, 'aria-pressed': sel }, x);
    return h('section', { class: 'ia' }, con ? filaIA(ia, 'b', 'mostra', { 'aria-expanded': on }, ic('avall')) : filaIA(ia, 'b'), avis('ia-' + ia),
      on ? h('div', { class: 'lim' },
        P.length ? [h('h2', null, t('ai.projects')), h('div', { class: 'xips' }, xip('', t('ai.allProjects'), !triats.length), P.map(x => xip(x, x, triats.includes(ACCES.norma(x))))), triats.length ? p('petit suau', t('ai.noProjectHint')) : null] : null,
        h('h2', null, t('ai.hide')), sw('amaga_imports', 'ai.hideAmounts', !!l.amaga_imports), l.amaga_imports ? p('petit suau', t('x.amtX')) : null, sw('amaga_correus', 'ai.hideEmails', !!l.amaga_correus), sw('nivell_maxim', 'ai.hideArchive', l.nivell_maxim === 'core'),
        ex ? h('div', { class: 'exemple' }, p('petit suau', t('ai.example')), p('cosn', textCom(ex.x, ia))) : null,
        h('div', { class: 'mant' }, p('petit suau punt', S.llegit[ia] ? `${t('ai.connected')}, ${t('ai.read', { q: fa(S.llegit[ia]) })}` : t('ai.never').replace(/^./, x => x.toUpperCase())), boto('txt', 'prova', t('ai.again'), ia), boto('txt', 'desconnecta', t('ai.off'), ia))) : null);
  }), h('div', { class: 'peus' }, p('petit suau', t('ai.always')), p('petit suau', t('ai.scope')), IAS.every(i => S.con[i]) || !perConnectar().length ? boto('txt', 'altraia', [ic('mesu'), t('ai.add')]) : null));
}

// ---------- activitat ----------
// Un codi sense frase no es mostra. Les propostes surten de mcp, que en té el resum.
const CLAU_DETALL = 'key ';
function fetDe(d) {
  const ia = nomReg(d.agent), junta = `${ia} ${dia(d.quan)} ${dataHora(d.quan).getHours()}`, f = (classe, i, k, sub) => ({ classe, i, quan: d.quan, t: t(k, { ia }), sub });
  if (d.eina === '9x_memoria_llegeix' && d.resultat === 'permes') {
    // El motor deixa també una entrada sense nom per cada lectura: no es mostra.
    if (!d.agent) return null;
    if (d.regla !== 'lectura_filtrada') return { ...f('', 'ull', 'act.read'), junta };
    const o = /notes_omeses=(\d+)/.exec(d.detall), c = /camps_redactats=(\d+)/.exec(d.detall);
    return { ...f('', 'ull', 'act.readLimited', t('x.lim', { o: o ? o[1] : 0, c: c ? c[1] : 0 })), junta };
  }
  if (d.eina !== '9x_memoria_desa') return null;
  if (d.resultat === 'permes') return f('', 'llapis', 'act.saved', (d.detall || '').startsWith(CLAU_DETALL) ? titol(d.detall.slice(CLAU_DETALL.length)) : '');
  if (d.regla === 'regla_read_only') return f('atu', 'pany', 'act.blocked', t('act.blockedSub'));
  if (d.regla === 'secret_detectat') return f('atu', 'clau', 'act.secret', t('act.secretSub'));
  return null;
}
function fets() {
  const r = S.decisions.map(fetDe).filter(Boolean);
  for (const x of S.propostes) {
    if ((x.organisme_id || 'multi-llm-context') !== S.org || !x.creada) continue;
    const ia = nomReg(x.agent), decidit = { aprovada: 'act.approved', feta: 'act.approved', denegada: 'x.denied', caducada: 'x.denied' }[x.estat];
    // Pausar totes les IA també deixa denegat tot el que era pendent o aprovat, i el motor no ho
    // distingeix d'un rebuig: per això la frase no diu qui ho ha tancat.
    // El motor no diu quan s'ha decidit: la decisió surt sense hora, just damunt de la petició.
    if (decidit) r.push({ classe: x.estat === 'caducada' ? '' : 'meu', i: decidit === 'act.approved' ? 'fet' : 'no', quan: x.creada, senseHora: true, t: t(decidit, { ia }), sub: x.resum });
    r.push({ classe: '', i: 'ma', quan: x.creada, t: t('act.asked', { ia }), sub: x.resum });
  }
  r.sort((a, b) => dataHora(b.quan) - dataHora(a.quan));
  // Les lectures d'una IA surten un cop per hora, la més nova i sense recompte: el motor
  // anota cada lectura amb límits, però només una per hora de les que no en tenen.
  const hores = new Set();
  return r.filter(x => !x.junta || (!hores.has(x.junta) && hores.add(x.junta)));
}
function activitat() {
  const tots = fets(), passa = x => filtre === 'all' || tots.length < 5 || x.classe === (filtre === 'stopped' ? 'atu' : 'meu'), dies = new Map();
  tots.filter(passa).forEach(x => { const d = dia(x.quan); if (!dies.has(d)) dies.set(d, []); dies.get(d).push(x); });
  const fet = x => h('article', { class: 'fet-a ' + x.classe }, h('span', { class: 'bol' }, ic(x.i)), h('div', null, h('h3', null, x.t), x.sub ? p('suau', x.sub) : null), h('time', { datetime: x.quan }, x.senseHora ? '' : hora(x.quan)));
  return pag('configuracio', cap('activity', tots.length < 5 ? null : h('div', { class: 'seg', role: 'group', 'aria-label': t('nav.activity') }, ['all', 'stopped', 'yours'].map(x => boto(null, 'filtre', t('act.' + x) + (x === 'stopped' ? ' ' + tots.filter(f => f.classe === 'atu').length : ''), x, { 'aria-pressed': filtre === x })))),
    dies.size ? [...dies].map(([d, l]) => h('section', null, h('h2', { class: 'grup' }, nomDia(d)), l.map(fet))) : p('', t('act.none')));
}

// ---------- configuració ----------
const jsonMCP = () => JSON.stringify({ mcpServers: { '9xadn': { command: S.con0.executable, args: S.con0.arguments } } }, null, 2);
function configuracio() {
  const fila = (o, viu) => {
    const k = 'o:' + o.id;
    const accionsOrg = viu ? [boto(null, 'pausa', t(S.pausa ? 'resume' : 'set.pause'))]
      : [o.estat === 'pausat' ? boto(null, 'orgestat', t('resume'), o.id, { 'data-i': 'actiu' }) : o.estat === 'actiu' ? boto(null, 'orgestat', t('set.pause'), o.id, { 'data-i': 'pausat' }) : null,
        boto(null, 'orgestat', t(o.estat === 'hibernat' ? 'set.wake' : 'set.hib'), o.id, { 'data-i': o.estat === 'hibernat' ? 'actiu' : 'hibernat' })];
    return h('li', { class: 'org-f' }, mini(o.id, Array(viu ? S.notes.length : S.quantes[o.id] || 0).fill('veu')),
      h('div', null, h('h3', null, o.nom), p('petit suau' + (viu ? ' punt' : ''), t(viu ? 'set.inuse' : 'set.' + o.estat)), p('petit suau', t('set.count', { r: o.regles.length, n: viu ? S.notes.length : S.quantes[o.id] ?? '?' }))),
      viu ? null : boto('txt', 'orgusa', t('set.use'), o.id),
      h('div', { class: 'amb' }, h('button', { type: 'button', class: 'icb', 'data-a': 'menu', 'data-v': k, 'aria-expanded': menu === k, 'aria-label': `${t('mem.more')}: ${o.nom}` }, ic('mes')),
        menu === k ? h('div', { class: 'menu' }, accionsOrg, boto(null, 'orgnom', t('x.ren'), o.id), boto(null, 'baixa', t('set.export'), o.id), viu ? null : boto('per', 'orgdel', t('mem.delete'), o.id)) : null));
  };
  const opc = (a, b, c) => h('div', { class: 'opc' }, h('div', null, h('h3', null, a), b ? (typeof b === 'string' ? p('petit suau', b) : b) : null), c);
  const cop = (v, x) => boto('txt', 'copia', [ic('copia'), x || t('set.path')], v);
  const grup = (k, hk, ara, x, cos) => h('section', { class: 'grup-c' }, h('h2', null, h('button', { type: 'button', 'data-a': 'mostra', 'data-v': k, 'aria-expanded': ob === k }, h('span', null, t(hk), h('small', null, ara)), ic('avall'))), ob === k ? h('div', { class: 'dins' }, x ? p('suau', t(x)) : null, avis(k), cos()) : null);
  const blocExec = () => {
    const e = S.execucio;
    return h('div', { class: 'ex-set' }, h('h3', null, t('set.exec')), p('petit suau', t('set.execX')),
      h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': S.execActives, 'data-a': 'execsw' }, h('span', null, t(S.execActives ? 'set.execOn' : 'set.execOff')), h('i')),
      e.dominis_autoritzats && e.dominis_autoritzats.length ? h('div', null, h('b', null, t('set.domains')), p('petit', e.dominis_autoritzats.join(', '))) : null,
      (e.comprovacions || []).length ? h('div', null, h('b', null, t('set.checks')), h('ul', { class: 'ex-ll' }, e.comprovacions.map(c => h('li', null, `${c.id}: ${t('x.checkHttp')} ${c.url}`, p('petit suau', (c.inclou || []).map(insExec).join(', ')))))) : null,
      (e.accions || []).length ? h('div', null, h('b', null, t('set.actions')), h('ul', { class: 'ex-ll' }, e.accions.map(a => h('li', null, a.tipus === 'aplica_nota' ? t('x.actNote') : `${t('x.actExport')} (${fmtExec(a.format)})`)))) : null);
  };
  return pag('configuracio', cap('settings'),
    h('div', { class: 'set-top' }, metr('')),
    h('div', { class: 'set-ll' },
      boto('txt', 'ves', t('set.ais'), 'assistents'),
      boto('txt', 'ves', t('set.repl'), 'replica'),
      boto('txt', 'ves', t('set.act'), 'activitat'),
      botoPausa('txt'),
      boto('txt', 'com', t('set.help')),
      boto('txt', 'repeteix', t('set.redo'))),
    h('div', { class: 'seg', role: 'group', 'aria-label': t('set.lang') }, [['en', 'English'], ['ca', 'Català'], ['es', 'Español']].map(([l, n]) => boto(null, 'llengua', n, l, { 'aria-pressed': L === l, lang: l }))),
    grup('orgs', 'set.orgs', t('set.orgsNow', { n: S.nom }), 'set.orgsX', () => [h('ul', null, fila({ id: S.org, nom: S.nom, regles: S.regles }, true), S.altres.map(o => fila({ ...o, regles: o.regles_humanes }, false))), accions(boto('txt', 'orgnou', t('org.new')), boto('txt', 'importa', t('set.import'))), S.execucio ? blocExec() : null]),
    grup('dades', 'set.data', t('set.dataNow'), 'set.dataX', () => [opc(t('set.folder'), h('code', null, S.casa), cop('casa')), opc(t('set.full', { n: S.nom }), t('set.fullX'), boto('txt', 'baixa', t('set.export'), S.org))]),
    grup('bak', 'set.bak', t('set.bakNow'), 'set.bakX', () => IAS.map(i => opc(NOM[i], t(S.copia[i] ? 'x.bak' : S.con[i] ? 'x.noCopy' : 'set.bakNo'), S.copia[i] ? cop('bak-' + i) : null))),
    grup('app', 'set.app', t('set.appNow'), '', () => [
      opc(t('set.quit'), t('set.quitX'), boto('txt', 'surt', t('close')))]),
    grup('tec', 'set.tech', t('set.techNow'), '', () => [
      opc(t('set.json'), t('set.jsonX'), cop('json', t('mem.copy'))), h('pre', null, jsonMCP()),
      opc(t('set.git'), S.repos.length ? S.repos.map(r => h('code', null, r)) : t('set.gitX'), repo ? null : boto('txt', 'carpeta', t('set.gitB'))),
      repo ? h('form', { class: 'repo', 'data-g': '1' }, h('input', { id: 'e-g', required: true, 'aria-label': t('set.git'), 'data-per': 'g', spellcheck: 'false' }), avis('repo'), accions(h('button', { class: 'sec' }, t('mem.save')), boto('txt', 'cancel', t('mem.cancel')))) : null,
      opc(t('act.tech'), '', boto('txt', 'registre', t('set.export'))), opc(t('e.old'), t('e.oldX'), boto('txt', 'tecnic', t('e.oldB'))), opc(t('set.ver'), S.versio, null)]));
}
function explora() {
  if (S.wsBuit) return buitWs();
  const x = S.expl || {};
  const comps = (S.execucio && S.execucio.comprovacions) || [];
  const te = tipus => comps.some(c => c.tipus === tipus || c.id === tipus);
  const evid = S.notes.filter(n => /\[EVIDENCE\]|\[EVIDÈNCIA\]|\[EVIDENCIA\]/.test(n.x || ''));
  const llest = !!(x.llest || (S.execucio && S.execActives && S.execucio.exploracio !== null));
  return pag('explora', cap('explore'),
    llest ? null : h('div', { class: 'expl-prep', id: 'expl-prep' }, p('', t('expl.need')),
      accions(boto('pri', 'explwifi', t('expl.wifiNow'))),
      h('form', { class: 'repo', 'data-web': '1' }, h('input', { id: 'e-web', maxlength: 253, 'aria-label': t('expl.webUrl'), placeholder: t('ob.webPh'), autocomplete: 'off', spellcheck: 'false' }), accions(h('button', { class: 'sec' }, t('expl.webNow'))))),
    h('button', { type: 'button', class: 'int', role: 'switch', 'aria-checked': !!x.activa, 'data-a': 'explsw' }, h('span', null, t(x.activa ? 'set.exploreOn' : 'set.exploreOff')), h('i')),
    p('petit suau', t('set.exploreEvery', { n: x.interval_minuts || 60 })),
    avis('expl'),
    llest ? accions(boto('pri', 'explara', t('set.exploreNow')), x.canvis_pendents ? boto('txt', 'explvist', t('set.exploreSeen')) : null) : (x.canvis_pendents ? accions(boto('txt', 'explvist', t('set.exploreSeen'))) : null),
    h('h2', null, t('expl.sensors')),
    p('petit', t('expl.web') + (te('web_launch_audit') || te('http_audit') ? '' : ' · —')),
    p('petit', t('expl.wifi') + (te('wifi_posture') || te('wifi-local') ? '' : ' · —')),
    h('h2', null, t('set.exploreLast')),
    x.darrer_resum ? p('petit', x.darrer_resum) : p('petit suau', t('set.exploreNone')),
    h('h2', null, t('expl.history')),
    evid.length ? evid.slice(0, 8).map(n => p('petit', n.x)) : p('petit suau', t('set.exploreNone')));
}
function replica() {
  const r = S.repl || {}, disp = r.dispositius_vistos || r.dispositius || [];
  return pag('configuracio', cap('replica'),
    h('div', { class: 'pag-cos' },
    p('petit', `${t('set.replicaId')}: ${r.device_name || ''} · ${r.device_id || ''}`),
    r.parell ? h('div', null, p('petit suau', t('set.replicaPair')), h('code', null, r.parell), boto('txt', 'copia', t('mem.copy'), 'parell')) : null,
    h('form', { class: 'repo', 'data-rpl': '1' }, h('input', { id: 'e-rpl', value: r.carpeta || '', 'aria-label': t('set.replicaFolder'), spellcheck: 'false' }), accions(h('button', { class: 'sec' }, t('set.replicaSave')))),
    h('form', { class: 'repo', 'data-pair': '1' }, h('input', { id: 'e-pair', 'aria-label': t('set.replicaPaste'), spellcheck: 'false', placeholder: t('set.replicaPaste') }), accions(h('button', { class: 'sec' }, t('set.replicaAuth')))),
    avis('repl'),
    accions(boto('sec', 'replara', t('set.replicaNow'))),
    r.darrera_sync ? p('petit suau', r.darrera_sync + (r.darrer_estat ? ' · ' + r.darrer_estat : '')) : null,
    disp.length ? h('ul', { class: 'ex-ll' }, disp.map(d => h('li', null, `${d.device_name || d.device_id} `, d.autoritzat ? boto('txt', 'replrev', t('set.replicaRev'), d.device_id) : null))) : p('petit suau', t('set.replicaNone')),
    (r.conflictes || []).length ? h('div', null, p('avis', t('set.replicaConflict')), h('ul', { class: 'ex-ll' }, r.conflictes.map(c => h('li', null, `${c.mena}: ${c.clau} `, boto('txt', 'replloc', t('set.replicaKeep'), c.id), boto('txt', 'replacc', t('set.replicaAccept'), c.id))))) : null));
}

// ---------- avisos i canvis ----------
let tt, desfe, ocupat = false;
function toast(x, undo) {
  clearTimeout(tt); desfe = undo; const e = $('#toast');
  e.replaceChildren(h('span', null, x), ...(undo ? [boto(null, 'desfes', t('undo'))] : [])); e.hidden = false;
  tt = setTimeout(() => { e.hidden = true; desfe = null; }, undo ? 6000 : 3000);
}
const calla = () => { clearTimeout(tt); $('#toast').hidden = true; desfe = null; };
// Fa un canvi al motor i torna a llegir-ho tot. Si falla, l'avís surt a «on», al costat del que ha fallat.
async function fes(on, fn, desa) {
  if (ocupat) return false;
  ocupat = true; err = null; torn++;
  try { await fn(); } catch (e) {
    if (e instanceof Error) console.error(e);
    err = { on, x: t(e.codi === 'secret_detectat' ? 'e.secret' : desa ? 'e.save' : 'x.err'), e };
    ocupat = false; await refresca(false); pinta(); return false;
  }
  ocupat = false; await refresca(false); return true;
}
const canvia = async (on, fn, msg, undo) => { if (await fes(on, fn)) { pinta(); if (msg) toast(msg, undo && (() => canvia(on, undo))); } };
// La primera vegada, abans de desar res que no sigui la regla, l'organisme inicial es desa sense les regles de sèrie.
const comenca = regla => api('/api/organismes/comenca', { nom: t('tpln.multi-llm-context'), regla });
const assenta = async () => { if (S.primera) await comenca(); };
const mem = cos => api('/api/memoria', cos);
const rg = cos => api('/api/organismes/regles', { organisme: S.org, ...cos });
const explLlest = () => !!(S && S.expl && S.expl.llest);
const vist = () => { const v = location.hash.slice(1); return V[v] ? v : pendent() ? 'primera-vegada' : 'inici'; };
const ves = v => { if (vist() === v) pinta(); else location.hash = v; };
const nota = id => S.notes.find(n => n.id === id);
const dlg = (...x) => { const d = $('#dlg'); d.replaceChildren(...x.flat()); if (!d.open) d.showModal(); };
const amunt = () => { pinta(); scrollTo(0, 0); $('#c-t')?.focus({ preventScroll: true }); };
const obre = o => { calla(); menu = ''; err = null; cam = nou(o); if (o.pas > 1 && buit()) cam.pas = 1; ves('primera-vegada'); };
const guarda = () => { const x = $('#c-x'); if (x) obText = x.value; const d = $('#c-d'); if (d) obDom = d.value; };
async function porta(x) { try { await navigator.clipboard.writeText(x); return true; } catch (_) { return false; } }
function baixaFitxer(nom, text) {
  const u = URL.createObjectURL(new Blob([text], { type: 'application/json' })), a = h('a', { href: u, download: nom });
  document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(u), 10000); toast(t('saved.down'));
}
// Restaurar una versió no en recupera l'arxiu ni les dates: s'hi tornen a posar.
async function restaura(n, versio) {
  await api('/api/memoria/restaura', { clau: n.id, versio });
  const c = n.cru, cos = { accio: 'edita', clau: n.id };
  if (n.arx) cos.tier = 'archive';
  for (const k of ['valid_from', 'valid_until', 'superseded_by']) if (c[k]) cos[k] = c[k];
  if (Object.keys(cos).length > 2) await mem(cos);
}
const historial = async clau => (await api('/api/memoria/historial?clau=' + encodeURIComponent(clau))).historial;
// S'envia sempre el mapa sencer: desar una IA no pot esborrar els límits d'una altra.
const limits = m => api('/api/organismes/edita', { id: S.org, acces_assistents: m });
function canviaLimit(ia, fn) {
  const abans = structuredClone(S.lim), m = structuredClone(S.lim), l = structuredClone(politica(ia));
  fn(l); m[CLAU[ia]] = l;
  return canvia('ia-' + ia, () => limits(m), t('ai.changed', { ia: NOM[ia] }), () => limits(abans));
}
// El títol d'una nota és la clau. Es retalla a 128 bytes, el màxim del motor, i no se'n repeteix cap.
function clauNova(ti) {
  const mida = s => new TextEncoder().encode(s).length, talla = (s, n) => { while (mida(s) > n) s = [...s].slice(0, -1).join(''); return s.trim(); };
  const base = talla(ti.replace(/\s+/g, ' ').trim(), 128); let k = base;
  for (let i = 2; nota(k); i++) k = `${talla(base, 124)} ${i}`;
  return k;
}
async function desaNota(id, ti, x, pr) {
  if (id === NOVA) { await assenta(); return mem({ accio: 'crea', clau: clauNova(ti), valor: x, ...(pr ? { projecte: pr } : {}) }); }
  const n = nota(id), c = n.cru;
  if (ti === n.ti) return mem({ accio: 'edita', clau: id, nomes_lectura: true, ...(x === n.x ? {} : { valor: x }), ...(pr === n.p ? {} : { projecte: pr }) });
  const clau = clauNova(ti), cos = { accio: 'crea', clau, valor: x, nomes_lectura: true };
  for (const [k, v] of Object.entries({ projecte: pr, tier: c.tier, valid_from: c.valid_from, valid_until: c.valid_until, superseded_by: c.superseded_by })) if (v) cos[k] = v;
  await mem(cos);
  try { await mem({ accio: 'esborra', clau: id }); } catch (e) { await mem({ accio: 'esborra', clau }).catch(() => {}); throw e; }
  for (const m of S.notes) if (m.cru.superseded_by === id) await mem({ accio: 'edita', clau: m.id, superseded_by: clau });
}

// ---------- accions ----------
const A = {
  mostra: v => { ob = ob === v ? '' : v; menu = ''; err = null; pinta(); }, menu: v => { menu = menu === v ? '' : v; pinta(); }, tanca: () => { menu = ''; pinta(); },
  ves: v => { menu = ''; ves(v); }, tecnic: () => { location.href = '/tecnic'; }, dlgx: () => $('#dlg').close(),
  com: () => dlg(h('h2', { id: 'dlg-t' }, t('how')), model(), h('ol', { class: 'ordre' }, [1, 2, 3].map(i => h('li', null, h('div', null, t('how.' + i))))), h('dl', { class: 'pr' }, [1, 2, 3].map(i => h('div', null, h('dt', null, t('how.q' + i)), h('dd', null, t('how.a' + i))))), accions(boto('pri', 'dlgx', t('close')))),
  llengua: v => { guarda(); L = v; try { localStorage.setItem(CLAU_LANG, v); } catch (_) { /* sense localStorage */ } err = null; api('/api/idioma', { lang: L }).catch(() => {}); if (pendent()) api('/api/onboarding', { accio: 'pas', idioma: L, ...(obDom ? { domini: apexDom(obDom) || obDom } : {}), ...(obText ? { regla: obText } : {}) }).catch(() => {}); pinta(); },
  wsusa: v => { menu = ''; return canvia('barra', () => api('/api/workspaces/' + encodeURIComponent(v), { actiu: true }, false, 'PATCH')); },
  wsnou: () => dlg(h('h2', { id: 'dlg-t' }, t('ws.new')), h('label', null, t('ws.name'), h('input', { id: 'e-ws', maxlength: 80, autocomplete: 'off' })), accions(boto('pri', 'wscrea', t('mem.save')), boto('txt', 'dlgx', t('mem.cancel')))),
  wscrea: async () => { const nom = ($('#e-ws') && $('#e-ws').value.trim()) || ''; if (!nom) return $('#e-ws') && $('#e-ws').focus(); $('#dlg').close(); menu = ''; await canvia('barra', () => api('/api/workspaces', { nom })); },
  wsren: () => dlg(h('h2', { id: 'dlg-t' }, t('ws.rename')), h('label', null, t('ws.name'), h('input', { id: 'e-ws', maxlength: 80, value: wsNom().nom, autocomplete: 'off' })), accions(boto('pri', 'wsdesa', t('mem.save')), boto('txt', 'dlgx', t('mem.cancel')))),
  wsdesa: async () => { const nom = ($('#e-ws') && $('#e-ws').value.trim()) || ''; if (!nom) return; $('#dlg').close(); await canvia('barra', () => api('/api/workspaces/' + encodeURIComponent(S.wsId), { nom }, false, 'PATCH')); },
  wsdel: () => {
    const n = nOrgWs();
    if (!n) return canvia('barra', () => api('/api/workspaces/' + encodeURIComponent(S.wsId), undefined, false, 'DELETE'));
    dlg(h('h2', { id: 'dlg-t' }, t('ws.delete')), p('', t('ws.deleteAsk', { n })), accions(boto('pri per', 'wsdel1', t('ws.delete')), boto('txt', 'dlgx', t('mem.cancel'))));
  },
  wsdel1: async () => { $('#dlg').close(); await canvia('barra', () => api('/api/workspaces/' + encodeURIComponent(S.wsId) + '?confirma=1', undefined, false, 'DELETE')); },
  wsmou: () => dlg(h('h2', { id: 'dlg-t' }, t('ws.move')), h('div', { class: 'menu' }, ((S.ws && S.ws.workspaces) || []).filter(w => w.id !== S.wsId).map(w => boto(null, 'wsmoua', w.nom, w.id))), accions(boto('txt', 'dlgx', t('mem.cancel')))),
  wsmoua: async v => { $('#dlg').close(); await canvia('barra', () => api('/api/organismes/' + encodeURIComponent(S.org) + '/workspace', { workspace_id: v })); },
  met: v => canvia(v === 'app' ? 'app' : 'barra', () => api('/api/telemetria', { activa: !S.met.activa })),
  pausa: v => {
    menu = ''; const repren = S.pausa;
    // Pausar tanca les peticions i no es pot desfer: si n'hi ha cap esperant, es pregunta abans.
    if (!repren && v !== 'si' && S.pendents.length) { pinta(); return dlg(h('h2', { id: 'dlg-t' }, t('x.pq')), p('', t('x.pqX')), accions(boto('pri', 'pausa', t('x.pqB'), 'si'), boto('txt', 'dlgx', t('mem.cancel'), null, { autofocus: true }))); }
    if ($('#dlg').open) $('#dlg').close();
    return canvia(vist() === 'configuracio' && ob === 'orgs' ? 'orgs' : 'barra', async () => {
    if (!repren) return api('/api/atura-tot', {});
    if (S.aturat) await api('/api/repren', {});
    if (S.estat !== 'actiu') await api('/api/organismes/estat', { id: S.org, estat: 'actiu' });
  }); },
  // recorregut
  exemple: () => { obEx = (obEx + 1) % 3; obText = t('ext.' + obEx); err = null; pinta(); }, altra: v => { obIA = v; amunt(); },
  mira: async () => { await refresca(false); amunt(); }, ma: () => { ob = 'tec'; ves('configuracio'); },
  obenrere: () => {
    const prev = { web: 'tria', regla: 'tria', permis: 'web', connecta: S.onb && S.onb.plantilla === 'personal' ? 'regla' : 'web', reinicia: 'connecta', prova: 'connecta' }[obPas];
    if (prev) { obPas = prev; obErr = ''; amunt(); }
  },
  obmarca: v => { obTria = v; pinta(); },
  obcontinua: async () => {
    const tria = obTria || S.org || 'multi-llm-context';
    const existent = !S.primera && (S.tots || []).find(o => o.id === tria);
    if (existent) {
      if (!await fes('c1', async () => { if (existent.id !== S.org) await api('/api/organismes/actiu', { id: existent.id }); const pl = ['multi-llm-context', 'digital-defense-explorer', 'google-ads-performance', 'seo-technical-guardian', 'geo-entity-authority', 'personal'].includes(existent.plantilla_origen) ? existent.plantilla_origen : ''; await api('/api/onboarding', { accio: 'pas', pas: 'prova_ia', idioma: L, organisme: existent.id, ...(pl ? { plantilla: pl } : {}) }); })) return;
    } else {
      const plantilla = ['multi-llm-context', 'digital-defense-explorer', 'google-ads-performance'].includes(tria) ? tria : 'multi-llm-context';
      if (!await fes('c1', () => api('/api/onboarding', { accio: 'crea', plantilla, idioma: L, sense_web: true }))) return;
      await api('/api/onboarding', { accio: 'pas', pas: 'prova_ia', plantilla, idioma: L });
    }
    obPas = 'prova_ia'; amunt();
  },
  obpas3: async () => { await api('/api/onboarding', { accio: 'pas', pas: 'explora', idioma: L }); obPas = 'explora'; amunt(); },
  obexpl: async () => {
    await api('/api/onboarding', { accio: 'completa' }); desaOnbFet(); obPas = ''; await refresca(false);
    if (explLlest()) {
      if (!await fes('expl', () => api('/api/explora', { organisme: S.org }))) { ves('explora'); return; }
    }
    ves('explora');
    setTimeout(() => $('#expl-prep .pri, #e-web')?.focus(), 0);
  },
  obtria: async v => {
    obErr = ''; obPlantilla = v;
    if (v === 'personal') { obPas = 'regla'; await api('/api/onboarding', { accio: 'pas', pas: 'regla', plantilla: 'personal', idioma: L }); await refresca(false); amunt(); return; }
    obPas = 'web'; await api('/api/onboarding', { accio: 'pas', pas: 'web', plantilla: v, idioma: L }); await refresca(false); amunt();
  },
  obweb: async () => {
    const x = apexDom(($('#c-d') && $('#c-d').value) || obDom);
    if (!x) { obErr = t('ob.domBad'); pinta(); return; }
    obDom = x;
    const plantilla = obPlantilla || S.onb.plantilla;
    if (!await fes('c1', () => api('/api/onboarding', { accio: 'crea', plantilla, idioma: L, domini: x, permis: 'allow' }))) { obErr = t('ob.domBad'); pinta(); return; }
    obPas = connectades().some(i => S.verif[i]) ? 'prova' : 'connecta'; amunt();
  },
  obsense: async () => {
    const plantilla = obPlantilla || S.onb.plantilla;
    if (!await fes('c1', () => api('/api/onboarding', { accio: 'crea', plantilla, idioma: L, sense_web: true }))) return;
    obPas = connectades().some(i => S.verif[i]) ? 'prova' : 'connecta'; amunt();
  },
  obregla: async () => {
    const x = ($('#c-x') && $('#c-x').value.trim()) || ''; if (!x) return $('#c-x').focus();
    obText = x;
    if (!await fes('c1', () => api('/api/onboarding', { accio: 'crea', plantilla: 'personal', idioma: L, regla: x }), true)) return;
    obPas = connectades().some(i => S.verif[i]) ? 'prova' : 'connecta'; amunt();
  },
  obperm: async v => {
    const plantilla = obPlantilla || S.onb.plantilla, domini = obDom || S.onb.domini;
    if (!await fes('c1', () => api('/api/onboarding', { accio: 'crea', plantilla, idioma: L, domini, permis: v }))) return;
    obPas = connectades().some(i => S.verif[i]) ? 'prova' : 'connecta'; amunt();
  },
  obcon: async v => {
    obIA = v;
    if (v === 'claude') await api('/api/onboarding', { accio: 'claude' }).catch(() => {});
    if (!await fes('c2', () => api('/api/mcp/connecta', { client: v }))) return;
    await api('/api/onboarding', { accio: 'pas', pas: 'prova_ia', ia: v });
    obPas = 'prova_ia'; amunt();
  },
  obreini: async () => {
    await refresca(false);
    if (iaDelPas() === 'claude' && S.claude && S.claude.antic_viu) { obAntic = true; pinta(); return; }
    obAntic = false;
    await api('/api/onboarding', { accio: 'pas', pas: 'prova', ia: iaDelPas() }); obPas = 'prova'; obDiag = Date.now(); amunt();
  },
  obcopia: async () => { if (await porta(promptProva())) { obCopiat = true; toast(t('copied')); pinta(); } else { getSelection().selectAllChildren($('#c-q')); } if (!obDiag) obDiag = Date.now(); },
  copiafeina: async v => { if (await porta(v)) toast(t('copied')); },
  obsalta: async () => { await api('/api/onboarding', { accio: 'salta' }); desaOnbFet(); obPas = ''; await refresca(false); ves('inici'); },
  obsaltaT: async () => { await api('/api/onboarding', { accio: 'completa' }); desaOnbFet(); obPas = ''; await refresca(false); ves('inici'); },
  obfi: async () => { await api('/api/onboarding', { accio: 'completa' }); desaOnbFet(); obPas = ''; await refresca(false); ves('inici'); },
  reconn: v => canvia('camp', () => api('/api/mcp/connecta', { client: v })),
  repren: async () => { await api('/api/onboarding', { accio: 'pas', pas: S.onb.pas_que_falta || 'connecta' }); obPas = S.onb.pas_que_falta || 'connecta'; await refresca(false); ves('primera-vegada'); },
  amagapas: async () => { await api('/api/onboarding', { accio: 'amaga' }); await refresca(false); pinta(); },
  repeteix: async () => { esborraOnbFet(); await api('/api/onboarding', { accio: 'repeteix' }); obPas = 'organisme'; obDom = ''; obText = null; obPlantilla = ''; obTria = S.org || 'multi-llm-context'; obCopiat = false; await refresca(false); ves('primera-vegada'); },
  c1: async () => {
    const x = $('#c-x').value.trim(), o = cam; if (!x) return $('#c-x').focus();
    o.text = x;
    const fet = await fes('c1', async () => {
      if (o.tipus === 'org') {
        const abans = S.org, r = await api('/api/organismes', { nom: nomOrgNou(), missio: '', plantilla_id: '' });
        try { await api('/api/organismes/regles', { organisme: r.id, accio: 'crea', regla: x }); }
        catch (e) { await api('/api/organismes/actiu', { id: abans }).catch(() => {}); await api('/api/organismes/elimina', { id: r.id }).catch(() => {}); throw e; }
      } else if (S.primera) await comenca(x);
      else if (o.enrere && S.regles[0]) { if (S.regles[0].regla !== x) await rg({ accio: 'edita', id: S.regles[0].id, regla: x }); }
      else await rg({ accio: 'crea', regla: x });
    }, true);
    if (!fet) return;
    if (o.tipus === 'org') { cam = null; canviar = ''; sincronitza(); if (!cam) { ves('memoria'); return toast(t('mem.ruleSaved')); } }
    else if (cam === o) { o.enrere = false; o.pas = o.tipus === 'afegeix' ? 2 : o.tipus === 'prova' ? 3 : (dedueix() || { pas: 3 }).pas; if (o.pas === 3 && !o.ia) o.ia = connectades()[0]; }
    amunt();
  },
  c2: async () => {
    const o = cam, ia = iaDelPas(); o.ia = ia; o.error = '';
    const fet = await fes('c2', () => api('/api/mcp/connecta', { client: ia }));
    err = null;
    if (cam !== o) return pinta();
    if (fet) { o.pas = 3; o.base = S.llegit[ia]; o.connectada = true; o.enrere = false; } else if (!off) o.error = '1';
    sincronitza(); amunt();
  },
  // Si el navegador no deixa copiar, la pregunta queda seleccionada; en copiar-la a mà, avança igual.
  c3: async () => {
    if (await porta(t('c.q')) || cam.aMa) return copiada();
    cam.aMa = true; getSelection().selectAllChildren($('#c-q'));
  },
  acaba: () => { cam = null; ves('assistents'); },
  mestard: () => { if (cam && cam.tipus !== 'nou') cam = null; err = null; ves('assistents'); },
  // inici
  aprova: async v => {
    const m = S.pendents.find(x => x.id === v).mcp, n = notaDe(m), ex = m.execucio;
    let res;
    if (!await fes('camp', async () => { res = await api('/api/aprova', { solicitud: v, decisio: 'aprova' }); })) return;
    if (ex) {
      const vista = (res && res.execucio) || {};
      resultatExec = { estat: vista.estat, error: vista.error, tipus: vista.tipus || ex.tipus, clau: vista.clau || (ex.diff && ex.diff.clau) || '', fitxer: vista.fitxer || (vista.resultat && vista.resultat.fitxer) || '', fitxer_complet: vista.fitxer_complet || '' };
      canviar = '';
    } else if (n && n.ll) canviar = n.id; else toast(t('act.approved', { ia: nomIA(m.agent) }));
    pinta(); $('#arrel h1')?.focus({ preventScroll: true });
  },
  rebutja: async v => {
    const m = S.pendents.find(x => x.id === v).mcp, cond = ($('#q-re') && $('#q-re').value.trim()) || '';
    const cos = { solicitud: v, decisio: 'denega' }; if (cond) cos.reconsiderar_si = cond;
    await canvia('camp', () => api('/api/aprova', cos), t('act.rejected', { ia: nomIA(m.agent) })); $('#arrel h1')?.focus({ preventScroll: true });
  },
  segueix: () => { resultatExec = null; pinta(); $('#arrel h1')?.focus({ preventScroll: true }); },
  copiacami: async v => { if (await porta(v)) toast(t('copied')); else { err = { on: 'camp', x: t('x.err') }; pinta(); } },
  execact: () => canvia('exec', () => api('/api/organismes/execucio', { id: S.org, actives: true }), t('set.execOn')),
  execlater: () => { desaMesTardExec(); api('/api/onboarding', { accio: 'amaga_exec' }).catch(() => {}); pinta(); },
  execsw: () => canvia('orgs', () => api('/api/organismes/execucio', { id: S.org, actives: !S.execActives })),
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
  revisa: () => { const e = $('#aprov'); if (e) e.scrollIntoView({ block: 'start' }); else pinta(); },
  detallp: v => { const pet = S.pendents.find(x => x.id === v); if (!pet) return; dlg(h('h2', { id: 'dlg-t' }, t('home.details')), campDecideixPendent(), accions(boto('pri', 'dlgx', t('close')))); },
  explvist: () => canvia('expl', () => api('/api/explora/vist', { organisme: S.org })),
  replara: () => canvia('repl', () => api('/api/replica/sync', {})),
  replauth: v => canvia('repl', () => api('/api/replica/dispositiu', { device_id: v, autoritza: true })),
  replrev: v => canvia('repl', () => api('/api/replica/dispositiu', { device_id: v, autoritza: false })),
  replloc: v => canvia('repl', () => api('/api/replica/conflicte', { id: v, decisio: 'local' })),
  replacc: v => canvia('repl', () => api('/api/replica/conflicte', { id: v, decisio: 'replica' })),
  obrenota: v => { canviar = ''; lent = 'tu'; ves('memoria'); setTimeout(() => A.edita(v)); }, limita: v => { ob = v; ves('assistents'); },
  // memòria
  novaregla: () => { if (S.wsBuit || !S.org) return; edita = null; regla = NOVA; err = null; lent = 'tu'; pinta(); $('#e-r').focus(); }, regla: v => { edita = null; regla = v; err = null; pinta(); $('#e-r').focus(); },
  treuregla: v => { const r = S.regles.find(x => x.id === v); regla = ''; return canvia('regla', () => rg({ accio: 'esborra', id: v }), `${t('mem.delete')}: ${t('mem.ruleText')}`, () => rg({ accio: 'crea', titol: r.titol || '', regla: r.regla, excepcio: r.excepcio || '' })); },
  nova: () => { if (S.wsBuit || !S.org) return; lent = 'tu'; ves('memoria'); setTimeout(() => { regla = ''; edita = NOVA; err = null; pinta(); $('#e-ti').scrollIntoView({ block: 'center' }); $('#e-ti').focus(); }); },
  cancel: () => { edita = null; regla = ''; repo = false; err = null; pinta(); }, edita: v => { if (!nota(v)) return; edita = v; regla = ''; err = null; pinta(); $('#e-x').scrollIntoView({ block: 'center' }); $('#e-x').focus(); },
  versions: async v => {
    const n = nota(v); let hi; if (!await fes('n:' + v, async () => { hi = await historial(v); })) return; pinta();
    dlg(h('h2', { id: 'dlg-t' }, t('mem.history')), h('div', null, h('b', null, t('mem.histNow')), p('cosn', n.x)),
      hi.length ? hi.map(x => h('div', { class: 'versio' }, h('b', null, `${nomDia(dia(x.modificat || x.quan))}, ${hora(x.modificat || x.quan)}`), p('', x.valor), boto('txt', 'restaura', t('x.restore'), v, { 'data-i': x.versio }))) : p('suau', t('mem.histNone')), accions(boto('pri', 'dlgx', t('close'))));
  },
  restaura: (v, i) => { const n = nota(v); $('#dlg').close(); return canvia('n:' + v, () => restaura(n, +i), t('mem.saved')); },
  protegeix: v => canvia('n:' + v, () => mem({ accio: 'edita', clau: v, nomes_lectura: true }), t('mem.locked'), () => mem({ accio: 'edita', clau: v, nomes_lectura: false })),
  arxiva: v => canvia('n:' + v, () => mem({ accio: 'edita', clau: v, tier: 'archive' }), t('mem.archived'), () => mem({ accio: 'edita', clau: v, tier: 'core' })),
  esborra: v => { const n = nota(v); return canvia('n:' + v, () => mem({ accio: 'esborra', clau: v }), `${t('mem.delete')}: ${n.ti}`, async () => restaura(n, (await historial(v))[0].versio)).then(() => { if (err && !nota(v)) { err.on = 'notes'; pinta(); } }); },
  lent: v => { lent = v; edita = null; pinta(); }, filtre: v => { filtre = v; pinta(); },
  // assistents
  lim: (v, i) => canviaLimit(i, l => { if (v === 'nivell_maxim') l.nivell_maxim = l.nivell_maxim === 'core' ? '' : 'core'; else l[v] = !l[v]; }),
  proj: (v, i) => canviaLimit(i, l => { const ps = l.projectes_permesos || [], k = ACCES.norma(v); l.projectes_permesos = !v ? [] : ps.some(x => ACCES.norma(x) === k) ? ps.filter(x => ACCES.norma(x) !== k) : [...ps, v]; }),
  desconnecta: v => canvia('ia-' + v, () => api('/api/mcp/desconnecta', { client: v }), t('ai.offDone', { ia: NOM[v] }), () => api('/api/mcp/connecta', { client: v })),
  afegeix: v => pendent() ? ves('inici') : obre({ tipus: 'afegeix', pas: 2, ia: v }), // L'última lectura es demana ara mateix: una consulta periòdica a mig fer en podria tenir una d'antiga.
  prova: async v => { let c; if (await fes('ia-' + v, async () => { c = (await api('/api/mcp/clients')).clients.find(x => x.id === v); })) obre({ tipus: 'prova', pas: 3, ia: v, base: c.ultima_lectura_memoria || '' }); else pinta(); },
  altraia: () => { ob = 'tec'; ves('configuracio'); },
  // organismes
  orgnou: async () => { esborraOnbFet(); await api('/api/onboarding', { accio: 'repeteix' }); obPas = 'organisme'; obDom = ''; obText = null; obPlantilla = ''; obTria = 'multi-llm-context'; await refresca(false); ves('primera-vegada'); },
  orgusa: async v => { menu = ''; const o = S.altres.find(x => x.id === v); if (await fes('orgs', async () => { await assenta(); await api('/api/organismes/actiu', { id: v }); if (o.estat !== 'actiu') await api('/api/organismes/estat', { id: v, estat: 'actiu' }); })) { edita = null; regla = ''; canviar = ''; resultatExec = null; lent = 'tu'; pinta(); toast(o.nom); } },
  orgestat: (v, i) => { menu = ''; const o = S.altres.find(x => x.id === v), posa = estat => () => api('/api/organismes/estat', { id: v, estat }); return canvia('orgs', posa(i), `${o.nom}: ${t('set.' + i)}`, posa(o.estat)); },
  orgnom: v => {
    menu = ''; pinta(); const nom = v === S.org ? S.nom : S.altres.find(x => x.id === v).nom;
    dlg(h('h2', { id: 'dlg-t' }, t('x.ren')), h('form', { class: 'edit', 'data-n': v }, h('input', { id: 'e-n', required: true, maxlength: 80, value: nom, 'aria-labelledby': 'dlg-t', autocomplete: 'off' }), accions(h('button', { class: 'pri' }, t('mem.save')), boto('txt', 'dlgx', t('mem.cancel')))));
    $('#e-n').select();
  },
  orgdel: v => { menu = ''; pinta(); const o = S.altres.find(x => x.id === v); dlg(h('h2', { id: 'dlg-t' }, t('set.del', { n: o.nom })), p('', t('set.delX')), accions(boto('pri per', 'orgdel1', t('mem.delete'), v), boto('txt', 'dlgx', t('mem.cancel'), null, { autofocus: true }))); },
  orgdel1: v => { $('#dlg').close(); return canvia('orgs', () => api('/api/organismes/elimina', { id: v })); },
  importa: () => {
    const f = h('input', { type: 'file', accept: '.9x,.json,application/json' });
    f.addEventListener('change', async () => {
      const x = f.files[0]; if (!x) return; const abans = S.org; let id;
      await canvia(pendent() ? 'c1' : 'orgs', async () => { const text = await x.text(); if (!pendent()) await assenta(); id = (await api('/api/organismes/importa', text, true)).id; if (pendent()) { const pas = connectades().some(i => S.verif[i]) ? 'prova' : 'connecta'; await api('/api/onboarding', { accio: 'pas', pas, idioma: L, organisme: id }); obPas = pas; } else await api('/api/organismes/actiu', { id: abans }); }, t('set.imported', { n: x.name }), () => api('/api/organismes/elimina', { id }));
    });
    f.click();
  },
  baixa: async v => { menu = ''; const on = ob === 'dades' ? 'dades' : 'orgs'; let j; if (!await fes(on, async () => { await assenta(); j = await api('/api/organismes/exporta-complet?id=' + encodeURIComponent(v)); })) return; pinta(); baixaFitxer(v + '.9x.json', JSON.stringify(j, null, 2) + '\n'); },
  // configuració
  copia: async v => { const x = v === 'casa' ? S.casa : v === 'json' ? jsonMCP() : v === 'parell' ? (S.repl && S.repl.parell) : S.copia[v.slice(4)]; if (await porta(x)) toast(t('copied')); else { err = { on: ob, x: t('x.err') }; pinta(); } },
  carpeta: () => { repo = true; pinta(); $('#e-g').focus(); }, registre: async () => { let j; if (await fes('tec', async () => { j = await api('/api/harness-decisions?limit=300'); })) { pinta(); baixaFitxer('9xadn-registre.json', JSON.stringify(j, null, 2) + '\n'); } },
  surt: async () => { if (await fes('app', async () => { await api('/api/tanca', {}); tancat = true; })) pinta(); },
  desfes: () => { const f = desfe; calla(); f?.(); },
};
const copiada = () => { cam.copiat = true; cam.aMa = false; amunt(); toast(t('copied')); vigila(); };
// El nom d'un organisme nou: «El meu context 2», perquè el recorregut no en demana cap.
function nomOrgNou() { const b = t('tpln.multi-llm-context'), noms = [S.nom, ...S.altres.map(o => o.nom)]; let i = 2; while (noms.includes(`${b} ${i}`)) i++; return `${b} ${i}`; }

document.addEventListener('click', e => { const b = e.target.closest('[data-a]'); if (b) A[b.dataset.a](b.dataset.v, b.dataset.i); else if (menu && !e.target.closest('.menu')) A.tanca(); else if (e.target.id === 'dlg') $('#dlg').close(); });
document.addEventListener('keydown', e => { if (e.key === 'Escape' && !$('#dlg').open) { if (menu) A.tanca(); else if (edita !== null || regla || repo) A.cancel(); } });
document.addEventListener('copy', () => { if (cam && cam.aMa && !cam.copiat) setTimeout(copiada); });
document.addEventListener('input', e => { if (e.target && e.target.id === 'c-d') { obDom = e.target.value; const n = apexDom(obDom); const live = document.querySelector('.cosa .petit'); if (live && n) live.textContent = t('ob.webOn', { d: n }); } if (e.target && e.target.id === 'c-x') obText = e.target.value; });
document.addEventListener('submit', async e => {
  e.preventDefault(); const f = e.target.dataset;
  if (f.r) {
    const x = $('#e-r').value.trim(), r = S.regles.find(y => y.id === f.r); if (!x) return;
    if (await fes('regla', () => r ? rg({ accio: 'edita', id: r.id, titol: r.titol || '', regla: x, excepcio: r.excepcio || '' }) : S.primera ? comenca(x) : rg({ accio: 'crea', regla: x }), true)) { regla = ''; pinta(); toast(t('mem.ruleSaved')); }
  } else if (f.n) {
    const nom = $('#e-n').value.trim(); if (!nom) return; $('#dlg').close();
    await canvia('orgs', async () => { await assenta(); await api('/api/organismes/edita', { id: f.n, nom }); });
  } else if (f.g) {
    if (await fes('repo', () => api('/api/audita', { repo: $('#e-g').value.trim() }))) { repo = false; pinta(); }
  } else if (f.web) {
    const d = apexDom($('#e-web') && $('#e-web').value);
    if (!d) { err = { on: 'expl', x: t('ob.domBad') }; pinta(); return; }
    if (!await fes('expl', async () => { await api('/api/explora/prepara', { organisme: S.org, domini: d }); await api('/api/explora', { organisme: S.org }); })) { pinta(); return; }
    toast(t('expl.done')); pinta();
  } else if (f.rpl) {
    if (await fes('repl', () => api('/api/replica', { carpeta: $('#e-rpl').value.trim() }))) pinta();
  } else if (f.pair) {
    if (await fes('repl', () => api('/api/replica/dispositiu', { parell: $('#e-pair').value.trim(), autoritza: true }))) pinta();
  } else {
    const ti = $('#e-ti').value.trim(), x = $('#e-x').value.trim(); if (!ti || !x) return;
    if (await fes('nota', () => desaNota(f.f, ti, x, $('#e-pr') ? $('#e-pr').value.trim() : nota(f.f).p), true)) { edita = null; pinta(); toast(t('mem.saved')); }
  }
});
// En passar per una IA, l'organisme gran es veu com el veu ella.
const ull = ia => { const l = linies(ia); document.querySelectorAll('#dib .lin:not(.espera)').forEach((x, i, tots) => x.setAttribute('class', 'lin ' + l[Math.floor(i * l.length / tots.length)])); };
for (const [ev, on] of [['pointerover', 1], ['focusin', 1], ['pointerout', 0], ['focusout', 0]]) document.addEventListener(ev, e => { const f = e.target.closest?.('[data-ull]'); if (f) ull(on ? f.dataset.ull : 'tu'); });

// ---------- pintar ----------
const V = { 'primera-vegada': primera, inici, memoria, explora, replica, assistents, activitat, configuracio };
let ultima = '';
function clauFocus(f) {
  if (!f || !f.closest('#arrel')) return '';
  if (f.id) return '#' + CSS.escape(f.id);
  return f.dataset.a ? `[data-a="${f.dataset.a}"]` + ['v', 'i'].map(k => f.dataset[k] === undefined ? '' : `[data-${k}="${CSS.escape(f.dataset[k])}"]`).join('') : '';
}
function pinta() {
  const arrel = $('#arrel');
  document.documentElement.lang = L;
  if (tancat) { arrel.replaceChildren(h('main', { class: 'benv' }, h('div', { class: 'mig' }, h1(t('set.bye')), p('gran suau', t('set.byeX'))))); return; }
  if (!S) { arrel.replaceChildren(h('main', { class: 'prim' }, h('div', { class: 'una' }, barraOff(), avis('tot'), avis('tot') ? boto('txt', 'tecnic', `${t('e.oldB')}: ${t('e.old')}`) : null))); return; }
  const v = vist(), nova = v !== ultima, primerCop = !ultima;
  if (nova) {
    if (ob && ultima && !(v === 'assistents' && IAS.includes(ob)) && !(v === 'configuracio' && ob === 'tec')) ob = '';
    edita = null; regla = ''; repo = false; menu = ''; if (!cam || cam.tipus === 'nou') err = null;
    if (v !== 'primera-vegada' && cam && cam.tipus !== 'nou') { cam = null; sincronitza(); }
  }
  // El que s'està escrivint, el focus i els desplegables sobreviuen a un repintat.
  const clau = clauFocus(document.activeElement), escrits = nova ? [] : [...arrel.querySelectorAll('input[id], textarea[id]')].map(e => [e.id, e.dataset.per, e.value, e.selectionStart, e.selectionEnd]), oberts = [...arrel.querySelectorAll('details[open]')].map(e => e.id);
  arrel.replaceChildren(V[v]());
  for (const [id, per, valor, a, b] of escrits) { const e = document.getElementById(id); if (e && e.dataset.per === per) { e.value = valor; e.setSelectionRange(a, b); } }
  for (const id of oberts) { const e = document.getElementById(id); if (e) e.open = true; }
  if (nova) { scrollTo(0, 0); if (!primerCop) arrel.querySelector('h1')?.focus({ preventScroll: true }); }
  else { arrel.querySelectorAll('.neix').forEach(e => e.classList.remove('neix')); if (clau) arrel.querySelector(clau)?.focus({ preventScroll: true }); }
  ultima = v;
}
addEventListener('hashchange', () => { if (S) pinta(); });

// ---------- mirar si hi ha res de nou ----------
let rel;
async function vigila() {
  clearTimeout(rel);
  if (tancat) return;
  const abans = cam && cam.llegit;
  if (!ocupat && document.visibilityState === 'visible') await refresca();
  if (!abans && cam && cam.llegit) amunt();
  clearTimeout(rel);
  if (obPas === 'prova' && !obDiag) obDiag = Date.now();
  rel = setTimeout(vigila, pendent() && (obPas === 'prova_ia' || obPas === 'prova' || obPas === 'reinicia' || obPas === 'connecta') ? 2000 : 5000);
}
document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'visible') vigila(); });
vigila();
}
