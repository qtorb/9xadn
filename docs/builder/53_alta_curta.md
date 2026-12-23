# 53 · L'alta curta: correu, contrasenya i un codi del correu

23/12/2026 · CTO (Claude) · Decisió d'Albert, 23/12 15:16 UTC: «Només correu i contrasenya». L'app de codis (TOTP) és opcional. Substitueix el TOTP obligatori de la B3.

## Qui fa què

- **Servidor (`identitat/`, `cmd/xen-id/`, `adapter/correu/`) i les seves proves:** fil de l'Advisor que va fer l'esborrat, a partir del que ja hi ha en aquesta branca.
- **Pantalles (`web/xen/`) i proves de navegador:** fil de l'Advisor de l'alta.
- **Revisió:** el CTO, que posa l'etiqueta, i el revisor independent.

Les condicions del revisor manen: [les vuit](https://github.com/qtorb/9xadn/issues/167#issuecomment-7997911393) i [els nou punts sobre aquest contracte](https://github.com/qtorb/9xadn/issues/167#issuecomment-7997935263).

## Contracte

**El mode és explícit.** `Compte.Segon = "correu"` s'escriu en néixer el compte. Amb TOTP, el mode és `totp`. Sense TOTP ni aquest camp, o amb una plaça que no és `b01`–`b50`, no s'entra. Un compte amb TOTP **mai** rep ni accepta un codi del correu.

**El codi del correu:** 6 xifres, 10 minuts, 5 intents, un sol ús, lligat al repte de l'entrada o a la sessió que l'ha demanat. 5 per hora i 15 al dia per compte, a part dels correus de l'alta. **I 60 per hora entre tots els comptes**, sumant `codi_entrada` i `codi_totp` (hora de rellotge, com `altaCorreusHora`). Amb els 60 de l'alta fan 120, per sota dels 200 aproximats d'OVHcloud, i en queden 80 per als restabliments i els avisos. En arribar-hi: `espera` fins a l'hora següent, l'últim codi enviat continua valent, una sola línia al registre de seguretat i un sol avís a l'operador (`cfg.Alerta`) per hora, i no tanca les altes. No compta els correus de restabliment. Només ho veu qui ja ha posat bé la contrasenya, i qui entra amb l'app de codis no en depèn. El comptador és en memòria: reiniciar `xen-id` el posa a zero, com el de l'alta. Un codi d'alta, un d'entrada i un per activar el TOTP no serveixen l'un per l'altre. 10 errors en una hora, 15 minuts de bloqueig.

| Ruta | Canvi |
|---|---|
| `POST /api/alta` | Mateixos camps. `major` és cert quan es prem el botó, que té la línia dels 18 anys al costat. `avis` val ara `politica-0.5`, la versió de la política vigent (PR 233): el compte desa quan es van declarar els 18 anys i quina política hi havia, no cap avís llegit |
| `POST /api/alta/codi` `{codi, contrasenya}` | Amb el codi bo **neix el compte**, en mode correu: posa la galeta de sessió, treu la de l'alta i respon `{"ok":true}`. Ja no torna `totp`. Mateixos errors, i `espera` amb 3 comptes nous per xarxa i dia (S19) |
| `POST /api/alta/totp` | **Desapareix** |
| `POST /api/entrada` | Respon `{"repte":…, "segon":"totp"\|"correu"}`. Amb `correu`, el codi ja ha sortit. Un altre codi: es repeteix la crida, amb un repte nou. Sense més codis: `espera`, i l'últim enviat continua valent |
| `POST /api/entrada/segon` `{repte, codi}` | Igual |
| `GET /api/estat` | Hi afegeix `"Segon":"totp"\|"correu"` |
| `POST /api/contrasenya`, `POST /api/esborrat` | En mode correu, `codi` es deixa buit: sessió i contrasenya, amb límit d'intents i avís. Amb TOTP, igual que ara |
| `POST /api/codi` `{}`, **nova**, amb sessió | Només en mode correu i només per activar el TOTP: envia el codi. `{"ok":true}`; `espera`; `estat` si hi ha TOTP |
| `POST /api/totp` `{contrasenya, codi}` | En mode correu, `codi` és el de `/api/codi` |
| `POST /api/totp/confirma` `{codi}` | Respon `{"codis":[…]}`: els 10 si el compte no tenia TOTP, buit si només canvia d'app. Tanca totes les sessions i anul·la reptes, codis i enllaços |
| `POST /api/totp/treu` `{contrasenya, codi}`, **nova** | Torna al mode correu, amb el TOTP o un codi de recuperació. Mai fora de `b01`–`b50` |
| `POST /api/codis` | Només amb TOTP; sense, `estat` |
| `POST /api/restabliment/fi` `{testimoni, codi, nova}` | En mode correu n'hi ha prou amb l'enllaç, també amb el compte bloquejat. Ho decideix el compte, no l'enllaç. No obre sessió |
| `POST /api/recuperacio` | En mode correu envia l'enllaç de contrasenya nova i gasta el seu límit. Mateixa resposta |

**Enllaç nou:** `/#contrasenya=TESTIMONI`, el del correu `restabliment_correu`. `/#restabliment=TESTIMONI` és el de sempre.

**Correus nous** (`adapter/correu/smtp`): `codi_entrada`, `codi_totp` (variable `codi`) i `restabliment_correu` (variable `testimoni`). El codi va al cos i no a l'assumpte. El text diu que no demanarem mai el codi i què cal fer si no l'has demanat.

## Pantalles

1. **Alta, tres passos:** 1 correu i contrasenya (18 anys i enllaç a la política), 2 codi del correu, 3 repositoris. Fora l'app, el QR i els 10 codis. «Pas N de 3». **L'avís no surt a l'alta** (Albert, 23/12, 16:27): ni pantalla, ni frase, ni text desplegable. Hi queda l'enllaç a la política de privacitat, que ho explica. No s'ha de tornar a posar. Els 18 anys van sense casella, en una sola línia que es veu sobre el botó. Text mínim, [del revisor](https://github.com/qtorb/9xadn/issues/167#issuecomment-7998389826): «Albert Garcia Pujadas tracta les teves dades per fer funcionar el teu organisme i protegir el compte. [Privacitat i drets](política). En continuar, declares que tens 18 anys o més.»
2. **Entrada en dues pantalles:** primer correu i contrasenya; després un sol camp, que diu quin codi és: «Hem enviat un codi a nom@…» o «Codi de l'app d'autenticació». «Envia'n un altre» només amb `correu`. El codi de recuperació, només amb `totp`.
3. **Esborrar el compte (D2):** en mode correu, sense el camp del codi.
4. **Contrasenya nova des de `#contrasenya=`:** només el camp de la contrasenya.
5. **Compte, l'últim:** activar i treure l'app de codis. En activar-la surten els 10 codis, que es poden saltar. **Va després d'obrir:** el servidor ja ho té, la pantalla encara no.
6. **Altes tancades:** «Ara mateix no s'hi pot apuntar ningú. Obrirem l'alta aviat.».

La política de la beta parla dels 10 codis i del mòbil: el text nou és de Marca.

## Què hi ha fet al servidor i què falta

**Escrit pel CTO, sense proves i sense revisar:** `identitat/correu_codi.go` (mode, codis i límits), entrada, segon factor, canvis de Compte, restabliment, recuperació, activar i treure el TOTP, bretxa, esborrat i caducitat a la cua. `go build ./identitat` passa.

**Falta:**
- El topall total de 60 codis per hora (`enviaCodi`), amb la seva prova.
- `AltaCodi`: que el compte hi neixi sencer, amb `Segon: SegonCorreu`. Passar-hi el que feia `AltaTOTP` (pany del compte, plaça i bústia un altre cop, S19, avís de places, registre) i treure `AltaTOTP` i les reserves de 30 minuts.
- `cmd/xen-id/api.go`: les rutes de la taula (avui no compila: `ConfirmaTOTP` torna els codis), `TestRutes` i `tempsMinim`.
- `adapter/correu/smtp`: els tres textos.
- Proves: les que canvien de forma i les noves de les condicions. Entre elles, una base creada amb rc1, un compte sense mode que no s'obre, un compte amb TOTP i `codi` buit refusat, codis que no s'intercanvien, i `enumeracio_test.go` amb els tres casos.
- `deploy/assaig/prova.py`: alta i entrada noves.

**Si es torna a rc1:** un compte en mode correu queda tancat. Si algú hi posa la contrasenya bona, rc1 el desa sense el camp `Segon`, i també queda tancat a rc2. Per això, un cop obertes les altes amb rc2, no es torna a rc1 (runbook 05 §6). L'assaig ho ha de provar.
