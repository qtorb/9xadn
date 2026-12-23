// Genera les imatges del lloc: targetes per compartir (og/ca.png, og/es.png, og/en.png, 1200×630)
// i la icona (icon-512.png), amb el monograma de la ruta A i la font Inter Tight.
// Ús: node docs/gtm/02_web/imatges.cjs docs/gtm/02_web/site   (després, generar.py fa favicon.ico)
const { chromium } = require('playwright');
const path = require('path'), fs = require('fs');

const OUT = process.argv[2];
const FONT = 'data:font/woff2;base64,' + fs.readFileSync(path.join(__dirname, 'fonts', 'inter-tight.woff2')).toString('base64');
// Text per compartir: MARCA25 v2 («Els agents moren quan canvia el model. Un organisme, no.» queda per compartir i per a xarxes).
const T = {
  ca: ['Els agents moren quan canvia el model. Un organisme, no.', 'Construïm l’organisme que sobreviu als models. Vida artificial que és teva.'],
  es: ['Los agentes mueren cuando cambia el modelo. Un organismo, no.', 'Construimos el organismo que sobrevive a los modelos. Vida artificial que es tuya.'],
  en: ['Agents die when the model changes. An organism doesn’t.', 'We’re building the organism that outlives the models. Artificial life that’s yours.'],
};
const base = `@font-face{font-family:IT;src:url(${FONT}) format("woff2");font-weight:100 900}
*{margin:0;box-sizing:border-box}body{font-family:IT,sans-serif;font-feature-settings:"ss01"}
.m{font-weight:700;letter-spacing:-.06em;line-height:.8}.m i{font-style:normal;color:#fff}`;
const og = (t) => `<style>${base}
body{width:1200px;height:630px;background:#00a39a;color:#0b0b0b;padding:64px 72px;display:flex;flex-direction:column;justify-content:center}
.top{display:flex;align-items:center;gap:14px;font-weight:700;font-size:30px;letter-spacing:-.02em;margin-bottom:48px}.top .m{font-size:56px}
h1{font-size:84px;line-height:1;letter-spacing:-.045em;font-weight:700;max-width:1000px}
p{font-size:28px;line-height:1.35;margin-top:30px;max-width:880px}
</style><div class="top"><span class="m">9<i>x</i></span>9xADN</div><h1>${t[0]}</h1><p>${t[1]}</p>`;
const icon = `<style>${base}body{width:512px;height:512px;background:#00a39a;display:grid;place-items:center;border-radius:0}.m{font-size:330px;color:#0b0b0b;transform:translate(-6px,14px)}</style><span class="m">9<i>x</i></span>`;
(async () => {
  const b = await chromium.launch();
  fs.mkdirSync(path.join(OUT, 'og'), { recursive: true });
  for (const l of Object.keys(T)) {
    const p = await b.newPage({ viewport: { width: 1200, height: 630 } });
    await p.setContent(og(T[l])); await p.evaluate(() => document.fonts.ready);
    await p.screenshot({ path: path.join(OUT, 'og', l + '.png') }); await p.close();
  }
  const p = await b.newPage({ viewport: { width: 512, height: 512 } });
  await p.setContent(icon); await p.evaluate(() => document.fonts.ready);
  await p.screenshot({ path: path.join(OUT, 'icon-512.png') });
  await b.close();
})();
