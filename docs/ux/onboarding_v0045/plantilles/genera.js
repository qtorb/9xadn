// Genera els .9x-template.json a partir de prototip/plantilles.js. Ús: node genera.js [domini]
const P = require('../prototip/plantilles.js'), fs = require('fs'), path = require('path');
const D = process.argv[2] || 'yourbrand.com', IDX = { en: 0, ca: 1, es: 2 };
for (const [k, p] of Object.entries(P)) if (k !== 'buit') for (const [l, i] of Object.entries(IDX)) {
  const f = x => x.replaceAll('{d}', D);
  const o = { nom: `${D} ${p.curt}`, missio: f(p.missio[i]), plantilla_origen: 'imported', regles_humanes: p.regles.map(r => ({ regla: f(r[i]) })),
    ...(p.amagaImports ? { governanca: { acces_assistents: { '*': { amaga_imports: true } } } } : {}),
    execucio: { versio: 1, dominis_autoritzats: [D, 'www.' + D], comprovacions: [{ id: 'home', tipus: 'http_audit', url: `https://${D}/`, inclou: p.inclou, desa_evidencia: true }],
      accions: [{ id: 'update-note', tipus: 'aplica_nota' }, { id: 'export-file', tipus: 'exporta_artefacte', format: p.format }] } };
  fs.writeFileSync(path.join(__dirname, `${k}.${l}.9x-template.json`), JSON.stringify({ format: '9xadn-organism-template', schema_version: 1, organism: o }, null, 2) + '\n');
}
