// Única peça que sap d'on venen les dades. Demà: GET /api/colonia i POST /api/colonia/ordre.
async function obreFont(canvi, error) {
  const db = window.claude && await window.claude.use("db");
  if (!db) return null;
  const e = { colonia: null, territori: [], membres: [], fets: [], ordres: [] }, vist = new Set();
  const falla = x => error(x), avisa = k => { vist.add(k); if (vist.size === 5) canvi(e); };
  db.doc("colonia/actual").onSnapshot(s => {
    if (!s.exists && s.metadata && s.metadata.fromCache) return;
    e.colonia = s.exists ? s.data() : null; avisa("colonia");
  }, falla);
  const llista = (k, q) => q.onSnapshot(s => { e[k] = s.docs.map(d => d.data()); avisa(k); }, falla);
  llista("territori", db.collection("territori"));
  llista("membres", db.collection("membres"));
  llista("fets", db.collection("fets").orderBy("quan", "desc").limit(300));
  llista("ordres", db.collection("ordres").orderBy("quan", "desc").limit(100));
  return { ordre: o => db.doc("ordres/" + o.id).set(o) };
}
