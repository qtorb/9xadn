// Alta de la beta (B3 i B4 del doc 33, amb l'alta curta del doc 53). Són tres
// passos: el compte, el codi del correu i els repositoris. Les crides
// de l'alta són tres, totes POST al mateix origen: /api/alta/estat, /api/alta i /api/alta/codi.
// Triar els repositoris (#repos), amb la sessió oberta, en són tres de
// xen-api: /api/xen/naixement, /api/xen/neix i /api/xen/avui.
//
// Res no es desa al navegador, tampoc la contrasenya: viu en una variable
// d'aquesta pàgina i se'n va en tancar-la. Viatja una sola vegada, amb el codi
// del correu. Si el mòbil torna a carregar la pàgina mentre la persona mira el
// correu, l'adreça diu #codi i la contrasenya es torna a demanar.

// La versió de la política de privacitat vigent, que el servidor anota amb el
// compte. A l'alta no hi ha cap avís (Albert, 23/12): només l'enllaç.
const POLITICA_VERSIO = 'politica-0.5';

// Adreces de fora de l'app. Una adreça buida amaga el seu enllaç o botó.
// Sense la de la política no es pot obrir l'alta: ho mira TestBetaPolitica.
const FORA = {
  llista: { ca: 'https://9xadn.com/ca/estat/#llista', es: 'https://9xadn.com/es/estado/#llista', en: 'https://9xadn.com/en/status/#llista' },
  politica: { ca: 'https://9xadn.com/ca/privacitat/beta/', es: 'https://9xadn.com/es/privacidad/beta/', en: 'https://9xadn.com/en/privacy/beta/' },
  navegador: { ca: 'https://9xadn.com/beta', es: 'https://9xadn.com/beta', en: 'https://9xadn.com/beta' },
};

// temps diu una espera en minuts, i des de 60, en hores.
const temps = (n, m1, m, h1, h) => (n < 60 ? `${n} ${n === 1 ? m1 : m}` : `${Math.ceil(n / 60)} ${n <= 60 ? h1 : h}`);

const T = {
  ca: {
    legal: ['Albert Garcia Pujadas tracta les teves dades per fer funcionar el teu organisme i protegir el compte.', 'Privacitat i drets', 'En continuar, declares que tens 18 anys o més.'],
    finsA3: 'Fins a 3 projectes públics de GitHub.', forma: 'propietari/nom o enllaç', cadaDia: 'Torna demà: fa una lectura cada dia.',
    aturades: "Ara mateix no s'hi pot apuntar ningú", aviat: "Obrirem l'alta aviat.", prova: 'Prova la beta sense compte',
    crea: 'Crea el teu compte', que: "9xADN mira cada dia els projectes de GitHub que triïs i et diu què val la pena fer-hi.",
    mostra: 'Mostra', amaga: 'Amaga',
    enviatSense: 'Hem enviat un codi de 6 xifres al teu correu.', brossa: 'No arriba? Mira el correu brossa.',
    enviatAltre: "N'hem enviat un altre. Només val l'últim. En podem enviar 3 al dia.", tornaPw: 'Torna a escriure la contrasenya',
    eCodiVell: "Aquest codi ja no val. Toca «Envia'n un altre».", eCodiVellSense: 'Aquest codi ja no val. Torna a començar.', comenca2: 'Torna a començar',
    eNoSe: "S'ha tallat la connexió i no sabem si el compte s'ha creat. Prova d'entrar. Si no pots, torna a començar.",
    p1: 'Pas 1 de 3', correu: 'Correu', contrasenya: 'Contrasenya',
    dotze: '12 caràcters o més.',
    continua: 'Continua', jaTens: 'Ja tens compte? Entra',
    p2: 'Pas 2 de 3', mira: 'Mira el correu',
    enviat: (a) => `Hem enviat un codi de 6 xifres a ${a}.`,
    codiCorreu: 'Codi del correu',
    unAltre: "Envia'n un altre", canvia: "Canvia l'adreça",
    ple: 'Les 50 places són ocupades',
    llista: "Deixa el correu a la llista d'espera i t'escriurem si n'obrim més.", vesLlista: "Ves a la llista d'espera",
    acabades: "S'han acabat mentre t'apuntaves. No hem creat cap compte i hem esborrat el teu correu.",
    eCorreu: 'Aquest correu no sembla complet.', eCurta: 'En calen 12 caràcters o més.', eMenor: "La beta és només per a majors d'edat.",
    eCodi: "El codi no coincideix. Revisa'l o demana'n un altre.",
    eXarxa: 'No hi ha connexió. Torna-ho a provar quan en tinguis.',
    p4: 'Pas 3 de 3', tria: 'Tria què mirarà',
    repositori: 'Repositori',
    afegeixlo: 'Afegeix-lo', treu: 'Treu', comenca: 'Comença', despres: 'Ho faré després',
    comprovant: 'Comprovant els repositoris…', llegint: 'Fent la primera lectura…', potsTancar: 'Pots tancar. Continuarà sol.',
    feta: 'Primera lectura feta', vesAvui: 'Ves a Avui',
    eForma: "Escriu-lo com propietari/nom. O enganxa l'enllaç de GitHub.", eRepetit: 'Aquest ja el tens.', eTres: 'Ja en tens 3, que és el màxim.',
    eCap: 'Afegeix un repositori per començar.', eNoTrobat: (r) => `No trobem ${r}. Revisa el nom. Si és privat, no el podem llegir.`,
    eGitHub: 'GitHub no respon. El teu compte ja està creat. Torna-ho a provar més tard.',
    eNoComenca: 'La primera lectura no ha començat. El que has escrit continua aquí. Torna-ho a provar.',
    eEspera: (n) => `Massa intents. Torna-ho a provar d'aquí a ${temps(n, 'minut', 'minuts', 'hora', 'hores')}.`,
    eOcupat: "Ara mateix hi ha molta gent. Torna-ho a provar d'aquí a un minut.",
    eComuna: "Aquesta contrasenya és massa coneguda. Tria'n una altra. El codi encara val.",
    eLlarga: 'Fes-la de 128 caràcters o menys.', eIntern: 'Alguna cosa ha fallat al servidor. Torna-ho a provar.',
  },
  es: {
    legal: ['Albert Garcia Pujadas trata tus datos para hacer funcionar tu organismo y proteger la cuenta.', 'Privacidad y derechos', 'Al continuar, declaras que tienes 18 años o más.'],
    finsA3: 'Hasta 3 proyectos públicos de GitHub.', forma: 'propietario/nombre o enlace', cadaDia: 'Vuelve mañana: hace una lectura cada día.',
    aturades: 'Ahora mismo no se puede apuntar nadie', aviat: 'Abriremos las altas pronto.', prova: 'Prueba la beta sin cuenta',
    crea: 'Crea tu cuenta', que: '9xADN mira cada día los proyectos de GitHub que elijas y te dice qué vale la pena hacer en ellos.',
    mostra: 'Mostrar', amaga: 'Ocultar',
    enviatSense: 'Hemos enviado un código de 6 cifras a tu correo.', brossa: '¿No llega? Mira el correo no deseado.',
    enviatAltre: 'Hemos enviado otro. Solo vale el último. Podemos enviar 3 al día.', tornaPw: 'Vuelve a escribir la contraseña',
    eCodiVell: 'Este código ya no vale. Toca «Enviar otro».', eCodiVellSense: 'Este código ya no vale. Vuelve a empezar.', comenca2: 'Volver a empezar',
    eNoSe: 'Se ha cortado la conexión y no sabemos si la cuenta se ha creado. Prueba a entrar. Si no puedes, vuelve a empezar.',
    p1: 'Paso 1 de 3', correu: 'Correo', contrasenya: 'Contraseña',
    dotze: '12 caracteres o más.',
    continua: 'Continuar', jaTens: '¿Ya tienes cuenta? Entra',
    p2: 'Paso 2 de 3', mira: 'Mira el correo',
    enviat: (a) => `Hemos enviado un código de 6 cifras a ${a}.`,
    codiCorreu: 'Código del correo',
    unAltre: 'Enviar otro', canvia: 'Cambiar la dirección',
    ple: 'Las 50 plazas están ocupadas',
    llista: 'Deja el correo en la lista de espera y te escribiremos si abrimos más.', vesLlista: 'Ir a la lista de espera',
    acabades: 'Se han acabado mientras te apuntabas. No hemos creado ninguna cuenta y hemos borrado tu correo.',
    eCorreu: 'Este correo no parece completo.', eCurta: 'Tiene que tener 12 caracteres o más.', eMenor: 'La beta es solo para mayores de edad.',
    eCodi: 'El código no coincide. Revísalo o pide otro.',
    eXarxa: 'No hay conexión. Vuelve a probar cuando la tengas.',
    p4: 'Paso 3 de 3', tria: 'Elige qué mirará',
    repositori: 'Repositorio',
    afegeixlo: 'Añadirlo', treu: 'Quitar', comenca: 'Empezar', despres: 'Lo haré después',
    comprovant: 'Comprobando los repositorios…', llegint: 'Haciendo la primera lectura…', potsTancar: 'Puedes cerrar. Seguirá solo.',
    feta: 'Primera lectura hecha', vesAvui: 'Ir a Hoy',
    eForma: 'Escríbelo como propietario/nombre. O pega el enlace de GitHub.', eRepetit: 'Este ya lo tienes.', eTres: 'Ya tienes 3, que es el máximo.',
    eCap: 'Añade un repositorio para empezar.', eNoTrobat: (r) => `No encontramos ${r}. Revisa el nombre. Si es privado, no podemos leerlo.`,
    eGitHub: 'GitHub no responde. Tu cuenta ya está creada. Vuelve a probar más tarde.',
    eNoComenca: 'La primera lectura no ha empezado. Lo que has escrito sigue aquí. Vuelve a probar.',
    eEspera: (n) => `Demasiados intentos. Vuelve a probar dentro de ${temps(n, 'minuto', 'minutos', 'hora', 'horas')}.`,
    eOcupat: 'Ahora mismo hay mucha gente. Vuelve a probar dentro de un minuto.',
    eComuna: 'Esta contraseña es demasiado conocida. Elige otra. El código todavía vale.',
    eLlarga: 'Que tenga 128 caracteres o menos.', eIntern: 'Algo ha fallado en el servidor. Vuelve a probar.',
  },
  en: {
    legal: ['Albert Garcia Pujadas processes your data to run your organism and protect your account.', 'Privacy and your rights', "By continuing, you declare that you're 18 or older."],
    finsA3: 'Up to 3 public GitHub projects.', forma: 'owner/name or link', cadaDia: 'Come back tomorrow: it reads once a day.',
    aturades: 'Nobody can sign up right now', aviat: "We'll open sign-ups soon.", prova: 'Try the beta without an account',
    crea: 'Create your account', que: "Every day, 9xADN looks at the GitHub projects you choose and tells you what's worth doing in them.",
    mostra: 'Show', amaga: 'Hide',
    enviatSense: "We've sent a 6-digit code to your email.", brossa: 'Nothing there? Check your spam folder.',
    enviatAltre: "We've sent another one. Only the latest works. We can send 3 a day.", tornaPw: 'Type your password again',
    eCodiVell: 'That code no longer works. Tap “Send another”.', eCodiVellSense: 'That code no longer works. Start again.', comenca2: 'Start again',
    eNoSe: "The connection dropped and we don't know if your account was created. Try signing in. If you can't, start again.",
    p1: 'Step 1 of 3', correu: 'Email', contrasenya: 'Password',
    dotze: '12 characters or more.',
    continua: 'Continue', jaTens: 'Already have an account? Sign in',
    p2: 'Step 2 of 3', mira: 'Check your email',
    enviat: (a) => `We've sent a 6-digit code to ${a}.`,
    codiCorreu: 'Code from the email',
    unAltre: 'Send another', canvia: 'Change the address',
    ple: 'All 50 places are taken',
    llista: "Leave your email on the waiting list and we'll write if we open more.", vesLlista: 'Go to the waiting list',
    acabades: "They ran out while you were signing up. We haven't created an account, and we've deleted your email address.",
    eCorreu: "This email address doesn't look complete.", eCurta: 'It needs 12 characters or more.', eMenor: 'The beta is for adults only.',
    eCodi: "That code doesn't match. Check it or ask for another.",
    eXarxa: "You're offline. Try again when you're connected.",
    p4: 'Step 3 of 3', tria: 'Choose what it looks at',
    repositori: 'Repository',
    afegeixlo: 'Add it', treu: 'Remove', comenca: 'Start', despres: "I'll do it later",
    comprovant: 'Checking the repositories…', llegint: 'Doing its first reading…', potsTancar: 'You can close this. It will carry on by itself.',
    feta: 'First reading done', vesAvui: 'Go to Today',
    eForma: 'Write it as owner/name. Or paste the GitHub link.', eRepetit: 'You already have this one.', eTres: 'You have 3, which is the limit.',
    eCap: 'Add a repository to start.', eNoTrobat: (r) => `We can't find ${r}. Check the name. If it's private, we can't read it.`,
    eGitHub: "GitHub isn't responding. Your account is ready. Try again later.",
    eNoComenca: "The first reading hasn't started. What you typed is still here. Try again.",
    eEspera: (n) => `Too many attempts. Try again in ${temps(n, 'minute', 'minutes', 'hour', 'hours')}.`,
    eOcupat: "It's busy right now. Try again in a minute.",
    eComuna: 'This password is too common. Choose another one. Your code still works.',
    eLlarga: 'Make it 128 characters or fewer.', eIntern: 'Something went wrong on our server. Try again.',
  },
};
// L'avís de B1: lliurament 14, versió 0.3 (PR 216).

const l = ['ca', 'es', 'en'].includes(new URLSearchParams(location.search).get('l')) ? new URLSearchParams(location.search).get('l') : 'ca';
const t = T[l];
document.documentElement.lang = l;
const arrel = document.getElementById('alta');

// L'estat de l'alta, només en memòria.
const alta = { correu: '', contrasenya: '', repos: [] };

function el(tag, attrs, ...fills) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (k === 'class') e.className = v; else if (k === 'text') e.textContent = v; else e.setAttribute(k, v);
  }
  for (const f of fills) if (f) e.append(f);
  return e;
}
const boto = (text, cls, fn) => { const b = el('button', { type: 'button', class: cls, text }); b.addEventListener('click', fn); return b; };
const enllac = (text, href, cls) => (href ? el('a', { href, class: cls || 'enllac', text }) : null);
const marca = () => { const s = el('span', { class: 'm m-gran', 'aria-hidden': 'true' }); s.append('9', el('i', { text: 'x' })); return s; };

function pantalla(nom, titol, pas, ...fills) {
  const cos = el('div', { class: 'cos ' + nom, 'data-pantalla': nom }, marca(), pas ? el('p', { class: 'pasn', text: pas }) : null);
  const h = el('h1', { class: 'ttl', tabindex: '-1', text: titol });
  const err = el('p', { class: 'err', role: 'alert', hidden: '' });
  cos.append(h, err);
  for (const f of fills) if (f) cos.append(f);
  arrel.replaceChildren(cos);
  h.focus();
  window.scrollTo(0, 0);
  return { cos, error: (text) => { err.textContent = text || ''; err.hidden = !text; if (text) err.scrollIntoView({ block: 'nearest' }); } };
}

function camp(etiqueta, attrs) {
  const i = el('input', { class: 'inp', ...attrs });
  return { caixa: el('label', { class: 'fld', text: etiqueta }, i), i };
}

// campPw és un camp de contrasenya amb el botó que l'ensenya.
function campPw(etiqueta, attrs) {
  const c = camp(etiqueta, { type: 'password', autocomplete: 'new-password', required: '', maxlength: '200', ...attrs });
  const b = boto(t.mostra, 'enllac veu', () => {
    const veu = c.i.type === 'password';
    c.i.type = veu ? 'text' : 'password';
    b.textContent = veu ? t.amaga : t.mostra;
  });
  return { caixa: el('div', { class: 'ambveu' }, c.caixa, b), i: c.i };
}

// campCodi accepta el codi escrit, enganxat amb espais o text, o posat pel
// mòbil. Amb les 6 xifres crida ple: no cal tocar cap botó.
function campCodi(etiqueta, ple) {
  const c = camp(etiqueta, { type: 'text', inputmode: 'numeric', autocomplete: 'one-time-code', required: '' });
  c.i.classList.add('codi6');
  let ultim = '';
  c.i.addEventListener('input', () => {
    const v = c.i.value.replace(/\D/g, '').slice(0, 6);
    if (v !== c.i.value) c.i.value = v;
    if (v.length === 6 && v !== ultim) ple();
    ultim = v;
  });
  return c;
}

// crida fa un POST, o un GET si no hi ha cos, i torna {status, j}. status 0:
// no hi ha hagut resposta.
async function crida(cami, cos) {
  const com = cos === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(cos) };
  try {
    const r = await fetch(cami, { ...com, credentials: 'same-origin', cache: 'no-store' });
    let j = {};
    try { j = await r.json(); } catch (e) { /* una resposta sense cos */ }
    return { status: r.status, j, espera: Number(r.headers.get('Retry-After')) || 0 };
  } catch (e) {
    return { status: 0, j: {}, espera: 0 };
  }
}

// comu diu el text d'una resposta que no és de cap pas en concret, o
// canvia de pantalla si cal. Torna '' quan ja ha canviat de pantalla.
function comu(r, aMig) {
  if (r.status === 0) return t.eXarxa;
  switch (r.j.error) {
    case 'altes_tancades': aturades(); return '';
    case 'ple': ple(aMig); return '';
    case 'espera': return t.eEspera(Math.max(1, Math.ceil((Number(r.j.segons) || r.espera || 60) / 60)));
    case 'ocupat': return t.eOcupat;
    default: return t.eIntern;
  }
}

function ocupa(botons, fn) {
  return async () => {
    for (const b of botons) b.disabled = true;
    try { await fn(); } finally { for (const b of botons) b.disabled = false; }
  };
}

// fragment canvia el que diu l'adreça, sense tornar a carregar res.
const fragment = (h) => history.replaceState(null, '', location.pathname + location.search + h);

// legal és el mínim de privacitat del pas 1 (text del revisor, doc 53), en
// lletra petita i abans del botó: s'ha de poder llegir abans de tocar-lo. Per treure'l, n'hi ha prou amb no cridar-la.
const legal = () => el('p', { class: 'legal' }, `${t.legal[0]} `, el('a', { href: FORA.politica[l], text: t.legal[1] }), `. ${t.legal[2]}`);

// Pas 1: correu i contrasenya.
function compte(missatge) {
  fragment('');
  const c = camp(t.correu, { type: 'email', autocomplete: 'username', inputmode: 'email', autocapitalize: 'none', required: '', value: alta.correu });
  const pw = campPw(t.contrasenya, { minlength: '12' });
  pw.i.value = alta.contrasenya;
  const envia = el('button', { type: 'submit', class: 'b1', text: t.continua });
  const f = el('form', { class: 'pas', novalidate: '' }, c.caixa, pw.caixa, el('p', { class: 'note', text: t.dotze }),
    legal(), envia);
  const p = pantalla('compte-b', t.crea, t.p1, el('p', { text: t.que }), f, enllac(t.jaTens, './', 'enllac mig'));
  if (typeof missatge === 'string') p.error(missatge);
  f.addEventListener('submit', (e) => {
    e.preventDefault();
    const correu = c.i.value.trim();
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(correu)) { p.error(t.eCorreu); c.i.focus(); return; }
    if ([...pw.i.value].length < 12) { p.error(t.eCurta); pw.i.focus(); return; }
    if ([...pw.i.value].length > 128) { p.error(t.eLlarga); pw.i.focus(); return; }
    ocupa([envia], async () => {
      alta.correu = correu; alta.contrasenya = pw.i.value;
      const text = await demana();
      if (text === null) codi(); else if (text) p.error(text);
    })();
  });
}

// demana comença l'alta o demana un altre codi. null: el correu ha sortit
// (o això diu el servidor, que respon igual hi hagi compte o no).
async function demana() {
  const r = await crida('/api/alta', { correu: alta.correu, avis: POLITICA_VERSIO, l, major: true });
  if (r.status === 200) return null;
  if (r.j.error === 'correu') return t.eCorreu;
  if (r.j.error === 'menor') return t.eMenor;
  return comu(r, true);
}

// espera deixa el botó apagat uns segons, i ho diu: qui toca de seguida
// gastaria els pocs correus que es poden enviar.
function espera(b, text) {
  let n = 20;
  const pinta = () => {
    b.disabled = n > 0;
    b.textContent = n > 0 ? `${text} (${n})` : text;
    if (n-- > 0) setTimeout(() => b.isConnected && pinta(), 1000);
  };
  pinta();
}

// Pas 2: el codi del correu. La contrasenya hi viatja, i si és massa coneguda
// es canvia aquí mateix, sense gastar el codi. Sense contrasenya, la pàgina
// s'ha tornat a carregar: es demana un altre cop.
function codi() {
  fragment('#codi');
  const represa = !alta.contrasenya;
  const c = campCodi(t.codiCorreu, () => { if (pw.caixa.hidden) f.requestSubmit(); });
  const pw = campPw(represa ? t.tornaPw : t.contrasenya, { minlength: '12' });
  pw.caixa.hidden = !represa;
  const envia = el('button', { type: 'submit', class: 'b1', text: t.continua });
  const altre = represa ? null : boto(t.unAltre, 'b2', null);
  const f = el('form', { class: 'pas', novalidate: '' }, c.caixa, pw.caixa, envia);
  const dit = el('p', { role: 'status', text: represa ? t.enviatSense : t.enviat(alta.correu) });
  const p = pantalla('codi-b', t.mira, t.p2, dit, f, el('p', { class: 'note', text: t.brossa }), altre,
    boto(represa ? t.comenca2 : t.canvia, 'enllac mig', () => compte()));
  c.i.focus();
  if (altre) {
    espera(altre, t.unAltre);
    altre.addEventListener('click', async () => {
      altre.disabled = envia.disabled = true;
      const text = await demana();
      envia.disabled = false;
      if (text === null) { p.error(''); dit.textContent = t.enviatAltre; c.i.value = ''; c.i.focus(); espera(altre, t.unAltre); return; }
      altre.disabled = false;
      if (text) p.error(text);
    });
  }
  let enviant = false;
  f.addEventListener('submit', async (e) => {
    e.preventDefault();
    if (enviant) return;
    if (!/^[0-9]{6}$/.test(c.i.value)) { p.error(t.eCodi); c.i.focus(); return; }
    if (!pw.caixa.hidden) {
      if ([...pw.i.value].length < 12) { p.error(t.eCurta); pw.i.focus(); return; }
      alta.contrasenya = pw.i.value;
    }
    enviant = envia.disabled = true;
    const r = await crida('/api/alta/codi', { codi: c.i.value, contrasenya: alta.contrasenya });
    enviant = envia.disabled = false;
    // El compte ja hi és, amb la sessió oberta.
    if (r.status === 200) { alta.contrasenya = ''; fragment('#repos'); repos(); return; }
    if (r.status === 0) {
      p.error(navigator.onLine === false ? t.eXarxa : t.eNoSe);
      if (navigator.onLine !== false && !p.cos.querySelector('a')) p.cos.append(enllac(t.jaTens, './', 'enllac mig'));
      return;
    }
    switch (r.j.error) {
      case 'codi': p.error(t.eCodi); c.i.select(); return;
      case 'alta_caducada': p.error(represa ? t.eCodiVellSense : t.eCodiVell); return;
      case 'contrasenya':
        pw.caixa.hidden = false; pw.i.value = '';
        p.error(r.j.tipus === 'llarga' ? t.eLlarga : r.j.tipus === 'curta' ? t.eCurta : t.eComuna);
        pw.i.focus();
        return;
    }
    const text = comu(r, true);
    if (text) p.error(text);
  });
}

// repoDe torna propietari/nom del que la persona ha escrit o enganxat: el
// nom, o l'adreça del repositori a GitHub, amb www o sense, i amb el que hi
// hagi al darrere (/tree/main, ?tab=…, #readme). '' si no és cap de les dues
// coses. xen-api i el motor ho tornen a mirar.
function repoDe(s) {
  s = s.trim().toLowerCase();
  const m = /^(?:https?:\/\/)?(?:www\.)?github\.com\/(.*)$/.exec(s);
  if (m) s = m[1].split(/[?#]/)[0].split('/').slice(0, 2).join('/').replace(/\.git$/, '');
  if (!/^[a-z0-9](?:[a-z0-9]|-[a-z0-9]){0,38}\/[a-z0-9._-]{1,100}$/.test(s)) return '';
  return /\/\.\.?$/.test(s) ? '' : s;
}

// alApp porta a l'app: la sessió ja és oberta, i si no, hi ha l'entrada.
const alApp = () => location.assign('./');

// B7 i B8: d'1 a 3 repositoris públics. El que s'ha escrit no es perd si
// alguna cosa falla.
function repos(missatge) {
  const c = camp(t.repositori, { type: 'text', placeholder: t.forma, inputmode: 'url', autocomplete: 'off', autocapitalize: 'none', autocorrect: 'off', spellcheck: 'false', maxlength: '300' });
  const llista = el('div', { class: 'triats' });
  const afegir = el('button', { type: 'submit', class: 'b2', text: t.afegeixlo });
  const f = el('form', { class: 'pas', novalidate: '' }, c.caixa, afegir);
  const pinta = () => {
    llista.replaceChildren(...alta.repos.map((r) => {
      const treu = boto(t.treu, 'enllac', () => { alta.repos = alta.repos.filter((x) => x !== r); pinta(); p.error(''); c.i.focus(); });
      treu.setAttribute('aria-label', `${t.treu} ${r}`);
      return el('div', { class: 'triat' }, el('b', { text: r }), treu);
    }));
  };
  // afegeix posa a la llista el que hi ha escrit. Torna si es pot continuar.
  const afegeix = () => {
    const r = repoDe(c.i.value);
    const e = !r ? t.eForma : alta.repos.includes(r) ? t.eRepetit : alta.repos.length >= 3 ? t.eTres : '';
    p.error(e);
    if (!e) { alta.repos.push(r); c.i.value = ''; pinta(); }
    c.i.focus();
    return !e;
  };
  const comenca = boto(t.comenca, 'b1', null);
  const p = pantalla('repos-b', t.tria, t.p4, el('p', { text: t.finsA3 }), f, llista, comenca, boto(t.despres, 'enllac', alApp));
  pinta();
  if (typeof missatge === 'string') p.error(missatge);
  f.addEventListener('submit', (e) => { e.preventDefault(); afegeix(); });
  comenca.addEventListener('click', ocupa([comenca, afegir], async () => {
    // Qui escriu un nom i toca «Comença» el vol a la llista.
    if (c.i.value.trim() && !afegeix()) return;
    if (!alta.repos.length) { p.error(t.eCap); c.i.focus(); return; }
    const r = await crida('/api/xen/neix', { repos: alta.repos });
    if (r.status === 200 || r.j.error === 'preparant' || r.j.error === 'ja_nascut') { prepara(); return; }
    // Hi ha un esborrat demanat: l'app ho explica.
    if (r.j.error === 'esborrat') { location.replace('./'); return; }
    if (r.status === 401) { alApp(); return; }
    p.error(r.status === 0 ? t.eXarxa
      : r.status === 429 ? t.eEspera(Math.max(1, Math.ceil((r.espera || 60) / 60)))
      : r.status === 400 ? t.eForma : r.status === 503 ? t.eOcupat : t.eNoComenca);
  }));
}

// errorNaixement diu per què l'última sol·licitud no ha acabat bé.
function errorNaixement(n) {
  if (n.motiu === 'no_disponible' && n.repo) return t.eNoTrobat(n.repo);
  if (n.motiu === 'github') return t.eGitHub;
  return alta.repos.length ? t.eNoComenca : t.eIntern;
}

// Mentre es prepara i mentre llegeix. Pregunta cada 2 segons, i al cap d'un
// minut, cada 10. Llavors també surt el botó per anar a l'app: continua sol.
async function prepara() {
  const que = () => el('p', { text: t.potsTancar });
  let p = pantalla('prepara-b', t.comprovant, t.p4, que());
  const jo = () => p.cos.isConnected;
  let llegint = false;
  for (let i = 0; jo(); i++) {
    if (i === 30) p.cos.append(boto(t.vesAvui, 'b2', alApp));
    await new Promise((ok) => setTimeout(ok, i < 30 ? 2000 : 10000));
    if (!jo()) return;
    const r = await crida('/api/xen/naixement');
    if (!jo()) return;
    if (r.status === 401) { alApp(); return; }
    p.error(r.status === 0 ? t.eXarxa : '');
    if (r.status !== 200) continue;
    if (r.j.estat === 'error') { repos(errorNaixement(r.j)); return; }
    if (r.j.estat === 'sense_repos') { repos(t.eNoComenca); return; }
    if (r.j.estat !== 'a_punt') continue;
    // L'organisme hi és; la primera lectura pot no haver acabat.
    if (!llegint) { llegint = true; p = pantalla('llegint-b', t.llegint, t.p4, que()); i = 0; }
    const v = await crida('/api/xen/avui');
    if (!jo()) return;
    if (v.status === 200 && (v.j.estat === 'res' || v.j.estat === 'troballes')) { feta(); return; }
  }
}

// B9: la primera lectura ja és feta.
function feta() {
  pantalla('feta-b', t.feta, '', el('p', { text: t.cadaDia }), boto(t.vesAvui, 'b1', alApp));
}

// B10: no queden places. aMig: s'han acabat mentre la persona s'apuntava.
function ple(aMig) {
  alta.contrasenya = '';
  pantalla('ple-b', t.ple, '', aMig ? el('p', { text: t.acabades }) : null,
    el('p', { text: t.llista }),
    enllac(t.vesLlista, FORA.llista[l], 'b1'), enllac(t.prova, FORA.navegador[l], 'b2'), enllac(t.jaTens, './', 'enllac mig'));
}

// B12: les altes són tancades, abans d'obrir o quan s'aturen.
function aturades() {
  alta.contrasenya = '';
  pantalla('aturades-b', t.aturades, '', el('p', { text: t.aviat }), enllac(t.prova, FORA.navegador[l], 'b1'), enllac(t.jaTens, './', 'enllac mig'));
}

// En sortir de la pàgina no hi queda res, tampoc la contrasenya. Si el navegador la recupera amb «Enrere», torna a començar (S26).
addEventListener('pagehide', () => {
  arrel.replaceChildren();
  Object.assign(alta, { correu: '', contrasenya: '', repos: [] });
});
addEventListener('pageshow', (e) => { if (e.persisted) location.reload(); });

(async () => {
  // Qui ja té compte i ve a triar els repositoris.
  if (location.hash === '#repos') {
    const r = await crida('/api/xen/naixement');
    if (r.status === 401 || r.status === 403 || r.status === 409 || (r.status === 200 && r.j.estat === 'a_punt')) { location.replace('./'); return; }
    if (r.status === 200 && r.j.estat === 'preparant') prepara();
    else if (r.status === 200 && r.j.estat === 'error') repos(errorNaixement(r.j));
    else repos(r.status === 200 ? '' : r.status === 0 ? t.eXarxa : r.status === 503 ? t.eOcupat : t.eIntern);
    return;
  }
  // Abans de res: hi ha places? No es demana ni es desa cap dada.
  const r = await crida('/api/alta/estat', {});
  if (r.status === 200 && r.j.altes === 'obertes') { if (location.hash === '#codi') codi(); else compte(); }
  else if (r.status === 200 && r.j.altes === 'plenes') ple(false);
  else if (r.status === 200 || r.j.error === 'altes_tancades') aturades();
  else { const p = pantalla('error-b', '9xADN', ''); p.error(comu(r, false)); }
})();
