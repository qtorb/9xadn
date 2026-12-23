// Prova de la beta en un navegador de mòbil, amb un GitHub SINTÈTIC. Cal haver
// fet web/beta/build.sh. Ús: node web/beta/prova.mjs [carpeta de captures]
import { createRequire } from "node:module";
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import path from "node:path";
import assert from "node:assert/strict";
const require = createRequire(import.meta.url);
const { chromium, devices } = require("playwright");

const arrel = path.resolve("dist-beta/site"), captures = process.argv[2];
const TIPUS = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".json": "application/json", ".woff2": "font/woff2", ".svg": "image/svg+xml" };
const servidor = createServer(async (q, r) => {
  let f = path.join(arrel, path.normalize(new URL(q.url, "http://x").pathname));
  if (f.endsWith("/")) f += "index.html";
  try {
    const b = await readFile(f);
    r.writeHead(200, { "Content-Type": TIPUS[path.extname(f)] || "application/octet-stream" }).end(b);
  } catch { r.writeHead(404).end(); }
}).listen(0);
const base = () => `http://localhost:${servidor.address().port}/beta/`;

// ---- GitHub sintètic ----
const avui = Date.now(), dia = (n) => new Date(avui - n * 864e5).toISOString();
const pr = (number, d, draft = false) => ({ number, title: `PR sintètica ${number} <img src=x onerror=alert(1)>`, state: "open", draft, created_at: dia(d + 1), updated_at: dia(d) });
const run = (id, d, conclusion, wf = 1) => ({ id, name: "ci", path: ".github/workflows/ci.yml", head_branch: "main", status: "completed", conclusion, created_at: dia(d), workflow_id: wf });
const issue = (number) => ({ number, title: `Issue sintètic ${number}`, state: "open", body: "res", created_at: dia(3), updated_at: dia(1) });
const REPOS = {
  "exemple/web": { pulls: [pr(1, 1), pr(2, 2), pr(3, 3), pr(4, 0)], runs: [run(1, 2, "success"), run(2, 1, "success", 2)], issues: [issue(20), issue(21), issue(22)] },
  "exemple/eines": { pulls: [pr(7, 20)], runs: [run(1, 1, "success")], issues: [] },
  "exemple/avui": { pulls: [pr(1, 1), pr(9, 30, true)], runs: [run(1, 3, "success"), run(2, 0, "failure")], issues: [issue(1)] },
  "exemple/trenta": { pulls: Array.from({ length: 30 }, (_, i) => pr(i + 1, 1)), runs: [], issues: [] },
  "exemple/esborranys": { pulls: [pr(1, 30, true)], runs: [], issues: [] },
  "exemple/plena": { pulls: Array.from({ length: 30 }, (_, i) => pr(i + 1, 1, true)), runs: [], issues: [] },
  "exemple/mitges": { pulls: [], runs: 500, issues: [] },
  "exemple/buit": { pulls: [], runs: [], issues: [] },
};
let peticions = [], mode = "";
async function github(route) {
  const u = new URL(route.request().url());
  peticions.push(u.pathname);
  const dona = (status, x, headers = {}) => route.fulfill({ status, body: JSON.stringify(x), headers: { "access-control-allow-origin": "*", "access-control-expose-headers": "X-RateLimit-Remaining, X-RateLimit-Reset", "content-type": "application/json", ...headers } });
  if (mode === "limit") return dona(403, {}, { "X-RateLimit-Remaining": "0", "X-RateLimit-Reset": String(Math.floor(avui / 1000) + 1500) });
  if (mode === "xarxa") return route.abort();
  const [, , o, n, ...resta] = u.pathname.split("/"), r = REPOS[`${o}/${n}`], que = resta.join("/");
  if (!r) return dona(404, {});
  if (!que) return dona(200, { full_name: `${o}/${n}`, default_branch: "main", open_issues_count: 1 });
  if (que === "actions/runs") return typeof r.runs === "number" ? dona(r.runs, {}) : dona(200, { workflow_runs: r.runs });
  if (que === "pulls") return dona(200, r.pulls);
  if (que === "issues") return dona(200, r.issues);
  if (que.startsWith("dependabot")) return dona(401, {});
  const p = r.pulls.find((x) => que === `pulls/${x.number}`);
  return p ? dona(200, p) : dona(200, []);
}

const nav = await chromium.launch();
const errors = [];
async function nou(lang = "ca", extra = {}) {
  const c = await nav.newContext({ ...devices["iPhone 13"], defaultBrowserType: undefined, locale: lang, ...extra });
  await c.route("https://api.github.com/**", github);
  const p = await c.newPage();
  p.on("pageerror", (e) => errors.push(String(e)));
  p.on("console", (m) => { if (m.type() === "error" && !/Failed to load resource/.test(m.text())) errors.push(m.text()); });
  await p.goto(base());
  return p;
}
const text = (p, s) => p.locator(s).innerText();
const visible = (p, s) => p.locator(s).isVisible();
async function mira(p, repo) {
  await p.fill("#repo", repo);
  await p.click("#b-mira");
}
async function resultat(p, repo) {
  await mira(p, repo);
  await p.waitForFunction((r) => document.querySelector("#r-dt").textContent.startsWith(r) && !document.querySelector("#resultat").hidden, repo);
}
const foto = async (p, n) => {
  const w = await p.evaluate(() => [document.documentElement.scrollWidth, innerWidth]);
  assert.ok(w[0] <= w[1], `${n}: desplaçament lateral ${w}`);
  assert.ok(!/xen/i.test(await p.evaluate(() => document.body.innerText)), `${n}: diu Xen`);
  assert.ok(!/undefined|\$\{|NaN|Invalid/.test(await p.evaluate(() => document.body.innerText)), `${n}: text trencat`);
  const petits = await p.$$eval("main button, form button, #ajuda button, #projectes button", (l) => l.filter((x) => x.offsetParent && x.getBoundingClientRect().height < 44).map((x) => x.id || x.textContent));
  assert.deepEqual(petits, [], `${n}: botons petits`);
  if (captures) await p.screenshot({ path: `${captures}/${n}.png`, fullPage: true });
};
const registre = (p) => p.evaluate(() => new Promise((ok) => {
  const o = indexedDB.open("9xadn-beta", 1);
  o.onsuccess = () => {
    const s = o.result.transaction("registre").objectStore("registre"), k = s.getAllKeys(), v = s.getAll();
    v.onsuccess = () => { o.result.close(); ok(Object.fromEntries(k.result.map((x, i) => [x, v.result[i]]))); };
  };
}));
// envelleix fa veure que el registre és d'un altre dia: avança el rellotge.
const dema = async (p, dies = 1) => { await p.clock.setFixedTime(new Date(avui + dies * 864e5)); await p.reload(); };

const proves = {
  async "resultat buit, tres idiomes"() {
    for (const [l, t] of [["ca", "res per proposar-te"], ["es", "nada que proponerte"], ["en", "nothing to propose"]]) {
      const p = await nou(l);
      await foto(p, `inici-${l}`);
      await resultat(p, "exemple/web");
      assert.match(await text(p, "#r-ttl"), new RegExp(t));
      assert.equal(await p.evaluate(() => document.activeElement.id), "r-ttl");
      assert.equal(await p.locator("#r-comprovat > div").count(), 4);
      assert.match(await text(p, "#r-comprovat"), /4 (obertes|abiertas|open)/);
      for (const s of ["#b-altre", "#b-exemple", "#r-llista"]) assert.ok(await visible(p, s), s);
      assert.equal(await p.locator("#r-llista a").getAttribute("href"), `/${l}/#llista`);
      await foto(p, `buit-${l}`);
      await p.context().close();
    }
  },
  async "frases segons el que s'ha llegit"() {
    const p = await nou();
    for (const [repo, ...res] of [
      ["exemple/avui", /única oberta.*Els esborranys no els compta/, /d’un workflow ha fallat avui/, /N’ha llegit 1\./],
      ["exemple/trenta", /les 30 més noves/, /cap execució acabada/],
      ["exemple/esborranys", /Només hi ha esborranys/],
      ["exemple/plena", /les 30 més noves.*Els esborranys no els compta/],
      ["exemple/mitges", /No n’hi ha cap d’oberta/, /no ha deixat llegir-lo/],
    ]) {
      await resultat(p, repo);
      for (const re of res) assert.match(await text(p, "#r-comprovat"), re, repo);
      if (repo === "exemple/mitges") assert.match(await text(p, "#r-ttl"), /una part/);
      await foto(p, "frases-" + repo.split("/")[1]);
      await p.click("#b-altre");
    }
  },
  async "segon projecte, i esborrar-ne només un"() {
    const p = await nou();
    await resultat(p, "exemple/web");
    const abans = (await registre(p))["r:exemple/web"];
    await p.click("#b-altre");
    assert.ok(await visible(p, "#repo"));
    assert.match(await text(p, "#projectes"), /exemple\/web/);
    await foto(p, "inici-amb-mirats");
    await resultat(p, "exemple/eines");
    assert.match(await text(p, "#r-ttl"), /1 cosa per fer/);
    assert.equal(await p.locator("#r-troballes img").count(), 0, "títol com a HTML");
    await foto(p, "segon-projecte");
    assert.equal((await registre(p))["r:exemple/web"], abans);
    peticions = [];
    await p.click(".b-proj:has-text('exemple/web')");
    await p.waitForFunction(() => document.querySelector("#r-dt").textContent.startsWith("exemple/web"));
    await p.click("#b-altre");
    await mira(p, "https://github.com/Exemple/Eines/pulls"); // ja mirat: s'obre
    await p.waitForFunction(() => document.querySelector("#r-dt").textContent.startsWith("exemple/eines"));
    await p.reload();
    await p.waitForFunction(() => document.querySelector("#r-dt").textContent.startsWith("exemple/eines"));
    assert.deepEqual(peticions, []);
    await p.click("#b-esborra-un");
    assert.match(await text(p, "#b-esborra-un"), /exemple\/eines/);
    await p.click("#b-esborra-un");
    await p.waitForFunction(() => document.querySelector("#estat").textContent.includes("esborrat"));
    assert.deepEqual(Object.keys(await registre(p)).filter((k) => k.startsWith("r:")), ["r:exemple/web"]);
    assert.equal((await registre(p))["r:exemple/web"], abans);
    await p.click(".b-proj");
    await p.waitForSelector("#b-esborra");
    assert.ok(!(await visible(p, "#b-esborra-un")));
    await p.click("#b-esborra");
    await p.click("#b-esborra");
    await p.waitForFunction(() => document.querySelector("#estat").textContent.includes("Esborrat"));
    assert.deepEqual(await registre(p), {});
  },
  async "límit, amb exemple i sense cap petició més"() {
    const p = await nou();
    await resultat(p, "exemple/web");
    await p.click("#b-altre");
    mode = "limit";
    await mira(p, "exemple/eines");
    await p.waitForSelector("#ajuda .b2");
    assert.match(await text(p, "#estat"), /fins a les \d/);
    assert.equal(await p.inputValue("#repo"), "exemple/eines");
    await foto(p, "limit");
    peticions = [];
    await p.click("#ajuda .b2");
    await p.waitForSelector(".b-exemple");
    assert.match(await text(p, ".b-exemple"), /Exemple real/i);
    assert.ok((await p.locator("#r-troballes article").count()) > 0);
    const ex = JSON.parse(await readFile(path.join(arrel, "beta/exemple.json"), "utf8"));
    assert.equal(ex.mirat.length + ex.passos.length, 0, "l'exemple porta dades que no s'ensenyen");
    assert.equal(await p.locator("#r-troballes button").count(), 0);
    for (const s of ["#b-continua", "#b-esborra", "#b-altre", "#estat"]) assert.ok(!(await visible(p, s)), s);
    await foto(p, "exemple");
    await p.click("#b-teu");
    assert.equal(await p.inputValue("#repo"), "exemple/eines");
    assert.deepEqual(peticions, []);
    assert.ok(!("r:qtorb/rosmarops" in (await registre(p))));
    mode = "";
  },
  async "errors: només l'usuari, 404, xarxa, buit"() {
    const p = await nou();
    await mira(p, "exemple");
    await p.waitForSelector("#ajuda a");
    assert.equal(await p.locator("#ajuda a").getAttribute("href"), "https://github.com/exemple?tab=repositories");
    assert.match(await text(p, "#estat"), /exemple\/projecte/);
    await foto(p, "nomes-usuari");
    await mira(p, "un nom<b>");
    await p.waitForFunction(() => document.querySelector("#estat").textContent.includes("propietari/repositori"));
    assert.equal(await p.locator("#ajuda a").count(), 0);
    await mira(p, "exemple/privat");
    await p.waitForFunction(() => document.querySelector("#estat").textContent.includes("no troba"));
    await foto(p, "no-trobat");
    mode = "xarxa";
    await mira(p, "exemple/web");
    await p.waitForFunction(() => document.querySelector("#estat").textContent.includes("connexió"));
    assert.ok(await visible(p, "#ajuda .b2"));
    mode = "";
  },
  async "l'endemà: la PR aturada amb «No» no desapareix"() {
    const p = await nou();
    await resultat(p, "exemple/eines");
    await p.click("#r-troballes .b2");
    await p.waitForSelector("#r-troballes .b-chip");
    await dema(p);
    await p.waitForSelector("#b-continua:visible");
    await foto(p, "torna-endema");
    await p.click("#b-continua");
    await p.waitForFunction(() => document.querySelector("#r-ttl").textContent.includes("res de nou"));
    assert.match(await text(p, "#r-comprovat"), /La #7 continua aturada/);
    await foto(p, "segon-dia");
  },
  async "copiar la tasca ho diu a la targeta"() {
    const p = await nou("es", { permissions: ["clipboard-read", "clipboard-write"] });
    await resultat(p, "exemple/eines");
    await p.click("#r-troballes .b1");
    await p.waitForSelector("#r-troballes .b-chip");
    assert.match(await text(p, "#r-troballes"), /Copiado/);
  },
  async "registre de la versió anterior, malmès i en dues pestanyes"() {
    const p = await nou();
    await resultat(p, "exemple/web");
    const vell = (await registre(p))["r:exemple/web"];
    const posa = (o) => p.evaluate((x) => new Promise((ok) => {
      const d = indexedDB.open("9xadn-beta", 1);
      d.onsuccess = () => {
        const t = d.result.transaction("registre", "readwrite"), s = t.objectStore("registre");
        s.clear();
        for (const [k, v] of Object.entries(x)) s.put(v, k);
        t.oncomplete = () => { d.result.close(); ok(); };
      };
    }), o);
    await posa({ actual: vell });
    await p.reload();
    await p.waitForFunction(() => document.querySelector("#r-dt").textContent.startsWith("exemple/web"));
    await p.waitForTimeout(200);
    assert.deepEqual(await registre(p), { "r:exemple/web": vell, ultim: "exemple/web" });
    await posa({ "r:exemple/dolent": "{", "r:exemple/web": vell, ultim: "exemple/dolent" });
    await p.reload();
    await p.waitForFunction(() => document.querySelector("#r-ttl").textContent.includes("no es pot llegir"));
    await foto(p, "illegible");
    assert.ok((await visible(p, "#b-altre")) && (await visible(p, "#b-esborra-un")));
    await p.click(".b-proj:has-text('exemple/web')");
    await p.waitForFunction(() => document.querySelector("#r-dt").textContent.startsWith("exemple/web"));
    await posa({ actual: "{" });
    await p.reload();
    await p.waitForFunction(() => document.querySelector("#r-ttl").textContent.includes("no es pot llegir"));
    assert.ok(await visible(p, "#b-esborra"));
    // El registre antic malmès s'esborra sol, sense tocar els altres.
    await posa({ actual: "{", "r:exemple/web": vell, "r:exemple/dos": vell });
    await p.reload();
    await p.waitForSelector("#b-esborra-un:visible");
    await p.click("#b-esborra-un");
    assert.match(await text(p, "#b-esborra-un"), /el registre antic/);
    await p.click("#b-esborra-un");
    await p.waitForFunction(() => document.querySelector("#estat").textContent.includes("registre antic"));
    assert.deepEqual(await registre(p), { "r:exemple/web": vell, "r:exemple/dos": vell });
    // Dues pestanyes: esborrat en una, l'altra no el fa tornar.
    await posa({ "r:exemple/web": vell, ultim: "exemple/web" });
    await p.reload();
    await p.waitForFunction(() => document.querySelector("#r-dt").textContent.startsWith("exemple/web"));
    await posa({});
    await p.clock.setFixedTime(new Date(avui + 864e5));
    await p.reload();
    await resultat(p, "exemple/eines");
    await posa({});
    await p.click("#r-troballes .b2");
    await p.waitForSelector("#b-recarrega:visible");
    assert.deepEqual(await registre(p), {});
  },
};
let mal = 0;
for (const [n, f] of Object.entries(proves)) {
  mode = "";
  try { await f(); console.log("passed", n); } catch (e) { mal++; console.log("FAILED", n, "\n", e.message.slice(0, 900)); }
}
if (errors.length) { mal++; console.log("errors a la pàgina:", errors); }
await nav.close();
servidor.close();
process.exit(mal ? 1 : 0);
