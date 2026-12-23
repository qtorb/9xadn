// Única peça que sap d'on venen les dades. Demà: GET /api/colonia i POST /api/colonia/ordre.
// estat/actual és l'estat.json del motor, sencer; ordres/<id>, una per ordre.
async function obreFont(canvi, error) {
  const db = window.claude && await window.claude.use("db");
  if (!db) return null;
  let estat, ordres;
  const avisa = () => { if (estat !== undefined && ordres) canvi(Object.assign({ colonia: null, territori: [], membres: [], fets: [] }, estat, { ordres })); };
  db.doc("estat/actual").onSnapshot(s => {
    if (!s.exists && s.metadata && s.metadata.fromCache) return;
    estat = s.exists ? s.data() : null; avisa();
  }, error);
  db.collection("ordres").orderBy("quan", "desc").limit(100).onSnapshot(s => { ordres = s.docs.map(d => d.data()); avisa(); }, error);
  return { ordre: o => db.doc("ordres/" + o.id).set(o) };
}
