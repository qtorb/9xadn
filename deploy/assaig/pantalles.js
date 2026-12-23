// 9xADN · assaig de les pantalles de la beta contra la màquina virtual: Caddy,
// xen-api, xen-id i el motor de veritat, en un mòbil emulat. Va fora de la
// màquina, amb un túnel cap al seu 443, i llegeix els correus de la bústia de prova:
//
//   ssh -N -L 8443:127.0.0.1:443 …
//   S='…/s' node pantalles.js FASE N        (S: l'ordre que entra a la màquina)
//
// alta: els tres passos, fins a la primera lectura; surt i torna a entrar amb el
//   codi del correu. contrasenya: la nova, amb l'enllaç del correu. app: entra amb
//   l'app de codis (TOTP='otpauth://…'), i cap pantalla no li ofereix el correu.
// demana, enllac i tancat: esborrar el compte, com a B6. tancades: altes tancades.
// Tot SINTÈTIC.
const { chromium, devices } = require('playwright')
const { createHmac } = require('crypto')
const { execFileSync } = require('child_process')
const fs = require('fs')
const [, , fase, n] = process.argv
const adreca = `prova${n}@assaig.test`
const pwVella = 'una frase de pas ben llarga per al compte ' + n
const pwNova = pwVella + ' nova'
const marca = `/tmp/pantalles-pw-${n}` // la contrasenya nova, entre una fase i la següent
const pw = () => (fs.existsSync(marca) ? pwNova : pwVella)
const url = 'https://app.assaig.localhost'
const be = t => console.log('  bé: ' + t)
let usat = ''

// ---- la bústia de la màquina
const LLEGEIX = `
import email, glob, json
r = []
for f in sorted(glob.glob('/opt/assaig/bustia/*-${adreca}')):
    m = email.message_from_file(open(f, newline=''))
    r.append([f, m.get_payload(decode=True).decode()])
print(json.dumps(r))`
const bustia = () => JSON.parse(execFileSync(process.env.S, ['sudo python3 -'], { input: LLEGEIX, maxBuffer: 1 << 26 }))
async function correu(quants, que) { // el primer correu amb que, després dels quants primers
  for (let i = 0; i < 40; i++) {
    for (const [, cos] of bustia().slice(quants)) { const m = que.exec(cos); if (m) return m[0] }
    await new Promise(r => setTimeout(r, 1500))
  }
  throw new Error('no arriba cap correu amb ' + que)
}
const XIFRES = /\b\d{6}\b/

function codiApp() {
  const s = new URL(process.env.TOTP).searchParams.get('secret')
  let bits = ''
  for (const c of s) bits += 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'.indexOf(c).toString(2).padStart(5, '0')
  const k = Buffer.from(bits.match(/.{8}/g).map(b => parseInt(b, 2)))
  const t = Buffer.alloc(8)
  t.writeBigUInt64BE(BigInt(Math.floor((Date.now() + Number(process.env.DESFASE || 0) * 1000) / 30000)))
  const h = createHmac('sha1', k).update(t).digest()
  return String((h.readUInt32BE(h[19] & 15) & 0x7fffffff) % 1e6).padStart(6, '0')
}
async function codiNou() { // un codi de l'app només val un cop
  while (codiApp() === usat) await new Promise(r => setTimeout(r, 1000))
  return (usat = codiApp())
}

async function main() {
  const b = await chromium.launch({ args: ['--host-resolver-rules=MAP app.assaig.localhost:443 127.0.0.1:' + (process.env.PORT || 8443)] })
  const c = await b.newContext({ ...devices['Pixel 7'], locale: 'ca-ES', timezoneId: 'Europe/Madrid', ignoreHTTPSErrors: true, acceptDownloads: true })
  const g = await c.newPage()
  g.setDefaultTimeout(90000)
  const errors = []
  g.on('pageerror', e => errors.push(String(e)))
  const rebuts = new Map()
  g.on('response', r => { if (!r.url().includes('/api/')) rebuts.set(new URL(r.url()).pathname, r.status()) })
  g.on('request', r => { if (!r.url().startsWith(url) && !/^(blob|data):/.test(r.url())) errors.push('petició a fora: ' + r.url()) })
  g.on('console', m => { if (/Content Security Policy|Refused to/i.test(m.text())) errors.push('CSP: ' + m.text().slice(0, 200)) })
  // La lletra de la marca s'ha demanat, ha arribat i la fa servir el text.
  const lletra = async () => {
    const x = await g.evaluate(async () => {
      await document.fonts.ready
      return { bona: [...document.fonts].filter(f => /Inter Tight/.test(f.family) && f.status === 'loaded').length, cos: getComputedStyle(document.body).fontFamily }
    })
    const w = rebuts.get('/inter-tight.woff2')
    if (!x.bona || !/Inter Tight/.test(x.cos) || (w !== 200 && w !== 304)) throw new Error(`la lletra no hi és: ${JSON.stringify(x)}, resposta ${w}`)
    be(`Inter Tight: resposta ${w}, carregada, i és la del text`)
  }
  const toca = nom => g.getByRole('button', { name: nom, exact: true }).click()
  const titol = async nom => { await g.getByRole('heading', { name: nom }).first().waitFor(); return g.locator('main:visible').first().innerText() }
  const pas = nom => g.locator(`[data-pantalla="${nom}"]`).waitFor()
  // Mai de la pàgina sencera: per fer-la, el navegador posa la finestra a 4 × 4 píxels un moment, el
  // dibuix no hi cap i Avui passa a Fitxes.
  const foto = async nom => { if (process.env.CAPTURES) await g.screenshot({ path: `${process.env.CAPTURES}/${nom}.png` }) }
  const primer = async contrasenya => {
    await g.locator('#correu').waitFor()
    await g.fill('#correu', adreca)
    await g.fill('#contrasenya', contrasenya || pw())
    await g.locator('#f-entrada [type=submit]').click()
  }
  const entra = async () => {
    const q = process.env.TOTP ? 0 : bustia().length
    await primer()
    await g.locator('#e-codi').waitFor()
    await g.fill('#e-codi', process.env.TOTP ? await codiNou() : await correu(q, XIFRES)) // s'envia sol
  }
  const surt = async () => { await toca('Compte'); await toca('Surt'); await g.locator('#f-entrada').waitFor() }
  const demana = async () => {
    await toca('Compte')
    await toca('Esborra l’organisme i el compte')
    await toca('Continua')
    await titol('Confirma que ho vols esborrar')
    await g.fill('#d2-contrasenya', pw())
    if (process.env.TOTP) await g.fill('#d2-codi', await codiNou())
    else if (await g.locator('#d2-codi').isVisible()) throw new Error('demana un codi, i sense app no en cal cap')
    await foto('esborra_confirma')
    await g.locator('#b-d2').click()
    return titol('L’organisme està aturat')
  }

  if (fase === 'tancades') {
    await g.goto(url + '/beta?l=ca')
    await pas('aturades-b')
    await foto('altes_tancades')
    be('altes tancades: ' + (await g.locator('main').innerText()).replace(/\s+/g, ' ').slice(0, 160))
  } else if (fase === 'alta') {
    const t0 = Date.now()
    await g.goto(url + '/beta?l=ca')
    await pas('compte-b')
    await foto('alta_1')
    await lletra()
    await g.getByLabel('Correu').fill(adreca)
    await g.getByLabel('Contrasenya').fill(pwVella)
    if (await g.locator('#major').count()) await g.locator('#major').check()
    let q = bustia().length
    await toca('Continua')
    await pas('codi-b')
    await foto('alta_2')
    const x = await correu(q, XIFRES)
    await g.locator('.codi6').fill(x === '000000' ? '000001' : '000000')
    await g.locator('.err:visible').waitFor()
    be('un codi que no és: ' + await g.locator('.err').innerText())
    await g.locator('.codi6').fill(x) // s'envia sol
    await pas('repos-b')
    await foto('alta_3')
    if (/QR|codis de recuperació/i.test(await g.locator('main').innerText())) throw new Error("encara surten l'app o els codis")
    be("el compte ha nascut amb el codi del correu, sense app ni codis de recuperació")
    for (const r of ['exemple/un', 'https://github.com/exemple/dos']) { // el nom, o l'enllaç
      await g.getByLabel('Repositori').fill(r)
      await toca('Afegeix-lo')
    }
    await g.getByLabel('Repositori').fill('exemple/tres')
    await toca('Comença')
    await pas('feta-b')
    await foto('alta_feta')
    be(`primera lectura feta, ${Math.round((Date.now() - t0) / 1000)} s des de la primera pantalla`)
    await toca('Ves a Avui')
    await g.locator('#b-compte').waitFor()
    const v = await g.evaluate(async () => (await fetch('/api/xen/avui')).json())
    await g.waitForTimeout(1500) // les etiquetes surten amb una animació
    await foto('avui_dia_1')
    if ((v.fitxes || []).length !== 3 || v.mirats !== 3) throw new Error(`Avui és buit el primer dia: ${v.estat}, ${(v.fitxes || []).length} fitxes, ${v.mirats} mirats`)
    await g.locator('#org-lloc svg#org').waitFor()
    be('Avui, el primer dia: ' + (await g.locator('main:visible').first().innerText()).replace(/\s+/g, ' ').slice(0, 300))
    await surt()
    q = bustia().length
    await primer('aquesta no és la contrasenya')
    await g.locator('#e-error:visible').waitFor()
    if (await g.locator('#f-segon').isVisible()) throw new Error('passa al segon pas amb una contrasenya dolenta')
    be('contrasenya dolenta: ' + await g.locator('#e-error').innerText())
    await primer()
    await g.locator('#e-codi').waitFor()
    await foto('entrada_correu')
    const vell = await correu(q, XIFRES)
    const q2 = bustia().length
    const text = (await g.locator('#f-segon').innerText()).replace(/\s+/g, ' ')
    for (const s of ['#b-e-canvia', '#b-recupera']) if (await g.locator(s).isVisible()) throw new Error('en mode correu surt ' + s)
    be('segon pas: ' + text.slice(0, 160))
    await g.locator('#b-altre:enabled').click()
    const nou = await correu(q2, XIFRES)
    if (vell !== nou) {
      await g.fill('#e-codi', vell)
      await g.locator('#segon-error:visible').waitFor()
      be("després d'«Envia'n un altre», el d'abans ja no val")
    }
    await g.fill('#e-codi', nou)
    await g.locator('#b-compte').waitFor()
    be('entra amb el nou i veu el seu organisme')
  } else if (fase === 'avui') { // el disseny nou d'Avui (PR 240), amb el compte de la fase alta
    await g.goto(url + '/')
    await entra()
    await g.locator('#b-compte').waitFor()
    await g.locator('#org-lloc svg#org').waitFor()
    await g.locator('#org [role=button], #org button, #org-lloc button').first().waitFor()
    await lletra()
    for (const f of ['/organisme.js', '/organisme.css', '/xen.js', '/xen.css']) if (![200, 304].includes(rebuts.get(f))) throw new Error(`${f}: ${rebuts.get(f)}`)
    await g.waitForTimeout(1500) // les etiquetes surten amb una animació
    await foto('avui_grafic')
    const noms = ['un', 'dos', 'tres']
    for (const x of noms) await g.getByRole('button', { name: new RegExp('^' + x + ': ') }).waitFor()
    const veu = await g.locator('#org .etiqueta').evaluateAll(es => es.map(e => [getComputedStyle(e).opacity, e.textContent]))
    if (veu.length !== 3 || veu.some(x => x[0] !== '1')) throw new Error('les etiquetes no es veuen: ' + JSON.stringify(veu))
    be('gràfic: ' + (await g.locator('#avui').innerText()).replace(/\s+/g, ' ').slice(0, 300))
    await g.getByRole('button', { name: /^un: / }).press('Enter')
    await g.getByRole('heading', { name: 'un', exact: true }).waitFor()
    if (!/#projecte-\d+$/.test(g.url())) throw new Error('adreça: ' + g.url())
    await g.waitForTimeout(1500) // les etiquetes surten amb una animació
    await foto('avui_projecte')
    be('un projecte: ' + (await g.locator('#avui').innerText()).replace(/\s+/g, ' ').slice(0, 300))
    await g.goBack()
    await g.getByRole('button', { name: /^un: / }).waitFor()
    be('enrere torna a Avui')
    const fitxes = g.getByRole('button', { name: 'Fitxes', exact: true }).or(g.getByRole('tab', { name: 'Fitxes' })).or(g.getByRole('radio', { name: 'Fitxes' }))
    await fitxes.first().click()
    await g.waitForTimeout(500)
    const t = await g.locator('#avui').innerText()
    for (const x of noms) if (!t.includes(x)) throw new Error(`a Fitxes no hi ha ${x}: ${t.slice(0, 200)}`)
    await foto('avui_fitxes')
    // Un títol que ja comença com una fórmula: el motor escriu els seus, i es posa pel mig, a la resposta.
    const dolent = '=HYPERLINK("https://exemple.test";"x"), \'y\'\r\n+1 (a) ) \\ <img src=x onerror=alert(1)>'
    const v = await g.evaluate(async () => (await fetch('/api/xen/avui')).json())
    v.troballes[0].titol = dolent
    await g.route('**/api/xen/avui', r => r.fulfill({ json: v }))
    await g.reload()
    await g.getByRole('button', { name: 'Fitxes', exact: true }).waitFor()
    if (await g.locator('#avui img').count()) throw new Error('el títol hostil ha fet una etiqueta')
    if (!g.url().includes('#fitxes')) throw new Error("el mode no és a l'adreça: " + g.url())
    const boto = nom => g.getByRole('button', { name: new RegExp(nom) }).or(g.getByRole('link', { name: new RegExp(nom) })).first()
    let abans = errors.length
    const espera = g.waitForEvent('download')
    await boto('CSV').click()
    const d = await espera
    await d.saveAs(`${process.env.CAPTURES}/baixat.csv`)
    await g.waitForTimeout(1500)
    be(`CSV: baixat com a ${d.suggestedFilename()}, des de ${d.url().slice(0, 40)}; errors i peticions a fora: ${errors.length - abans}`)
    // El PDF el fa el diàleg d'imprimir del navegador, que sense finestra no
    // surt: es compta que la pantalla el demana i s'imprimeix tal com ha quedat.
    abans = errors.length
    await g.evaluate(() => { window.impres = 0; window.print = () => { window.impres++ } })
    await boto('PDF').click()
    await g.waitForFunction(() => window.impres === 1)
    await g.pdf({ path: `${process.env.CAPTURES}/baixat.pdf`, format: 'A4' })
    await g.waitForTimeout(1500)
    be(`PDF: la pantalla demana imprimir un cop, i imprès; errors i peticions a fora: ${errors.length - abans}`)
    const desat = await g.evaluate(async () => [localStorage.length, sessionStorage.length, (await indexedDB.databases()).length, (await caches.keys()).length, document.cookie.length])
    if (desat.some(x => x)) throw new Error('desa coses al dispositiu: ' + desat)
    be('res desat al dispositiu')
    await g.unroute('**/api/xen/avui')
    await g.reload()
    await boto('CSV').waitFor()
    be("recarregat, continua a Fitxes, per l'adreça")
    be('fitxes: ' + t.replace(/\s+/g, ' ').slice(0, 400))
    await g.setViewportSize({ width: 1280, height: 800 })
    await g.waitForTimeout(500)
    await foto('avui_ordinador')
    if (!await g.evaluate(() => document.documentElement.scrollWidth <= innerWidth)) throw new Error("es desplaça de costat a l'ordinador")
  } else if (fase === 'mides') { // Gràfic o Fitxes, en mòbils petits, amb projectes quiets i molt actius
    await g.goto(url + '/')
    await entra()
    await g.locator('#b-compte').waitFor()
    const v = await g.evaluate(async () => (await fetch('/api/xen/avui')).json())
    const setmana = [[0, 9, 14, 2, 21, 6, 12], [3, 0, 8, 17, 5, 11, 4], [12, 7, 0, 0, 9, 23, 15]]
    const casos = { 'com ve del servidor': x => x, 'setmana molt activa': x => { x.fitxes.forEach((f, i) => f.activitat.forEach((d, j) => { d.n = setmana[i % 3][j]; d.sencer = true })); return x } }
    casos['setmana molt activa i noms llargs'] = x => JSON.parse(JSON.stringify(casos['setmana molt activa'](x)).replaceAll('exemple/un', 'exemple/servidor-de-comandes').replaceAll('exemple/dos', 'exemple/web-de-la-botiga-nova').replaceAll('exemple/tres', 'exemple/dades-i-informes-anuals'))
    let actual = x => x
    await g.route('**/api/xen/avui', r => r.fulfill({ json: actual(JSON.parse(JSON.stringify(v))) }))
    let mals = 0
    for (const [w, h] of [[390, 664], [375, 667], [360, 640], [412, 839]]) for (const [nom, f] of Object.entries(casos)) {
      actual = f
      await g.setViewportSize({ width: w, height: h })
      await g.reload()
      await g.locator('#modes').waitFor()
      await g.waitForTimeout(1500)
      const dibuix = await g.locator('#org-lloc svg#org').isVisible(), noms = await g.locator('#org .etiqueta').count()
      const ample = await g.evaluate(() => document.documentElement.scrollWidth <= innerWidth)
      const bo = dibuix && noms === 3 && ample
      mals += !bo && w >= 375
      console.log(`  ${bo ? 'bé' : w >= 375 ? 'MAL' : 'nota'}: ${w} × ${h}, ${nom}: ${dibuix ? 'Gràfic, amb ' + noms + ' etiquetes' : 'Fitxes'}${ample ? '' : ', i es desplaça de costat'}`)
      await foto(`mida_${w}_${Object.keys(casos).indexOf(nom)}`)
    }
    if (mals) throw new Error(mals + ' mides sense dibuix')
  } else if (fase === 'contrasenya') {
    await g.goto(url + '/')
    await toca('Has oblidat la contrasenya?')
    await g.fill('#r1-correu', adreca)
    const q = bustia().length
    await g.locator('#f-r1 [type=submit]').click()
    await g.locator('#r1-fet').waitFor()
    const e = await correu(q, /#contrasenya=[\w.~-]+/)
    await g.goto('about:blank')
    await g.goto(url + '/' + e)
    await g.locator('#r2-nova').waitFor()
    if (g.url().includes('=')) throw new Error("l'enllaç es queda a la barra")
    if (await g.locator('#r2-codi').isVisible()) throw new Error('demana un codi')
    await foto('contrasenya_nova')
    await g.fill('#r2-nova', pwNova)
    await g.locator('#f-r2 [type=submit]').click()
    await g.locator('#r2-fet').waitFor()
    fs.writeFileSync(marca, '')
    be('contrasenya nova amb l’enllaç sol')
    if ((await c.cookies()).some(x => /sessio/.test(x.name) && x.value)) throw new Error('ha obert una sessió')
    await g.goto('about:blank')
    await g.goto(url + '/' + e)
    await g.locator('#r2-nova').waitFor()
    await g.fill('#r2-nova', pwNova + ' i una altra')
    await g.locator('#f-r2 [type=submit]').click()
    await g.locator('#r2-error:visible, #r5:visible, [role=alert]:visible').first().waitFor()
    if (await g.locator('#r2-fet').isVisible()) throw new Error("l'enllaç ha valgut dos cops")
    be('el mateix enllaç, un altre cop, no val')
    await g.goto('about:blank')
    await g.goto(url + '/')
    await primer(pwVella)
    await g.locator('#e-error:visible').waitFor()
    be('la contrasenya vella ja no val')
    await entra()
    await g.locator('#b-compte').waitFor()
    be('entra amb la nova')
  } else if (fase === 'app') {
    await g.goto(url + '/')
    const q = bustia().length
    await primer()
    await g.locator('#e-codi').waitFor()
    await foto('entrada_app')
    if (await g.locator('#b-altre').isVisible()) throw new Error("ofereix el correu a un compte amb l'app")
    be('segon pas: ' + (await g.locator('#f-segon').innerText()).replace(/\s+/g, ' ').slice(0, 160))
    await g.fill('#e-codi', await codiNou())
    await g.locator('#b-compte').waitFor()
    if (bustia().length !== q) throw new Error('ha rebut un correu')
    be("entra amb l'app, sense cap correu")
  } else {
    if (fase === 'enllac') {
      const e = bustia().reverse().map(x => /#esborrat=[\w.~-]+/.exec(x[1])).find(Boolean)[0]
      await g.goto(url + '/' + e)
      await titol('Han demanat esborrar el teu compte')
      if (g.url().includes('#')) throw new Error("l'enllaç es queda a la barra")
      await foto('enllac')
      await toca('Atura l’esborrat')
      await titol('Esborrat aturat. Ara canvia la contrasenya.')
      be("aturat amb l'enllaç del correu")
      await g.goto('about:blank')
      await g.goto(url + '/' + e)
      await toca('Atura l’esborrat')
      await titol('Aquest enllaç ja no val')
      be('el mateix enllaç, un altre cop: ja no val')
    }
    await g.goto('about:blank')
    await g.goto(url + '/')
    if (fase === 'tancat') {
      await primer()
      await g.locator('#e-error:visible').waitFor()
      if (await g.locator('#f-segon').isVisible()) throw new Error('passa al segon pas')
      await foto('tancat')
      be('el compte ja no hi és. La pantalla diu: ' + await g.locator('#e-error').innerText())
    } else {
      await entra()
      if (fase === 'demana') {
        await g.locator('#b-compte').waitFor()
        be('demanat: ' + (await demana()).replace(/\s+/g, ' ').slice(0, 160))
        await toca('Tanca')
        await entra()
        await titol(/^S’esborrarà /)
        if (await g.locator('#pestanyes').isVisible()) throw new Error('encara es veuen les pestanyes')
        await foto('esborrant')
        be('en tornar a entrar només pot baixar-lo, aturar-ho o sortir')
        await toca('Baixa el teu organisme')
        await g.locator('#f-baixa input').first().waitFor()
        for (const i of await g.locator('#f-baixa input:visible').all()) await i.fill('una frase sintètica per al fitxer')
        const [d] = await Promise.all([g.waitForEvent('download'), g.locator('#b-baixa-fes').click()])
        const mida = fs.statSync(await d.path()).size
        if (mida < 100) throw new Error('fitxer de ' + mida)
        be(`baixa ${d.suggestedFilename().replace(/.*\./, '*.')}, ${mida} octets`)
        await g.reload()
        await titol(/^S’esborrarà /)
        await toca('Atura l’esborrat')
        be('aturat des de l’app: ' + (await titol('Esborrat aturat')).replace(/\s+/g, ' ').slice(0, 140))
        await toca('Continua')
        await g.locator('#b-compte').waitFor()
        await demana()
        be('demanat un altre cop')
      } else {
        await g.locator('#b-compte').waitFor()
        await demana()
        be('entra, i el torna a demanar')
      }
    }
  }
  if (errors.length) throw new Error(errors.join('; '))
  be('cap error de la pàgina')
  await b.close()
}
main().catch(e => { console.log('  MAL: ' + String(e.message || e).split('\n').slice(0, 6).join(' | ')); process.exit(1) })
