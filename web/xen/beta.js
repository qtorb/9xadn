// Alta de la beta (B3 i B4 del doc 33). Pantalles i textos del lliurament 15
// de Marca; l'avís és el del lliurament 14. L'alta són quatre crides, totes
// POST al mateix origen: /api/alta/estat, /api/alta, /api/alta/codi i
// /api/alta/totp. Triar els repositoris (#repos), amb la sessió oberta, en
// són tres de xen-api: /api/xen/naixement, /api/xen/neix i /api/xen/avui.
//
// Res no es desa al navegador: ni la contrasenya, ni la clau de l'app
// d'autenticació, ni els 10 codis. Viuen en variables d'aquesta pàgina i
// se'n van en tancar-la. La contrasenya viatja una sola vegada, amb el codi
// del correu.
import { qrSVG } from './qr.mjs';

// La versió de l'avís que s'ensenya i que el servidor anota amb el compte.
const AVIS_VERSIO = '0.3';

// Adreces de fora de l'app. Una adreça buida amaga el seu enllaç o botó.
// Sense la de la política no es pot obrir l'alta: ho mira TestBetaPolitica.
const FORA = {
  portada: { ca: 'https://9xadn.com/ca/', es: 'https://9xadn.com/es/', en: 'https://9xadn.com/en/' },
  llista: { ca: 'https://9xadn.com/ca/estat/#llista', es: 'https://9xadn.com/es/estado/#llista', en: 'https://9xadn.com/en/status/#llista' },
  politica: { ca: 'https://9xadn.com/ca/privacitat/beta/', es: 'https://9xadn.com/es/privacidad/beta/', en: 'https://9xadn.com/en/privacy/beta/' },
  navegador: { ca: 'https://9xadn.com/beta', es: 'https://9xadn.com/beta', en: 'https://9xadn.com/beta' },
};

// temps diu una espera en minuts, i des de 60, en hores.
const temps = (n, m1, m, h1, h) => (n < 60 ? `${n} ${n === 1 ? m1 : m}` : `${Math.ceil(n / 60)} ${n <= 60 ? h1 : h}`);

const T = {
  ca: {
    llegit: 'Ho he llegit, continua', araNo: 'Ara no',
    p1: 'Pas 1 de 4', crea: 'Crea el teu compte', correu: 'Correu', contrasenya: 'Contrasenya',
    dotze: '12 caràcters o més. Una frase llarga va bé.', major: 'Tinc 18 anys o més.',
    politica: 'Política de privacitat de la beta', continua: 'Continua', jaTens: 'Ja tens compte? Entra',
    p2: 'Pas 2 de 4', mira: 'Mira el correu',
    enviat: (a) => `Hem enviat un codi de 6 xifres a ${a}. Val 15 minuts.`,
    codiCorreu: 'Codi del correu', comprova: 'Comprova el codi', brossa: 'No arriba? Mira el correu brossa.',
    tresAlDia: 'Com a màxim enviem 3 correus al dia a cada adreça. Si no arriba en uns minuts, torna-ho a provar demà.',
    unAltre: "Envia'n un altre", canvia: "Canvia l'adreça",
    p3: 'Pas 3 de 4', protegeix: 'Protegeix el compte',
    caldra: "Per entrar et caldrà també un codi d'una app d'autenticació.",
    afegeix: "Afegeix 9xADN a l'app", copiaClau: 'Copia la clau', codiApp: "Codi de l'app d'autenticació",
    capApp: "No tens cap app d'aquestes? A l'iPhone, Contrasenyes ja en fa. A l'Android, pots instal·lar Google Authenticator.",
    escaneja: "Escaneja el QR amb una app d'autenticació.",
    trenta: 'Tens 30 minuts. Si tanques, hauràs de tornar a començar.',
    desa: 'Desa els 10 codis', siPerds: 'Si perds el mòbil, cada codi et deixa entrar una vegada. Només els ensenyem ara.',
    baixals: "Baixa'ls", copials: "Copia'ls",
    ple: 'Les 50 places són ocupades', mentrestant: 'Mentrestant, pots provar la beta al navegador, sense compte.',
    llista: "Deixa el correu a la llista d'espera i t'escriurem si n'obrim més.", vesLlista: "Ves a la llista d'espera",
    prova: 'Prova-la al navegador', acabades: "S'han acabat mentre t'apuntaves. No hem creat cap compte i hem esborrat el teu correu.",
    aturades: 'Hem aturat les altes una estona', mesTard: 'Torna-ho a provar més tard. No hem desat cap dada teva.',
    eCorreu: 'Aquest correu no sembla complet.', eCurta: 'En calen 12 caràcters o més.', eMenor: "La beta és només per a majors d'edat.",
    eCodi: "El codi no coincideix. Revisa'l o demana'n un altre.", eCodiVell: "Aquest codi ja no val. Demana'n un altre.",
    eApp: 'El codi no coincideix. Espera el següent i torna-ho a provar.', eXarxa: 'No hi ha connexió. Torna-ho a provar quan en tinguis.',
    p4: 'Pas 4 de 4', tria: 'Tria què mirarà', finsA3: 'Fins a 3 repositoris públics de GitHub. Només els llegeix: no hi escriu res.',
    repositori: 'Repositori', forma: 'propietari/nom', enganxa: "També pots enganxar-ne l'enllaç.",
    afegeixlo: 'Afegeix-lo', treu: 'Treu', deTres: (n) => `${n} de 3`, comenca: 'Comença', despres: 'Ho faré després',
    comprovant: 'Comprovant els repositoris…', llegint: 'Fent la primera lectura…', potsTancar: 'Pots tancar. Continuarà sol.',
    feta: 'Primera lectura feta', vesAvui: 'Ves a Avui',
    quan: 'Quan torno?', quanR: 'Demà. Fa una lectura cada dia.',
    avisareu: "M'avisareu?", avisareuR: "No. Entra quan vulguis. Hi haurà dies sense res nou, i t'ho dirà.",
    falla: 'I si falla alguna cosa?', fallaR: 'És una beta. Escriu a hola@9xadn.com.',
    eForma: "Escriu-lo com propietari/nom. O enganxa l'enllaç de GitHub.", eRepetit: 'Aquest ja el tens.', eTres: 'Ja en tens 3, que és el màxim.',
    eCap: 'Afegeix un repositori per començar.', eNoTrobat: (r) => `No trobem ${r}. Revisa el nom. Si és privat, no el podem llegir.`,
    eGitHub: 'GitHub no respon. El teu compte ja està creat. Torna-ho a provar més tard.',
    eNoComenca: 'La primera lectura no ha començat. El que has escrit continua aquí. Torna-ho a provar.',
    copiat: 'Copiat.', eCopia: "No s'ha pogut copiar. Selecciona el text i copia'l.", altraPw: 'Tria una altra contrasenya',
    eEspera: (n) => `Massa intents. Torna-ho a provar d'aquí a ${temps(n, 'minut', 'minuts', 'hora', 'hores')}.`,
    eOcupat: "Ara mateix hi ha molta gent. Torna-ho a provar d'aquí a un minut.",
    eAltaVella: 'Aquesta alta ja no val. No hem creat cap compte. Torna a començar.',
    eComuna: "Aquesta contrasenya és massa coneguda. Tria'n una altra. El codi encara val.",
    eLlarga: 'Fes-la de 128 caràcters o menys.', eIntern: 'Alguna cosa ha fallat al servidor. Torna-ho a provar.',
    eNoSe: "No sabem si el compte s'ha creat. Prova d'entrar. Si no pots, torna a començar.",
  },
  es: {
    llegit: 'He leído esto, continuar', araNo: 'Ahora no',
    p1: 'Paso 1 de 4', crea: 'Crea tu cuenta', correu: 'Correo', contrasenya: 'Contraseña',
    dotze: '12 caracteres o más. Una frase larga va bien.', major: 'Tengo 18 años o más.',
    politica: 'Política de privacidad de la beta', continua: 'Continuar', jaTens: '¿Ya tienes cuenta? Entra',
    p2: 'Paso 2 de 4', mira: 'Mira el correo',
    enviat: (a) => `Hemos enviado un código de 6 cifras a ${a}. Vale 15 minutos.`,
    codiCorreu: 'Código del correo', comprova: 'Comprobar el código', brossa: '¿No llega? Mira el correo no deseado.',
    tresAlDia: 'Como máximo enviamos 3 correos al día a cada dirección. Si no llega en unos minutos, vuelve a probar mañana.',
    unAltre: 'Enviar otro', canvia: 'Cambiar la dirección',
    p3: 'Paso 3 de 4', protegeix: 'Protege la cuenta',
    caldra: 'Para entrar necesitarás también un código de una app de autenticación.',
    afegeix: 'Añadir 9xADN a la app', copiaClau: 'Copiar la clave', codiApp: 'Código de la app de autenticación',
    capApp: '¿No tienes ninguna? En el iPhone, Contraseñas ya los crea. En Android, puedes instalar Google Authenticator.',
    escaneja: 'Escanea el QR con una app de autenticación.',
    trenta: 'Tienes 30 minutos. Si cierras, tendrás que volver a empezar.',
    desa: 'Guarda los 10 códigos', siPerds: 'Si pierdes el móvil, cada código te deja entrar una vez. Solo los enseñamos ahora.',
    baixals: 'Descargarlos', copials: 'Copiarlos',
    ple: 'Las 50 plazas están ocupadas', mentrestant: 'Mientras tanto, puedes probar la beta en el navegador, sin cuenta.',
    llista: 'Deja el correo en la lista de espera y te escribiremos si abrimos más.', vesLlista: 'Ir a la lista de espera',
    prova: 'Probarla en el navegador', acabades: 'Se han acabado mientras te apuntabas. No hemos creado ninguna cuenta y hemos borrado tu correo.',
    aturades: 'Hemos parado las altas un rato', mesTard: 'Vuelve a probar más tarde. No hemos guardado ningún dato tuyo.',
    eCorreu: 'Este correo no parece completo.', eCurta: 'Tiene que tener 12 caracteres o más.', eMenor: 'La beta es solo para mayores de edad.',
    eCodi: 'El código no coincide. Revísalo o pide otro.', eCodiVell: 'Este código ya no vale. Pide otro.',
    eApp: 'El código no coincide. Espera al siguiente y vuelve a probar.', eXarxa: 'No hay conexión. Vuelve a probar cuando la tengas.',
    p4: 'Paso 4 de 4', tria: 'Elige qué mirará', finsA3: 'Hasta 3 repositorios públicos de GitHub. Solo los lee: no escribe nada en ellos.',
    repositori: 'Repositorio', forma: 'propietario/nombre', enganxa: 'También puedes pegar el enlace.',
    afegeixlo: 'Añadirlo', treu: 'Quitar', deTres: (n) => `${n} de 3`, comenca: 'Empezar', despres: 'Lo haré después',
    comprovant: 'Comprobando los repositorios…', llegint: 'Haciendo la primera lectura…', potsTancar: 'Puedes cerrar. Seguirá solo.',
    feta: 'Primera lectura hecha', vesAvui: 'Ir a Hoy',
    quan: '¿Cuándo vuelvo?', quanR: 'Mañana. Hace una lectura cada día.',
    avisareu: '¿Me avisaréis?', avisareuR: 'No. Entra cuando quieras. Habrá días sin nada nuevo, y te lo dirá.',
    falla: '¿Y si falla algo?', fallaR: 'Es una beta. Escribe a hola@9xadn.com.',
    eForma: 'Escríbelo como propietario/nombre. O pega el enlace de GitHub.', eRepetit: 'Este ya lo tienes.', eTres: 'Ya tienes 3, que es el máximo.',
    eCap: 'Añade un repositorio para empezar.', eNoTrobat: (r) => `No encontramos ${r}. Revisa el nombre. Si es privado, no podemos leerlo.`,
    eGitHub: 'GitHub no responde. Tu cuenta ya está creada. Vuelve a probar más tarde.',
    eNoComenca: 'La primera lectura no ha empezado. Lo que has escrito sigue aquí. Vuelve a probar.',
    copiat: 'Copiado.', eCopia: 'No se ha podido copiar. Selecciona el texto y cópialo.', altraPw: 'Elige otra contraseña',
    eEspera: (n) => `Demasiados intentos. Vuelve a probar dentro de ${temps(n, 'minuto', 'minutos', 'hora', 'horas')}.`,
    eOcupat: 'Ahora mismo hay mucha gente. Vuelve a probar dentro de un minuto.',
    eAltaVella: 'Esta alta ya no vale. No hemos creado ninguna cuenta. Vuelve a empezar.',
    eComuna: 'Esta contraseña es demasiado conocida. Elige otra. El código todavía vale.',
    eLlarga: 'Que tenga 128 caracteres o menos.', eIntern: 'Algo ha fallado en el servidor. Vuelve a probar.',
    eNoSe: 'No sabemos si la cuenta se ha creado. Prueba a entrar. Si no puedes, vuelve a empezar.',
  },
  en: {
    llegit: "I've read this, continue", araNo: 'Not now',
    p1: 'Step 1 of 4', crea: 'Create your account', correu: 'Email', contrasenya: 'Password',
    dotze: '12 characters or more. A long phrase works well.', major: "I'm 18 or older.",
    politica: 'Beta privacy policy', continua: 'Continue', jaTens: 'Already have an account? Sign in',
    p2: 'Step 2 of 4', mira: 'Check your email',
    enviat: (a) => `We've sent a 6-digit code to ${a}. It's valid for 15 minutes.`,
    codiCorreu: 'Code from the email', comprova: 'Check the code', brossa: 'Nothing there? Check your spam folder.',
    tresAlDia: "We send at most 3 emails a day to each address. If it doesn't arrive in a few minutes, try again tomorrow.",
    unAltre: 'Send another', canvia: 'Change the address',
    p3: 'Step 3 of 4', protegeix: 'Protect your account',
    caldra: "To sign in, you'll also need a code from an authenticator app.",
    afegeix: 'Add 9xADN to the app', copiaClau: 'Copy the key', codiApp: 'Code from your authenticator app',
    capApp: "Don't have one? On iPhone, the Passwords app can do it. On Android, you can install Google Authenticator.",
    escaneja: 'Scan the QR code with an authenticator app.',
    trenta: "You have 30 minutes. If you close this, you'll need to start again.",
    desa: 'Save your 10 codes', siPerds: 'If you lose your phone, each code lets you in once. We only show them now.',
    baixals: 'Download them', copials: 'Copy them',
    ple: 'All 50 places are taken', mentrestant: 'Meanwhile, you can try the beta in your browser, with no account.',
    llista: "Leave your email on the waiting list and we'll write if we open more.", vesLlista: 'Go to the waiting list',
    prova: 'Try it in your browser', acabades: "They ran out while you were signing up. We haven't created an account, and we've deleted your email address.",
    aturades: "We've paused sign-ups for a while", mesTard: "Try again later. We haven't kept any of your data.",
    eCorreu: "This email address doesn't look complete.", eCurta: 'It needs 12 characters or more.', eMenor: 'The beta is for adults only.',
    eCodi: "That code doesn't match. Check it or ask for another.", eCodiVell: 'That code no longer works. Ask for another.',
    eApp: "That code doesn't match. Wait for the next one and try again.", eXarxa: "You're offline. Try again when you're connected.",
    p4: 'Step 4 of 4', tria: 'Choose what it looks at', finsA3: 'Up to 3 public GitHub repositories. It only reads them: it never writes to them.',
    repositori: 'Repository', forma: 'owner/name', enganxa: 'You can also paste the link.',
    afegeixlo: 'Add it', treu: 'Remove', deTres: (n) => `${n} of 3`, comenca: 'Start', despres: "I'll do it later",
    comprovant: 'Checking the repositories…', llegint: 'Doing its first reading…', potsTancar: 'You can close this. It will carry on by itself.',
    feta: 'First reading done', vesAvui: 'Go to Today',
    quan: 'When do I come back?', quanR: 'Tomorrow. It reads once a day.',
    avisareu: 'Will you notify me?', avisareuR: "No. Come in whenever you like. Some days there'll be nothing new, and it will say so.",
    falla: 'What if something breaks?', fallaR: "It's a beta. Write to hola@9xadn.com.",
    eForma: 'Write it as owner/name. Or paste the GitHub link.', eRepetit: 'You already have this one.', eTres: 'You have 3, which is the limit.',
    eCap: 'Add a repository to start.', eNoTrobat: (r) => `We can't find ${r}. Check the name. If it's private, we can't read it.`,
    eGitHub: "GitHub isn't responding. Your account is ready. Try again later.",
    eNoComenca: "The first reading hasn't started. What you typed is still here. Try again.",
    copiat: 'Copied.', eCopia: "It couldn't be copied. Select the text and copy it.", altraPw: 'Choose another password',
    eEspera: (n) => `Too many attempts. Try again in ${temps(n, 'minute', 'minutes', 'hour', 'hours')}.`,
    eOcupat: "It's busy right now. Try again in a minute.",
    eAltaVella: "This sign-up is no longer valid. We haven't created an account. Start again.",
    eComuna: 'This password is too common. Choose another one. Your code still works.',
    eLlarga: 'Make it 128 characters or fewer.', eIntern: 'Something went wrong on our server. Try again.',
    eNoSe: "We don't know if your account was created. Try signing in. If you can't, start again.",
  },
};

// L'avís de B1: lliurament 14, versió 0.3 (PR 216).
const AVIS = {
 "ca": {
  "h1": "On viu el teu organisme durant la beta",
  "key": "El teu organisme de 9xADN viu al nostre servidor, i el podem llegir.",
  "files": [
   [
    "Què mira",
    [
     "Fins a 3 repositoris públics de GitHub que tries tu. No et demanem accés al teu compte de GitHub."
    ]
   ],
   [
    "Qui el pot llegir",
    [
     "Tu i nosaltres. El registre diu què ha mirat, què ha trobat i què li has respost. Una persona només l’obrirà si ens ho demanes o per arreglar una avaria. Cada vegada ho anotarem i t’avisarem. No envia res a cap model d’IA."
    ]
   ],
   [
    "És una beta",
    [
     "Pot fallar, i encara no hi ha hagut cap auditoria externa de seguretat. Si s’avaria el servidor, es poden perdre fins a uns 7 dies de registre, o tot si la còpia també falla."
    ]
   ],
   [
    "Fins quan",
    [
     "Fins al 28 de febrer de 2027. T’avisarem el 14 de febrer. El 30 de març, com a molt tard, haurem esborrat l’organisme, el compte i les còpies."
    ]
   ],
   [
    "Baixar-lo o esborrar-lo",
    [
     "Des de l’app, quan vulguis. Es baixa en un fitxer xifrat que, de moment, només pots guardar. Esborrar-ho tot triga 30 dies com a màxim."
    ]
   ],
   [
    "Si no vols que el puguem llegir",
    [
     "Fes servir la ",
     {
      "a": "beta al navegador",
      "href": "https://9xadn.com/beta"
     },
     ". No demana compte, i el registre no ens arriba."
    ]
   ]
  ],
  "peu": "Responsable de les dades: Albert Garcia Pujadas, hola@9xadn.com",
  "politica": "Política de privacitat completa"
 },
 "es": {
  "h1": "Dónde vive tu organismo durante la beta",
  "key": "Tu organismo de 9xADN vive en nuestro servidor, y podemos leerlo.",
  "files": [
   [
    "Qué mira",
    [
     "Hasta 3 repositorios públicos de GitHub que eliges tú. No te pedimos acceso a tu cuenta de GitHub."
    ]
   ],
   [
    "Quién puede leerlo",
    [
     "Tú y nosotros. El registro dice qué ha mirado, qué ha encontrado y qué le has respondido. Una persona solo lo abrirá si nos lo pides o para arreglar una avería. Cada vez lo anotaremos y te avisaremos. No envía nada a ningún modelo de IA."
    ]
   ],
   [
    "Es una beta",
    [
     "Puede fallar, y todavía no ha habido ninguna auditoría externa de seguridad. Si se avería el servidor, se pueden perder hasta unos 7 días de registro, o todo si la copia también falla."
    ]
   ],
   [
    "Hasta cuándo",
    [
     "Hasta el 28 de febrero de 2027. Te avisaremos el 14 de febrero. El 30 de marzo, como muy tarde, habremos borrado el organismo, la cuenta y las copias."
    ]
   ],
   [
    "Descargarlo o borrarlo",
    [
     "Desde la app, cuando quieras. Se descarga en un archivo cifrado que, de momento, solo puedes guardar. Borrarlo todo tarda 30 días como máximo."
    ]
   ],
   [
    "Si no quieres que podamos leerlo",
    [
     "Usa la ",
     {
      "a": "beta en el navegador",
      "href": "https://9xadn.com/beta"
     },
     ". No pide cuenta, y el registro no nos llega."
    ]
   ]
  ],
  "peu": "Responsable de los datos: Albert Garcia Pujadas, hola@9xadn.com",
  "politica": "Política de privacidad completa"
 },
 "en": {
  "h1": "Where your organism lives during the beta",
  "key": "Your 9xADN organism lives on our server, and we can read it.",
  "files": [
   [
    "What it looks at",
    [
     "Up to 3 public GitHub repositories that you choose. We don’t ask for access to your GitHub account."
    ]
   ],
   [
    "Who can read it",
    [
     "You and us. The log says what it looked at, what it found and what you answered. A person will only open it if you ask us to or to fix a fault. Each time, we will record it and tell you. It sends nothing to any AI model."
    ]
   ],
   [
    "It’s a beta",
    [
     "It can fail, and there has been no external security audit yet. If the server breaks down, up to about 7 days of the log can be lost, or all of it if the backup fails too."
    ]
   ],
   [
    "Until when",
    [
     "Until 28 February 2027. We will tell you on 14 February. By 30 March at the latest, we will have deleted the organism, your account and the backups."
    ]
   ],
   [
    "Download it or delete it",
    [
     "From the app, whenever you want. It downloads as an encrypted file that, for now, you can only keep. Deleting everything takes 30 days at most."
    ]
   ],
   [
    "If you don’t want us to be able to read it",
    [
     "Use the ",
     {
      "a": "beta in your browser",
      "href": "https://9xadn.com/beta"
     },
     ". It needs no account, and the log never reaches us."
    ]
   ]
  ],
  "peu": "Data controller: Albert Garcia Pujadas, hola@9xadn.com",
  "politica": "Full privacy policy"
 }
};

const l = ['ca', 'es', 'en'].includes(new URLSearchParams(location.search).get('l')) ? new URLSearchParams(location.search).get('l') : 'ca';
const t = T[l];
document.documentElement.lang = l;
const arrel = document.getElementById('alta');

// L'estat de l'alta, només en memòria.
const alta = { correu: '', contrasenya: '', uri: '', codis: [], repos: [] };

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
const campCodi = (etiqueta) => camp(etiqueta, { type: 'text', inputmode: 'numeric', autocomplete: 'one-time-code', maxlength: '6', pattern: '[0-9]{6}', required: '' });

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

// B1: l'avís. No es demana res abans de llegir-lo.
function avis() {
  const a = AVIS[l];
  const dl = el('dl');
  for (const [dt, dd] of a.files) {
    const d = el('dd');
    for (const s of dd) {
      if (typeof s === 'string') d.append(s);
      else d.append(el('a', { href: s.href, text: s.a }));
    }
    dl.append(el('div', null, el('dt', { text: dt }), d));
  }
  const p = pantalla('avis-b', a.h1, '', el('p', { class: 'clau-b', text: a.key }), dl,
    boto(t.llegit, 'b1', compte), enllac(t.araNo, FORA.portada[l], 'b2'),
    el('p', { class: 'note', text: a.peu }), enllac(a.politica, FORA.politica[l]));
  return p;
}

// B2: correu, contrasenya i 18 anys.
function compte(missatge) {
  const c = camp(t.correu, { type: 'email', autocomplete: 'username', inputmode: 'email', required: '', value: alta.correu });
  const pw = camp(t.contrasenya, { type: 'password', autocomplete: 'new-password', required: '', minlength: '12', maxlength: '128' });
  const major = el('input', { type: 'checkbox', id: 'major' });
  const envia = el('button', { type: 'submit', class: 'b1', text: t.continua });
  const f = el('form', { class: 'pas', novalidate: '' }, c.caixa, pw.caixa, el('p', { class: 'note', text: t.dotze }),
    el('label', { class: 'tria' }, major, el('span', { text: t.major })), enllac(t.politica, FORA.politica[l]), envia);
  const p = pantalla('compte-b', t.crea, t.p1, f, enllac(t.jaTens, './'));
  if (typeof missatge === 'string') p.error(missatge);
  f.addEventListener('submit', (e) => {
    e.preventDefault();
    const correu = c.i.value.trim();
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(correu)) { p.error(t.eCorreu); c.i.focus(); return; }
    if ([...pw.i.value].length < 12) { p.error(t.eCurta); pw.i.focus(); return; }
    if ([...pw.i.value].length > 128) { p.error(t.eLlarga); pw.i.focus(); return; }
    if (!major.checked) { p.error(t.eMenor); major.focus(); return; }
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
  const r = await crida('/api/alta', { correu: alta.correu, avis: AVIS_VERSIO, l, major: true });
  if (r.status === 200) return null;
  if (r.j.error === 'correu') return t.eCorreu;
  if (r.j.error === 'menor') return t.eMenor;
  return comu(r, true);
}

// B3: el codi del correu. La contrasenya hi viatja, i si és massa coneguda
// es canvia aquí mateix, sense gastar el codi.
function codi() {
  const c = campCodi(t.codiCorreu);
  const pw = camp(t.altraPw, { type: 'password', autocomplete: 'new-password', minlength: '12', maxlength: '128' });
  pw.caixa.hidden = true;
  const envia = el('button', { type: 'submit', class: 'b1', text: t.comprova });
  const altre = boto(t.unAltre, 'enllac', null), canvia = boto(t.canvia, 'enllac', () => compte());
  const f = el('form', { class: 'pas', novalidate: '' }, c.caixa, pw.caixa, envia);
  const p = pantalla('codi-b', t.mira, t.p2, el('p', { text: t.enviat(alta.correu) }), f,
    el('p', { class: 'note', text: t.brossa }), el('p', { class: 'note', text: t.tresAlDia }), altre, canvia);
  altre.addEventListener('click', ocupa([altre, envia], async () => {
    const text = await demana();
    if (text === null) { p.error(''); c.i.value = ''; c.i.focus(); } else if (text) p.error(text);
  }));
  f.addEventListener('submit', (e) => {
    e.preventDefault();
    if (!/^[0-9]{6}$/.test(c.i.value.trim())) { p.error(t.eCodi); c.i.focus(); return; }
    if (!pw.caixa.hidden) {
      if ([...pw.i.value].length < 12) { p.error(t.eCurta); pw.i.focus(); return; }
      alta.contrasenya = pw.i.value;
    }
    ocupa([envia, altre], async () => {
      const r = await crida('/api/alta/codi', { codi: c.i.value.trim(), contrasenya: alta.contrasenya });
      if (r.status === 200 && r.j.totp) { alta.uri = r.j.totp; alta.contrasenya = ''; app(); return; }
      switch (r.j.error) {
        case 'codi': p.error(t.eCodi); c.i.focus(); return;
        case 'alta_caducada': p.error(t.eCodiVell); return;
        case 'contrasenya':
          pw.caixa.hidden = false; pw.i.value = '';
          p.error(r.j.tipus === 'llarga' ? t.eLlarga : r.j.tipus === 'curta' ? t.eCurta : t.eComuna);
          pw.i.focus();
          return;
      }
      const text = comu(r, true);
      if (text) p.error(text);
    })();
  });
}

// B4 (mòbil) i B5 (ordinador): l'app d'autenticació.
function app() {
  // Mobile by what the browser says it is, not by its pointer: a laptop
  // with a touch screen scans the QR with a phone.
  const mobil = navigator.userAgentData ? navigator.userAgentData.mobile : /Android|iPhone|iPad|iPod/.test(navigator.userAgent);
  let secret = '';
  try { secret = new URL(alta.uri).searchParams.get('secret') || ''; } catch (e) { /* es queda buida */ }
  const c = campCodi(t.codiApp);
  const envia = el('button', { type: 'submit', class: 'b1', text: t.comprova });
  const copia = boto(t.copiaClau, 'b2', async () => { try { await navigator.clipboard.writeText(secret); } catch (e) { clau.hidden = false; } });
  const clau = el('p', { class: 'clau', text: secret, hidden: '' });
  const f = el('form', { class: 'pas', novalidate: '' }, c.caixa, envia);
  const dalt = mobil
    ? [el('p', { text: t.caldra }), enllac(t.afegeix, alta.uri, 'b1'), copia, clau]
    : [el('p', { text: t.escaneja }), qrSVG(alta.uri), copia, clau];
  const p = pantalla(mobil ? 'app-b' : 'qr-b', t.protegeix, t.p3, ...dalt, f,
    mobil ? el('p', { class: 'note', text: t.capApp }) : null, el('p', { class: 'note', text: t.trenta }));
  f.addEventListener('submit', (e) => {
    e.preventDefault();
    if (!/^[0-9]{6}$/.test(c.i.value.trim())) { p.error(t.eApp); c.i.focus(); return; }
    ocupa([envia], async () => {
      const r = await crida('/api/alta/totp', { codi: c.i.value.trim() });
      if (r.status === 200 && Array.isArray(r.j.codis)) { alta.uri = ''; alta.codis = r.j.codis; codis(); return; }
      if (r.status === 0) { p.error(t.eNoSe); p.cos.append(enllac(t.jaTens, './')); return; }
      if (r.j.error === 'codi') { p.error(t.eApp); c.i.value = ''; c.i.focus(); return; }
      if (r.j.error === 'alta_caducada') { alta.uri = ''; compte(t.eAltaVella); return; }
      const text = comu(r, true);
      if (text) p.error(text);
    })();
  });
}

// B6: els 10 codis, que només s'ensenyen ara. Baixar-los o copiar-los no
// canvia de pantalla: una baixada pot fallar, o el mòbil la pot demanar abans.
// Després surt «Continua», que és l'única manera d'anar endavant.
function codis() {
  const llista = el('ol', { class: 'codis' });
  for (const c of alta.codis) llista.append(el('li', { text: c }));
  const text = alta.codis.join('\n') + '\n';
  const segueix = boto(t.continua, 'b1', () => {
    alta.codis = [];
    // Si es torna a carregar la pàgina, continua per aquí.
    history.replaceState(null, '', location.pathname + location.search + '#repos');
    repos();
  });
  segueix.hidden = true;
  const dit = el('p', { class: 'note', role: 'status' });
  const p = pantalla('codis-b', t.desa, '', el('p', { text: t.siPerds }), llista,
    boto(t.baixals, 'b2', () => {
      const a = el('a', { href: URL.createObjectURL(new Blob([text], { type: 'text/plain' })), download: '9xadn-codis.txt' });
      document.body.append(a); a.click(); a.remove();
      p.error(''); segueix.hidden = false;
    }),
    boto(t.copials, 'b2', async () => {
      try { await navigator.clipboard.writeText(text); } catch (e) { p.error(t.eCopia); segueix.hidden = false; return; }
      p.error(''); dit.textContent = t.copiat; segueix.hidden = false;
    }), dit, segueix);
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
  const compte = el('p', { class: 'note', role: 'status' });
  const afegir = el('button', { type: 'submit', class: 'b2', text: t.afegeixlo });
  const f = el('form', { class: 'pas', novalidate: '' }, c.caixa, el('p', { class: 'note', text: t.enganxa }), afegir);
  const pinta = () => {
    llista.replaceChildren(...alta.repos.map((r) => {
      const treu = boto(t.treu, 'enllac', () => { alta.repos = alta.repos.filter((x) => x !== r); pinta(); p.error(''); c.i.focus(); });
      treu.setAttribute('aria-label', `${t.treu} ${r}`);
      return el('div', { class: 'triat' }, el('b', { text: r }), treu);
    }));
    compte.textContent = t.deTres(alta.repos.length);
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
  const p = pantalla('repos-b', t.tria, t.p4, el('p', { text: t.finsA3 }), f, llista, compte, comenca, boto(t.despres, 'enllac', alApp));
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
  const dl = el('dl');
  for (const [q, r] of [[t.quan, t.quanR], [t.avisareu, t.avisareuR], [t.falla, t.fallaR]]) dl.append(el('div', null, el('dt', { text: q }), el('dd', { text: r })));
  pantalla('feta-b', t.feta, '', dl, boto(t.vesAvui, 'b1', alApp));
}

// B10: no queden places. aMig: s'han acabat mentre la persona s'apuntava.
function ple(aMig) {
  alta.contrasenya = ''; alta.uri = '';
  pantalla('ple-b', t.ple, '', aMig ? el('p', { text: t.acabades }) : null,
    FORA.navegador[l] ? el('p', { text: t.mentrestant }) : null, el('p', { text: t.llista }),
    enllac(t.vesLlista, FORA.llista[l], 'b1'), enllac(t.prova, FORA.navegador[l], 'b2'), enllac(t.jaTens, './'));
}

// B12: les altes són aturades.
function aturades() {
  alta.contrasenya = ''; alta.uri = '';
  pantalla('aturades-b', t.aturades, '', el('p', { text: t.mesTard }),
    FORA.navegador[l] ? el('p', { text: t.mentrestant }) : null, enllac(t.prova, FORA.navegador[l], 'b2'));
}

// En sortir de la pàgina no hi queda res: ni els codis, ni la clau, ni la
// contrasenya. Si el navegador la recupera amb «Enrere», torna a començar (S26).
addEventListener('pagehide', () => {
  arrel.replaceChildren();
  Object.assign(alta, { correu: '', contrasenya: '', uri: '', codis: [], repos: [] });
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
  if (r.status === 200 && r.j.altes === 'obertes') avis();
  else if (r.status === 200 && r.j.altes === 'plenes') ple(false);
  else if (r.status === 200 || r.j.error === 'altes_tancades') aturades();
  else { const p = pantalla('error-b', '9xADN', ''); p.error(comu(r, false)); }
})();
