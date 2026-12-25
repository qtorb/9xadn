# 01 · Direcció

23/12/2026. Les paraules de l'Albert van entre cometes, amb l'hora de Madrid del 23/12 si no es diu res més.

## La visió, amb les seves paraules

- «Hay que ser más contundente con la propuesta para que 9xADN sea el sitio donde puedes crear, activar y gestionar tu organismo "autónomo"»: als teus dispositius, al teu núvol i, per a algunes tasques, amb un model de llenguatge.
- «Autónomo, con tu permiso.»
- «Vull producte real, de l'organisme, sense fake.»
- De la beta, a les 13:06: «es muy incompleto: ¿mis dispositivos, nube...?»
- A les 18:09: no li queda clar com s'avalua si l'organisme «s'ha expandit, ha crescut, s'autoreplica», ni amb quins KPI.

**El que en trec (lectura meva):** la beta de GitHub és el primer pas, no el producte sencer. L'Albert vol un organisme que visqui on ell digui, que miri més coses seves i que actuï quan ell ho aprova. I vol que es vegi: una app «visual, intuïtiva, fàcil i elegant» és per a ell el que ha de diferenciar 9xADN.

## Com es treballa amb l'Albert

- **Curt, amb el resultat primer.** Sense sigles, números de PR ni argot si no li calen.
- **Una sola llista de peticions, un sol cop.** Repetir preguntes és el que més l'ha molestat. Abans de demanar, mira si ja ho va respondre.
- **Decideix tu el que es pugui desfer** i digues què has fet. A les 12:46: «som una startup i estem explorant, deixa de posar pals a la roda».
- **Dibuixa abans de construir.** Una proposta, amb captures. Una llista de text no val.
- **Simplicitat per a qui ho fa servir.** De l'alta: «només correu i contrasenya».
- **No li parlis d'autenticació, de servidors ni de tokens.** Resol-ho amb el CTO.
- **No li prometis hores.** Digues què falta. Les estimacions d'aquests dies han fallat gairebé totes.
- **És directe.** Una frase seva pot canviar el pla sencer: llegeix-la, digues com l'has entesa i continua.

Temes tancats, que no s'han de tornar a obrir: `notify@` és un àlies; l'OVHcloud està resolt; l'avís «viu al nostre servidor i el podem llegir» no torna a l'alta (queda a la política de privacitat); les dates de la beta estan acceptades.

## Què és l'organisme avui, sense adornar-ho

| Sí | No |
|---|---|
| Llegeix d'1 a 3 repositoris públics: tots el primer dia, després un cada dia | No creix ni s'expandeix pel seu compte |
| Té quatre detectors fixos: proves que fallen fa 1 dia o més; avís de dependència de 2 dies; una issue que cita un fitxer canviat fa 7 dies; una PR aturada 7 dies | No aprèn a detectar coses noves |
| Proposa com a molt 3 coses per cicle | No es replica |
| Recorda el que ha vist i el que li respons | No té objectius |
| «Sí» i «Soroll» canvien una mica què mira primer | No actua: el «Sí» obre GitHub amb un text preparat, i l'envies tu |

En una revisió de GTM, 13 de 14 repositoris petits van acabar en «res per proposar». És el risc de producte més gran: algú s'hi apunta i no hi veu res.

Detall: [doc 54](../builder/54_avui_real.md) i la pàgina [«Abast de l'organisme»](https://claude.ai/artifact/CCxQv4bbAuSfthrhnvMkf2), privada de l'Albert.

## Decisions en vigor

El registre és [`docs/brand/03_Registre_decisions.md`](../brand/03_Registre_decisions.md). Mana sobre aquest resum.

| Tema | Decisió | On |
|---|---|---|
| Límit de fons | Mai sobre els comptes de la persona, mai propagació | MARCA24 |
| Missatge | «Posa en marxa el teu propi organisme digital.» · «Autònom, amb el teu permís.» | MARCA53 |
| Nom | En públic, «organisme» i 9xADN. «Xen» només a dins | MARCA45, MARCA46 |
| Beta amb compte | 50 places, repositoris públics, sense model extern | CTO55 v2, BETA-AVUI |
| Entrada | Correu, contrasenya i codi per correu. L'app de codis és opcional | [doc 53](../builder/53_alta_curta.md) |
| Dates | Avís 14/2, final 28/2, esborrat 14/3, cap còpia després del 30/3/2027 | MARCA47 |
| Disseny d'Avui | «Empremta», amb Gràfic i Fitxes exportables a PDF i CSV | MARCA55 i MARCA56, a la PR 238 |
| Comunicació | Cap fins que l'Albert hagi provat bé la beta. La web continua anunciant la beta al navegador | GTM23 |
| Auditoria externa | No és condició per obrir. Risc assumit | CTO54 bis |
| Organisme a casa | Mirar una carpeta que tries i copiar fitxers amb un sí cada vegada. No esborra, no mou i no sobreescriu | CASA2 i CASA3, a la PR 211 |
| Permís del CTO | Pot etiquetar, fusionar i publicar el que és d'obrir la beta. **S'acaba quan la beta amb compte sigui oberta** | PERMIS-CTO |

## Decisions obertes

| Què | Qui | Recomanació |
|---|---|---|
| Obrir les altes amb rc2 i acceptar els riscos del document 35 | Albert, per escrit | Sí, si l'ha provada al mòbil i el revisor ha signat |
| Pantalla «Com va» | Albert | Sí, la següent. Respon la seva pregunta amb xifres de veritat |
| Un objectiu per projecte | Albert | Sí, just després |
| Llegir tots els projectes cada dia | Albert | Sí. Canvia una agenda que ell va aprovar, i hi cap |
| Rèplica | Albert | Encara no: primer que sigui útil un de sol |
| Llicència AGPL-3.0 per al codi (CTO72) | Albert | Decidir-la abans de repartir cap programa |
| Organisme que descobreix i actua (PR 187) | Albert i CTO | No fusionar-la com està: xoca amb la MARCA24 |

## Què ha anat malament i per què

1. **Es va construir, assajar i instal·lar una alta que l'Albert no havia vist.** Demanava un QR i deu codis de recuperació. La va rebutjar al primer intent i va costar una tarda. Es va tractar com un requisit de seguretat i ningú no li va ensenyar una captura.
2. **La primera pantalla Avui era una llista de text.** «Simplona i vulgar». El motor anava per davant i el disseny va arribar al final.
3. **La data d'obertura va canviar cinc vegades:** 4/1, 28/12, avui, 24/12 i avui un altre cop. Cada canvi va deixar textos, PR i missatges vells.
4. **Li vam demanar coses ja respostes o ja fetes.** Diversos xats li parlaven alhora i cap no tenia la llista sencera.
5. **Feina duplicada i encreuada** entre projectes: qui feia la B7, la S28 començada dues vegades.
6. **Les estimacions no s'han complert.** Comptaven el codi i no la revisió, l'assaig ni els arranjaments.
7. **Tot està provat amb màquines, res amb persones.** Falten un mòbil real, Safari i algú que no sigui l'Albert.

## Riscos, per ordre

1. **Que l'organisme no trobi res** i la gent no torni. Es mira el primer dia amb les places obertes.
2. **Que falli l'esborrat de comptes** dins del termini promès. Dates a [02](02_estat.md#dates-que-no-es-poden-passar).
3. **Que es perdi el servidor.** Les còpies dels organismes de la gent són al mateix servidor. Fora només hi ha la còpia automàtica del proveïdor, setmanal i una de sola. La que hi ha és del 21/12 i no porta cap compte: fins a la següent, no hi ha cap camí enrere ([05](05_configuracio_i_servidor.md#còpies)).
4. **Tot depèn de l'Albert:** instal·lar demana el seu ordinador i el seu doble clic.
5. **Que un document vell mani.** [AGENTS.md](../../AGENTS.md), [README.md](../../README.md) i [docs/rols](../rols/README.md) descriuen etapes anteriors ([03](03_codi.md#documents-que-enganyen)).
