// Alta de la beta (B3 del doc 33). Pantalles i textos del lliurament 15 de
// Marca; l'avís és el del lliurament 14. Quatre crides, totes POST al mateix
// origen: /api/alta/estat, /api/alta, /api/alta/codi i /api/alta/totp.
//
// Res no es desa al navegador: ni la contrasenya, ni la clau de l'app
// d'autenticació, ni els 10 codis. Viuen en variables d'aquesta pàgina i
// se'n van en tancar-la. La contrasenya viatja una sola vegada, amb el codi
// del correu.
import { qrSVG } from './qr.mjs';

// La versió de l'avís que s'ensenya i que el servidor anota amb el compte.
const AVIS_VERSIO = '0.2';

// OBRIR. Les altes no es poden obrir (xen-id altes obre ho comprova, a
// web/obrir.go) mentre aquesta línia digui true o la política no tingui
// adreça en els tres idiomes. L'avís és el del lliurament 14, que diu
// «Sense publicar» i té les dates com a hipòtesi: és d'Albert aprovar-lo.
const AVIS_PENDENT = true;

// Adreces de fora de l'app. Una adreça buida amaga el seu enllaç o botó.
// PENDENT (BUILDER392): la de la política no és publicada enlloc encara, i
// la beta al navegador només s'ha d'ensenyar quan sigui oberta.
const FORA = {
  portada: { ca: 'https://9xadn.com/ca/', es: 'https://9xadn.com/es/', en: 'https://9xadn.com/en/' },
  llista: { ca: 'https://9xadn.com/ca/estat/#llista', es: 'https://9xadn.com/es/estado/#llista', en: 'https://9xadn.com/en/status/#llista' },
  politica: { ca: '', es: '', en: '' },
  navegador: { ca: '', es: '', en: '' },
};

const T = {
  ca: {
    llegit: 'Ho he llegit, continua', araNo: 'Ara no',
    p1: 'Pas 1 de 4', crea: 'Crea el teu compte', correu: 'Correu', contrasenya: 'Contrasenya',
    dotze: '12 caràcters o més. Una frase llarga va bé.', major: 'Tinc 18 anys o més.',
    politica: 'Política de privacitat de la beta', continua: 'Continua', jaTens: 'Ja tens compte? Entra',
    p2: 'Pas 2 de 4', mira: 'Mira el correu',
    enviat: (a) => `Hem enviat un codi de 6 xifres a ${a}. Val 15 minuts.`,
    codiCorreu: 'Codi del correu', comprova: 'Comprova el codi', brossa: 'No arriba? Mira el correu brossa.',
    tresAlDia: 'Com a màxim enviem 3 correus al dia a cada adreça.',
    unAltre: "Envia'n un altre", canvia: "Canvia l'adreça",
    p3: 'Pas 3 de 4', protegeix: 'Protegeix el compte',
    caldra: "Per entrar et caldrà també un codi d'una app d'autenticació.",
    afegeix: "Afegeix 9xADN a l'app", copiaClau: 'Copia la clau', codiApp: "Codi de l'app d'autenticació",
    capApp: "No tens cap app d'aquestes? A l'iPhone, Contrasenyes ja en fa. A l'Android, pots instal·lar Google Authenticator.",
    escaneja: "Escaneja el QR amb una app d'autenticació.",
    trenta: 'Tens 30 minuts. Si tanques, hauràs de tornar a començar.',
    desa: 'Desa els 10 codis', siPerds: 'Si perds el mòbil, cada codi et deixa entrar una vegada. Només els ensenyem ara.',
    baixals: "Baixa'ls i continua", copials: "Copia'ls i continua",
    p4: 'Pas 4 de 4', tria: 'Tria què mirarà',
    fins3: 'Fins a 3 repositoris públics de GitHub. Només els llegeix: no hi escriu res.',
    repositori: 'Repositori', propNom: 'propietari/nom', tambe: "També pots enganxar-ne l'enllaç.",
    afegeixLo: 'Afegeix-lo', treu: 'Treu', de3: (n) => `${n} de 3`, comenca: 'Comença', despres: 'Ho faré després',
    llegint: 'Fent la primera lectura…', potsTancar: 'Pots tancar. Continuarà sol.', feta: 'Primera lectura feta',
    q1: 'Quan torno?', a1: 'Demà. Fa una lectura cada dia.',
    q2: "M'avisareu?", a2: "No. Entra quan vulguis. Hi haurà dies sense res nou, i t'ho dirà.",
    q3: 'I si falla alguna cosa?', a3: 'És una beta. Escriu a hola@9xadn.com.', vesAvui: 'Ves a Avui',
    creat: 'El compte ja està creat.', quanTriis: 'Quan triïs un repositori, començarà.', triaUn: "Tria'n un",
    eForma: "Escriu-lo com propietari/nom. O enganxa l'enllaç de GitHub.",
    eNoTrobem: (r) => `No trobem ${r}. Revisa el nom. Si és privat, no el podem llegir.`,
    eJaElTens: 'Aquest ja el tens.', eGitHub: 'GitHub no respon. El teu compte ja està creat. Torna-ho a provar més tard.',
    senseCap: 'Afegeix un repositori per començar.', ambTres: 'Ja en tens 3, que és el màxim.',
    comprovant: 'Comprovant els repositoris…',
    eNoComenca: 'La primera lectura no ha començat. El que has escrit continua aquí. Torna-ho a provar.',
    ple: 'Les 50 places són ocupades', mentrestant: 'Mentrestant, pots provar la beta al navegador, sense compte.',
    llista: "Deixa el correu a la llista d'espera i t'escriurem si n'obrim més.", vesLlista: "Ves a la llista d'espera",
    prova: 'Prova-la al navegador', acabades: "S'han acabat mentre t'apuntaves. No hem creat cap compte i hem esborrat el teu correu.",
    aturades: 'Hem aturat les altes una estona', mesTard: 'Torna-ho a provar més tard. No hem desat cap dada teva.',
    eCorreu: 'Aquest correu no sembla complet.', eCurta: 'En calen 12 caràcters o més.', eMenor: "La beta és només per a majors d'edat.",
    eCodi: "El codi no coincideix. Revisa'l o demana'n un altre.", eCodiVell: "Aquest codi ja no val. Demana'n un altre.",
    eApp: 'El codi no coincideix. Espera el següent i torna-ho a provar.', eXarxa: 'No hi ha connexió. Torna-ho a provar quan en tinguis.',
    eEspera: (n) => `Massa intents. Torna-ho a provar d'aquí a ${n === 1 ? '1 minut' : n + ' minuts'}.`,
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
    tresAlDia: 'Como máximo enviamos 3 correos al día a cada dirección.',
    unAltre: 'Enviar otro', canvia: 'Cambiar la dirección',
    p3: 'Paso 3 de 4', protegeix: 'Protege la cuenta',
    caldra: 'Para entrar necesitarás también un código de una app de autenticación.',
    afegeix: 'Añadir 9xADN a la app', copiaClau: 'Copiar la clave', codiApp: 'Código de la app de autenticación',
    capApp: '¿No tienes ninguna? En el iPhone, Contraseñas ya los crea. En Android, puedes instalar Google Authenticator.',
    escaneja: 'Escanea el QR con una app de autenticación.',
    trenta: 'Tienes 30 minutos. Si cierras, tendrás que volver a empezar.',
    desa: 'Guarda los 10 códigos', siPerds: 'Si pierdes el móvil, cada código te deja entrar una vez. Solo los enseñamos ahora.',
    baixals: 'Descargarlos y continuar', copials: 'Copiarlos y continuar',
    p4: 'Paso 4 de 4', tria: 'Elige qué mirará',
    fins3: 'Hasta 3 repositorios públicos de GitHub. Solo los lee: no escribe nada en ellos.',
    repositori: 'Repositorio', propNom: 'propietario/nombre', tambe: 'También puedes pegar el enlace.',
    afegeixLo: 'Añadirlo', treu: 'Quitar', de3: (n) => `${n} de 3`, comenca: 'Empezar', despres: 'Lo haré después',
    llegint: 'Haciendo la primera lectura…', potsTancar: 'Puedes cerrar. Seguirá solo.', feta: 'Primera lectura hecha',
    q1: '¿Cuándo vuelvo?', a1: 'Mañana. Hace una lectura cada día.',
    q2: '¿Me avisaréis?', a2: 'No. Entra cuando quieras. Habrá días sin nada nuevo, y te lo dirá.',
    q3: '¿Y si falla algo?', a3: 'Es una beta. Escribe a hola@9xadn.com.', vesAvui: 'Ir a Hoy',
    creat: 'La cuenta ya está creada.', quanTriis: 'Cuando elijas un repositorio, empezará.', triaUn: 'Elegir uno',
    eForma: 'Escríbelo como propietario/nombre. O pega el enlace de GitHub.',
    eNoTrobem: (r) => `No encontramos ${r}. Revisa el nombre. Si es privado, no podemos leerlo.`,
    eJaElTens: 'Este ya lo tienes.', eGitHub: 'GitHub no responde. Tu cuenta ya está creada. Vuelve a probar más tarde.',
    senseCap: 'Añade un repositorio para empezar.', ambTres: 'Ya tienes 3, que es el máximo.',
    comprovant: 'Comprobando los repositorios…',
    eNoComenca: 'La primera lectura no ha empezado. Lo que has escrito sigue aquí. Vuelve a probar.',
    ple: 'Las 50 plazas están ocupadas', mentrestant: 'Mientras tanto, puedes probar la beta en el navegador, sin cuenta.',
    llista: 'Deja el correo en la lista de espera y te escribiremos si abrimos más.', vesLlista: 'Ir a la lista de espera',
    prova: 'Probarla en el navegador', acabades: 'Se han acabado mientras te apuntabas. No hemos creado ninguna cuenta y hemos borrado tu correo.',
    aturades: 'Hemos parado las altas un rato', mesTard: 'Vuelve a probar más tarde. No hemos guardado ningún dato tuyo.',
    eCorreu: 'Este correo no parece completo.', eCurta: 'Tiene que tener 12 caracteres o más.', eMenor: 'La beta es solo para mayores de edad.',
    eCodi: 'El código no coincide. Revísalo o pide otro.', eCodiVell: 'Este código ya no vale. Pide otro.',
    eApp: 'El código no coincide. Espera al siguiente y vuelve a probar.', eXarxa: 'No hay conexión. Vuelve a probar cuando la tengas.',
    eEspera: (n) => `Demasiados intentos. Vuelve a probar dentro de ${n === 1 ? '1 minuto' : n + ' minutos'}.`,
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
    tresAlDia: 'We send at most 3 emails a day to each address.',
    unAltre: 'Send another', canvia: 'Change the address',
    p3: 'Step 3 of 4', protegeix: 'Protect your account',
    caldra: "To sign in, you'll also need a code from an authenticator app.",
    afegeix: 'Add 9xADN to the app', copiaClau: 'Copy the key', codiApp: 'Code from your authenticator app',
    capApp: "Don't have one? On iPhone, the Passwords app can do it. On Android, you can install Google Authenticator.",
    escaneja: 'Scan the QR code with an authenticator app.',
    trenta: "You have 30 minutes. If you close this, you'll need to start again.",
    desa: 'Save your 10 codes', siPerds: 'If you lose your phone, each code lets you in once. We only show them now.',
    baixals: 'Download and continue', copials: 'Copy and continue',
    p4: 'Step 4 of 4', tria: 'Choose what it looks at',
    fins3: 'Up to 3 public GitHub repositories. It only reads them: it never writes to them.',
    repositori: 'Repository', propNom: 'owner/name', tambe: 'You can also paste the link.',
    afegeixLo: 'Add it', treu: 'Remove', de3: (n) => `${n} of 3`, comenca: 'Start', despres: "I'll do it later",
    llegint: 'Doing its first reading…', potsTancar: 'You can close this. It will carry on by itself.', feta: 'First reading done',
    q1: 'When do I come back?', a1: 'Tomorrow. It reads once a day.',
    q2: 'Will you notify me?', a2: "No. Come in whenever you like. Some days there'll be nothing new, and it will say so.",
    q3: 'What if something breaks?', a3: "It's a beta. Write to hola@9xadn.com.", vesAvui: 'Go to Today',
    creat: 'Your account is ready.', quanTriis: 'It will start once you choose a repository.', triaUn: 'Choose one',
    eForma: 'Write it as owner/name. Or paste the GitHub link.',
    eNoTrobem: (r) => `We can't find ${r}. Check the name. If it's private, we can't read it.`,
    eJaElTens: 'You already have this one.', eGitHub: "GitHub isn't responding. Your account is ready. Try again later.",
    senseCap: 'Add a repository to start.', ambTres: 'You have 3, which is the limit.',
    comprovant: 'Checking the repositories…',
    eNoComenca: "The first reading hasn't started. What you typed is still here. Try again.",
    ple: 'All 50 places are taken', mentrestant: 'Meanwhile, you can try the beta in your browser, with no account.',
    llista: "Leave your email on the waiting list and we'll write if we open more.", vesLlista: 'Go to the waiting list',
    prova: 'Try it in your browser', acabades: "They ran out while you were signing up. We haven't created an account, and we've deleted your email address.",
    aturades: "We've paused sign-ups for a while", mesTard: "Try again later. We haven't kept any of your data.",
    eCorreu: "This email address doesn't look complete.", eCurta: 'It needs 12 characters or more.', eMenor: 'The beta is for adults only.',
    eCodi: "That code doesn't match. Check it or ask for another.", eCodiVell: 'That code no longer works. Ask for another.',
    eApp: "That code doesn't match. Wait for the next one and try again.", eXarxa: "You're offline. Try again when you're connected.",
    eEspera: (n) => `Too many attempts. Try again in ${n === 1 ? '1 minute' : n + ' minutes'}.`,
    eOcupat: "It's busy right now. Try again in a minute.",
    eAltaVella: "This sign-up is no longer valid. We haven't created an account. Start again.",
    eComuna: 'This password is too common. Choose another one. Your code still works.',
    eLlarga: 'Make it 128 characters or fewer.', eIntern: 'Something went wrong on our server. Try again.',
    eNoSe: "We don't know if your account was created. Try signing in. If you can't, start again.",
  },
};

// L'avís de B1: lliurament 14, versió 0.2. Les dates marcades (m) són una
// hipòtesi de Marca, pendent d'Albert (MARCA47).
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
     "Pot fallar, i encara no hi ha hagut cap auditoria externa de seguretat. Si s’avaria el servidor, es poden perdre fins a uns 7 dies de registre."
    ]
   ],
   [
    "Fins quan",
    [
     "Fins al ",
     {
      "m": "28 de febrer de 2027"
     },
     ". T’avisarem el ",
     {
      "m": "14 de febrer"
     },
     ". El ",
     {
      "m": "30 de març"
     },
     ", com a molt tard, haurem esborrat l’organisme, el compte i les còpies."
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
     "Puede fallar, y todavía no ha habido ninguna auditoría externa de seguridad. Si se avería el servidor, se pueden perder hasta unos 7 días de registro."
    ]
   ],
   [
    "Hasta cuándo",
    [
     "Hasta el ",
     {
      "m": "28 de febrero de 2027"
     },
     ". Te avisaremos el ",
     {
      "m": "14 de febrero"
     },
     ". El ",
     {
      "m": "30 de marzo"
     },
     ", como muy tarde, habremos borrado el organismo, la cuenta y las copias."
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
     "It can fail, and there has been no external security audit yet. If the server breaks down, up to about 7 days of the log can be lost."
    ]
   ],
   [
    "Until when",
    [
     "Until ",
     {
      "m": "28 February 2027"
     },
     ". We will tell you on ",
     {
      "m": "14 February"
     },
     ". By ",
     {
      "m": "30 March"
     },
     " at the latest, we will have deleted the organism, your account and the backups."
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
const alta = { correu: '', contrasenya: '', uri: '', codis: [] };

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

// crida fa un POST i torna {status, j}. status 0: no hi ha hagut resposta.
async function crida(cami, cos) {
  try {
    const r = await fetch(cami, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(cos), credentials: 'same-origin', cache: 'no-store' });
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
      else if (s.m) d.append(el('mark', { text: s.m }));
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
  const pw = camp(t.contrasenya, { type: 'password', autocomplete: 'new-password', minlength: '12', maxlength: '128' });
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

// B6: els 10 codis, que només s'ensenyen ara. Després, a l'app.
function codis() {
  const llista = el('ol', { class: 'codis' });
  for (const c of alta.codis) llista.append(el('li', { text: c }));
  const text = alta.codis.join('\n') + '\n';
  // Baixar i copiar no canvien de pantalla: si la baixada falla o el
  // navegador demana confirmació, els codis continuen aquí. «Continua» surt
  // quan s'ha fet una de les dues coses.
  const segueix = boto(t.continua, 'b1', () => { alta.codis = []; repos(); });
  segueix.hidden = true;
  const fet = () => { segueix.hidden = false; segueix.focus(); };
  pantalla('codis-b', t.desa, '', el('p', { text: t.siPerds }), llista,
    boto(t.baixals, 'b1', () => {
      const a = el('a', { href: URL.createObjectURL(new Blob([text], { type: 'text/plain' })), download: '9xadn-codis.txt' });
      document.body.append(a); a.click(); a.remove();
      fet();
    }),
    boto(t.copials, 'b2', async () => { try { await navigator.clipboard.writeText(text); fet(); } catch (e) { /* no s'ha copiat: «Continua» no surt */ } }),
    segueix);
}

// El pas 4 (B7 a B9 del lliurament 15): triar fins a 3 repositoris públics
// i néixer. La llista viu a la pàgina: si alguna cosa falla, el que s'ha
// escrit continua aquí.
const tria = { repos: [], escrit: '' };
const MAX_REPOS = 3;
const REPO = /^[a-z0-9](?:[a-z0-9]|-[a-z0-9]){0,38}\/[a-z0-9._-]{1,100}$/;

// repoDe torna propietari/nom del que la persona ha escrit o enganxat, o
// ''. Fa el mateix que naixement.Repo, del servidor: una adreça de GitHub
// pot portar més coses al darrere (/tree/main, ?tab=…, #readme); «a/b/c»
// sol no és un repositori. El servidor només accepta el que surt d'aquí.
const DOMINIS = ['https://github.com/', 'https://www.github.com/', 'github.com/', 'www.github.com/'];

function repoDe(s) {
  s = s.trim().toLowerCase();
  if (s.length > 200) return '';
  const d = DOMINIS.find((x) => s.startsWith(x));
  if (d) {
    const parts = s.slice(d.length).split(/[?#]/)[0].split('/');
    if (parts.length < 2) return '';
    s = parts[0] + '/' + parts[1].replace(/\.git$/, '');
  }
  return REPO.test(s) && !/\/\.{1,2}$/.test(s) ? s : '';
}

async function estatNaixement() {
  try {
    const r = await fetch('/api/xen/naixement', { credentials: 'same-origin', cache: 'no-store' });
    let j = {};
    try { j = await r.json(); } catch (e) { /* una resposta sense cos */ }
    return { status: r.status, j };
  } catch (e) {
    return { status: 0, j: {} };
  }
}

// errorNaixement diu el text d'una sol·licitud que ha acabat sense organisme.
// GitHub respon igual si el repositori no hi és o és privat, i el text també.
const errorNaixement = (j) => (j.motiu === 'no_disponible' && j.repo ? t.eNoTrobem(j.repo) : t.eGitHub);

// B7 i B8: la llista, amb els seus errors.
function repos(missatge) {
  const llista = el('ul', { class: 'repos' });
  const quants = el('p', { class: 'note' });
  const c = camp(t.repositori, { type: 'text', autocomplete: 'off', autocapitalize: 'none', spellcheck: 'false', placeholder: t.propNom, maxlength: '200', value: tria.escrit });
  const afegeix = el('button', { type: 'submit', class: 'b2', text: t.afegeixLo });
  const form = el('form', { novalidate: '' }, c.caixa, el('p', { class: 'note', text: t.tambe }), afegeix);
  const ple = el('p', { class: 'note', text: t.ambTres });
  const comenca = boto(t.comenca, 'b1', () => envia());
  const despres = boto(t.despres, 'b2', () => { tria.escrit = c.i.value; sense(); });
  const estat = el('p', { class: 'note', role: 'status', hidden: '' });
  const p = pantalla('repos-b', t.tria, t.p4, el('p', { text: t.fins3 }), llista, quants, form, ple, estat, comenca, despres);
  const pinta = () => {
    llista.replaceChildren();
    for (const r of tria.repos) {
      llista.append(el('li', {}, el('span', { text: r }),
        boto(t.treu, 'enllac', () => { tria.repos = tria.repos.filter((x) => x !== r); p.error(''); pinta(); })));
    }
    quants.textContent = t.de3(tria.repos.length);
    form.hidden = tria.repos.length >= MAX_REPOS;
    ple.hidden = !form.hidden;
  };
  // posa afegeix el que hi ha escrit. Torna false si no ha pogut.
  const posa = () => {
    const r = repoDe(c.i.value);
    if (!r) { p.error(t.eForma); c.i.focus(); return false; }
    if (tria.repos.includes(r)) { p.error(t.eJaElTens); c.i.focus(); return false; }
    tria.repos.push(r); tria.repos.sort();
    c.i.value = ''; tria.escrit = '';
    p.error(''); pinta();
    return true;
  };
  form.addEventListener('submit', (e) => { e.preventDefault(); posa(); });
  async function envia() {
    // El que hi ha escrit i no s'ha afegit també compta, si hi cap.
    if (c.i.value.trim() && tria.repos.length < MAX_REPOS && !posa()) return;
    if (!tria.repos.length) { p.error(t.senseCap); c.i.focus(); return; }
    p.error('');
    estat.textContent = t.comprovant; estat.hidden = false;
    const botons = [comenca, despres, afegeix];
    for (const b of botons) b.disabled = true;
    const r = await crida('/api/xen/neix', { repos: tria.repos });
    for (const b of botons) b.disabled = false;
    estat.hidden = true;
    if (r.status === 200 || r.j.error === 'preparant') { espera(); return; }
    if (r.j.error === 'ja_nascut') { location.assign('./'); return; }
    if (r.status === 401) { location.assign('./'); return; }
    p.error(r.status === 0 ? t.eXarxa : t.eNoComenca);
  }
  pinta();
  if (missatge) p.error(missatge);
}

// B9: mentre es prepara, i quan la primera lectura és feta.
const ESPERA_PAS = 2000; // ms entre dues preguntes de l'estat
const ESPERA_MAX = 90; // preguntes: tres minuts; després la pantalla es queda i prou

function espera() {
  pantalla('llegint-b', t.llegint, t.p4, el('p', { text: t.potsTancar }));
  let n = 0;
  const mira = async () => {
    if (!document.querySelector('[data-pantalla="llegint-b"]')) return;
    const r = await estatNaixement();
    if (r.status === 401) { location.assign('./'); return; }
    if (r.status === 200) {
      if (r.j.estat === 'a_punt') { tria.repos = []; feta(); return; }
      if (r.j.estat === 'error') { repos(errorNaixement(r.j)); return; }
      if (r.j.estat === 'sense_repos') { repos(t.eNoComenca); return; }
    }
    if (++n < ESPERA_MAX) setTimeout(mira, ESPERA_PAS);
  };
  setTimeout(mira, ESPERA_PAS);
}

function feta() {
  const dl = el('dl', {});
  for (const [q, a] of [[t.q1, t.a1], [t.q2, t.a2], [t.q3, t.a3]]) dl.append(el('dt', { text: q }), el('dd', { text: a }));
  pantalla('feta-b', t.feta, '', dl, enllac(t.vesAvui, './', 'b1'));
}

// B9 sense cap repositori: el compte hi és, i l'organisme encara no.
function sense() {
  pantalla('sense-b', t.creat, '', el('p', { text: t.quanTriis }), boto(t.triaUn, 'b1', () => repos()));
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

// Qui ja té compte i encara no té organisme arriba amb ?pas=repos, des de
// l'app. Qui no té sessió torna a l'entrada.
async function reprenRepos() {
  const r = await estatNaixement();
  if (r.status === 401 || (r.status === 200 && r.j.estat === 'a_punt')) { location.replace('./'); return; }
  if (r.status === 200 && r.j.estat === 'preparant') espera();
  else if (r.status === 200 && r.j.estat === 'error') repos(errorNaixement(r.j));
  else if (r.status === 200 && r.j.estat === 'sense_repos') sense();
  else { const p = pantalla('error-b', '9xADN', ''); p.error(r.status === 0 ? t.eXarxa : t.eIntern); }
}

// Abans de res: hi ha places? No es demana ni es desa cap dada.
(async () => {
  if (new URLSearchParams(location.search).get('pas') === 'repos') { reprenRepos(); return; }
  const r = await crida('/api/alta/estat', {});
  if (r.status === 200 && r.j.altes === 'obertes') avis();
  else if (r.status === 200 && r.j.altes === 'plenes') ple(false);
  else if (r.status === 200 || r.j.error === 'altes_tancades') aturades();
  else { const p = pantalla('error-b', '9xADN', ''); p.error(comu(r, false)); }
})();
