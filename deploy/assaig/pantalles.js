// 9xADN · assaig de les pantalles d'esborrar (B6) contra la beta de la màquina
// virtual: Caddy, xen-api, xen-id i el motor de veritat, en un mòbil emulat. Va
// fora de la màquina, amb un túnel cap al seu 443:
//
//   ssh -N -L 8443:127.0.0.1:443 …
//   TOTP='otpauth://…' ENLLAC='#esborrat=…' node pantalles.js demana|enllac|tancat N
//
// demana: demana l'esborrat, entra, baixa l'organisme, l'atura, i el torna a
// demanar. enllac: l'atura amb l'enllaç del correu, que no val dos cops, entra i
// el torna a demanar. tancat: el que veu qui hi torna quan el compte ja no hi és. SINTÈTIC.
const { chromium, devices } = require('playwright')
const { createHmac } = require('crypto')
const fs = require('fs')
const [, , fase, n] = process.argv
const adreca = `prova${n}@assaig.test`
const pw = 'una frase de pas ben llarga per al compte ' + n
const url = 'https://app.assaig.localhost'
let usat = ''

function codi() {
  const s = new URL(process.env.TOTP).searchParams.get('secret')
  let bits = ''
  for (const c of s) bits += 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'.indexOf(c).toString(2).padStart(5, '0')
  const k = Buffer.from(bits.match(/.{8}/g).map(b => parseInt(b, 2)))
  const t = Buffer.alloc(8)
  t.writeBigUInt64BE(BigInt(Math.floor((Date.now() + Number(process.env.DESFASE || 0) * 1000) / 30000)))
  const h = createHmac('sha1', k).update(t).digest()
  return String((h.readUInt32BE(h[19] & 15) & 0x7fffffff) % 1e6).padStart(6, '0')
}
async function codiNou() { // un codi només val un cop
  while (codi() === usat) await new Promise(r => setTimeout(r, 1000))
  return (usat = codi())
}
const be = t => console.log('  bé: ' + t)

async function main() {
  const b = await chromium.launch({ args: ['--host-resolver-rules=MAP app.assaig.localhost:443 127.0.0.1:' + (process.env.PORT || 8443)] })
  const c = await b.newContext({ ...devices['Pixel 7'], locale: 'ca-ES', timezoneId: 'Europe/Madrid', ignoreHTTPSErrors: true, acceptDownloads: true })
  const g = await c.newPage()
  g.setDefaultTimeout(60000)
  const errors = []
  g.on('pageerror', e => errors.push(String(e)))
  const toca = nom => g.getByRole('button', { name: nom, exact: true }).click()
  const titol = async nom => { await g.getByRole('heading', { name: nom }).first().waitFor(); return g.locator('main:visible').first().innerText() }
  const foto = async nom => { if (process.env.CAPTURES) await g.screenshot({ path: `${process.env.CAPTURES}/${nom}.png`, fullPage: true }) }
  const entra = async () => {
    await g.locator('#entrada').waitFor()
    await g.fill('#correu', adreca)
    await g.fill('#contrasenya', pw)
    const x = await codiNou()
    for (let i = 0; i < 6; i++) await g.locator('#otp input').nth(i).fill(x[i])
    await g.locator('#f-entrada [type=submit]').click()
  }
  const demana = async () => {
    await toca('Compte')
    await toca('Esborra l’organisme i el compte')
    await toca('Continua')
    await titol('Confirma que ho vols esborrar')
    await g.fill('#d2-contrasenya', pw)
    await g.fill('#d2-codi', await codiNou())
    await g.locator('#b-d2').click()
    return titol('L’organisme està aturat')
  }
  if (fase === 'enllac') {
    await g.goto(url + '/' + process.env.ENLLAC)
    await titol('Han demanat esborrar el teu compte')
    if (g.url().includes('#')) throw new Error("l'enllaç es queda a la barra")
    await foto('enllac')
    await toca('Atura l’esborrat')
    await titol('Esborrat aturat. Ara canvia la contrasenya.')
    await foto('enllac_aturat')
    be("aturat amb l'enllaç del correu")
    await g.goto('about:blank')
    await g.goto(url + '/' + process.env.ENLLAC)
    await toca('Atura l’esborrat')
    await titol('Aquest enllaç ja no val')
    be('el mateix enllaç, un altre cop: ja no val')
  }
  await g.goto('about:blank')
  await g.goto(url + '/')
  await entra()
  if (fase === 'demana') {
    await g.locator('#b-compte').waitFor()
    be('entra i veu el seu organisme')
    const t = await demana()
    await foto('demanat')
    be('demanat: ' + t.replace(/\s+/g, ' ').slice(0, 160))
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
    const a = await titol('Esborrat aturat')
    await foto('aturat')
    be('aturat: ' + a.replace(/\s+/g, ' ').slice(0, 140))
    await toca('Continua')
    await g.locator('#b-compte').waitFor()
    await demana()
    be('demanat un altre cop')
  } else if (fase === 'enllac') {
    await g.locator('#b-compte').waitFor()
    await demana()
    be('entra, i el torna a demanar')
  } else {
    await g.waitForTimeout(8000)
    await foto('tancat')
    if (!await g.locator('#entrada').isVisible()) throw new Error('ha entrat: ' + (await g.locator('body').innerText()).slice(0, 200))
    be('el compte ja no hi és. La pantalla diu: ' + (await g.locator('#entrada .warn:visible, #entrada [role=alert]:visible').allInnerTexts()).join(' '))
  }
  if (errors.length) throw new Error(errors.join('; '))
  be('cap error de la pàgina')
  await b.close()
}
main().catch(e => { console.log('  MAL: ' + String(e.message || e).split('\n').slice(0, 6).join(' | ')); process.exit(1) })
