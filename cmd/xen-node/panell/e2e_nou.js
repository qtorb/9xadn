// Recorregut del panell nou amb el binari de debò i una IA simulada per stdio.
// Ús: go build -o /tmp/xn ./cmd/xen-node && node cmd/xen-node/panell/e2e_nou.js /tmp/xn [carpeta de captures]
// Cal Playwright amb Chromium. No forma part del binari. Dades sintètiques.
const { chromium } = require('playwright'), { spawn } = require('child_process'), fs = require('fs'), os = require('os'), path = require('path');
const [, , BIN, CAP] = process.argv;
const errors = []; let ultima, tancat = false;
const cal = (c, x) => { if (!c) { errors.push(x); console.log('  FALLA', x); } else console.log('  ok   ', x); };
const espera = ms => new Promise(r => setTimeout(r, ms));

function casa(ias) {
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'xn-')), env = { ...process.env, HOME: home, XEN_NODE_DADES: path.join(home, 'dades'), XEN_NODE_SENSE_NAVEGADOR: '1', BROWSER: 'true', DISPLAY: '', DO_NOT_TRACK: '1', NO_PROXY: '*' };
  delete env.APPDATA; delete env.XDG_DATA_HOME;
  if (ias.includes('claude')) { fs.mkdirSync(path.join(home, '.config/Claude'), { recursive: true }); fs.writeFileSync(path.join(home, '.config/Claude/claude_desktop_config.json'), '{"mcpServers":{"altre":{"command":"x"}}}'); }
  if (ias.includes('cursor')) fs.mkdirSync(path.join(home, '.cursor'));
  return { home, env };
}
async function obre(c) {
  c.proc = spawn(BIN, [], { env: c.env }); let out = '';
  c.proc.stdout.on('data', d => out += d); c.proc.stderr.on('data', d => out += d);
  for (let i = 0; i < 100; i++) { const m = /http:\/\/[\d.:]+\//.exec(out); if (m) { c.url = m[0]; try { await fetch(c.url.replace(/\/$/, '') + '/api/installacio/sense', { method: 'POST', headers: { 'Content-Type': 'application/json', Origin: c.url.replace(/\/$/, '') }, body: '{}' }); } catch (_) {} return c.url; } await espera(50); }
  throw new Error('no arrenca: ' + out);
}
// Una IA que parla amb 9xADN per stdio, com ho fa un client de debò.
async function ia(c, nom, crides) {
  const f = nom.includes('claude') ? '.config/Claude/claude_desktop_config.json' : '.cursor/mcp.json';
  const s = JSON.parse(fs.readFileSync(path.join(c.home, f))).mcpServers['9xadn'], q = spawn(s.command, s.args, { env: c.env });
  let buf = ''; const res = {}; q.stdout.on('data', d => { buf += d; const l = buf.split('\n'); buf = l.pop(); for (const x of l) if (x.trim()) { const j = JSON.parse(x); res[j.id] = j; } });
  const envia = (id, method, params) => q.stdin.write(JSON.stringify({ jsonrpc: '2.0', ...(id ? { id } : {}), method, params }) + '\n');
  const rep = async id => { for (let i = 0; i < 200; i++) { if (res[id]) return res[id]; await espera(25); } throw new Error('sense resposta'); };
  envia(1, 'initialize', { protocolVersion: '2025-06-18', capabilities: {}, clientInfo: { name: nom, version: '1' } }); await rep(1); envia(0, 'notifications/initialized', {});
  const out = []; let id = 2;
  for (const [name, args] of crides) { envia(id, 'tools/call', { name, arguments: args }); out.push(await rep(id++)); }
  q.stdin.end(); q.kill(); return out.map(r => r.result.content[0].text);
}

(async () => {
  const b = await chromium.launch(), pagina = async (mida, L, url) => {
    const ctx = await b.newContext({ viewport: mida, deviceScaleFactor: 2, permissions: ['clipboard-read', 'clipboard-write'], acceptDownloads: true, locale: 'ca-ES' });
    if (L) await ctx.addInitScript(l => { if (!localStorage.getItem('9xadn_lang')) localStorage.setItem('9xadn_lang', l); }, L);
    const p = ultima = await ctx.newPage(); p.setDefaultTimeout(9000);
    p.on('console', m => { if (m.type() === 'error' && !/status of (4\d\d)/.test(m.text()) && !(tancat && /ERR_CONNECTION_REFUSED/.test(m.text()))) errors.push('consola: ' + m.text()); }); p.on('pageerror', e => errors.push('pàgina: ' + e.message));
    await p.goto(url); await p.waitForSelector('h1'); return p;
  };
  const ORD = { width: 1366, height: 860 };
  const foto = async (p, n) => { if (CAP) { await p.waitForTimeout(750); await p.screenshot({ path: path.join(CAP, n + '.png') }); } };
  const text = p => p.evaluate(() => document.querySelector('#arrel').innerText);
  const h1 = p => p.locator('#arrel h1').innerText();

  console.log('Primera vegada, amb Claude Desktop i Grok Build');
  const c = casa(['claude', 'cursor']); await obre(c);
  const p = await pagina(ORD, '', c.url);
  cal(await h1(p) === 'What should your AIs know?', 'obre en anglès amb un navegador en català');
  await p.close(); const q = await pagina(ORD, 'ca', c.url);
  const va = async x => { await q.click(`nav button:visible:has-text("${x}")`); await q.waitForSelector(`nav [aria-current=page]:has-text("${x}")`); };
  await foto(q, '01-escriu');
  await q.click('button:has-text("Més tard")'); await q.waitForSelector('.app'); cal(await q.locator('.falta').count() === 0 && await q.locator('.una').count() === 1, 'Més tard: Inici ensenya el mateix pas');
  await va('Memòria'); cal(!/saved in 9xADN|Say which/.test(await text(q)), 'cap regla de sèrie a la vista'); cal(/Et toca/.test(await text(q)), 'la franja diu què falta');
  await q.click('.falta button'); await q.fill('#c-x', 'ghp_abcdefghijklmnop'); await q.click('button:has-text("Continua")');
  await q.waitForSelector('.avis'); cal(await q.inputValue('#c-x') === 'ghp_abcdefghijklmnop' && /sembla una contrasenya/.test(await text(q)), 'una clau no es desa i el text es queda');
  await q.fill('#c-x', 'Respon-me en català, amb frases curtes.'); await q.waitForTimeout(5600); cal(await q.inputValue('#c-x') === 'Respon-me en català, amb frases curtes.', 'el que s’escriu sobreviu a la consulta periòdica');
  await q.click('button:has-text("Continua")'); await q.waitForSelector('text=Connecta Claude Desktop');
  cal(await q.evaluate(() => document.activeElement.id) === 'c-t', 'el focus va al títol'); cal(/Guardem una còpia/.test(await text(q)), 'Claude ja té fitxer: diu que en guarda una còpia'); await foto(q, '02-connecta');
  await q.click('button:has-text("Faig servir Grok Build")'); cal(!/Guardem una còpia/.test(await text(q)), 'Grok no té fitxer: no promet cap còpia'); await q.click('button:has-text("Faig servir Claude Desktop")');
  await q.evaluate(() => { location.hash = 'primera-vegada'; }); await q.click('button:has-text("Enrere")'); cal(await q.inputValue('#c-x') === 'Respon-me en català, amb frases curtes.', 'Enrere ensenya la frase'); await q.fill('#c-x', 'Respon-me en català.'); await q.click('button:has-text("Continua")');
  await q.waitForSelector('text=Connecta Claude Desktop'); const orgs = () => q.evaluate(() => fetch('/api/organismes').then(r => r.json()));
  let o = await orgs(); cal(o.organismes[0].regles_humanes.length === 1 && o.organismes[0].regles_humanes[0].regla === 'Respon-me en català.', 'tornar enrere edita la regla, no en fa una altra');
  await q.click('.accions .pri'); await q.waitForSelector('text=Pregunta-ho a Claude Desktop'); await q.reload(); await q.waitForSelector('text=Pregunta-ho a Claude Desktop'); cal(true, 'després de recarregar, el pas es dedueix'); await foto(q, '03-copia');
  await q.click('.accions .pri'); await q.waitForSelector('text=Ara ves a Claude Desktop'); cal(await q.evaluate(() => navigator.clipboard.readText()) === 'Llegeix 9xADN i digues-me què hi he escrit.', 'la pregunta és al porta-retalls'); await foto(q, '04-espera');
  const r = await ia(c, 'claude-ai', [['9x_memoria_llegeix', {}]]); cal(/Respon-me en català/.test(r[0]) && !/saved in 9xADN/.test(r[0]), 'la IA llegeix la frase i cap regla de sèrie');
  await q.waitForSelector('text=Claude Desktop ja ho sap', { timeout: 6000 }); await foto(q, '05-ja-ho-sap'); await q.click('button:has-text("Acaba")'); await q.waitForSelector('text=Ara no has de fer res aquí'); await foto(q, '06-inici');

  console.log('Memòria');
  await va('Memòria'); await q.click('button:has-text("Escriu una nota")'); await q.waitForSelector('#e-ti'); await q.fill('#e-ti', 'Preu final de Tramuntana'); await q.fill('#e-x', '12.400 € sense IVA.'); await q.fill('#e-pr', 'Tramuntana'); await q.click('.edit .pri'); await q.waitForSelector('text=Nota desada');
  await q.evaluate(async () => { const f = (r, c) => fetch(r, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(c) }); await f('/api/memoria', { accio: 'crea', clau: 'Tarifa de Vidal', valor: '85 € per hora', projecte: 'Vidal' }); });
  await ia(c, 'claude-ai', [['9x_memoria_desa', { agent: 'claude', clau: 'client/contacte_tramuntana', valor: 'Clara, clara@tramuntana.example <img src=x onerror="window.dolent=1">', projecte: 'Tramuntana' }], ['9x_memoria_desa', { agent: 'claude', clau: 'Preu final de Tramuntana', valor: 'x' }], ['9x_memoria_desa', { agent: 'claude', clau: 'k', valor: 'ghp_abcdefghijklmnop' }]]);
  await q.waitForSelector('text=Client contacte tramuntana', { timeout: 8000 }); cal((await text(q)).includes('<img src=x') && !await q.evaluate(() => window.dolent), 'una nota amb HTML es veu com a text'); await foto(q, '07-memoria');
  const N = 'client/contacte_tramuntana', obreN = async x => { if (await q.locator(`[data-a=mostra][data-v="${x}"]`).getAttribute('aria-expanded') !== 'true') await q.click(`[data-a=mostra][data-v="${x}"]`); };
  await obreN(N); await q.click(`[data-a=arxiva]`); await q.waitForSelector('#toast >> text=Desfés'); await q.click('#toast button'); await q.waitForSelector('[data-a=arxiva]'); cal(true, 'arxivar i desfer');
  await q.click('[data-a=arxiva]'); await q.waitForSelector('#toast >> text=Arxivada'); await q.click(`[data-a=esborra]`); await q.waitForSelector('#toast >> text=Esborra'); cal(await q.locator(`[data-v="${N}"]`).count() === 0, 'esborrada'); await q.click('#toast button'); await q.waitForSelector(`[data-v="${N}"]`);
  let m = await q.evaluate(() => fetch('/api/memoria').then(r => r.json())); cal(m.notes.find(n => n.clau === N).tier === 'archive', 'desfer un esborrat conserva l’arxiu');
  await obreN('Preu final de Tramuntana'); await q.click('[data-a=edita]'); cal(await q.inputValue('#e-pr') === 'Tramuntana' && await q.locator('#e-pl option').count() === 2, 'la nota ensenya el seu projecte i proposa els que hi ha'); await q.fill('#e-ti', 'Preu de Tramuntana'); await q.fill('#e-x', '12.500 € sense IVA.'); await q.click('.edit .pri'); await q.waitForSelector('text=Nota desada');
  m = await q.evaluate(() => fetch('/api/memoria').then(r => r.json())); const pr = m.notes.find(n => n.clau === 'Preu de Tramuntana'); cal(m.notes.length === 3 && pr.projecte === 'Tramuntana' && pr.nomes_lectura, 'canviar el títol conserva projecte i protecció');
  await obreN('Preu de Tramuntana'); await q.click('[data-a=edita]'); await q.fill('#e-x', '12.600 € sense IVA.'); await q.click('.edit .pri'); await q.waitForSelector('text=12.600'); await q.waitForSelector('text=Nota desada'); await obreN('Preu de Tramuntana'); await q.click('[data-a=versions]'); await q.waitForSelector('dialog >> text=12.500'); await foto(q, '08-versions'); await q.click('dialog [data-a=restaura]'); await q.waitForSelector('main >> text=12.500'); cal(true, 'torna a una versió anterior');

  console.log('Assistents');
  await q.evaluate(() => fetch('/api/organismes/edita', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id: 'multi-llm-context', acces_assistents: { other: { nivell_maxim: 'core' }, '*': { amaga_correus: true } } }) }));
  await va('Assistents'); await q.click('.ia .fila'); await q.waitForSelector('.lim'); await q.waitForTimeout(5200); cal(await q.getAttribute('[data-v=amaga_correus]', 'aria-checked') === 'true', 'hereta el límit de «*»');
  await q.click('.xip >> text=Tramuntana'); await q.waitForSelector('text=Llegeix 2 de 3 notes'); await q.click('[data-v=amaga_imports]'); await q.waitForSelector('text=Ho llegeix així'); await foto(q, '09-assistents');
  o = await orgs(); const ac = o.organismes[0].governanca.acces_assistents; cal(ac.other.nivell_maxim === 'core' && ac['*'].amaga_correus && ac['claude-desktop'].amaga_imports, 'el mapa sencer es conserva');
  const lle = (await ia(c, 'claude-ai', [['9x_memoria_llegeix', { inclou_arxiu: true }]]))[0]; cal(/import amagat/.test(lle) && /correu amagat/.test(lle) && !/Vidal|85 €|12\.500/.test(lle), 'la IA rep el que diu la pantalla');
  await q.click('[data-a=prova]'); await q.waitForSelector('text=Pregunta-ho a Claude Desktop'); await q.click('.accions .pri'); await q.waitForSelector('text=Ara ves a'); await q.waitForTimeout(4500); cal(await h1(q) === 'Ara ves a Claude Desktop', 'provar la connexió no val amb una lectura d’abans');
  await ia(c, 'claude-ai', [['9x_memoria_llegeix', {}]]); await q.waitForSelector('text=ja ho sap', { timeout: 6000 }); await q.click('button:has-text("Acaba")'); await q.waitForSelector('.ia'); cal(true, 'provar la connexió avança amb la lectura nova');
  // Una altra IA que no té fitxer; el fitxer malmès surt al costat.
  fs.writeFileSync(path.join(c.home, '.cursor/mcp.json'), '{ no json'); await q.click('.ia .fila.off'); await q.waitForSelector('text=Connecta Grok Build'); await q.click('.accions .pri'); await q.waitForSelector('text=No hem pogut connectar Grok Build'); cal(/té un error/.test(await text(q)) && fs.readFileSync(path.join(c.home, '.cursor/mcp.json'), 'utf8') === '{ no json', 'fitxer malmès: ho diu i no el toca'); await foto(q, '10-error-connexio');
  fs.unlinkSync(path.join(c.home, '.cursor/mcp.json')); await q.click('button:has-text("Torna-ho a provar")'); await q.waitForSelector('text=Pregunta-ho a Grok Build'); await q.click('button:has-text("Més tard")'); await q.waitForSelector('.ia');

  console.log('Peticions');
  const prop = (x, mes) => ['9x_accio_proposa', { agent: 'claude', accio: 'canvia', resum: x, ...mes }];
  await ia(c, 'claude-ai', [prop('Apujar el preu final a 13.200 €', { recurs: 'Preu de Tramuntana', evidencies: ['el correu del 22 de desembre'] }), prop('Enviar el pressupost', { recurs: 'correu a clara' }), prop('Canviar el contacte', { recurs: 'client/contacte_tramuntana' })]);
  await va('Inici'); await q.waitForSelector('.decideix', { timeout: 8000 }); let x = await text(q); cal(/Ara\s+12\.500/.test(x) && /ho ha mirat a: el correu/.test(x) && /N’hi ha 2 més/.test(x) && await h1(q) === 'Apujar el preu final a 13.200 €', 'petició amb la nota, el perquè i les que esperen'); await foto(q, '11-peticio');
  await q.click('[data-a=aprova]'); await q.waitForSelector('text=Enviar el pressupost'); x = await text(q); cal(!/\bAra\n/.test(x) && !/Et portem a la nota/.test(x) && /rep el teu sí/.test(x), 'sense nota no s’endevina res'); cal(/Sobre\s+correu a clara/.test(x) && !/canvia/.test(x), 'es veu el recurs quan no és una nota'); await q.click('#q-tot summary'); cal(/Acció\s+canvia/.test(await text(q)), 'la petició sencera, si la persona l’obre');
  await q.click('[data-a=rebutja]'); await q.waitForSelector('text=Canviar el contacte'); await q.click('[data-a=aprova]'); await q.waitForSelector('text=Has dit que sí'); await q.click('button:has-text("Obre la nota")'); await q.waitForSelector('#e-x'); cal(await q.inputValue('#e-x') === '12.500 € sense IVA.', 'porta a la nota que cal canviar'); await q.click('button:has-text("Cancel·la")');
  await va('Activitat'); await q.waitForSelector('.fet-a'); x = await text(q); cal(/volgut canviar una nota protegida/.test(x) && /sembla una contrasenya/.test(x) && /Claude no té permís per fer això/.test(x) && /Has aprovat/.test(x) && /amb els seus límits/.test(x) && (x.match(/ha llegit la memòria/g) || []).length <= 2 && !/Claude Desktop|claude-desktop|vegades|Una altra IA|ursor/.test(x), 'activitat: lectures, frenades i decisions'); await foto(q, '12-activitat');
  await q.click('.seg >> text=Aturat'); cal(await q.locator('.fet-a').count() === 2, 'filtre d’aturades');

  console.log('Pausa i configuració');
  await ia(c, 'claude-ai', [prop('Enviar un recordatori')]); await va('Inici'); await q.waitForSelector('.decideix', { timeout: 8000 });
  await q.click('.peu [data-a=pausa]'); await q.waitForSelector('dialog[open] >> text=Vols pausar totes les IA?'); cal(await q.evaluate(() => document.activeElement.dataset.a) === 'dlgx', 'pausar amb peticions pendents ho pregunta, amb el focus a Cancel·la'); await foto(q, '13a-pregunta-pausa');
  await q.keyboard.press('Enter'); await q.waitForSelector('.decideix'); cal(await q.locator('dialog[open]').count() === 0, 'cancel·lar no pausa'); await q.click('.peu [data-a=pausa]'); await q.click('dialog .pri'); await q.waitForSelector('text=Totes les IA estan en pausa'); const pa = (await ia(c, 'claude-ai', [['9x_memoria_desa', { agent: 'claude', clau: 'z', valor: 'z' }]]))[0]; cal(/abans de la pausa ja no valen/.test(await text(q)), 'la pausa diu què passa amb les peticions'); cal(/aturat_pel_propietari/.test(pa), 'en pausa, la IA no pot desar'); await foto(q, '13-pausa'); await q.click('.camp .pri'); await q.waitForSelector('.calma');
  await q.click('.peu [data-v=configuracio]'); await q.click('button:has-text("Els teus organismes")'); await q.waitForSelector('.org-f'); await foto(q, '14-configuracio');
  await q.locator('.org-f').first().locator('.icb').click(); await q.click('.menu [data-a=orgnom]'); await q.fill('#e-n', 'La meva feina'); await q.click('dialog .pri'); await q.waitForSelector('.quin >> text=La meva feina'); await q.locator('.org-f').first().locator('.icb').click(); await q.click('.menu [data-a=orgnom]'); await q.fill('#e-n', 'El meu context'); await q.keyboard.press('Enter'); await q.waitForSelector('.quin >> text=El meu context'); cal(true, 'canvia el nom d’un organisme');
  const amb = () => q.locator('.org-f').first().locator('.icb'); await amb().click(); let d = q.waitForEvent('download'); await q.click('.menu [data-a=baixa]'); const paq = path.join(c.home, 'copia.9x.json'); await (await d).saveAs(paq); cal(JSON.parse(fs.readFileSync(paq)).organism.memoria.length === 3, 'exporta l’organisme sencer');
  let fc = q.waitForEvent('filechooser'); await q.click('button:has-text("Importa un fitxer")'); await (await fc).setFiles(paq); await q.waitForSelector('text=Importat: copia.9x.json'); o = await orgs(); cal(o.organismes.length === 2 && o.actiu_id === 'multi-llm-context' && await q.locator('.org-f').count() === 2, 'importa sense canviar el que està en ús');
  await q.locator('.org-f').nth(1).locator('.icb').click(); await q.click('button:has-text("Hiberna")'); await q.waitForSelector('text=Hibernat: es queda'); await q.click('.org-f [data-a=orgusa]'); await q.waitForTimeout(400); o = await orgs(); cal(o.actiu_id !== 'multi-llm-context' && o.organismes.find(y => y.id === o.actiu_id).estat === 'actiu', 'fer servir un organisme hibernat el desperta');
  await q.click('.org-f [data-a=orgusa]'); await q.waitForTimeout(400); await q.locator('.org-f').nth(1).locator('.icb').click(); await q.click('.menu .per'); await q.waitForSelector('dialog[open]'); await q.click('dialog .per'); await q.waitForTimeout(500); o = await orgs(); cal(o.organismes.length === 1, 'esborra amb confirmació');
  await amb().click(); cal(await q.locator('.menu .per').count() === 0, 'l’últim organisme no es pot esborrar'); await q.keyboard.press('Escape');
  await q.locator('.dins [data-a=orgnou]').click(); await q.waitForSelector('#c-x'); await q.fill('#c-x', 'token ghp_abcdefghijklmnop'); await q.click('button:has-text("Continua")'); await q.waitForSelector('.avis'); o = await orgs(); cal(o.organismes.length === 1 && o.actiu_id === 'multi-llm-context', 'un organisme nou refusat no deixa rastre'); await q.fill('#c-x', 'Només feina.'); await q.click('button:has-text("Continua")'); await q.waitForSelector('text=Regla desada'); o = await orgs(); cal(o.organismes.length === 2 && o.organismes[1].nom === 'El meu context 2' && o.organismes[1].regles_humanes.length === 1, 'organisme nou amb una sola regla');
  await q.click('.peu [data-v=configuracio]'); for (const [g, n] of [['Les teves dades', '15-dades'], ['Còpies de seguretat', '16-copies'], ['Aplicació', '17-aplicacio'], ['Opcions tècniques', '18-tecniques']]) { await q.click('h2 >> text=' + g); await foto(q, n); if (g[0] === 'C') cal(/Com estava abans de l’últim canvi/.test(await text(q)), 'la còpia de Claude hi és'); }
  await q.click('[data-a=carpeta]'); await q.fill('#e-g', '/no/existeix'); await q.click('.repo .sec'); await q.waitForSelector('.repo .avis'); cal(await q.inputValue('#e-g') === '/no/existeix', 'una carpeta que no val ho diu al costat'); await q.click('.repo >> text=Cancel·la');
  await q.click('.opc [data-a=tecnic]'); await q.waitForURL('**/tecnic'); cal(/Brots i colònia/.test(await q.content()), 'obre el panell tècnic'); await q.goBack(); await q.waitForSelector('.app');

  console.log('Tres idiomes i tres mides');
  await q.evaluate(() => fetch('/api/organismes/actiu', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{"id":"multi-llm-context"}' }));
  await ia(c, 'claude-ai', [prop('Apujar el preu final a 13.200 €', { recurs: 'Preu de Tramuntana', evidencies: ['el correu del 22 de desembre'] })]);
  const comprova = async (p, nom) => {
    const z = await p.evaluate(() => { const d = document.documentElement, v = document.querySelector('#arrel').innerText; return { des: d.scrollWidth - d.clientWidth, h1: document.querySelectorAll('#arrel h1').length, pri: document.querySelectorAll('#arrel .pri').length, clau: (v.match(/\b(?:home|see|mem|ai|act|set|c|e|x|nav|org|sub|hint|foot)\.[a-z]\w*/g) || []).join(), tec: /9x_|\/home|\/tmp|criteri\/|multi-llm|contacte_/.test(v), obj: [...document.querySelectorAll('#arrel button')].filter(e => { const r = e.getBoundingClientRect(); return r.width && (r.right > d.clientWidth + 1 || r.left < -1) && !e.closest('.seg'); }).length }; });
    if (z.des > 0 || z.h1 !== 1 || z.pri > 1 || z.clau || (z.tec && !nom.includes('configuracio')) || z.obj) cal(false, `${nom}: ${JSON.stringify(z)}`);
  };
  let vistes = 0;
  await Promise.all(['en', 'ca', 'es'].map(async L => { for (const w of [1366, 720, 390]) {
    const p = await pagina({ width: w, height: 844 }, L, c.url + '#inici'); await p.waitForSelector('.decideix');
    for (const v of ['inici', 'memoria', 'assistents', 'activitat', 'configuracio']) {
      await p.evaluate(h => { location.hash = h; }, v); await p.waitForTimeout(80); await comprova(p, `${L} ${w} ${v}`); vistes++;
      if (CAP && L === 'ca' && w !== 720) await foto(p, `${w}-${v}`);
      if (v === 'assistents') { await p.click('.ia .fila'); await comprova(p, `${L} ${w} assistents obert`); }
      if (v === 'memoria') { await p.click('[data-a=nova]'); await p.waitForSelector('#e-ti'); await comprova(p, `${L} ${w} nota nova`); await p.keyboard.press('Escape'); await p.click('.nf'); await comprova(p, `${L} ${w} nota oberta`); }
      if (v === 'configuracio') for (const g of await p.locator('.grup-c h2 button').all()) { await g.click(); await comprova(p, `${L} ${w} configuracio`); }
    }
    await p.context().close();
  } }));
  cal(true, `${vistes} pantalles revisades`);

  console.log('Sense ratolí, sense 9xADN i sense cap IA');
  const k = await pagina(ORD, 'ca', c.url); await k.waitForSelector('.decideix'); for (let i = 0; i < 40; i++) { await k.keyboard.press('Tab'); if (await k.evaluate(() => document.activeElement.dataset.a) === 'rebutja') break; } await k.keyboard.press('Enter'); await k.waitForSelector('.calma'); cal(await k.evaluate(() => document.activeElement.tagName) === 'H1', 'rebutjar amb el teclat; el focus va al títol');
  await k.waitForTimeout(3300); cal(await k.locator('#toast').isHidden(), 'l’avís marxa als 3 segons');
  await k.evaluate(() => { location.hash = 'configuracio'; }); await k.click('h2 >> text=Aplicació'); tancat = true; await k.click('[data-a=surt]'); await k.waitForSelector('text=9xADN s’ha tancat'); cal(true, 'tanca');
  await q.waitForSelector('text=9xADN no està en marxa', { timeout: 9000 }); cal(true, 'si 9xADN no respon, ho diu a dalt'); await foto(q, '19-no-respon');
  const c2 = casa([]); await obre(c2); const s = await pagina(ORD, 'ca', c2.url); await s.click('button:has-text("Continua")'); await s.waitForSelector('text=No hem trobat'); await foto(s, '20-cap-ia'); fs.mkdirSync(path.join(c2.home, '.cursor')); await s.click('button:has-text("Torna a mirar")'); await s.waitForSelector('text=Connecta Grok Build'); cal(true, 'troba la IA quan s’instal·la');
  await s.click('.accions .pri'); await s.waitForSelector('text=Pregunta-ho'); await s.context().clearPermissions(); await s.evaluate(() => { navigator.clipboard.writeText = () => Promise.reject(new Error('no')); }); await s.click('.accions .pri'); await s.waitForTimeout(100); cal(await s.evaluate(() => String(getSelection())) === 'Llegeix 9xADN i digues-me què hi he escrit.', 'si no deixa copiar, la pregunta queda seleccionada'); await s.keyboard.press('Control+C'); await s.waitForSelector('text=Ara ves a Grok Build'); cal(true, 'copiar-la a mà també avança');
  await ia(c2, 'grok-shell', [['9x_memoria_llegeix', {}]]); await s.waitForSelector('text=Grok Build ja ho sap', { timeout: 6000 }); cal(true, 'recorregut sencer amb Grok Build');
  c2.proc.kill(); await b.close();
  for (const y of [c, c2]) fs.rmSync(y.home, { recursive: true, force: true });
  console.log(errors.length ? `\n${errors.length} errors:\n` + errors.join('\n') : '\nTot bé.'); process.exit(errors.length ? 1 : 0);
})().catch(async e => { console.error(e.message, errors); if (CAP && ultima) await ultima.screenshot({ path: path.join(CAP, 'falla.png') }).catch(() => {}); process.exit(1); });
