// D'on venen les dades a l'app de l'ordinador (cmd/xen-local): del servidor, per la connexió de l'app.
// La pàgina privada de claude.ai fa servir font-artifact.js, amb la mateixa funció.
async function obreFont(canvi, error) {
  const mira = async () => {
    const r = await fetch("/api/colonia", { cache: "no-store" });
    if (!r.ok) throw new Error("estat");
    const e = await r.json();
    canvi({ colonia: e.colonia || null, territori: e.territori || [], membres: e.membres || [], fets: e.fets || [], ordres: e.ordres || [] });
  };
  mira().catch(error);
  setInterval(() => { if (!document.hidden) mira().catch(error); }, 15000);
  return {
    ordre: async o => {
      const c = { tipus: o.tipus, objectiu: o.objectiu };
      if (o.tipus === "porta") c.porta = o.dades.porta;
      const r = await fetch("/api/colonia/ordre", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(c) });
      if (!r.ok) throw new Error("ordre");
      await mira();
    },
  };
}
