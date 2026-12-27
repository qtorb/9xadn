// Les quatre opcions del pas 1. {d} és el domini que escriu la persona. Textos: [EN, CA, ES].
// D'aquest fitxer surten també els .9x-template.json de la carpeta plantilles/ (genera.js).
const PLANTILLES = {
  seo: {
    curt: 'SEO', nom: 'SEO Technical Guardian',
    fa: ['Rules for technical changes, checks of your site and redirect files.', 'Regles per als canvis tècnics, comprovacions del teu web i fitxers de redireccions.', 'Reglas para los cambios técnicos, comprobaciones de tu web y archivos de redirecciones.'],
    missio: ['Keeps technical SEO changes on {d} safe: check first, ask before touching indexing, redirect what disappears.', 'Fa segurs els canvis de SEO tècnic a {d}: primer comprova, pregunta abans de tocar la indexació i redirigeix el que desapareix.', 'Hace seguros los cambios de SEO técnico en {d}: primero comprueba, pregunta antes de tocar la indexación y redirige lo que desaparece.'],
    regles: [
      ['Check a page of {d} before giving technical advice about it. If you cannot check it, say so.', 'Comprova la pàgina de {d} abans de donar-ne consells tècnics. Si no la pots comprovar, digues-ho.', 'Comprueba la página de {d} antes de dar consejos técnicos sobre ella. Si no puedes comprobarla, dilo.'],
      ['Before proposing a noindex, a robots.txt block or a canonical change, list the pages it affects and ask me.', 'Abans de proposar un noindex, un bloqueig a robots.txt o un canvi de canonical, digues quines pàgines afecta i pregunta’m.', 'Antes de proponer un noindex, un bloqueo en robots.txt o un cambio de canonical, di a qué páginas afecta y pregúntame.'],
      ['When a URL changes or disappears, propose a 301 redirect to the closest equivalent page, not to the home page.', 'Quan una URL canvia o desapareix, proposa una redirecció 301 a la pàgina equivalent més propera, no a la portada.', 'Cuando una URL cambia o desaparece, propón una redirección 301 a la página equivalente más cercana, no a la portada.']],
    inclou: ['meta', 'canonical', 'jsonld', 'robots', 'sitemap', 'llms', 'redireccions'], format: 'seo_redirect_map_csv',
    fitxer: ['a redirects file', 'un fitxer de redireccions', 'un archivo de redirecciones'],
    feina: ['Use 9xADN to check the home page of {d}. Tell me what needs fixing, most important first, and save a summary as a note in 9xADN.', 'Fes servir 9xADN per comprovar la portada de {d}. Digues-me què cal arreglar, primer el més important, i desa’n un resum com a nota a 9xADN.', 'Usa 9xADN para comprobar la portada de {d}. Dime qué hay que arreglar, primero lo más importante, y guarda un resumen como nota en 9xADN.'],
    feinaT: ['Run your first check of {d}', 'Fes la primera comprovació de {d}', 'Haz la primera comprobación de {d}'],
  },
  geo: {
    curt: 'GEO', nom: 'GEO Entity & Authority',
    fa: ['How AIs should name and cite you: facts, sources, llms.txt and JSON-LD.', 'Com t’han d’anomenar i citar les IA: dades, fonts, llms.txt i JSON-LD.', 'Cómo deben nombrarte y citarte las IA: datos, fuentes, llms.txt y JSON-LD.'],
    missio: ['Keeps the facts about {d} consistent and sourced, so that AIs can name and cite it correctly.', 'Manté coherents i amb font les dades sobre {d}, perquè les IA el puguin anomenar i citar bé.', 'Mantiene coherentes y con fuente los datos sobre {d}, para que las IA puedan nombrarlo y citarlo bien.'],
    regles: [
      ['Always describe {d} with the same name, category and one-sentence definition. If my notes have none, ask me for it.', 'Descriu sempre {d} amb el mateix nom, la mateixa categoria i la mateixa definició d’una frase. Si no és a les notes, demana-me-la.', 'Describe siempre {d} con el mismo nombre, la misma categoría y la misma definición de una frase. Si no está en las notas, pídemela.'],
      ['Never invent citations, reviews, awards or figures. If a claim has no source, mark it as missing.', 'No inventis mai cites, ressenyes, premis ni xifres. Si una afirmació no té font, marca que hi falta.', 'No inventes nunca citas, reseñas, premios ni cifras. Si una afirmación no tiene fuente, marca que falta.'],
      ['llms.txt and JSON-LD can only say what is also visible on the pages of {d}.', 'El llms.txt i el JSON-LD només poden dir coses que també es vegin a les pàgines de {d}.', 'El llms.txt y el JSON-LD solo pueden decir cosas que también se vean en las páginas de {d}.']],
    inclou: ['meta', 'canonical', 'jsonld', 'robots', 'llms'], format: 'json_evidencia',
    fitxer: ['an evidence file', 'un fitxer d’evidències', 'un archivo de evidencias'],
    feina: ['Use 9xADN to check the home page of {d}. Tell me if it is clear who we are and which claims have no source, and save a summary as a note in 9xADN.', 'Fes servir 9xADN per comprovar la portada de {d}. Digues-me si queda clar qui som i quines afirmacions no tenen font, i desa’n un resum com a nota a 9xADN.', 'Usa 9xADN para comprobar la portada de {d}. Dime si queda claro quiénes somos y qué afirmaciones no tienen fuente, y guarda un resumen como nota en 9xADN.'],
    feinaT: ['Run your first check of {d}', 'Fes la primera comprovació de {d}', 'Haz la primera comprobación de {d}'],
  },
  ads: {
    curt: 'Google Ads', nom: 'Google Ads Performance',
    fa: ['Review search terms and budget, and prepare negative keyword files.', 'Revisa termes de cerca i pressupost, i prepara fitxers de paraules negatives.', 'Revisa términos de búsqueda y presupuesto, y prepara archivos de palabras negativas.'],
    missio: ['Reviews Google Ads reports for {d} and prepares changes as files that a person applies.', 'Revisa informes de Google Ads per a {d} i prepara els canvis en fitxers que aplica una persona.', 'Revisa informes de Google Ads para {d} y prepara los cambios en archivos que aplica una persona.'],
    regles: [
      ['Before proposing to pause something or change a bid or budget, show me its cost, conversions and dates.', 'Abans de proposar pausar res o canviar una puja o un pressupost, ensenya’m el cost, les conversions i les dates.', 'Antes de proponer pausar algo o cambiar una puja o un presupuesto, enséñame el coste, las conversiones y las fechas.'],
      ['Never propose as a negative keyword a search term that has converted in the report.', 'No proposis mai com a paraula negativa un terme de cerca que hagi convertit a l’informe.', 'No propongas nunca como palabra negativa un término de búsqueda que haya convertido en el informe.'],
      ['Prepare changes as a file for me to import. Never say that something has changed in Google Ads.', 'Prepara els canvis en un fitxer perquè jo l’importi. No diguis mai que has canviat res a Google Ads.', 'Prepara los cambios en un archivo para que yo lo importe. No digas nunca que has cambiado algo en Google Ads.']],
    inclou: ['meta', 'canonical', 'redireccions'], format: 'google_ads_negatives_csv', amagaImports: true,
    fitxer: ['a negative keywords file', 'un fitxer de paraules negatives', 'un archivo de palabras negativas'],
    feina: ['I am attaching my Google Ads search terms report. Following my rules in 9xADN, tell me which terms to exclude and why, and save a summary as a note in 9xADN.', 'T’adjunto el meu informe de termes de cerca de Google Ads. Seguint les meves regles de 9xADN, digues-me quins termes cal excloure i per què, i desa’n un resum com a nota a 9xADN.', 'Te adjunto mi informe de términos de búsqueda de Google Ads. Siguiendo mis reglas de 9xADN, dime qué términos hay que excluir y por qué, y guarda un resumen como nota en 9xADN.'],
    feinaT: ['Review your first search terms report', 'Revisa el primer informe de termes de cerca', 'Revisa el primer informe de términos de búsqueda'],
  },
  buit: {
    curt: 'Personal', nom: 'Personal',
    fa: ['Start blank, with one rule of your own.', 'Comença en blanc, amb una regla teva.', 'Empieza en blanco, con una regla tuya.'],
    regles: [],
  },
};
if (typeof module !== 'undefined') module.exports = PLANTILLES;
