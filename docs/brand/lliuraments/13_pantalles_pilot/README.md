# 9xADN · Lliurament 13 · Pantalles del pilot

23/12/2026 · Versió 0.4 (resposta del CTO) · Claude (marca, UX i UI), **per al CTO** · Estat: **proposat**, pendent de l'OK de l'Albert

> **La beta oberta substitueix el pilot** (Albert, 23/12/2026). Mana el [lliurament 15](../15_alta_beta/README.md). D'aquí continuen valent C1, D, E, O i R, amb els canvis que hi diu. P1–P6 ja no es fan servir, D2, D4, D6, R1 i R2 canvien amb l'alta curta (lliurament 15, §1), i F, T i O5 són per després d'obrir.

L'Albert (23/12/2026): «Abans del 30/12: textos i pantalles que falten a l'app per al pilot: exportar el Xen, esborrar compte i Xen, avís que algú ha obert el teu registre (MARCA40) i entrada del provador amb l'avís de la MARCA39. Passa-ho al CTO, no al Builder.»

- [Pantalles](pantalles.html), 33 en mòbil, amb estats i errors
- [Textos](textos.md), tots en català, amb els sis correus nous i els onze del compte que ja s'envien
- [Castellà i anglès](textos_es_en.md), traducció meva, sense revisar per cap altra persona

**CTO: això és material per als teus encàrrecs, no un encàrrec al Builder.** Respon a les pantalles que el [doc 29 del Builder](https://github.com/qtorb/9xadn/pull/143) (PR 143) espera per a P2, P3, P4 i T2.

**Canvis de la v0.4**, després de la resposta del CTO a Marca (23/12/2026) i de l'[encàrrec del pilot](../../../tech/31_encarrec_pilot.md) (doc 31):

| Què | D'on ve | Estat |
|---|---|---|
| 7 dies per aturar l'esborrat (D1–D6). La v0.3 deia que no es podia desfer | Doc 31, P3 | Criteri del CTO; l'Albert el pot canviar |
| El compte s'esborra sempre amb l'organisme | Doc 31, P3: Albert, 23/12, 07:31 UTC | Decidit. Tanca la MARCA42 (PR 149) |
| E1 diu que es poden perdre fins a uns 7 dies de registre | Resposta del CTO, C4 | Falta confirmar quina còpia té el VPS |
| R1–R5, els enllaços dels correus del compte, i els seus textos | Doc 31, P3.8; BUILDER210 | Proposat |
| O5, una lectura que no s'havia anotat | Doc 31, P4.5 | Proposat |
| Els correus de final del pilot passen al lliurament 12 | PR 149 | Una sola versió |

**Afegit a la v0.3**, després que l'Albert demanés avançar («que no quedi res parat», 23/12/2026):

| Bloc | Es basa en | Estat |
|---|---|---|
| F1–F3 · Obrir el fitxer | MARCA44 | **Hipòtesi.** No s'ha de construir fins que l'Albert l'aprovi |
| X1–X2 · Final del pilot | MARCA41 | Text a punt; les **dates** no estan aprovades |
| T1–T2 · Xifres d'ús | MARCA10 | Regla aprovada; pantalles proposades |

## 1. Què hi ha avui i què falta

Llegit al codi de `main` (40289ad) el 23/12/2026. No he executat res.

| Bloc | Comprovat avui | Falta |
|---|---|---|
| Entrada | `xen-id alta` crea un sol compte, al servidor (BUILDER205). No hi ha alta pública | Invitació, alta des de l'app i registre de quina versió de l'avís s'ha llegit |
| Baixar l'organisme | La `.9x` existeix: `xen-run exporta` i `importa`, al servidor. `ninex.mjs` ja la sap crear i obrir al navegador (BUILDER160) | Ordre al motor, ruta i pantalla. La prova de migració amb el Xen real és del 26–28/12 |
| Esborrar | Res: `identitat/` no té cap cas d'ús d'esborrar | Tot, i que els terminis siguin certs |
| Obertures | Res: qui administra pot llegir el registre sense deixar rastre | L'ordre única que anota, l'avís a l'app i el correu |

## 2. El que he trobat i cal resoldre

**Un provador es podria baixar l'organisme i no poder-lo obrir.** La `.9x` va xifrada i només l'obre `xen-run`. El repositori és privat i la llicència està pendent, així que el provador no té el programa. La promesa «te'l pots endur» seria certa a mitges. Vegeu la MARCA44.

**Resolt el 23/12: la còpia del portàtil.** Hi hauria dut dades de provadors durant 60 dies. L'Albert ha decidit que no n'hi vagi cap i que cap còpia no passi de 30 dies (doc 31). Falta construir-ho, i confirmar la rotació d'OVHcloud.

**El correu «esborrat fet» surt el dia 7, i les còpies xifrades duren més.** Per això no diu que ja les hem esborrat: diu quin dia caduquen.

**Qui atura un esborrat des del correu pot tenir algú a dins.** Per demanar-lo calia la contrasenya i un codi. D6 tanca totes les sessions i demana una contrasenya nova.

**L'app d'avui encara diu «Xen».** La MARCA45 el treu de tot el que és públic, i a `web/xen/` n'hi ha que un provador veuria:

| Avui | Proposta |
|---|---|
| Entra al teu Xen | Entra a 9xADN |
| El teu Xen (títol i capçalera) | El teu organisme |
| El teu Xen està en pausa | El teu organisme està en pausa |
| El Xen està fent el cicle. | L'organisme està fent el cicle. |

Els noms del codi no canvien. El fitxer baixat es diu `9xadn-AAAA-MM-DD.9x`, no `xen-…`, perquè el provador el veu.

## 3. Decisions que proposo a l'Albert

| # | Proposta | Alternativa i per què no |
|---|---|---|
| **MARCA43** | **Una pantalla «Compte»**, a la capçalera, en lloc de «Surt». Hi viuen baixar, obertures, avís, política, sortir i esborrar. Avui i Agenda no canvien | Una tercera pestanya: donaria a la gestió el mateix pes que a les troballes |
| **MARCA44** | **Cap provador entra fins que pugui obrir el seu fitxer sense nosaltres.** Proposta: una pàgina de 9xADN que obre la `.9x` al mateix navegador, amb la frase, i ensenya el registre en text. No envia res | Donar-li `xen-run`: és una eina de terminal i depèn de la llicència. Baixar-lo sense xifrar: més fàcil d'obrir, però qualsevol que trobi el fitxer el llegeix |

## 4. Què demano al CTO

| Pregunta | Què recomana Marca |
|---|---|
| Baixar demana contrasenya? | No, n'hi ha prou amb la sessió: la condició és «sense demanar-ho a ningú». Però cada baixada s'anota al registre de seguretat i s'envia un correu, perquè una sessió robada es noti. Com a màxim un correu al dia, encara que es baixi més vegades (CTO, 23/12/2026) |
| Què compta com a obertura? | Tot el que deixa que una persona llegeixi el contingut: `show`, `vista`, `exporta` feta per nosaltres, obrir el fitxer o restaurar-ne una còpia. No compten el cicle, `verify` ni copiar un fitxer xifrat |
| Quan surt l'avís? | En anotar l'obertura, a l'app i per correu. Mai s'espera que l'avaria estigui arreglada |
| I si algú amb `root` se salta l'ordre? | L'app diu «cap obertura anotada», no «ningú l'ha obert». No prometem més del que podem demostrar |
| Quant val la invitació? | 14 dies, un sol ús, com la CTO59 v2 (PR 145). El camp de P2 continua pendent fins que l'Albert l'aprovi |
| Quan es retira l'accés a les fonts? | El dia 7, amb la resta. El dia 0 es deixa de fer servir, però es guarda: si s'esborrés, aturar-ho no ho tornaria tot al seu lloc |
| Com queda l'organisme si s'atura l'esborrat? | En pausa. El torna a engegar la persona, quan ha canviat la contrasenya |
| I si algú toca «Esborra-ho tot ara» (X2) l'última setmana? | S'esborra amb tots, en acabar el 28/3, sense esperar els 7 dies. Si no, les còpies podrien passar del 13/4 |
| L'enllaç d'un correu fa l'acció en obrir-se? | No, només quan es toca el botó. Hi ha serveis de correu que obren els enllaços sols |
| On va la pregunta de les xifres d'ús? | A la posada en marxa, després de crear el compte. Mai barrejada amb l'avís: són dos consentiments diferents |
| Els noms del catàleg es veuen a T2? | Sí, literals. Per això `naixement` i `neix` no hi haurien de sortir (MARCA27): proposo `posada_en_marxa` |

**Calendari:** res d'això toca Avui ni Agenda del Xen #1 durant la validació (30/12–12/1). El fitxer porta el mode de cada cicle: si l'Albert se'l baixés abans del 13/1, trencaria la prova a cegues.

## 5. Criteris d'acceptació

**Entrada**
- Cap camp demana dades abans de «Ho he llegit, continua». Es desa la versió de l'avís i la data.
- «Ara no» no crea res. Un enllaç caducat i un d'usat ensenyen el mateix (P6).
- «Continua» de P3 demana la casella d'edat. «Acaba» de P5 demana la dels codis.

**Baixar**
- Funciona amb l'organisme en pausa i no hi canvia res.
- La frase no surt del navegador ni es queda a la pàgina.
- El fitxer baixat s'obre amb `xen-run importa` i dona la mateixa versió del registre.

**Esborrar**
- Demana contrasenya i codi. Amb un error, no s'esborra res i es diu.
- L'organisme s'atura i les sessions es tanquen al moment. Les dates de D3 i D5 surten del servidor, no d'un text fix.
- Durant els 7 dies només es pot baixar, aturar l'esborrat o sortir. Qualsevol altra ruta porta a D5.
- Aturar-lo des de D6 no demana entrar, tanca totes les sessions i deixa l'organisme en pausa.
- El correu «esborrat fet» surt abans d'esborrar l'adreça i porta la data en què caduquen les còpies.

**Enllaços dels correus**
- R1 respon igual si l'adreça té compte o no.
- El testimoni surt de la barra d'adreces abans de fer cap petició. Un enllaç caducat, usat o inventat ensenya sempre R5.

**Obertures**
- Sense motiu escrit, el registre no s'obre.
- La targeta d'Avui es queda fins a «Entesos» o «Mira-ho», també en una altra sessió.
- El correu i la targeta no diuen res del contingut.

**Obrir el fitxer** (si s'aprova la MARCA44)
- Funciona sense compte i amb la xarxa tallada un cop carregada la pàgina.
- Tot el que ve del fitxer es mostra com a text, mai com a HTML: els títols vénen de tercers.

**Final del pilot i xifres**
- Les dates surten d'un sol lloc al servidor. Baixar funciona fins a l'últim minut del 28/3.
- Sense un sí, no s'envia res. Apagar l'interruptor buida la cua.

**Accessibilitat**
- Botons i files de 44 px o més, camps de 16 px, focus visible en turquesa.
- Els errors s'anuncien (`role="alert"`) i diuen què ha passat, no només amb color. El vermell no es fa servir.
- El turquesa no és mai color de text. En obrir una pantalla, el focus va al títol.

## 6. Què no hi ha

- **Què mirarà l'organisme d'un provador.** Està ajornat (CTO55), i per això P5 acaba a «posada en marxa» sense dibuixar-la.
- **Posar el fitxer un altre cop en marxa.** Les pantalles no prometen que es pugui fer.

## Tancament

- **Recomanació:** aprovar la MARCA43 i la MARCA44. El CTO hi està d'acord amb el disseny de la MARCA44, però encara no està encarregada.
- **Risc principal:** que un provador es quedi amb un fitxer que no pot obrir, o que un «30 dies» no sigui cert per una còpia oblidada.
- **Evidència que falta:** cap persona ha fet servir aquestes pantalles. La prova del 4–10/1 pregunta com se l'emporten, i hi podria entrar E1.
- **Decisió concreta:** MARCA43 i MARCA44, per a l'Albert.
