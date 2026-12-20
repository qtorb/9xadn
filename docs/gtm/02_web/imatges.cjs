// Genera les imatges del lloc: targetes per compartir (og/ca.png, og/es.png, og/en.png, 1200×630)
// i la icona (icon-512.png), amb el monograma de la ruta A i la font Inter Tight.
// Ús: node docs/gtm/02_web/imatges.cjs docs/gtm/02_web/site   (després, generar.py fa favicon.ico)
const { chromium } = require('playwright');
const path = require('path'), fs = require('fs');

const OUT = process.argv[2];
const FONT = 'data:font/woff2;base64,' + fs.readFileSync(path.join(__dirname, 'fonts', 'inter-tight.woff2')).toString('base64');
const T = {
  ca: ['De camí a la vida artificial amb autonomia.', 'Agents que no esperen ordres: prenen la iniciativa, tenen criteri propi i recorden tot el camí.', 'Curiositat', 'Persistència', 'Prudència', 'Plasticitat'],
  es: ['De camino a la vida artificial con autonomía.', 'Agentes que no esperan órdenes: toman la iniciativa, tienen criterio propio y recuerdan todo el camino.', 'Curiosidad', 'Persistencia', 'Prudencia', 'Plasticidad'],
  en: ['On the way to autonomous artificial life.', 'Agents that don’t wait for orders: they take the initiative, have their own judgement and remember the whole way.', 'Curiosity', 'Persistence', 'Prudence', 'Plasticity'],
};
const base = `@font-face{font-family:IT;src:url(${FONT}) format("woff2");font-weight:100 900}
*{margin:0;box-sizing:border-box}body{font-family:IT,sans-serif;font-feature-settings:"ss01"}
.m{font-weight:700;letter-spacing:-.06em;line-height:.8}.m i{font-style:normal;color:#fff}`;
const og = (t) => `<style>${base}
body{width:1200px;height:630px;background:#00a39a;color:#0b0b0b;padding:64px 72px;display:grid;grid-template-columns:1fr 360px;gap:56px;align-items:center}
.top{display:flex;align-items:center;gap:14px;font-weight:700;font-size:30px;letter-spacing:-.02em;margin-bottom:56px}.top .m{font-size:56px}
h1{font-size:76px;line-height:1;letter-spacing:-.045em;font-weight:700}
p{font-size:27px;line-height:1.35;margin-top:26px;max-width:640px}
ul{list-style:none;padding:0;display:grid;gap:22px}li{display:grid;gap:8px;font-weight:700;font-size:22px}
li span{height:16px;border-radius:8px;background:rgba(11,11,11,.16);overflow:hidden}li span i{display:block;height:100%;border-radius:8px;background:#0b0b0b}
li:first-child span i{background:#fff}
</style><div><div class="top"><span class="m">9<i>x</i></span>9xADN</div><h1>${t[0]}</h1><p>${t[1]}</p></div>
<ul><li>${t[2]}<span><i style="width:82%"></i></span></li><li>${t[3]}<span><i style="width:67%"></i></span></li><li>${t[4]}<span><i style="width:41%"></i></span></li><li>${t[5]}<span><i style="width:58%"></i></span></li></ul>`;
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
