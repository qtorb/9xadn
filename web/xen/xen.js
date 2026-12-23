// App del Xen #1 (E19): Entrada, Avui i Agenda del lliurament 10 (MARCA36).
//
// Parla només amb el mateix origen: /api/entrada… i /api/estat de xen-id, i
// /api/xen/… de xen-api. El «Sí» obre github.com amb l'issue preomplert; el
// desa la persona. El Xen no escriu mai (CTO53). Tot el text que ve de la
// vista entra amb textContent, mai com a HTML.
"use strict";

(() => {
  const $ = (id) => document.getElementById(id);

  // el crea un element amb atributs i fills (text o elements).
  function el(tag, attrs, ...kids) {
    const n = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v === undefined || v === null || v === false) continue;
      if (k === "class") n.className = v;
      else if (k === "on") for (const [ev, f] of Object.entries(v)) n.addEventListener(ev, f);
      else n.setAttribute(k, v === true ? "" : String(v));
    }
    for (const c of kids.flat()) {
      if (c === undefined || c === null || c === false) continue;
      n.append(c instanceof Node ? c : document.createTextNode(String(c)));
    }
    return n;
  }

  // Textos fixos del lliurament 10. La resta són propostes del Builder per
  // a Marca (BUILDER245).
  const T = {
    perFer: (n) => (n === 1 ? "1 cosa per fer" : `${n} coses per fer`),
    res: "Avui no hi ha res.",
    perque: "Per què ho he mirat:",
    si: "Sí, obre GitHub",
    // Avui dibuixat (propostes per a Marca):
    organisme: "El teu organisme",
    ajudaSi: "L’avís ja és escrit. L’envies tu.",
    ajudaCopia: "Dona’l a qui el pugui fer.",
    aProjecte: (x) => `A ${x}`,
    miraProva: "Mira la prova",
    miro: (n, x) => n === 1 ? `El teu organisme mira ${x}.` : `El teu organisme mira ${n} projectes.`,
    primeraDe: (n) => `La primera de ${n}.`,
    perqueCurt: "Per què?",
    resDecidir: "Avui, res per decidir",
    pausaDesDe: (d) => `En pausa des del ${d}`,
    noLlegit: (x) => `Avui no he pogut llegir ${x}`,
    demaHoProvo: "Veus l’última lectura. Demà ho torno a provar.",
    unaLinia: "Cada línia és un canvi.",
    // Què hi passa, a l'etiqueta de cada projecte.
    canvisAvui: (n) => n === "1" ? "1 canvi avui" : `${n} canvis avui`,
    resAvui: "res avui",
    falla: "falla",
    perDecidir: "per decidir",
    hasDitNo: "has dit que no",
    hasDitSi: "has dit que sí",
    noLlegitAvui: "sense llegir avui",
    llegitEl: (d) => `llegit ${d}`,
    resMes: "Avui, res més per decidir",
    nCanvis: (n, mes) => `${n === 0 ? "cap canvi" : n === 1 ? "1 canvi" : `${n} canvis`}${mes ? " o més" : ""}`,
    desDeLlavors: "Des de llavors, cap.",
    capSetmana: "Cap canvi en els últims 7 dies.",
    diesNom: "Canvis de cada dia. Un guió vol dir que aquell dia no s’ha llegit sencer.",
    guio: "– és un dia que no s’ha llegit sencer.",
    comprovacions: (n) => `${n} comprovacions`,
    funciona: "funciona",
    funcionen: "funcionen",
    xPrs: "PR obertes",
    xIssues: "Issues oberts",
    totElQueSe: "Tots els detalls",
    mesDAvui: "Més d’avui",
    // Les fitxes (lliurament 19, v0.3).
    nPerDecidir: (n) => `${n} per decidir`,
    resPerDecidir: "res per decidir",
    ultimaLectura: (d) => `Última lectura: ${d}.`,
    senseCanvis: (d) => `Sense canvis des de ${d}`,
    pdf: "Baixa les fitxes en PDF",
    csv: "Baixa les fitxes en CSV",
    peuPaper: "Cada línia del dibuix és un canvi. «–» i «+» marquen dies que no s’han llegit sencers.",
    columnes: ["projecte", "data_lectura", "estat", "troballa", "prova", "canvis_avui", "canvis_avui_complet", "comprovacions_be", "comprovacions_total", "pr_obertes", "issues"],
    ajudaPdf: "S’obre la impressió. Tria «Desa com a PDF».",
    no: "No",
    fallida: (x) => `No he pogut llegir ${x}. Ho torno a provar demà.`,
    pausa: "El teu organisme està en pausa",
    represa: "Torna’l a posar en marxa",
    agenda: "Avui he mirat",
    // Propostes del Builder (no són al lliurament 10):
    unaFont: "una font",
    codi: (c) => `Codi: ${c}`,
    resNou: "Res nou",
    enPausa: "En pausa",
    pausaDes: (d) => `Des del ${d}. No mira res fins que el tornis a posar en marxa.`,
    senseCicle: "Avui encara no ha mirat res.",
    // El que sap de cada projecte (propostes per a Marca):
    resPerFer: "Avui no et proposo res.",
    encaraNo: (d) => `Avui encara no he mirat res. L’última lectura és del ${d}.`,
    trobadaEl: (d) => `trobada el ${d}`,
    silenci: "No m’ho tornis a dir en 30 dies",
    fetSi: "Desa l’issue a GitHub. Quan el vegi, ho donaré per fet.",
    fetNo: "D’acord. Com a mínim en 7 dies no t’ho torno a dir.",
    fetSoroll: "D’acord. No t’ho torno a dir en 30 dies.",
    arreglat: "Ja està",
    projectesTtl: "El que sé dels teus projectes",
    llegit: (d) => `Llegit ${d}`,
    encaraNoLlegit: "Encara no l’he llegit.",
    incompleta: "Una part no l’he pogut llegir.",
    commits: (n, mes, d) => n === 0 ? "Cap commit en els 7 dies abans de llegir-lo" : `${n === 1 ? "1 commit" : `${n} commits`}${mes ? " o més" : ""} en 7 dies, l’últim ${d}`,
    prs: (n, mes) => n === 0 ? "Cap PR oberta" : n === 1 ? "1 PR oberta" : `${n} PR obertes${mes ? " o més" : ""}`,
    issues: (n) => n === 0 ? "Cap issue obert" : n === 1 ? "1 issue obert" : `${n} issues oberts`,
    ciBe: (xs) => xs.length > 3 ? `CI: ${xs.length} workflows passen` : `CI: ${xs.join(", ")} ${xs.length === 1 ? "passa" : "passen"}`,
    ciFalla: (x, d) => `CI: ${x} falla des del ${d}`,
    ciCap: "No hi he vist cap CI a la branca principal",
    pr: (n) => `PR ${n}`,
    quieta: (n, esborrany) => (esborrany ? "Esborrany. " : "") + (n === 0 ? "S’ha mogut avui" : n === 1 ? "S’ha mogut ahir" : `Fa ${n} dies que no es mou`),
    mesPrs: (n) => n === 1 ? "i 1 PR més" : `i ${n} PR més`,
    desDe: (d) => `Des de la lectura del ${d}`,
    capCanvi: "Res de nou.",
    pendentDe: "Estic pendent de",
    despresTtl: "I ara?",
    despres1: "Demà el torno a mirar. Només el llegeixo: no hi escric res.",
    despresN: "Cada dia trio un dels teus projectes i el miro a fons. Només els llegeixo: no hi escric res.",
    mirat: (n, l) => `He mirat ${n === 1 ? "1 projecte" : n + " projectes"}: ${l.commits} commits, ${l.issues} issues, ${l.execucions} execucions del CI.`,
    projectes: (n, m) => (m === undefined ? `${n} ${n === 1 ? "projecte" : "projectes"}` : `${m} ${m === 1 ? "projecte mirat" : "projectes mirats"}`),
    prova: "Prova:",
    obre: (i, n) => (n === 1 ? "obre-la" : `obre la ${i + 1}`),
    copia: "Copia l’encàrrec",
    copiat: "Copiat.",
    fet: "Ja està fet",
    respostaSi: "Sí",
    respostaNo: "No",
    respostaFet: "Fet",
    troballa: "Troballa",
    resA: "Res",
    noMirat: "No l’he mirat.",
    amagada: (d) => `L’agenda es veurà a partir del ${d}.`,
    senseAgenda: "Avui no hi ha agenda.",
    errEntrada: "No has pogut entrar. Revisa el correu i la contrasenya.",
    errTard: "Ha passat massa estona. Torna a entrar.",
    // Alta curta (doc 53, propostes per a Marca):
    miraCorreu: "Mira el correu",
    codiEnviat: (a) => `Hem enviat un codi de 6 xifres a ${a}.`,
    codiEnviatAltre: "N’hem enviat un altre. Només val l’últim.",
    codiCorreu: "Codi del correu",
    codiCorreuDolent: "El codi no coincideix o ja no val. Revisa’l o demana’n un altre.",
    codiCorreuFalta: "Escriu les 6 xifres del correu.",
    unAltre: "Envia’n un altre",
    escriuCodi: "Escriu el codi",
    ambAppText: "Obre l’app d’autenticació i copia el codi de 9xADN.",
    ambRecText: "És un dels 10 codis que vas desar. Cada un val una sola vegada.",
    codiRecDolent: "Aquest codi no val, o ja s’ha fet servir. Prova’n un altre.",
    altreEspera: (s) => `Fes servir l’últim codi que t’hem enviat. ${T.errEspera(s)}`,
    d4Pw: "Revisa la contrasenya.",
    errEspera: (s) => {
      const n = Math.max(1, Math.ceil(s / 60));
      const h = Math.ceil(n / 60);
      return `Massa intents. Torna-ho a provar d’aquí a ${n < 60 ? `${n} ${n === 1 ? "minut" : "minuts"}` : `${h} ${h === 1 ? "hora" : "hores"}`}.`;
    },
    errXarxa: "No hi ha connexió amb el servidor. Torna-ho a provar.",
    errOcupat: "L’organisme està fent el cicle. Torna-ho a provar d’aquí a un moment.",
    // Lliurament 13 (pantalla E3):
    preparant: "Preparant el fitxer…",
    fraseCurta: "En calen 12 caràcters o més.",
    frasesDiferents: "Les dues frases no coincideixen.",
    baixaOcupat: "L’organisme està fent el cicle. Torna-ho a provar d’aquí a un moment.",
    baixaFalla: "El fitxer no s’ha pogut crear. Al servidor no ha canviat res. Torna-ho a provar.",
    // Propostes del Builder per a Marca (no són al lliurament 13, BUILDER364):
    baixaLimit: (s) => `Ja l’has baixat 6 vegades en una hora. Torna-ho a provar d’aquí a ${Math.max(1, Math.ceil(s / 60))} minuts.`,
    baixaSorteig: "Encara no es pot baixar. Es podrà quan s’acabi el sorteig.",
    baixaBuit: "Encara no hi ha cap organisme per baixar.",
    recupera: "Escriu el correu i torna a tocar l’enllaç.",
    // Lliurament 13, R1 a R6:
    novaCurta: "En calen 12 caràcters o més.",
    sensEscanejar: "No el pots escanejar? Afegeix aquesta clau a l’app.",
    novaComuna: "Aquesta contrasenya és massa coneguda. Prova’n una altra.",
    noCanviada: "No s’ha canviat. Revisa el codi.",
    codiApp: "Codi de l’app d’autenticació",
    codiRec: "Codi de recuperació",
    ambRec: "Fes servir un codi de recuperació",
    codiDolent: "El codi no coincideix. Espera el següent i torna-ho a provar.",
    aturada: "Recuperació aturada. La teva contrasenya i els teus codis són els mateixos.",
    r6: (d) => `Si no has estat tu, atura-ho abans del ${d}. I canvia la contrasenya del teu correu.`,
    // Lliurament 15, respostes del servidor:
    novaLlarga: "Fes-la de 128 caràcters o menys.",
    ocupat: "Ara mateix hi ha molta gent. Torna-ho a provar d’aquí a un minut.",
    noDesat: "Alguna cosa ha fallat al servidor. Torna-ho a provar.",
    // Propostes per a Marca (B7, no són a cap lliurament):
    ambApp: "Fes servir el codi de l’app",
    correuFalta: "Escriu el correu del teu compte.",
    noCopiat: "No s’ha pogut copiar. Selecciona el text i copia’l.",
    // Lliurament 15, B8 i B9:
    creat: "El compte ja està creat.",
    quanTriis: "Quan triïs un repositori, començarà.",
    triaUn: "Tria’n un",
    comprovant: "Comprovant els repositoris…",
    potsTancar: "Pots tancar. Continuarà sol.",
    jaNo: (r) => `Ja no trobem ${r}.`,
    jaNoMes: "Potser ha canviat de nom o ja no és públic.",
    // Lliurament 13, D1 a D6, amb els canvis i la D7 del 15. Cada parella és
    // [amb organisme, només compte].
    esborra: ["Esborra l’organisme i el compte", "Esborra el compte"],
    d1Text: ["S’esborra tot alhora. Tens 7 dies per aturar-ho.", "Encara no tens cap organisme. Tens 7 dies per aturar-ho."],
    d1Avui: ["L’organisme s’atura i es tanquen totes les sessions.", "Es tanquen totes les sessions."],
    d1Set: ["Esborrem del servidor l’organisme, el registre, el compte i la llista de repositoris. Ja no es pot desfer.",
      "Esborrem el compte del servidor. Ja no es pot desfer."],
    d3Ttl: ["L’organisme està aturat", "Hem tancat totes les sessions"],
    d3Text: [(d) => `L’esborrarem ${d}, amb el compte.`, (d) => `Esborrarem el compte ${d}.`],
    d3Fins: ["Si entres al compte, pots baixar l’organisme o aturar l’esborrat.", "Si entres al compte, pots aturar l’esborrat."],
    d3Dia: ["Ho esborrem del servidor i t’ho confirmem per correu. Després esborrem la teva adreça.",
      "L’esborrem del servidor i t’ho confirmem per correu. Després esborrem la teva adreça."],
    d3Copies: (d) => `Com a molt tard, ${d}`,
    noEsborrat: "No s’ha esborrat res.",
    d4Codi: "Revisa la contrasenya i el codi.",
    d4Res: "No sabem si ha arribat.",
    d4ResMes: "Torna a entrar: si ha arribat, veuràs la data d’esborrat. També t’ho direm per correu.",
    d5Ttl: (d) => `S’esborrarà ${d}`,
    d5Text: [(n) => `El teu organisme està aturat. Després del dia ${n} no el podrem recuperar.`, (n) => `Després del dia ${n} no podrem recuperar el compte.`],
    d5Fet: ["El compte torna a funcionar. L’organisme continua en pausa fins que el tornis a posar en marxa.", "El compte torna a funcionar."],
    // Propostes per a Marca (B6, no són a cap lliurament):
    noDisponible: "Ara no es pot esborrar des de l’app. Escriu a hola@9xadn.com.",
    protegit: "Aquest compte no es pot esborrar des de l’app.",
    noAturable: "Ja no es pot aturar",
    esborrant: "S’està esborrant tot. T’ho confirmarem per correu.",
    recuperaEnviat: "Si és el correu d’un compte, t’hi arribaran els passos de la recuperació.",
  };

  const DIES = ["Dg", "Dl", "Dt", "Dc", "Dj", "Dv", "Ds"];
  // data «AAAA-MM-DD» (UTC) → «Dc 23/12».
  function dia(s) {
    const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(s || "");
    if (!m) return "";
    const d = new Date(Date.UTC(+m[1], +m[2] - 1, +m[3]));
    return `${DIES[d.getUTCDay()]} ${m[3]}/${m[2]}`;
  }
  const curt = (s) => dia(s).slice(3);
  // quan diu un dia respecte del dia de la vista: avui, ahir o el 21/12.
  function quan(d, avui) {
    const n = Math.round((Date.parse(avui) - Date.parse(d)) / 86400000);
    return n === 0 ? "avui" : n === 1 ? "ahir" : `el ${curt(d)}`;
  }

  // Només enllaços a github.com, i només https.
  function github(u) {
    try {
      const x = new URL(u);
      return x.protocol === "https:" && x.hostname === "github.com" && x.username === "" && x.password === "" ? x.href : null;
    } catch {
      return null;
    }
  }

  function avis(text) {
    const a = $("avis");
    a.textContent = text;
    a.hidden = false;
    clearTimeout(avis.t);
    avis.t = setTimeout(() => (a.hidden = true), 5000);
  }

  // api fa una petició JSON al mateix origen. Torna {status, body, retry}.
  async function api(method, path, body) {
    const init = { method, credentials: "same-origin", cache: "no-store", redirect: "error", headers: {} };
    if (body !== undefined) {
      init.headers["Content-Type"] = "application/json";
      init.body = JSON.stringify(body);
    }
    for (let intent = 0; ; intent++) {
      let r;
      try {
        r = await fetch(path, init);
      } catch {
        return { status: 0, body: {} };
      }
      let b = {};
      try {
        b = await r.json();
      } catch {}
      // El motor diu «ocupat» mentre el tick té el bloqueig: dos intents més.
      if (r.status === 503 && b.error !== "no_disponible" && intent < 2) {
        const s = Math.min(10, Math.max(1, parseInt(r.headers.get("Retry-After") || "5", 10) || 5));
        await new Promise((ok) => setTimeout(ok, s * 1000));
        continue;
      }
      return { status: r.status, body: b, retry: r.headers.get("Retry-After") };
    }
  }

  // ---- Entrada ----

  // El codi es pot escriure, enganxar amb espais o text, o el posa el mòbil.
  // Amb les 6 xifres, entra tot sol.
  function xifres(camp, ple) {
    let ultim = "";
    camp.addEventListener("input", () => {
      if (camp.inputMode !== "numeric") return;
      const v = camp.value.replace(/\D/g, "").slice(0, 6);
      if (v !== camp.value) camp.value = v;
      if (ple && v.length === 6 && v !== ultim) ple();
      ultim = v;
    });
  }

  // espera deixa el botó apagat uns segons, i ho diu: qui toca de seguida
  // gastaria els pocs codis que es poden enviar.
  function espera(b) {
    clearTimeout(b.t);
    let n = 20;
    const pinta = () => {
      b.disabled = n > 0;
      b.textContent = n > 0 ? `${T.unAltre} (${n})` : T.unAltre;
      if (n-- > 0) b.t = setTimeout(pinta, 1000);
    };
    pinta();
  }

  function errorEntrada(text) {
    const e = $("e-error");
    e.textContent = text;
    e.hidden = false;
  }

  // El que cal entre les dues pantalles de l'entrada. La contrasenya es guarda
  // en memòria per poder demanar un altre codi, i s'oblida en entrar, en
  // tornar enrere i en sortir de la pàgina.
  let segon = null; // {correu, contrasenya, repte, que, quan}
  let entraRec = false;

  function oblidaSegon() {
    segon = null;
    clearTimeout($("b-altre").t);
    $("e-codi").value = "";
    $("f-segon").hidden = true;
    $("f-entrada").hidden = false;
    text("segon-error", "");
  }

  // pintaSegon diu quin codi toca. Amb l'app, no s'ofereix cap codi al correu.
  function pintaSegon(rec) {
    entraRec = rec;
    const mail = segon.que === "correu";
    const c = $("e-codi");
    c.value = "";
    c.inputMode = rec ? "text" : "numeric";
    c.autocomplete = rec ? "off" : "one-time-code";
    c.classList.toggle("rec", rec);
    $("segon-ttl").textContent = mail ? T.miraCorreu : T.escriuCodi;
    $("segon-text").textContent = mail ? T.codiEnviat(segon.correu) : rec ? T.ambRecText : T.ambAppText;
    $("segon-nom").textContent = mail ? T.codiCorreu : rec ? T.codiRec : T.codiApp;
    $("segon-brossa").hidden = $("b-altre").hidden = !mail;
    $("b-e-canvia").hidden = $("b-recupera").hidden = mail;
    $("b-e-canvia").textContent = rec ? T.ambApp : T.ambRec;
    text("segon-error", "");
    c.focus();
  }

  // primer envia la contrasenya. Torna el text de l'error, o "" si toca el codi.
  async function primer(correu, contrasenya) {
    const r = await api("POST", "/api/entrada", { correu, contrasenya });
    const que = r.body.segon;
    if (r.status === 200 && typeof r.body.repte === "string" && (que === "correu" || que === "totp")) {
      segon = { correu, contrasenya, repte: r.body.repte, que, quan: Date.now() };
      return "";
    }
    if (segon && r.body.error === "espera") return T.altreEspera(r.body.segons || 60);
    return r.status === 200 ? T.noDesat : errorDe(r, T.errEntrada);
  }

  async function entra() {
    const correu = $("correu").value.trim();
    const contrasenya = $("contrasenya").value;
    $("e-error").hidden = true;
    if (!correu || !contrasenya) return errorEntrada(T.errEntrada);
    const e = await primer(correu, contrasenya);
    if (e) return errorEntrada(e);
    $("contrasenya").value = "";
    $("f-entrada").hidden = true;
    $("f-segon").hidden = false;
    pintaSegon(false);
    if (segon.que === "correu") espera($("b-altre"));
  }

  async function altreCodi() {
    const b = $("b-altre");
    b.disabled = true;
    text("segon-error", "");
    const e = await primer(segon.correu, segon.contrasenya);
    if (e) {
      b.disabled = false;
      return text("segon-error", e);
    }
    pintaSegon(false);
    if (segon.que !== "correu") return;
    $("segon-text").textContent = T.codiEnviatAltre;
    espera(b);
  }

  async function entraSegon() {
    const codi = net($("e-codi").value);
    const mail = segon.que === "correu";
    if (entraRec ? !codi : !/^\d{6}$/.test(codi)) return text("segon-error", mail ? T.codiCorreuFalta : entraRec ? T.codiRecDolent : T.codiDolent);
    text("segon-error", "");
    const r = await api("POST", "/api/entrada/segon", { repte: segon.repte, codi });
    if (r.status === 200) {
      // Res de la contrasenya ni del codi es queda a la pàgina.
      oblidaSegon();
      $("f-entrada").reset();
      await inici();
      // Qui encara no ha triat cap repositori hi va de seguida.
      if (senseRepos) triaRepos();
      return;
    }
    // El repte ha caducat, o s'han acabat els intents. Amb el correu, demanar
    // un altre codi ho arregla aquí mateix; amb l'app, cal tornar a començar.
    if (r.body.error === "enllac" && !mail) {
      oblidaSegon();
      return errorEntrada(T.errTard);
    }
    $("e-codi").select();
    if (r.body.error === "enllac" || r.body.error === "credencials") {
      return text("segon-error", mail ? T.codiCorreuDolent : entraRec ? T.codiRecDolent : T.codiDolent);
    }
    text("segon-error", errorDe(r, T.noDesat));
  }

  async function recuperaSegon() {
    const r = await api("POST", "/api/recuperacio", { correu: segon.correu });
    avis(r.status === 202 ? T.recuperaEnviat : errorDe(r, T.noDesat));
  }

  async function recupera(camp) {
    const correu = camp.value.trim();
    if (!correu) {
      camp.focus();
      avis(T.recupera);
      return;
    }
    const r = await api("POST", "/api/recuperacio", { correu });
    avis(r.status === 202 ? T.recuperaEnviat : errorDe(r, T.noDesat));
  }

  // ---- Enllaços dels correus (B7; R1 a R5 i P5) ----
  //
  // El testimoni ve al fragment de l'adreça (#restabliment=,
  // #contrasenya=, #atura=, #confirma=). Es treu de la barra abans de cap petició, viu només en
  // aquesta variable i surt només al cos d'un POST, quan la persona toca el
  // botó: alguns antivirus obren els enllaços dels correus tots sols.

  let testimoni = "";
  let allibera = ""; // el de l'últim pas de la recuperació, 30 minuts
  let codisNous = [];

  const SECCIONS = ["r1", "r2", "r2-fet", "r3", "r3-fet", "r4", "p5", "d3", "d6", "d6-fet", "d6-no", "r5"];
  const ENLLACOS = { restabliment: "r2", contrasenya: "r2", atura: "r3", confirma: "r4", esborrat: "d6" };

  function text(id, t) {
    $(id).textContent = t || "";
    $(id).hidden = !t;
  }

  // oblida treu de la pàgina tot el que és secret d'aquestes pantalles.
  function oblida() {
    testimoni = allibera = "";
    codisNous = [];
    for (const id of ["f-r1", "f-r2", "f-r4", "f-esborra"]) $(id).reset();
    $("p5-codis").replaceChildren();
    $("p5-desats").checked = false;
    $("b-p5").disabled = true;
    $("r4-clau").textContent = "";
    $("r4-obre").removeAttribute("href");
    treuQR();
    $("r4-inici").hidden = false;
    $("f-r4").hidden = true;
    $("r1-fet").hidden = true;
    for (const id of ["r1-error", "r2-error", "r3-error", "r4-inici-error", "r4-error", "d2-error", "d5-error", "d6-error"]) text(id, "");
    tipusCodi(false);
    tipusEsborra(false);
  }

  function seccio(nom) {
    mostra("enllac");
    for (const s of SECCIONS) $(s).hidden = s !== nom;
    $(nom + "-ttl").focus();
  }

  // agafaEnllac llegeix l'enllaç, el treu de la barra i ensenya la seva
  // pantalla. Diu si n'hi havia cap.
  function agafaEnllac() {
    const m = /^#(restabliment|contrasenya|atura|confirma|esborrat)=(.*)$/.exec(location.hash);
    if (!m) return false;
    history.replaceState(null, "", location.pathname + location.search);
    surtDeBaixa();
    oblida();
    if (!/^[A-Za-z0-9_-]{43}$/.test(m[2])) {
      seccio(m[1] === "esborrat" ? "d6-no" : "r5");
      return true;
    }
    testimoni = m[2];
    ambCodi(m[1] !== "contrasenya");
    seccio(ENLLACOS[m[1]]);
    return true;
  }

  // errorDe diu amb paraules per què el servidor ha dit que no. Un enllaç
  // que ja no val porta a R5, i llavors no hi ha res més a dir.
  function errorDe(r, credencials) {
    const e = r.body.error;
    if (r.status === 0) return T.errXarxa;
    if (e === "enllac") {
      oblida();
      seccio("r5");
      return "";
    }
    if (e === "credencials") return credencials;
    if (e === "contrasenya") {
      const motiu = String(r.body.motiu || "");
      return motiu.startsWith("massa curta") ? T.novaCurta : motiu.startsWith("massa llarga") ? T.novaLlarga : T.novaComuna;
    }
    if (r.status === 429) return T.errEspera(r.body.segons || parseInt(r.retry || "60", 10) || 60);
    return r.status === 503 ? T.ocupat : T.noDesat;
  }

  // unCop fa f amb el botó apagat, perquè dos tocs no facin dues peticions.
  async function unCop(boto, f) {
    if (boto.disabled) return;
    boto.disabled = true;
    try {
      await f();
    } finally {
      boto.disabled = false;
    }
  }

  const enviar = (f) => (ev) => {
    ev.preventDefault();
    return unCop(ev.target.querySelector("[type=submit]"), f);
  };

  async function demanaEnllac() {
    const correu = $("r1-correu").value.trim();
    text("r1-error", correu ? "" : T.correuFalta);
    $("r1-fet").hidden = true;
    if (!correu) return;
    const r = await api("POST", "/api/restabliment", { correu });
    if (r.status === 202) $("r1-fet").hidden = false;
    else text("r1-error", errorDe(r, T.noDesat));
  }

  // ambCodi diu si la contrasenya nova demana també un codi: no, si el compte
  // no té l'app. Ho diu l'enllaç del correu.
  let calCodi = true;
  function ambCodi(cal) {
    calCodi = cal;
    $("r2-codi-camp").hidden = $("b-r2-canvia").hidden = !cal;
  }

  let ambRecuperacio = false;
  function tipusCodi(rec) {
    ambRecuperacio = rec;
    $("r2-codi").value = "";
    $("r2-codi").inputMode = rec ? "text" : "numeric";
    $("r2-codi").autocomplete = rec ? "off" : "one-time-code";
    $("r2-codi-nom").textContent = rec ? T.codiRec : T.codiApp;
    $("b-r2-canvia").textContent = rec ? T.ambApp : T.ambRec;
  }

  const net = (s) => s.replace(/\s/g, "");
  const curta = (s) => [...s].length < 12;

  async function restableix() {
    const nova = $("r2-nova").value;
    const codi = calCodi ? net($("r2-codi").value) : "";
    if (curta(nova)) return text("r2-error", T.novaCurta);
    if (calCodi && (ambRecuperacio ? !codi : !/^\d{6}$/.test(codi))) return text("r2-error", T.noCanviada);
    text("r2-error", "");
    const r = await api("POST", "/api/restabliment/fi", { testimoni, codi, nova });
    if (r.status !== 200) return text("r2-error", errorDe(r, T.noCanviada));
    oblida();
    seccio("r2-fet");
  }

  async function aturaEnllac() {
    text("r3-error", "");
    const r = await api("POST", "/api/recuperacio/atura", { testimoni });
    if (r.status !== 200) return text("r3-error", errorDe(r, T.noDesat));
    oblida();
    seccio("r3-fet");
  }

  async function confirma() {
    text("r4-inici-error", "");
    const r = await api("POST", "/api/recuperacio/confirma", { testimoni });
    if (r.status !== 200) return text("r4-inici-error", errorDe(r, T.noDesat));
    const uri = String(r.body.uri || "");
    const clau = /[?&]secret=([A-Z2-7]+)(&|$)/.exec(uri);
    if (!uri.startsWith("otpauth://totp/") || !clau || !r.body.allibera) return text("r4-inici-error", T.noDesat);
    testimoni = "";
    allibera = r.body.allibera;
    $("r4-clau").textContent = clau[1].replace(/(.{4})(?=.)/g, "$1 ");
    $("r4-obre").href = uri;
    $("r4-inici").hidden = true;
    $("f-r4").hidden = false;
    $("r4-nova").focus();
    if (!esMobil()) posaQR(uri);
  }

  // esMobil ho diu el navegador, no el punter, com a l'alta (beta.js): en un
  // mòbil, l'app d'autenticació hi és i el QR no es podria escanejar.
  function esMobil() {
    return navigator.userAgentData ? navigator.userAgentData.mobile : /Android|iPhone|iPad|iPod/.test(navigator.userAgent);
  }

  const COM_CLAU = $("r4-com").textContent;

  function treuQR() {
    for (const q of $("r4-qr").querySelectorAll("svg")) q.remove();
    $("r4-qr").hidden = true;
    $("r4-com").textContent = COM_CLAU;
  }

  // posaQR hi afegeix el QR. L'enllaç ja s'ha gastat: si el QR no es pot
  // fer, la pantalla continua amb la clau escrita.
  async function posaQR(uri) {
    treuQR();
    try {
      const { qrSVG } = await import("./qr.mjs");
      const q = qrSVG(uri);
      // Mentre carregava, la pantalla pot haver canviat: no hi torna la clau.
      if ($("r4-obre").getAttribute("href") !== uri) return;
      $("r4-qr").append(q);
      $("r4-qr").hidden = false;
      $("r4-com").textContent = T.sensEscanejar;
    } catch { /* hi ha la clau */ }
  }

  async function completa() {
    const nova = $("r4-nova").value;
    const codi = net($("r4-codi").value);
    if (curta(nova)) return text("r4-error", T.novaCurta);
    if (!/^\d{6}$/.test(codi)) return text("r4-error", T.codiDolent);
    text("r4-error", "");
    const r = await api("POST", "/api/recuperacio/completa", { allibera, nova, codi });
    if (r.status !== 200) return text("r4-error", errorDe(r, T.codiDolent));
    oblida();
    codisNous = r.body.codis || [];
    // Qui no en tenia no en rep cap.
    if (!codisNous.length) return seccio("r2-fet");
    $("p5-codis").replaceChildren(...codisNous.map((c) => el("li", {}, c)));
    seccio("p5");
  }

  async function copia(t) {
    try {
      await navigator.clipboard.writeText(t);
      avis(T.copiat);
    } catch {
      avis(T.noCopiat);
    }
  }

  // entraDes surt d'aquestes pantalles cap a l'entrada, o cap a l'app si hi
  // ha una sessió oberta.
  function entraDes() {
    oblida();
    return inici();
  }

  // ---- Recuperació en marxa (R6, S7) ----

  // pintaR6 rep el dia, en segons, en què la recuperació es podrà acabar.
  function pintaR6(fi) {
    $("r6").hidden = !fi;
    if (fi) $("r6-text").textContent = T.r6(new Date(fi * 1000).toLocaleDateString("ca", { day: "numeric", month: "long" }));
  }

  async function aturaSessio() {
    const r = await api("POST", "/api/recuperacio/atura", {});
    // 409: ja no n'hi ha cap en marxa.
    if (r.status === 200 || r.status === 409) {
      pintaR6(0);
      avis(T.aturada);
    } else if (r.status === 401) mostra("entrada");
    else avis(errorDe(r, T.noDesat));
  }

  // Una app que es queda oberta dies també ho ha de veure.
  async function repassa() {
    if (document.visibilityState !== "visible" || $("app").hidden) return;
    const r = await api("GET", "/api/estat");
    if (r.status !== 200 || $("app").hidden) return;
    pintaR6(r.body.Recuperacio);
    // L'esborrat es pot haver demanat, o aturat, des d'un altre lloc.
    if (!r.body.Esborrat !== !pendent) await inici();
  }

  // ---- Esborrar el compte (doc 31, P3; pantalles D1 a D7) ----

  // pendent és cert mentre hi ha un esborrat demanat: llavors D5 ocupa el
  // lloc d'Avui i d'Agenda, i només es pot baixar, aturar-lo o sortir.
  let pendent = false;
  // nomesCompte és 1 si la persona no ha triat cap repositori, i 0 si no se
  // sap: és la posició de cada text.
  let nomesCompte = 0;
  let baixaVe = "compte"; // on es torna després de baixar

  const deData = (s) => new Date(s * 1000);
  const llarga = (s) => deData(s).toLocaleDateString("ca", { day: "numeric", month: "long" });
  const curta2 = (s) => deData(s).toLocaleDateString("ca", { day: "2-digit", month: "2-digit" });
  // En català, l'1 i l'11 porten apòstrof.
  const ambArticle = (s, d) => ([1, 11].includes(deData(s).getDate()) ? "l’" : "el ") + d;
  const elDia = (s) => ambArticle(s, llarga(s));

  function pintaEsborra() {
    const i = nomesCompte;
    $("b-esborra").textContent = $("b-d2").textContent = $("esborra-ttl").textContent = T.esborra[i];
    $("esborra-text").textContent = T.d1Text[i];
    $("esborra-avui").textContent = T.d1Avui[i];
    $("esborra-7").textContent = T.d1Set[i];
    for (const id of ["b-baixa", "b-esborra-baixa", "esborra-fitxers", "b-d5-baixa"]) $(id).hidden = !!i;
  }

  // Amb l'app de codis, esborrar el compte demana la contrasenya i un codi.
  // Sense, n'hi ha prou amb la contrasenya (doc 53).
  let quinSegon = "totp";

  let esborraRec = false;
  function tipusEsborra(rec) {
    esborraRec = rec;
    $("d2-codi").value = "";
    $("d2-codi").inputMode = rec ? "text" : "numeric";
    $("d2-codi").autocomplete = rec ? "off" : "one-time-code";
    $("d2-codi-nom").textContent = rec ? T.codiRec : T.codiApp;
    $("b-d2-canvia").textContent = rec ? T.ambApp : T.ambRec;
    $("d2-codi-camp").hidden = $("b-d2-canvia").hidden = quinSegon === "correu";
  }

  // errorEsborra diu sempre si s'ha esborrat alguna cosa o no (D4).
  function errorEsborra(cap, mes) {
    $("d2-error").replaceChildren(el("b", {}, cap), mes || "");
    $("d2-error").hidden = !cap;
  }

  async function esborra() {
    const contrasenya = $("d2-contrasenya").value;
    const cal = quinSegon === "totp";
    const revisa = cal ? T.d4Codi : T.d4Pw;
    const codi = cal ? net($("d2-codi").value) : "";
    if (!contrasenya || (cal && (esborraRec ? !codi : !/^\d{6}$/.test(codi)))) return errorEsborra(T.noEsborrat, revisa);
    errorEsborra("");
    const r = await api("POST", "/api/esborrat", { contrasenya, codi });
    const e = r.body.error;
    if (r.status === 200) {
      const i = nomesCompte;
      const { fi, copies } = r.body;
      oblidaVista();
      pestanya("avui");
      oblida();
      $("d3-ttl").textContent = T.d3Ttl[i];
      $("d3-text").textContent = T.d3Text[i](elDia(fi));
      $("d3-fins").textContent = `Fins ${ambArticle(fi, curta2(fi)).replace(/^el /, "al ").replace(/^l’/, "a l’")}`;
      $("d3-fins-text").textContent = T.d3Fins[i];
      $("d3-dia").textContent = ambArticle(fi, curta2(fi)).replace(/^./, (c) => c.toUpperCase());
      $("d3-dia-text").textContent = T.d3Dia[i];
      $("d3-copies").textContent = T.d3Copies(ambArticle(copies, curta2(copies)));
      seccio("d3");
      return;
    }
    // Ja n'hi havia un de demanat, o la sessió s'ha tancat: qui ho sap és
    // l'estat del compte.
    if (e === "estat" || e === "sessio") {
      oblida();
      return inici();
    }
    if (e === "credencials") return errorEsborra(T.noEsborrat, revisa);
    if (r.status === 429) return errorEsborra(T.noEsborrat, errorDe(r));
    if (e === "ocupat") return errorEsborra(T.noEsborrat, T.ocupat);
    if (e === "no_disponible") return errorEsborra(T.noEsborrat, T.noDisponible);
    if (e === "protegit") return errorEsborra(T.noEsborrat, T.protegit);
    // Sense resposta, o amb una que no és de l'API, pot haver arribat o no.
    errorEsborra(T.d4Res, T.d4ResMes);
  }

  // pintaD5 rep el dia, en segons, en què s'esborrarà. Si no se sap si hi ha
  // organisme, en parla: baixar-lo no s'ha d'amagar mai per error.
  async function pintaD5(fi) {
    pendent = true;
    oblidaVista();
    const r = await api("GET", "/api/xen/naixement");
    nomesCompte = r.status === 200 && (r.body.estat === "sense_repos" || r.body.estat === "error") ? 1 : 0;
    pintaEsborra();
    $("b-d5").hidden = false;
    $("d5-ttl").textContent = T.d5Ttl(elDia(fi));
    $("d5-text").textContent = T.d5Text[nomesCompte](deData(fi).getDate());
    text("d5-error", "");
    // El dia 7 el servidor ja no contesta cap d'aquestes rutes.
    if (r.status === 409) pintaEsborrant();
    pestanya("d5");
    mostra("app");
  }

  // pintaEsborrant treu els botons de D5: ja no es pot baixar ni aturar.
  function pintaEsborrant() {
    $("d5-ttl").textContent = T.noAturable;
    $("d5-text").textContent = T.esborrant;
    $("b-d5-baixa").hidden = $("b-d5").hidden = true;
  }

  async function aturaEsborrat() {
    text("d5-error", "");
    const r = await api("POST", "/api/esborrat/atura", {});
    if (r.status === 200) {
      $("d5-fet-text").textContent = T.d5Fet[nomesCompte];
      pestanya("d5-fet");
    } else if (r.status === 401 || r.body.error === "estat") {
      // Ja no hi ha sessió, ja s'ha aturat des d'un altre lloc, o ja és tard.
      await inici();
      if (pendent && r.status !== 401) pintaEsborrant();
    } else if (r.body.error === "enllac") pintaEsborrant();
    else text("d5-error", errorDe(r, T.noDesat));
  }

  async function aturaEsborratEnllac() {
    text("d6-error", "");
    const r = await api("POST", "/api/esborrat/atura", { testimoni });
    if (r.status === 200 || r.body.error === "enllac") {
      oblida();
      seccio(r.status === 200 ? "d6-fet" : "d6-no");
    } else text("d6-error", errorDe(r, T.noDesat));
  }

  // ---- Avui ----

  let vista = null;

  function capcalera(v) {
    const parts = [dia(v.data)];
    if (v.projectes) parts.push(T.projectes(v.projectes, v.mirats));
    return parts.join(" · ");
  }

  async function respon(f, resposta) {
    const r = await api("POST", "/api/xen/resposta", { proposta: f.seq, resposta });
    if (r.status !== 200 && r.status !== 409) avis(r.status === 503 ? T.errOcupat : T.errXarxa);
    else if (r.status === 200 && vista && vista.fitxes) {
      // Què passarà ara amb aquesta resposta.
      if (resposta === "soroll") avis(T.fetSoroll);
      else if (resposta === "no_ara") avis(T.fetNo);
      else if (f.accio && f.accio.url) avis(T.fetSi);
    }
    await carrega();
  }

  async function marcaFet(f) {
    const r = await api("POST", "/api/xen/fet", { proposta: f.seq });
    if (r.status !== 200 && r.status !== 409) avis(r.status === 503 ? T.errOcupat : T.errXarxa);
    await carrega();
  }

  function troballa(f, primera) {
    const url = f.accio && f.accio.url ? github(f.accio.url) : null;
    const pendent = f.resposta === "pendent" && !f.fet && !f.issue;
    const enllacos = (f.enllacos || []).map(github).filter(Boolean);
    const prova = f.prova || enllacos.length
      ? el("p", { class: "prova" }, el("span", {}, f.prova ? `${T.prova} ${f.prova}` : T.prova),
          enllacos.map((u, i) => el("a", { href: u, target: "_blank", rel: "noopener noreferrer" }, T.obre(i, enllacos.length))))
      : null;
    let accions;
    if (pendent && url) {
      accions = el("div", { class: "yn" },
        el("button", { type: "button", class: "b1", on: { click: () => {
          // Primer s'obre GitHub (dins del clic, perquè el navegador ho permeti),
          // després es desa el «Sí». L'issue el desa la persona.
          window.open(url, "_blank", "noopener,noreferrer");
          respon(f, "si");
        } } }, T.si),
        el("button", { type: "button", class: "b2", on: { click: () => respon(f, "no_ara") } }, T.no));
    } else if (pendent) {
      accions = el("div", { class: "yn" },
        el("button", { type: "button", class: "b1", on: { click: async () => {
          try {
            await navigator.clipboard.writeText(f.accio ? f.accio.text : "");
            avis(T.copiat);
          } catch {}
          respon(f, "si");
        } } }, T.copia),
        el("button", { type: "button", class: "b2", on: { click: () => respon(f, "no_ara") } }, T.no));
    } else if (!url && f.resposta === "si" && !f.fet) {
      accions = el("button", { type: "button", class: "b2", on: { click: () => marcaFet(f) } }, T.fet);
    } else {
      const fet = f.fet || f.issue;
      accions = el("span", { class: "chip st" }, fet ? T.respostaFet : f.resposta === "si" ? T.respostaSi : T.respostaNo);
    }
    return el("article", { class: primera ? "fd hot" : "fd" },
      el("p", { class: "src" }, [f.repo, f.tipus, f.data && T.trobadaEl(curt(f.data))].filter(Boolean).join(" · ")),
      el("h2", {}, f.titol),
      f.assumpte ? el("p", { class: "assumpte" }, f.assumpte) : null,
      f.perque ? el("p", { class: "why" }, el("b", {}, T.perque), " ", f.perque) : null,
      prova,
      accions,
      pendent && vista.fitxes ? el("button", { type: "button", class: "enllac note", on: { click: () => respon(f, "soroll") } }, T.silenci) : null);
  }

  // ---- El que sap de cada projecte ----

  // fet és una frase amb la pàgina de GitHub que la prova.
  function fet(x) {
    const u = x.url && github(x.url);
    return el("li", {}, u ? el("a", { href: u, target: "_blank", rel: "noopener noreferrer" }, x.text) : x.text);
  }

  function fitxa(f, avui) {
    const u = github(f.url);
    const cap = el("div", { class: "fitxa-cap" },
      el("h3", {}, u ? el("a", { href: u, target: "_blank", rel: "noopener noreferrer" }, f.repo) : f.repo),
      f.data ? el("span", { class: "note" }, T.llegit(quan(f.data, avui))) : null);
    if (!f.data) return el("article", { class: "fitxa" }, cap, el("p", { class: "note" }, T.encaraNoLlegit));
    const ci = f.ci || [];
    const be = ci.filter((w) => !w.falla).map((w) => w.nom);
    const fets = [
      { text: T.commits(f.commits.n, f.commits.mes, f.ultim && quan(f.ultim, avui)), url: `${f.url}/commits` },
      ...ci.filter((w) => w.falla).map((w) => ({ text: T.ciFalla(w.nom, curt(w.des_de)), url: w.url })),
      be.length ? { text: T.ciBe(be), url: `${f.url}/actions` } : null,
      ci.length || f.incompleta ? null : { text: T.ciCap },
      f.issues === undefined ? null : { text: T.issues(f.issues), url: `${f.url}/issues` },
      { text: T.prs(f.pr.n, f.pr.mes), url: `${f.url}/pulls` },
    ].filter(Boolean);
    const prs = (f.pr_obertes || []).slice(0, 3);
    return el("article", { class: "fitxa" }, cap,
      f.incompleta ? el("p", { class: "note" }, T.incompleta) : null,
      f.canvis_des ? el("div", { class: "canvis" }, el("b", {}, T.desDe(curt(f.canvis_des))),
        (f.canvis || []).length ? el("ul", {}, f.canvis.map(fet)) : el("p", {}, T.capCanvi)) : null,
      el("ul", {}, fets.map(fet)),
      prs.length ? el("ul", { class: "prs" }, prs.map((p) => {
        const h = github(p.url);
        const nom = [el("b", {}, T.pr(p.numero)), " ", p.titol];
        return el("li", {}, h ? el("a", { href: h, target: "_blank", rel: "noopener noreferrer" }, nom) : nom,
          el("span", { class: "note" }, T.quieta(p.dies, p.esborrany)));
      }), f.pr.n > prs.length ? el("li", { class: "note" }, T.mesPrs(f.pr.n - prs.length)) : null) : null);
  }

  // coneix és la part d'Avui que hi és cada dia, hi hagi troballes o no.
  function coneix(v) {
    const fs = v.fitxes || [];
    if (!fs.some((f) => f.data)) return [];
    const vigila = fs.flatMap((f) => (f.vigila || []).map((x) => [f.repo, x]));
    return [
      ...(v.arreglades || []).map((x) => el("div", { class: "nil" }, el("span", { class: "chip tq" }, T.arreglat), el("p", {}, `${x.repo} · ${x.text}`))),
      el("h2", { class: "sub" }, T.projectesTtl),
      ...fs.map((f) => fitxa(f, v.data)),
      ...(vigila.length ? [el("h2", { class: "sub" }, T.pendentDe),
        el("ul", { class: "vigila" }, vigila.map(([repo, x]) => {
          const li = fet(x);
          li.prepend(el("span", { class: "note" }, repo));
          return li;
        }))] : []),
      v.estat === "pausa" ? null : el("div", { class: "despres" }, el("h2", { class: "sub" }, T.despresTtl), el("p", {}, fs.length === 1 ? T.despres1 : T.despresN)),
    ].filter(Boolean);
  }

  function fallida(x) {
    return el("div", { class: "warn", role: "status" },
      el("b", {}, T.fallida(x.repo || T.unaFont)),
      x.codi ? el("small", {}, T.codi(x.codi)) : null);
  }

  function pintaText(v) {
    $("avui-dt").textContent = capcalera(v);
    const cos = $("avui-cos");
    cos.replaceChildren();
    const ttl = $("avui-ttl");
    if (v.estat === "pausa") {
      ttl.textContent = "";
      ttl.hidden = true;
      cos.append(
        el("div", { class: "nil pausa" },
          el("span", { class: "chip st" }, T.enPausa),
          el("b", {}, T.pausa),
          v.pausa && v.pausa.des_de ? el("p", { class: "note" }, T.pausaDes(curt(v.pausa.des_de))) : null),
        botoRepresa());
      // Les troballes del dia, si n'hi ha, es continuen veient (BUILDER223).
      (v.troballes || []).forEach((f) => cos.append(troballa(f, false)));
      cos.append(...coneix(v));
      return;
    }
    ttl.hidden = false;
    const sap = coneix(v);
    (v.fallides || []).forEach((x) => cos.append(fallida(x)));
    if (v.estat === "troballes") {
      ttl.textContent = v.per_fer || !v.fitxes ? T.perFer(v.per_fer || 0) : T.resPerFer;
      (v.troballes || []).forEach((f, i) => cos.append(troballa(f, i === 0)));
    } else if (sap.length) {
      ttl.textContent = v.estat === "res" ? T.resPerFer : T.encaraNo(curt(v.ultima));
    } else if (v.estat === "res") {
      ttl.textContent = "";
      ttl.hidden = true;
      const l = v.llegit;
      cos.append(el("div", { class: "nil" },
        el("span", { class: "chip st" }, T.resNou),
        el("b", {}, T.res),
        l && v.mirats !== undefined ? el("p", { class: "note" }, T.mirat(v.mirats, l)) : null));
    } else {
      ttl.textContent = "";
      ttl.hidden = true;
      cos.append(el("div", { class: "nil" }, el("b", {}, T.senseCicle)));
    }
    cos.append(...sap);
  }

  // ---- Avui, dibuixat ----
  //
  // Un dibuix (organisme.js) i una pregunta. Tocar una empremta l'acosta i diu
  // què en sé. Si la vista no porta els trets o les lectures (a cegues, o un
  // motor d'abans), Avui es pinta en text, com sempre.

  const ample = window.matchMedia("(min-width:900px),(min-width:640px) and (max-height:500px)");
  let tocat = null; // repo que es mira de prop
  let noHiCap = false; // el dibuix no cap a la finestra, i es veuen les fitxes
  let dibuixat = ""; // el que hi ha dibuixat, per no refer-lo si no canvia

  // nomCurt treu el propietari, si cap altre projecte no es diu igual.
  const senseAmo = (repo) => repo.slice(repo.indexOf("/") + 1);
  const nomCurt = (repo) => {
    const igual = (x) => x.repo && x.repo !== repo && senseAmo(x.repo).toLowerCase() === senseAmo(repo).toLowerCase();
    return vista && [...(vista.fitxes || []), ...(vista.troballes || [])].some(igual) ? repo : senseAmo(repo);
  };
  const llegides = (v) => (v.fitxes || []).filter((f) => f.data);
  const pendents = (v) => (v.troballes || []).filter((f) => f.resposta === "pendent" && !f.fet && !f.issue);
  const dibuixable = (v) => Boolean(window.Organisme && Array.isArray(v.trets) && v.trets.length === 9 && llegides(v).length);
  const diesEntre = (a, b) => Math.round((Date.parse(b) - Date.parse(a)) / 86400000);
  // titolCurt treu del titular el que ja diu l'explicació de sota.
  const titolCurt = (t, v) => {
    const ahir = new Date(Date.parse(v.data) - 86400000).toISOString().slice(0, 10);
    return t.titol.replace(" a la branca principal", "").replace(`des del ${curt(ahir)}`, "des d’ahir");
  };

  const signe = (n, mes) => `${n}${mes ? "+" : ""}`;
  const delDia = (f, d) => (f.activitat || []).find((x) => x.data === d);

  // quePassa és la segona línia de l'etiqueta: el que cal saber d'un projecte.
  function quePassa(f, v) {
    const t = (v.troballes || []).filter((x) => x.repo === f.repo), p = pendents(v).some((x) => x.repo === f.repo);
    if ((v.fallides || []).some((x) => x.repo === f.repo)) return T.noLlegitAvui;
    if (p) return (f.ci || []).some((w) => w.falla) ? T.falla : T.perDecidir;
    if (t.some((x) => x.resposta === "si")) return T.hasDitSi;
    if (t.some((x) => x.resposta === "no_ara" || x.resposta === "soroll")) return T.hasDitNo;
    if ((f.ci || []).some((w) => w.falla)) return T.falla;
    if (f.data !== v.data) return T.llegitEl(quan(f.data, v.data));
    const a = delDia(f, v.data);
    return a && a.n ? T.canvisAvui(signe(a.n, !a.sencer)) : T.resAvui;
  }

  function dibuixa(v, q) {
    const fs = llegides(v).filter((f) => !tocat || f.repo === tocat);
    const lloc = $("org-lloc"), dalt = $(tocat ? "b-prop" : "avui-dt"), alt = lloc.style.minHeight, baixat = window.scrollY;
    // La mida és la que dona la pantalla, sense l'alçada afegida d'un altre cop.
    lloc.style.minHeight = "";
    const W = Math.round(lloc.clientWidth), H = Math.round(lloc.clientHeight);
    const alcada = (h) => {
      lloc.style.minHeight = h;
      if (h && window.scrollY !== baixat) window.scrollTo(0, baixat);
    };
    if (!W || !H) return alcada(alt);
    const llarg = W < 380 ? 15 : 20;
    const dades = {
      trets: v.trets,
      sola: Boolean(tocat),
      guia: q && !tocat ? fs.findIndex((f) => f.repo === q.repo) : -1,
      // El que hi ha a dalt i el dibuix no pot tocar: la frase, o el botó de tornar.
      frase: [dalt.offsetLeft + dalt.offsetWidth, dalt.offsetHeight, dalt.offsetTop - lloc.offsetTop],
      nom: [T.organisme, ...fs.map((f) => `${nomCurt(f.repo)}: ${quePassa(f, v)}`)].join(". "),
      projectes: fs.map((f) => ({
        nom: nomCurt(f.repo).length > llarg ? nomCurt(f.repo).slice(0, llarg - 1) + "…" : nomCurt(f.repo),
        que: quePassa(f, v),
        diu: `${nomCurt(f.repo)}: ${quePassa(f, v)}`,
        dies: (f.activitat || []).map((d) => ({ n: d.n, fa: Math.max(0, diesEntre(d.data, v.data)) })),
        fallida: (v.fallides || []).some((x) => x.repo === f.repo),
      })),
    };
    const clau = JSON.stringify([dades, W, H, ample.matches]);
    if (clau === dibuixat) return alcada(alt);
    // Un canvi de mida refà el dibuix sense tornar-lo a fer créixer.
    const mateix = dibuixat && JSON.stringify(JSON.parse(dibuixat)[0]) === JSON.stringify(dades);
    $("org").classList.toggle("rapid", Boolean(dibuixat));
    // Refer el dibuix treu les etiquetes i en posa de noves: el focus hi torna.
    const i = [...$("org").querySelectorAll(".empremta")].indexOf(document.activeElement);
    const focus = dibuixat && i >= 0 ? JSON.parse(dibuixat)[0].projectes[i].diu : "";
    dibuixat = clau;
    $("org").classList.toggle("quiet", Boolean(mateix) || v.estat === "pausa");
    // Si no hi cap, el dibuix creix cap avall. Al mòbil, mentre el titular de la
    // pregunta es vegi sense baixar.
    const topall = q && !tocat && !ample.matches ? Math.max(H, window.innerHeight - 160 - (lloc.getBoundingClientRect().top + window.scrollY)) : H + 720;
    let h = H;
    while (h <= topall && !window.Organisme.pinta($("org"), dades, W, h, ample.matches, (i) => acosta(fs[i].repo))) h += 40;
    if (h > topall) {
      // Una finestra on no hi cap res: les fitxes, sense un botó que no faria res.
      pintaFitxes(v);
      $("modes").hidden = noHiCap = true;
      return;
    }
    noHiCap = false;
    alcada(h > H ? `${h}px` : "");
    const j = dades.projectes.findIndex((x) => x.diu === focus);
    if (j >= 0) $("org").querySelectorAll(".empremta")[j].focus({ preventScroll: true });
    if (q && tocat === q.repo) $("org").querySelector(".empremta").classList.add("troballa");
  }

  // Cada projecte té adreça pròpia (#projecte-2): enrere, al telèfon o al
  // navegador, torna a Avui en comptes de sortir de l'app. Porta el número i no
  // el nom, perquè l'historial del navegador es queda quan se surt del compte.
  const adreca = (repo) => "#projecte-" + (vista.fitxes.findIndex((f) => f.repo === repo) + 1);
  const deLAdreca = () => {
    const m = /^#projecte-(\d+)$/.exec(location.hash), f = m && vista && (vista.fitxes || [])[m[1] - 1];
    return f && f.data ? f.repo : null;
  };
  function netejaAdreca() {
    try {
      if (location.hash) history.replaceState(null, "", location.pathname + location.search);
    } catch {}
  }

  function acosta(repo) {
    try {
      if (repo && location.hash !== adreca(repo)) history.pushState({ prop: true }, "", adreca(repo));
    } catch {}
    const d = tocat;
    tocat = repo;
    if (!vista || !dibuixable(vista)) return;
    pintaAvui(vista);
    window.scrollTo(0, 0);
    if ($("avui").classList.contains("graella")) {
      const b = [...$("avui").querySelectorAll("h2 button")].find((x) => x.textContent === nomCurt(d || ""));
      return (b || $("avui-ttl")).focus();
    }
    // En tornar, el focus torna a l'etiqueta d'on venia.
    const i = repo ? -1 : llegides(vista).findIndex((f) => f.repo === d);
    (i < 0 ? $("avui-ttl") : $("org").querySelectorAll(".empremta")[i] || $("avui-ttl")).focus({ preventScroll: true });
  }

  function torna() {
    if (history.state && history.state.prop) return history.back();
    netejaAdreca();
    acosta(null);
  }

  const mes = (ttl, ...kids) => el("details", { class: "mes" }, el("summary", {}, ttl), ...kids);
  const surtA = (u, frase) => el("a", { class: "surt-a", href: u, target: "_blank", rel: "noopener noreferrer" }, frase);

  const majus = (t) => t[0].toUpperCase() + t.slice(1);

  const nomDia = (d, v) => d.data === v.data ? "avui" : new Date(Date.parse(d.data)).toLocaleDateString("ca", { weekday: "long", timeZone: "UTC" });

  // files són les comprovacions, les PR i els issues d'un projecte, en línies.
  function files(f) {
    const fila = (a, b, fort) => el("div", { class: fort ? "linia fort" : "linia" }, el("span", {}, a), b instanceof Node ? b : el("span", {}, b));
    const ci = f.ci || [], be = ci.filter((w) => !w.falla).map((w) => w.nom);
    return el("div", {},
      ...ci.filter((w) => w.falla).map((w) => fila(`«${w.nom}» falla`, github(w.url) ? surtA(github(w.url), T.miraProva) : "", true)),
      be.length ? fila(be.length > 3 ? T.comprovacions(be.length) : new Intl.ListFormat("ca").format(be), be.length > 1 ? T.funcionen : T.funciona) : null,
      f.pr ? fila(f.pr.n === 1 && !f.pr.mes ? "PR oberta" : T.xPrs, signe(f.pr.n, f.pr.mes)) : null,
      f.issues === undefined ? null : fila(T.xIssues, f.issues));
  }

  function peuProjecte(f, v) {
    const act = f.activitat || [], ultim = act.map((d) => Boolean(d.n)).lastIndexOf(true);
    const sensellegir = (d) => !d.n && !d.sencer;
    const diu = (d) => d.data === v.data ? `${majus(T.nCanvis(d.n, !d.sencer))} avui.` : `${majus(nomDia(d, v))}, ${T.nCanvis(d.n, !d.sencer)}.`;
    const inici = ultim < 0 ? T.capSetmana : diu(act[ultim]) + (ultim < act.length - 1 && act.slice(ultim + 1).every((d) => d.sencer) ? ` ${T.desDeLlavors}` : "");
    const frase = el("p", { class: "frase", role: "status" }, inici);
    // Tocar un dia el marca al dibuix. Tornar-lo a tocar, ho ensenya tot.
    const dies = act.map((d, i) => el("button", {
      type: "button", disabled: sensellegir(d), "aria-pressed": String(i === ultim),
      "aria-label": sensellegir(d) ? `${majus(nomDia(d, v))}, no s’ha llegit sencer` : diu(d),
      on: { click: () => {
        const fa = String(Math.min(6, Math.max(0, diesEntre(d.data, v.data)))), treu = $("org").getAttribute("data-dia") === fa;
        if (treu) $("org").removeAttribute("data-dia");
        else $("org").setAttribute("data-dia", fa);
        frase.textContent = treu ? inici : diu(d);
        dies.forEach((b, j) => b.setAttribute("aria-pressed", String(treu ? j === ultim : j === i)));
      } },
    }, el("b", {}, sensellegir(d) ? "–" : signe(d.n, !d.sencer)), d.data === v.data ? "avui" : dia(d.data).slice(0, 2).toLowerCase()));
    return [
      el("div", {}, frase, ultim < 0 ? null : el("p", { class: "frase" }, T.unaLinia)),
      dies.length ? el("div", { class: "dies", role: "group", "aria-label": T.diesNom }, dies) : null,
      act.some(sensellegir) ? el("p", { class: "note" }, T.guio) : null,
      files(f),
      mes(T.totElQueSe, fitxa(f, v.data)),
    ];
  }

  // decideix són els dos botons d'una pregunta, i què passa si és que sí.
  function decideix(f) {
    const url = f.accio && f.accio.url ? github(f.accio.url) : null;
    const si = el("button", { type: "button", class: "b1", on: { click: async () => {
      // Primer s'obre GitHub (dins del clic, perquè el navegador ho permeti),
      // després es desa el «Sí». L'issue el desa la persona.
      if (url) window.open(url, "_blank", "noopener,noreferrer");
      else {
        try {
          await navigator.clipboard.writeText(f.accio ? f.accio.text : "");
          avis(T.copiat);
        } catch {}
      }
      respon(f, "si");
    } } }, url ? T.si : T.copia);
    return [
      el("div", { class: "yn" }, si, el("button", { type: "button", class: "b2", on: { click: () => respon(f, "no_ara") } }, T.no)),
      el("p", { class: "note" }, url ? T.ajudaSi : T.ajudaCopia),
    ];
  }

  function peuPregunta(f, v) {
    const proves = (f.enllacos || []).map(github).filter(Boolean);
    return [
      f.assumpte ? el("p", { class: "assumpte" }, f.assumpte) : null,
      el("div", { class: "on-prova" }, el("span", {}, T.aProjecte(nomCurt(f.repo)), f.data && f.data !== v.data ? el("span", { class: "note" }, `, ${T.trobadaEl(curt(f.data))}`) : null), proves[0] ? surtA(proves[0], T.miraProva) : null),
      ...decideix(f),
      mes(T.perqueCurt,
        f.perque ? el("p", {}, f.perque) : null,
        f.prova ? el("p", { class: "note" }, `${T.prova} ${f.prova}`) : null,
        proves.slice(1).map((u, i) => surtA(u, T.obre(i + 1, proves.length))),
        el("button", { type: "button", class: "enllac note", on: { click: () => respon(f, "soroll") } }, T.silenci)),
      altres(v),
    ];
  }

  // altres és el que no cal decidir avui: respostes, arreglades i el que vigila.
  function altres(v) {
    const p = pendents(v), fetes = (v.troballes || []).filter((f) => !p.includes(f));
    const vigila = llegides(v).flatMap((f) => (f.vigila || []).map((x) => ({ ...x, text: `${nomCurt(f.repo)} · ${x.text}` })));
    const kids = [
      ...(v.arreglades || []).map((x) => el("p", {}, el("b", {}, T.arreglat), ` ${nomCurt(x.repo)} · ${x.text}`)),
      ...fetes.map((f) => troballa(f, false)),
      vigila.length ? el("p", {}, el("b", {}, T.pendentDe)) : null,
      vigila.length ? el("ul", { class: "vigila" }, vigila.map(fet)) : null,
    ].filter(Boolean);
    return kids.length ? mes(T.mesDAvui, ...kids) : null;
  }

  // ---- Avui, en fitxes ----
  //
  // El mateix que el dibuix, un projecte per fitxa, per a qui vol llegir-ho o
  // endur-s'ho. L'app no desa res al dispositiu: el mode va a l'adreça (#fitxes).

  let mode = location.hash === "#fitxes";
  const enFitxes = () => mode && !tocat;

  function pintaModes(fitxes) {
    $("modes").hidden = $("avui").hidden || !vista || Boolean(tocat) || noHiCap || !dibuixable(vista);
    $("m-grafic").setAttribute("aria-pressed", String(!fitxes));
    $("m-fitxes").setAttribute("aria-pressed", String(fitxes));
  }

  function canviaMode(fitxes) {
    try {
      history.replaceState(null, "", fitxes ? "#fitxes" : location.pathname + location.search);
    } catch {}
    tocat = null;
    mode = fitxes;
    if (!vista) return;
    pintaAvui(vista);
    window.scrollTo(0, 0);
  }

  const canvisAvui = (f, v) => {
    const a = f.data === v.data && delDia(f, v.data);
    return !a || (!a.n && !a.sencer) ? null : a;
  };

  // xifres són sempre les mateixes tres. El que no se sap és «–», mai un zero.
  function tresXifres(f, v) {
    const a = canvisAvui(f, v), ci = f.ci || [], be = ci.filter((w) => !w.falla).length;
    const x = (n, t) => el("div", {}, el("b", {}, n), el("span", {}, t));
    return el("div", { class: "xifres" },
      x(a ? signe(a.n, !a.sencer) : "–", a && a.n === 1 && a.sencer ? "canvi avui" : "canvis avui"),
      x(f.pr ? signe(f.pr.n, f.pr.mes) : "–", f.pr && f.pr.n === 1 && !f.pr.mes ? "PR oberta" : "PR obertes"),
      x(ci.length ? [String(be), el("small", {}, ` de ${ci.length}`)] : "–", be === 1 ? "comprovació bé" : "comprovacions bé"));
  }

  // situacio és la classe (el color) i la frase d'un projecte sense pregunta.
  function situacio(f, v) {
    if (!f.data) return ["t-cega", T.encaraNoLlegit];
    if ((v.fallides || []).some((x) => x.repo === f.repo)) return ["t-cega", `${majus(T.noLlegitAvui)}. ${T.ultimaLectura(curt(f.data))}`];
    const ts = (v.troballes || []).filter((x) => x.repo === f.repo), falla = (f.ci || []).find((w) => w.falla), a = canvisAvui(f, v);
    const quiet = () => {
      const act = f.activitat || [], i = act.map((d) => Boolean(d.n)).lastIndexOf(true);
      if (i < 0 || !act.slice(i + 1).every((d) => d.sencer)) return act.length && act.every((d) => d.sencer) ? T.capSetmana : "";
      return T.senseCanvis(nomDia(act[i], v));
    };
    const frase = ts.some((x) => x.resposta === "si") ? majus(T.hasDitSi) : ts.some((x) => x.resposta === "no_ara" || x.resposta === "soroll") ? majus(T.hasDitNo)
      : falla ? `«${falla.nom}» falla` : f.data !== v.data ? T.llegit(quan(f.data, v.data)) : a && !a.n ? quiet() : "";
    return [a && a.n ? "t-viva" : "t-quieta", frase];
  }

  function targeta(repo, f, x, v, pas, primera) {
    const gran = ample.matches, [classe, frase] = x ? ["t-decidir", ""] : situacio(f, v), llegida = f && f.data;
    const lloc = classe === "t-decidir" ? (gran ? [118, 56] : [38, 76]) : classe === "t-viva" ? (gran ? [54, 24] : [28, 26]) : gran ? [54, 60] : [28, 34];
    const proves = x ? (x.enllacos || []).map(github).filter(Boolean) : [];
    return el("article", { class: `targeta ${classe}` },
      el("div", { class: "cap-t" },
        el("div", {},
          el("h2", {}, llegida ? el("button", { type: "button", on: { click: () => acosta(repo) } }, nomCurt(repo)) : nomCurt(repo)),
          frase ? el("p", {}, frase) : null),
        llegida && (!x || primera) ? window.Organisme.fitxa(v.trets, diesDe(f, v), pas, lloc, gran) : null),
      el("div", { class: "peu-t" },
        x ? el("div", {}, el("h3", {}, titolCurt(x, v)), x.assumpte ? el("p", { class: "assumpte" }, x.assumpte) : null, proves[0] ? surtA(proves[0], T.miraProva) : null) : null,
        llegida ? tresXifres(f, v) : null,
        x ? el("div", { class: "accio" }, ...decideix(x).reverse()) : null,
        x ? mes(T.perqueCurt,
          x.perque ? el("p", {}, x.perque) : null,
          x.prova ? el("p", { class: "note" }, `${T.prova} ${x.prova}`) : null,
          proves.slice(1).map((h, i) => surtA(h, T.obre(i + 1, proves.length))),
          el("button", { type: "button", class: "enllac note", on: { click: () => respon(x, "soroll") } }, T.silenci)) : null));
  }

  // paper és el que s'imprimeix: només línies i lletra, amb l'adreça escrita.
  function paper(v, repos, titol) {
    const total = Math.max(1, ...llegides(v).map((f) => (f.activitat || []).reduce((a, d) => a + d.n, 0)));
    return el("section", { class: "paper" },
      el("header", {}, el("div", {}, el("span", { class: "m" }, "9", el("i", {}, "x")), el("p", { class: "ttl" }, titol)),
        el("p", {}, T.organisme, el("br"), new Date(Date.parse(v.data)).toLocaleDateString("ca", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }))),
      ...repos.map((repo) => {
        const f = (v.fitxes || []).find((y) => y.repo === repo), ts = (v.troballes || []).filter((x) => x.repo === repo && !x.fet && !x.issue);
        const p = pendents(v).some((x) => x.repo === repo), frase = f ? situacio(f, v)[1] : "";
        return el("article", { class: p ? "per-decidir" : "" },
          f && f.data ? window.Organisme.paper(v.trets, diesDe(f, v), Math.min(2.4, 64 / total)) : el("span"),
          el("div", {},
            el("h2", {}, repo),
            frase && !p ? el("p", {}, frase) : null,
            ts.flatMap((x) => [el("p", {}, el("b", {}, x.titol)), ...(x.enllacos || []).map(github).filter(Boolean).map((u) => el("p", { class: "adreca" }, u))]),
            f && f.data ? tresXifres(f, v) : null,
            f && f.data ? el("div", { class: "set" }, (f.activitat || []).map((d) => el("div", {}, el("b", {}, !d.n && !d.sencer ? "–" : signe(d.n, !d.sencer)), `${dia(d.data).slice(0, 2).toLowerCase()} ${Number(d.data.slice(8))}`))) : null));
      }),
      el("footer", {}, T.peuPaper));
  }

  const diesDe = (f, v) => (f.activitat || []).map((d) => ({ n: d.n, fa: Math.max(0, diesEntre(d.data, v.data)) }));

  function pintaFitxes(v) {
    treuDibuix();
    const p = v.estat === "pausa" ? [] : pendents(v), ttl = $("avui-ttl"), pausa = v.estat === "pausa", gran = ample.matches;
    const fs = (v.fitxes || []).filter((f) => !p.some((x) => x.repo === f.repo))
      .sort((a, b) => ((canvisAvui(b, v) || {}).n || 0) - ((canvisAvui(a, v) || {}).n || 0));
    const total = Math.max(1, ...llegides(v).map((f) => (f.activitat || []).reduce((a, d) => a + d.n, 0)));
    // Mateixa escala a totes: més gran, més moviment.
    const pas = gran ? Math.min(4.2, 126 / total) : window.innerWidth < 380 ? Math.min(2.2, 66 / total) : Math.min(3.2, 96 / total);
    const n = (v.fitxes || []).length, situa = `${T.projectes(n)}, ${p.length ? T.nPerDecidir(p.length) : T.resPerDecidir}`;
    const titol = pausa ? (v.pausa && v.pausa.des_de ? T.pausaDesDe(curt(v.pausa.des_de)) : T.pausa) : situa;
    const main = $("avui"), repos = [...new Set([...p.map((x) => x.repo), ...fs.map((f) => f.repo)])];
    ttl.hidden = false;
    ttl.textContent = titol;
    ttl.classList.remove("llarg");
    $("avui-dt").textContent = "";
    main.classList.add("graella");
    main.classList.toggle("decidir", p.length > 0);
    main.classList.toggle("pausat", pausa);
    const baixa = (nom, diu, fes) => el("button", { type: "button", class: "b2", "aria-label": diu, on: { click: fes } }, el("span", { class: "avall", "aria-hidden": "true" }), nom);
    $("avui-cos").replaceChildren(
      el("div", { class: "eines" },
        baixa("PDF", T.pdf, () => window.print()),
        baixa("CSV", T.csv, () => desa({ nom: `9xadn-fitxes-${v.data}.csv`, dades: csv(v) }))),
      ...(pausa ? [botoRepresa()] : []),
      ...(v.fallides || []).filter((x) => !fs.some((f) => f.repo === x.repo)).map(fallida),
      el("div", { class: `targetes${p.length === 1 && fs.length > 1 ? " una" : ""}` },
        p.map((x, i) => targeta(x.repo, (v.fitxes || []).find((f) => f.repo === x.repo), x, v, pas, p.findIndex((y) => y.repo === x.repo) === i)),
        fs.map((f) => targeta(f.repo, f, null, v, pas))),
      ...[altres(v)].filter(Boolean),
      paper(v, repos, titol));
    diuPerduts();
  }

  // csv és una fila per projecte (columnes del lliurament 19, v0.3). Un text de
  // GitHub que comenci com una fórmula porta un apòstrof al davant: un full de
  // càlcul l'executaria. Els salts de línia i els tabuladors passen a espais.
  function csv(v) {
    const casa = (x) => {
      const t = String(x === undefined || x === null ? "" : x).replace(/[\u0000-\u001f\u007f\u2028\u2029]+/g, " ").trim();
      return `"${(/^["'\s]*[=+\-@＝＋－＠]/.test(t) ? "'" + t : t).replace(/"/g, '""')}"`;
    };
    const files = (v.fitxes || []).map((f) => {
      const ci = f.ci || [], ts = (v.troballes || []).filter((x) => x.repo === f.repo), a = f.data && canvisAvui(f, v);
      return [f.repo, f.data, f.data ? quePassa(f, v) : T.encaraNoLlegit, ts.map((x) => x.titol).join(" / "),
        ts.flatMap((x) => (x.enllacos || []).map(github).filter(Boolean)).join(" "),
        a && a.n, a && a.sencer ? "sí" : "no", ci.length ? ci.filter((w) => !w.falla).length : "", ci.length || "", f.pr && signe(f.pr.n, f.pr.mes), f.issues];
    });
    return "\ufeff" + [T.columnes, ...files].map((l) => l.map(casa).join(";")).join("\r\n") + "\r\n";
  }

  // El PDF porta la data al nom.
  window.addEventListener("beforeprint", () => {
    if (vista && $("avui").classList.contains("graella")) document.title = `9xADN fitxes ${vista.data}`;
  });
  window.addEventListener("afterprint", () => (document.title = "9xADN"));
  // Si no hi cabia i ara sí, torna el dibuix.
  window.addEventListener("resize", () => noHiCap && vista && pintaAvui(vista));
  ample.addEventListener("change", () => vista && !noHiCap && $("avui").classList.contains("graella") && pintaAvui(vista, true));

  function pintaDibuix(v) {
    const fs = llegides(v), ttl = $("avui-ttl"), dt = $("avui-dt"), p = pendents(v);
    const q = v.estat === "pausa" ? undefined : p[0], f = fs.find((x) => x.repo === tocat);
    const fallides = v.fallides || [];
    if (!f) tocat = null;
    let peu;
    ttl.hidden = false;
    dt.textContent = f ? "" : T.miro(fs.length, nomCurt(fs[0].repo));
    if (f) {
      ttl.textContent = nomCurt(f.repo);
      peu = peuProjecte(f, v);
    } else if (v.estat === "pausa") {
      ttl.textContent = v.pausa && v.pausa.des_de ? T.pausaDesDe(curt(v.pausa.des_de)) : T.pausa;
      peu = [botoRepresa(), altres(v)];
    } else if (q) {
      ttl.textContent = titolCurt(q, v);
      peu = [p.length > 1 ? el("p", { class: "note" }, T.primeraDe(p.length)) : null, ...peuPregunta(q, v), ...fallides.map(fallida)];
    } else if (fallides.length) {
      ttl.textContent = T.noLlegit(fallides[0].repo ? nomCurt(fallides[0].repo) : T.unaFont);
      peu = [el("p", {}, T.demaHoProvo), ...fallides.slice(1).map(fallida), altres(v)];
    } else {
      ttl.textContent = v.estat === "sense_cicle" ? T.encaraNo(curt(v.ultima)) : (v.troballes || []).some((x) => x.resposta !== "pendent") ? T.resMes : T.resDecidir;
      peu = [el("p", {}, fs.length === 1 ? T.despres1 : T.despresN), altres(v)];
    }
    ttl.classList.toggle("llarg", ttl.textContent.length > 30);
    const main = $("avui");
    main.classList.toggle("decidir", Boolean(q));
    main.classList.toggle("pausat", v.estat === "pausa");
    main.classList.toggle("prop", Boolean(f));
    $("org").removeAttribute("data-dia");
    $("b-prop").hidden = !f;
    $("avui-cos").replaceChildren(...peu.filter(Boolean));
    if (!f) diuPerduts();
    dibuixa(v, q);
  }

  // treuDibuix no deixa res de l'organisme a la pàgina, ni els noms.
  function treuDibuix() {
    tocat = null;
    dibuixat = "";
    $("org").replaceChildren();
    $("org").removeAttribute("aria-label");
    $("org-lloc").hidden = $("b-prop").hidden = true;
    $("avui").classList.remove("viu", "decidir", "pausat", "prop", "graella");
  }

  // El dibuix es fa a mida: si l'espai canvia (girar el mòbil), es torna a fer.
  new ResizeObserver(() => {
    if (vista && dibuixable(vista)) dibuixa(vista, vista.estat === "pausa" ? undefined : pendents(vista)[0]);
  }).observe($("org-lloc"));

  // Les etiquetes es mesuren amb la lletra de debò: quan arriba, es refan.
  document.fonts.ready.then(() => {
    if (!vista || !dibuixat || $("org-lloc").hidden) return;
    dibuixat = dibuixat.replace(/]$/, ",0]");
    dibuixa(vista, vista.estat === "pausa" ? undefined : pendents(vista)[0]);
  });

  function botoRepresa() {
    const b = el("button", { type: "button", class: "b1", on: { click: async () => {
      b.disabled = true;
      const r = await api("POST", "/api/xen/represa", {});
      if (r.status !== 200 && r.status !== 409) avis(r.status === 503 ? T.errOcupat : T.errXarxa);
      await carrega();
    } } }, T.represa);
    return b;
  }

  function pintaAvui(v, fitxes = enFitxes()) {
    const viu = dibuixable(v);
    noHiCap = false;
    pintaModes(fitxes);
    $("avui").classList.remove("graella");
    if (viu && fitxes) return pintaFitxes(v);
    $("org-lloc").hidden = !viu;
    $("avui").classList.toggle("viu", viu);
    if (viu) return pintaDibuix(v);
    treuDibuix();
    pintaText(v);
  }

  // ---- Agenda ----

  function pintaAgenda(v) {
    $("agenda-dt").textContent = `${dia(v.data)} · Agenda`;
    const cos = $("agenda-cos");
    cos.replaceChildren();
    if (!v.agenda) {
      // A cegues (CTO62 bis, BUILDER220): l'Agenda no es veu fins després del sorteig.
      const fins = v.amagada && v.amagada.fins ? T.amagada(curt(v.amagada.fins)) : T.senseAgenda;
      cos.append(el("div", { class: "nil" }, el("p", { class: "note" }, fins)));
      return;
    }
    const files = [];
    (v.agenda.mirat || []).forEach((e) => {
      files.push(el("div", { class: "row" },
        el("span", { class: "t" }, String(e.seq)),
        el("div", {}, el("b", {}, e.que), el("p", {}, e.perque)),
        el("span", { class: e.resultat === "troballa" ? "chip tq" : "chip st" }, e.resultat === "troballa" ? T.troballa : T.resA)));
    });
    (v.agenda.no_mirat || []).forEach((s) => {
      files.push(el("div", { class: "row" },
        el("span", { class: "t" }, "—"),
        el("div", {}, el("b", {}, s.repo), el("p", {}, `${T.noMirat} ${s.perque}`))));
    });
    if (!files.length) files.push(el("p", { class: "note" }, T.senseAgenda));
    cos.append(...files);
  }

  // ---- Baixar l'organisme (doc 31, P2; pantalles E1 a E3) ----
  //
  // El servidor dona els blocs tal com són al disc. Es xifren aquí, amb
  // ninex.mjs (el mateix codi dels vectors), i la frase no surt de la
  // pàgina: no va a cap petició, no es desa enlloc i s'esborra dels camps
  // tan bon punt s'ha fet servir. El fitxer xifrat es guarda en memòria
  // només fins que la persona diu «Ja el tinc», per poder tornar-lo a
  // baixar sense demanar-lo un altre cop.

  let fitxer = null; // {nom, dades}

  function esborraFrases() {
    $("frase").value = "";
    $("frase2").value = "";
  }

  function estatBaixa(error, estat) {
    $("baixa-error").textContent = error || "";
    $("baixa-error").hidden = !error;
    $("baixa-estat").textContent = estat || "";
    $("baixa-estat").hidden = !estat;
  }

  function desa(f) {
    const url = URL.createObjectURL(new Blob([f.dades], { type: "application/octet-stream" }));
    const a = el("a", { href: url, download: f.nom, hidden: true });
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 60000);
  }

  // blocs llegeix la resposta d'exporta: {"ok":true,"blocs":{nom: base64}}.
  function blocs(v) {
    if (!v || v.ok !== true || typeof v.blocs !== "object" || v.blocs === null) throw Error("resposta");
    const out = {};
    for (const [n, s] of Object.entries(v.blocs)) {
      if (typeof s !== "string") throw Error("resposta");
      out[n] = Uint8Array.from(atob(s), (c) => c.charCodeAt(0));
    }
    if (!out.trajectoria) throw Error("resposta");
    return out;
  }

  async function baixa(ev) {
    ev.preventDefault();
    const frase = $("frase").value;
    if ([...frase].length < 12) return estatBaixa(T.fraseCurta);
    if (frase !== $("frase2").value) return estatBaixa(T.frasesDiferents);
    const boto = $("b-baixa-fes");
    boto.disabled = true;
    estatBaixa("", T.preparant);
    let error = T.baixaFalla;
    try {
      // Sense reintents: cada petició compta contra les 6 de l'hora.
      const r = await fetch("/api/xen/exporta", { method: "GET", credentials: "same-origin", cache: "no-store", redirect: "error" });
      if (r.status === 401) {
        esborraFrases();
        estatBaixa();
        mostra("entrada");
        return;
      }
      if (r.status === 503) error = T.baixaOcupat;
      if (r.status === 429) error = T.baixaLimit(parseInt(r.headers.get("Retry-After") || "3600", 10) || 3600);
      if (r.status === 409) error = (await r.json()).error === "sorteig_actiu" ? T.baixaSorteig : T.baixaBuit;
      if (r.status !== 200) throw Error("estat");
      const b = blocs(await r.json());
      const { seal } = await import("./ninex.mjs");
      const dades = await seal(b, frase);
      fitxer = { nom: `9xadn-${new Date().toISOString().slice(0, 10)}.9x`, dades };
      esborraFrases();
      estatBaixa();
      desa(fitxer);
      $("baixat-nom").textContent = fitxer.nom;
      pestanya("baixat");
    } catch {
      estatBaixa(error);
    } finally {
      boto.disabled = false;
    }
  }

  function surtDeBaixa() {
    fitxer = null;
    esborraFrases();
    estatBaixa();
    $("baixat-nom").textContent = "";
  }

  // ---- Navegació ----

  const PANTALLES = ["avui", "agenda", "compte", "baixa", "baixat", "esborra", "esborra2", "d5", "d5-fet"];

  function pestanya(nom) {
    if (nom === "baixa") baixaVe = pendent ? "d5" : $("esborra").hidden ? "compte" : "esborra";
    // Amb un esborrat demanat no hi ha Avui, ni Agenda, ni Compte.
    $("pestanyes").hidden = $("b-compte").hidden = pendent;
    // La contrasenya no es queda al formulari.
    if (nom !== "esborra2") $("f-esborra").reset(), tipusEsborra(false), errorEsborra("");
    // Sortir de les pantalles de baixar oblida la frase i el fitxer.
    if (nom !== "baixa" && nom !== "baixat") surtDeBaixa();
    if (nom === "baixa") esborraFrases(), estatBaixa();
    for (const p of PANTALLES) $(p).hidden = p !== nom;
    for (const t of ["avui", "agenda"]) {
      if (t === nom) $("t-" + t).setAttribute("aria-current", "page");
      else $("t-" + t).removeAttribute("aria-current");
    }
    pintaModes($("avui").classList.contains("graella"));
    $(nom).focus({ preventScroll: true });
  }

  function mostra(pantalla) {
    $("entrada").hidden = pantalla !== "entrada";
    $("app").hidden = pantalla !== "app";
    $("enllac").hidden = pantalla !== "enllac";
    if (pantalla !== "entrada") oblidaSegon();
    else if (!segon) $("correu").focus();
  }

  // ---- Una plaça sense organisme (B4 del doc 33) ----

  let senseRepos = false;
  // esperant és cert des que es veu que els repositoris es comproven fins que
  // hi ha la primera lectura: mentrestant, Avui es torna a demanar cada 5 s,
  // també si una de les peticions falla.
  let esperant = false;
  const tornaHi = () => { carrega.t = setTimeout(() => $("app").hidden || carrega(), 5000); };
  const triaRepos = () => location.assign("beta?l=ca#repos");

  // pintaBuit ensenya Avui i Agenda quan encara no hi ha organisme: triar els
  // repositoris, o esperar que es comprovin els que ja s'han triat.
  async function pintaBuit() {
    const r = await api("GET", "/api/xen/naixement");
    if (r.status === 401) {
      mostra("entrada");
      return;
    }
    if (r.status !== 200) {
      if (esperant) tornaHi();
      else avis(r.status === 503 ? T.errOcupat : T.errXarxa);
      return;
    }
    const preparant = (r.body.estat === "preparant" || r.body.estat === "a_punt");
    senseRepos = !preparant;
    nomesCompte = senseRepos ? 1 : 0;
    pintaEsborra();
    esperant = preparant;
    vista = null;
    treuDibuix();
    $("avui-dt").textContent = "";
    $("avui-ttl").hidden = true;
    $("avui-cos").replaceChildren(...(preparant
      ? [el("div", { class: "nil", role: "status" }, el("b", {}, T.comprovant), el("p", { class: "note" }, T.potsTancar))]
      : [el("div", { class: "nil" }, el("b", {}, T.creat), el("p", { class: "note" }, T.quanTriis)),
        el("button", { type: "button", class: "b1", on: { click: triaRepos } }, T.triaUn)]));
    $("agenda-dt").textContent = "Agenda";
    $("agenda-cos").replaceChildren(el("div", { class: "nil" }, el("p", { class: "note" }, T.senseAgenda)));
    if (preparant) tornaHi();
  }

  let perduts = [];
  const diuPerduts = () => $("avui-cos").prepend(...perduts.map((x) =>
    el("div", { class: "warn", role: "status" }, el("b", {}, T.jaNo(x)), T.jaNoMes)));

  // jaNoHiSon avisa a dalt d'Avui dels repositoris que l'última lectura no ha
  // trobat. Si no es pot saber, no diu res.
  async function jaNoHiSon(v) {
    const r = await api("GET", "/api/xen/naixement");
    if (r.status !== 200 || vista !== v || !Array.isArray(r.body.no_disponibles)) return;
    perduts = r.body.no_disponibles;
    if (!tocat) diuPerduts();
  }

  async function carrega() {
    clearTimeout(carrega.t);
    senseRepos = false;
    const r = await api("GET", "/api/xen/avui");
    if (r.status === 401) {
      oblidaVista();
      mostra("entrada");
      return;
    }
    // S'ha demanat des d'un altre lloc mentre l'app era oberta.
    if (r.status === 409 && r.body.error === "esborrat") {
      const e = await api("GET", "/api/estat");
      if (e.status === 401) mostra("entrada");
      else if (e.status === 200 && e.body.Esborrat) await pintaD5(e.body.Esborrat);
      else avis(T.errXarxa);
      return;
    }
    if (r.status === 409 && r.body.error === "sense_organisme") {
      await pintaBuit();
      return;
    }
    if (r.status !== 200) {
      if (esperant) tornaHi();
      else avis(r.status === 503 ? T.errOcupat : T.errXarxa);
      return;
    }
    vista = r.body;
    perduts = [];
    nomesCompte = 0;
    pintaEsborra();
    esperant = esperant && vista.estat === "sense_cicle";
    if (esperant) tornaHi();
    tocat = deLAdreca() || tocat;
    pintaAvui(vista);
    pintaAgenda(vista);
    await jaNoHiSon(vista);
  }

  async function inici() {
    const r = await api("GET", "/api/estat");
    if (r.status !== 200) {
      mostra("entrada");
      if (r.status === 0) errorEntrada(T.errXarxa);
      return;
    }
    pintaR6(r.body.Recuperacio);
    quinSegon = r.body.Segon === "correu" ? "correu" : "totp";
    tipusEsborra(false);
    if (r.body.Esborrat) {
      await pintaD5(r.body.Esborrat);
      return;
    }
    if (pendent) {
      pendent = false;
      pestanya("avui");
    }
    mostra("app");
    await carrega();
  }

  // oblidaVista treu d'Avui i d'Agenda tot el que hi havia de l'organisme.
  function oblidaVista() {
    clearTimeout(carrega.t);
    esperant = senseRepos = false;
    vista = null;
    perduts = [];
    mode = false;
    netejaAdreca();
    pintaModes(false);
    treuDibuix();
    $("avui-dt").textContent = $("avui-ttl").textContent = "";
    $("avui-cos").replaceChildren();
    $("agenda-cos").replaceChildren();
  }

  async function surt() {
    await api("POST", "/api/sortida", {});
    oblidaVista();
    pendent = false;
    pestanya("avui");
    mostra("entrada");
  }

  document.addEventListener("DOMContentLoaded", () => {
    xifres($("e-codi"), () => $("f-segon").requestSubmit());
    xifres($("d2-codi"));
    xifres($("r2-codi"));
    pintaEsborra();
    $("f-entrada").addEventListener("submit", enviar(entra));
    $("f-segon").addEventListener("submit", enviar(entraSegon));
    $("b-altre").addEventListener("click", altreCodi);
    $("b-segon-torna").addEventListener("click", () => {
      oblidaSegon();
      mostra("entrada");
    });
    $("b-recupera").addEventListener("click", () => unCop($("b-recupera"), recuperaSegon));
    $("b-surt").addEventListener("click", surt);
    $("b-prop").addEventListener("click", torna);
    $("m-grafic").addEventListener("click", () => canviaMode(false));
    $("m-fitxes").addEventListener("click", () => canviaMode(true));
    document.addEventListener("keydown", (e) => e.key === "Escape" && tocat && !$("avui").hidden && torna());
    window.addEventListener("popstate", () => {
      const r = deLAdreca();
      mode = r ? mode : location.hash === "#fitxes";
      if (!$("avui").hidden && (r !== tocat || (mode && !r) !== $("avui").classList.contains("graella"))) acosta(r);
    });
    $("b-compte").addEventListener("click", () => pestanya("compte"));
    $("b-baixa").addEventListener("click", () => pestanya("baixa"));
    $("f-baixa").addEventListener("submit", baixa);
    $("b-baixat-fet").addEventListener("click", () => pestanya(baixaVe));
    $("b-esborra").addEventListener("click", () => pestanya("esborra"));
    $("b-esborra-baixa").addEventListener("click", () => pestanya("baixa"));
    $("b-esborra-segueix").addEventListener("click", () => pestanya("esborra2"));
    for (const id of ["b-esborra-no", "b-d2-no"]) $(id).addEventListener("click", () => pestanya("compte"));
    $("b-d2-canvia").addEventListener("click", () => tipusEsborra(!esborraRec));
    $("f-esborra").addEventListener("submit", enviar(esborra));
    $("b-d5-baixa").addEventListener("click", () => pestanya("baixa"));
    $("b-d5").addEventListener("click", () => unCop($("b-d5"), aturaEsborrat));
    $("b-d5-surt").addEventListener("click", surt);
    $("b-d6").addEventListener("click", () => unCop($("b-d6"), aturaEsborratEnllac));
    $("b-d6-fet").addEventListener("click", () => seccio("r1"));
    $("b-baixat-torna").addEventListener("click", () => fitxer && desa(fitxer));
    window.addEventListener("pagehide", surtDeBaixa);
    window.addEventListener("pagehide", () => ($("f-esborra").reset(), $("f-entrada").reset(), oblidaSegon()));
    $("t-avui").addEventListener("click", () => pestanya("avui"));
    $("t-agenda").addEventListener("click", () => pestanya("agenda"));
    $("b-e-canvia").addEventListener("click", () => pintaSegon(!entraRec));
    $("b-oblidada").addEventListener("click", () => {
      const correu = $("correu").value;
      oblida();
      $("r1-correu").value = correu;
      seccio("r1");
    });
    $("f-r1").addEventListener("submit", enviar(demanaEnllac));
    $("f-r2").addEventListener("submit", enviar(restableix));
    $("f-r4").addEventListener("submit", enviar(completa));
    $("b-r2-canvia").addEventListener("click", () => tipusCodi(!ambRecuperacio));
    $("b-r3").addEventListener("click", () => unCop($("b-r3"), aturaEnllac));
    $("b-r4").addEventListener("click", () => unCop($("b-r4"), confirma));
    $("b-r6").addEventListener("click", () => unCop($("b-r6"), aturaSessio));
    $("b-r4-copia").addEventListener("click", () => copia(net($("r4-clau").textContent)));
    $("b-p5-copia").addEventListener("click", () => copia(codisNous.join("\n")));
    $("b-p5-baixa").addEventListener("click", () => desa({ nom: "9xadn-codis.txt", dades: codisNous.join("\n") + "\n" }));
    $("p5-desats").addEventListener("change", (ev) => ($("b-p5").disabled = !ev.target.checked));
    $("b-p5").addEventListener("click", entraDes);
    $("b-r5").addEventListener("click", () => seccio("r1"));
    $("b-r1-recupera").addEventListener("click", () => recupera($("r1-correu")));
    document.querySelectorAll(".b-entra").forEach((b) => b.addEventListener("click", entraDes));
    document.addEventListener("visibilitychange", repassa);
    window.addEventListener("hashchange", agafaEnllac);
    if (!agafaEnllac()) inici();
  });
})();
