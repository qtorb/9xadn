# 9xADN · Lliurament 13 · Pantalles del pilot

23/12/2026 · Versió 0.3 (sense «Xen» als textos, MARCA45; pantalles noves) · Claude (marca, UX i UI), **per al CTO** · Estat: **proposat**, pendent de l'OK de l'Albert

L'Albert (23/12/2026): «Abans del 30/12: textos i pantalles que falten a l'app per al pilot: exportar el Xen, esborrar compte i Xen, avís que algú ha obert el teu registre (MARCA40) i entrada del provador amb l'avís de la MARCA39. Passa-ho al CTO, no al Builder.»

- [Pantalles](pantalles.html), 25 en mòbil, amb estats i errors
- [Textos](textos.md), tots en català, amb els sis correus
- [Castellà i anglès](textos_es_en.md), traducció meva, sense revisar per cap altra persona

**CTO: això és material per als teus encàrrecs, no un encàrrec al Builder.** Respon a les pantalles que el [doc 29 del Builder](https://github.com/qtorb/9xadn/pull/143) (PR 143) espera per a P2, P3, P4 i T2.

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

**La còpia del portàtil no quadra amb dues promeses.** Es guarda 60 dies i en prometem 30. A més, fora de la validació surt en clar (`.tar.gz`, [runbook 01 §7](../../../ops/01_vps_dia0.md)): si inclou provadors, es podria llegir un registre sense cap anotació. **Recomano excloure els provadors de la còpia del portàtil.**

**Els 30 dies es compten des que la persona ho demana.** La còpia dels comptes al portàtil ja en dura 30. Si l'esborrat del servidor triga un sol dia, l'última còpia passa de termini. O s'esborra al moment, o la rotació s'escurça. La d'OVHcloud és **desconeguda**.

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

Si el compte s'esborra alhora que l'organisme és la **MARCA42**, al lliurament 12. Aquestes pantalles suposen que sí. Si fos que no, canvien C1, D1, D2 i D3.

## 4. Què demano al CTO

| Pregunta | Què recomana Marca |
|---|---|
| Qui xifra el fitxer? | El navegador. Si ho fa el servidor, E1 no pot dir «No te la podrem recuperar» sense més explicacions |
| Baixar demana contrasenya? | No, n'hi ha prou amb la sessió: la condició és «sense demanar-ho a ningú». Però s'anota al registre de seguretat i s'envia un correu, perquè una sessió robada es noti |
| Què compta com a obertura? | Tot el que deixa que una persona llegeixi el contingut: `show`, `vista`, `exporta` feta per nosaltres, obrir el fitxer o restaurar-ne una còpia. No compten el cicle, `verify` ni copiar un fitxer xifrat |
| Quan surt l'avís? | En anotar l'obertura, a l'app i per correu. Mai s'espera que l'avaria estigui arreglada |
| I si algú amb `root` se salta l'ordre? | L'app diu «cap obertura anotada», no «ningú l'ha obert». No prometem més del que podem demostrar |
| Quant val la invitació? | 14 dies, un sol ús. En obrir-la es comprova el correu, i no cal un segon correu de verificació |
| Es pot desfer l'esborrat? | No. Un termini per penedir-se vol dir guardar més temps el que algú ha demanat esborrar |
| Quant duren les anotacions d'obertura? | S'esborren amb el compte, com diu la política (lliurament 12, v0.4) |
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
- L'organisme s'atura i les sessions es tanquen al moment. La data de D3 surt del servidor, no d'un text fix.
- L'últim correu surt abans d'esborrar l'adreça.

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

- **Recomanació:** aprovar la MARCA43 i la MARCA44, i que el CTO les faci servir per escriure P2, P3 i P4.
- **Risc principal:** que un provador es quedi amb un fitxer que no pot obrir, o que un «30 dies» no sigui cert per una còpia oblidada.
- **Evidència que falta:** cap persona ha fet servir aquestes pantalles. La prova del 4–10/1 pregunta com se l'emporten, i hi podria entrar E1.
- **Decisió concreta:** MARCA43 i MARCA44, per a l'Albert.
