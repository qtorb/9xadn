# 9xADN · Lliurament 14 · Privacitat de la beta oberta

23/12/2026 · Versió 0.1 · Claude (marca, UX i UI) per a l'Albert i **per al CTO** · Estat: **proposat**

L'Albert (23/12/2026): «Canvi de rumb: beta oberta el Dl 4/1, en lloc del pilot amb provadors. 50 places i només repos públics de GitHub. […] No prometis res que no estigui construït el dia 4.»

- Avís, en mòbil: [català](avis.html), [castellà](avis_es.html), [anglès](avis_en.html)
- Política: [català](politica_beta.md), [castellà](politica_beta_es.md), [anglès](beta_policy_en.md)
- [Avaluació d'impacte](avaluacio_impacte.md), per signar

El [lliurament 12](../12_privacitat_pilot/README.md), del pilot, queda substituït. L'alta és al lliurament 15.

## 1. Com està escrit

**El text només diu el que podem fer encara que l'app no hi arribi.** Demanar una còpia i esborrar-ho tot és per correu. Si el CTO confirma que una peça funciona al servidor abans del 4/1, es canvia la frase:

| Peça | Data del [doc 31](../../../tech/31_encarrec_pilot.md) | Ara diu | Si hi és el dia 4 |
|---|---|---|---|
| Baixar (P2) | 31/12 | Escriu-nos i te la farem arribar | El baixes des de l'app en un fitxer xifrat. Encara no hi ha una pàgina per obrir-lo |
| Esborrar (P3) | 3/1 | Escriu-nos i ho esborrarem | Ho esborres des de l'app. Tens 7 dies per aturar-ho |
| Avís d'obertura (P4) | 5/1 | Ho anotarem i t'escriurem | Igual. També ho veus a l'app |
| Recuperar el compte | Falten pantalles (P3, punt 8) | Potser no podràs recuperar-lo | El recuperes en 7 dies |
| Mesura de l'ús (E22) | 10/1 | No n'hi ha cap | Igual. Si s'afegeix, es demana permís i es canvia la política |

## 2. Què ha de confirmar el CTO

| Marca | Pregunta | Recomanem |
|---|---|---|
| **B1** | Valen les dates del 28/2? | Avís 14/2, últim cicle 28/2, esborrat del servidor 14/3 i cap còpia el 30/3 (el teu calendari de la [PR 157](https://github.com/qtorb/9xadn/pull/157)) |
| **B2** | Com fem arribar una còpia a qui la demana, si P2 no hi és? | El registre en text llegible, per un canal que no sigui el correu en clar. Compta com a obertura demanada |
| **B3** | Podem esborrar un compte sencer a mà, en 30 dies, si P3 no hi és? | Provar-ho un cop al servidor real abans d'obrir |
| **B4** | On s'anoten les obertures fins que hi hagi P4? | Un fitxer amb qui, quan i per què, i un correu a mà |
| **B5** | Quin és el proveïdor de correu? | L'alta en depèn: sense correu no hi ha beta |
| **B6** | Quina còpia d'OVHcloud té el servidor i on es desa? | Mirar-ho al panell. L'Albert hi té accés |
| **B7** | Amb quina credencial es llegeixen els repositoris públics? | Que no digui a GitHub qui és la persona |
| **B8** | Es podrà recuperar el compte el dia 4? | Si no hi són les pantalles, deixar la frase com està |

**Tres coses que no quadren, i que has de resoldre amb l'Albert:**

1. **El servidor està congelat del 30/12 al 12/1** per la validació ([doc 31 §1](../../../tech/31_encarrec_pilot.md)). Obrir el 4/1 vol dir desplegar-hi enmig, o fer-ho en un altre lloc.
2. **Les peticions a GitHub no arriben per a 50.** Sense credencial són 60 per hora i IP, 1.440 al dia. Amb el pressupost de 40 per cicle, 50 organismes en demanen fins a 2.000: n'hi caben 36. Cal una credencial nostra.
3. **La CTO54 demana l'auditoria abans del primer provador.** El missatge de l'Albert obre sense. Cal que quedi escrit al registre com a canvi de la CTO54.

## 3. Decisions que proposo a l'Albert

| # | Proposta | Alternativa |
|---|---|---|
| **MARCA47** | **La beta s'acaba el 28/2/2027**, la data que ja vas triar per al pilot. Des del 4/1 són vuit setmanes. No s'allarga sense preguntar-ho | Sense data, amb 30 dies d'avís. Va contra la teva condició de la CTO30.2: «que tingui data de final» |
| **MARCA48** | **Si baixar des de l'app no hi és el 4/1, s'obre igualment i la còpia es demana per correu.** Canvia l'altra condició de la CTO30.2: «que el provador pugui exportar el seu Xen en qualsevol moment» | Esperar a obrir fins que P2 funcioni al servidor |

## 4. Termes

Els del [lliurament 12 §4](../12_privacitat_pilot/README.md#4-termes-que-han-de-coincidir-a-tot-arreu), amb aquests canvis: **la beta**, no «el pilot»; **persona** o **tu**, no «provador»; **repositoris públics de GitHub**, no «projectes» ni «fonts». No es diu «segur», «privat» ni «auditat».

## Tancament

- **Recomanació:** obrir el 4/1 només si es compleixen les [set condicions](avaluacio_impacte.md#5-les-set-condicions-per-obrir).
- **Risc principal:** obrir a desconeguts sense auditoria i sense haver provat mai l'esborrat al servidor real.
- **Evidència que falta:** ningú de fora ha llegit l'avís, i no sabem què estarà desplegat el dia 4.
- **Decisió:** MARCA47 i MARCA48.
