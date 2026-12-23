# GTM · 12 · Les tres xifres de la beta: altes, retorns i sís

23/12/2026 · GTM (Claude) · Estat: **GTM18 aprovada** (comptar tothom i dir-ho a l'avís, 23/12/2026). Les definicions i l'encàrrec són proposta de GTM. Encàrrec de l'Albert (23/12/2026): «Compta tres coses des del primer dia: altes, persones que tornen el dia 7, i troballes a què diuen sí.»

Base: decisió BETA-4-1 ([PR 160](https://github.com/qtorb/9xadn/pull/160)), [doc 24](../tech/24_telemetria.md), l'encàrrec de la beta (doc 33, [PR 157](https://github.com/qtorb/9xadn/pull/157)), el [doc 31](../tech/31_encarrec_pilot.md) i el codi de `main` al commit `e267efc`.

## 0. En poques paraules

- **Dues de les tres xifres ja es poden treure del que es desa:** les altes i els sís. **El retorn del dia 7, no:** l'app només guarda l'últim ús de cada sessió i el sobreescriu.
- **Calen quatre canvis petits** (§3). No porten galetes noves, ni Umami, ni cap servei nou.
- **No és un setè punt per obrir.** Convé que el que toca comptes vagi dins de les peces B3 i B6 del doc 33, i la resta pot arribar després d'obrir. La primera dada que es perdria és del **dl 11/1 a les 00:00 UTC**, set dies després d'obrir. Si s'obre abans del 4/1, el límit s'avança igual.
- **La primera xifra de retorn surt el dt 12/1,** quan s'ha acabat el dia 7 dels qui van entrar el 4/1.
- **Es compta tothom i es diu a l'avís (GTM18, aprovada, §4).** L'esborrany de la política encara diu que l'ús només es compta amb un interruptor activat, i Marca l'ha de canviar abans d'obrir.

## 1. Què és cada xifra

Els dies són dies UTC, com al registre de l'organisme. El dia de l'alta és el **dia 0**.

| Xifra | Compta | No compta |
|---|---|---|
| **Altes** | Un compte que ha acabat l'alta: correu verificat, contrasenya i primer codi del segon factor acceptat (B3, punt 4). No cal que ja hagi triat repos | Altes a mitges, llista d'espera i visites. Dues adreces de la mateixa persona són dues altes |
| **Tornen el dia 7** | Un compte que obre l'app amb la sessió iniciada durant el **dia 7 exacte**. Una vegada com a màxim | El cicle diari, obrir un correu, una entrada fallida, i entrar-hi quan l'esborrat ja està demanat |
| **Sís** | Una troballa amb la resposta `si`. Cada troballa admet una sola resposta | «No» (`no_ara`), `soroll`, les que no tenen resposta i el botó «Fet» |

**Com es llegeixen**

- **Retorn:** «tornen X de Y», on Y són només les altes que ja han acabat el dia 7. Qui va entrar fa tres dies encara no hi és.
- **Sís:** «X sís de Z troballes, de P persones». Sense el nombre de persones, una de sola podria fer tota la xifra.
- **Un sí és una intenció, no una feina feta.** En prémer «Sí», l'app obre GitHub amb l'issue omplert, i la persona pot no desar-lo. A les troballes que porten un encàrrec per copiar, el botó és «Copia l'encàrrec», i l'app també ho desa com a `si` (`web/xen/xen.js`). Compten igual, perquè al registre són la mateixa resposta.
- **Cap percentatge amb menys de 20 altes a Y** (GTM13, MARCA12).

**Per què el dia 7 exacte.** És el que demana l'encàrrec, i 4/1 i 11/1 són tots dos dilluns. En contra: qui torna el dia 6 o el 8 no hi surt, i amb 50 places la xifra serà petita.

**Qui no compta mai:** el compte de l'Albert i el Xen #1, i els comptes de prova, inclòs el de l'assaig del 2/1.

## 2. Què es desa avui

| Xifra | Avui a `main` | Es pot recuperar després? |
|---|---|---|
| Altes | `Compte` no té data d'alta. El registre de seguretat apunta `alta` amb l'hora i la referència del compte (`identitat/servei.go`, `Alta`) | Sí, mentre l'entrada existeixi: 90 dies segons el doc 31 |
| Dia 7 | `Sessio.Usada` és l'últim ús i se sobreescriu. Una sessió dura fins a 30 dies, i per això qui torna no ha de tornar a entrar i no deixa cap entrada nova | **No** |
| Sís | Cada `proposta` i cada `resposta` és al registre de l'organisme, amb el dia (`projectes/types.go`) | Sí, **fins que s'esborra l'organisme** |

## 3. Encàrrec per al CTO

```
Tres xifres de la beta (docs/gtm/12_xifres_beta.md). No és un setè punt per obrir.
GTM18 aprovada per l'Albert el 23/12: es compta tothom. No es desplega fins que l'avís
i la política de la beta portin el text del §4.

DINS DE B3 I B6, si hi cap. Límit: al VPS 7 dies després d'obrir
(dl 11/1, 00:00 UTC, si s'obre el 4/1).

1. B3 · xen-id, tres camps nous a Compte (és JSON: no cal migrar la base):
   - Alta: dia UTC, escrit a la mateixa transacció que fa néixer el compte (B3, punt 4).
     Un compte amb Alta = 0 no compta mai. Així el de l'Albert ja queda fora.
   - Torna7: cert si hi ha una petició amb sessió vàlida el dia Alta + 7.
     S'ha de marcar a perSessio I a obreSessio. Si només es fa a perSessio dins de la
     condició de sessioToc, es pot perdre qui entra el dia 7: la sessió nova ja té
     Usada = ara. No es marca si l'esborrat està demanat.
   - NoCompta: el posa una ordre de root (xen-id no-compta --correu A) i esborra Torna7.
     Serveix per als comptes de prova i per a qui s'hi oposi.
2. B6 · ABANS de buidar la plaça, la tasca de root suma els enters d'aquell compte a un
   fitxer de totals (0600). Hi van només sumes: altes, altes amb el dia 7 passat, tornen
   el dia 7, troballes, sís i persones amb algun sí. Cap referència, plaça, data ni adreça.
   Qui esborra abans del dia 7 hi entra com a alta que no ha tornat. Si la tasca es talla
   i es repeteix, no pot sumar dues vegades. NoCompta no suma res.
   Val igual per a l'esborrat general del final de la beta (14/3).

EL PUNT 3, AMB EL 2. EL 4 POT VENIR DESPRÉS D'OBRIR, abans del dt 12/1.

3. El xen-run de la beta, una ordre de només lectura que escriu quatre enters i res més:
   troballes, si, no_ara i soroll. L'executa l'usuari de cada plaça. Cap títol, repo ni
   XenID. El binari del Xen #1 no es toca i allà no s'executa. No és una «obertura»
   (doc 31, P4, punt 4): cal afegir-la al que no ho és, al costat de verify.
4. Una ordre de root que ajunta comptes vius i totals i escriu el text del §5. Un
   temporitzador l'envia per correu a l'Albert des de la bústia de la beta.
   Si l'enviament no hi cap a temps, n'hi ha prou amb l'ordre.

Fet vol dir, amb rellotge fals:
- entrar el dia 7 amb sessió nova, i obrir l'app el dia 7 amb la sessió del dia 0: compten;
- obrir-la els dies 6 i 8, i tenir només el cicle diari: no compten;
- deu obertures el dia 7 compten com una;
- esborrar un compte amb 2 sís no canvia cap total, i res del fitxer diu de qui eren;
- un compte amb NoCompta no surt enlloc, ni viu ni esborrat;
- el registre de l'organisme queda igual byte a byte després de comptar.
```

**Si el punt 1 no arriba a temps:** les altes es treuen del registre de seguretat i els sís, dels organismes vius. Només es perd el retorn dels qui van entrar primer, que són els d'Hacker News i de la llista d'espera.

**Si el punt 2 no arriba a temps:** quan algú esborra el compte, l'alta encara és al registre de seguretat, però els seus sís desapareixen i el total baixa. Amb els 7 dies d'espera del doc 31, el primer esborrat real tampoc no arriba abans de l'11/1.

## 4. Privacitat: es compta tothom i es diu (GTM18, aprovada el 23/12/2026)

**Decisió de l'Albert:** «tothom», a la pregunta de si comptem tothom i ho diem clarament a l'avís, o només qui doni permís. Se li va dir que no es demana permís a cadascú, que qui no hi vulgui ser ens escriu i el traiem, i que cap advocat ho ha revisat.

**La política publicada no ho cobreix.** La de 9xadn.com només parla del web i de la llista d'espera. L'[esborrany de la política del pilot](../brand/lliuraments/12_privacitat_pilot/politica_pilot.md) sí que parla de l'app, però diu que l'ús es compta «si actives l'interruptor». És la MARCA10. Les altes i els sís es treuen de dades que el servei ja necessita, però comptar-los és un ús nou i també s'ha de dir.

| Opció | A favor | En contra |
|---|---|---|
| **A · Comptar tothom, dir-ho a l'avís i treure qui ho demani** | Tres xifres completes. Només dues dades noves per persona: el dia de l'alta i si va tornar el dia 7 | Canvia la MARCA10 per a aquestes xifres. La base passa de consentiment a interès legítim, i cap advocat ho ha revisat |
| B · Només qui activi un interruptor | Manté la MARCA10 tal com és | L'interruptor no està construït. Amb 50 places, pocs diran que sí i no representaran la resta |
| C · Només les altes | Res a canviar a l'app | No respon dues de les tres preguntes |

**Triada: A.** La MARCA10 no canvia per a la resta de la telemetria (E22): allà l'interruptor continua apagat fins al sí.

**Encàrrec per a Marca**

```
GTM18, aprovada per l'Albert el 23/12: a la beta es compten altes, retorns del dia 7 i sís
de tothom, sense interruptor, i es diu a l'avís. Cal abans d'obrir el 4/1:
1. Política de la beta (ca, es, en): posa-hi el text de docs/gtm/12_xifres_beta.md §4, en
   lloc de la fila «Comptar com es fa servir l'app, si actives l'interruptor». Base legal:
   interès legítim. L'interruptor torna al text quan hi hagi la resta de la telemetria.
2. «Fins quan»: el dia de l'alta i la marca del dia 7 s'esborren amb el compte. Els totals es
   queden, sense res que digui de qui eren.
3. Avís que es llegeix abans de l'alta: una frase, per exemple «Comptem quanta gent s'hi
   apunta, quanta torna el dia 7 i a quantes troballes diu que sí. Si no hi vols ser,
   escriu-nos.»
4. Avaluació d'impacte i registre d'activitats: el mateix, amb la base legal nova i la manera
   d'oposar-s'hi.
Pots canviar la redacció, però no el que promet.
```

**Text per a la política:**

> **ca** · Comptem tres xifres de tota la beta: quantes persones s'hi apunten, quantes tornen el dia 7 i a quantes troballes diuen que sí. Les calcula el nostre servidor amb el teu compte i el registre del teu organisme, sense galetes noves ni eines de tercers. Nosaltres només en veiem els totals. La base legal és el nostre interès legítim a saber si la beta serveix. Si no hi vols ser, escriu a hola@9xadn.com i te'n traurem. Si esborres el compte, els totals es queden, sense res que digui qui ets.

> **es** · Contamos tres cifras de toda la beta: cuántas personas se apuntan, cuántas vuelven el día 7 y a cuántos hallazgos dicen que sí. Las calcula nuestro servidor con tu cuenta y el registro de tu organismo, sin cookies nuevas ni herramientas de terceros. Nosotros solo vemos los totales. La base legal es nuestro interés legítimo en saber si la beta sirve. Si no quieres estar, escribe a hola@9xadn.com y te sacaremos. Si borras la cuenta, los totales se quedan, sin nada que diga quién eres.

> **en** · We count three figures for the whole beta: how many people sign up, how many come back on day 7, and how many findings they say yes to. Our server works them out from your account and your organism's log, with no new cookies and no third-party tools. We only see the totals. The legal basis is our legitimate interest in knowing whether the beta is useful. If you don't want to be included, write to hola@9xadn.com and we will take you out. If you delete your account, the totals stay, with nothing that says who you are.

«Només en veiem els totals» descriu què ensenya l'ordre. Qui administra el servidor continua podent llegir el registre, i l'avís ja ho diu.

## 5. On ho veu l'Albert

Un correu a les 9:00 (hora de Madrid), **cada dia fins al dg 24/1 i després cada dilluns** fins que s'acabi la beta (28/2). Les xifres són acumulades fins a les 24:00 UTC del dia abans. Exemple amb **números inventats**:

```
Beta de 9xADN · fins al 14/1

Altes: 31 (29 places ocupades de 50)
Tornen el dia 7: 6 de 22 (9 encara no hi han arribat)
Sís: 14 de 88 troballes, de 9 persones

Comptes esborrats, ja inclosos a dalt: 2
```

No hi ha cap tauler ni cap pàgina pública. Si l'Albert vol publicar alguna xifra, es decideix a part.

## 6. Què no diran aquestes xifres

- **D'on ve cada alta.** Hacker News i el correu «ja pots entrar» surten el mateix dia, i no es podran separar. L'encàrrec no ho demana, i la GTM13 diu que no es desa l'origen de cada persona. Si es vol saber, cal un comptador per canal, separat dels comptes i funcionant des del 4/1, perquè després no es pot recuperar.
- **Si la beta agrada o no.** Amb 50 places, són recomptes per decidir amb qui parlar i què mirar.
