# 53 · L'alta curta: correu, contrasenya i un codi del correu

23/12/2026 · CTO (Claude) · Decisió d'Albert, 23/12 15:16 UTC: «Només correu i contrasenya». L'app de codis (TOTP) és opcional. Substitueix el TOTP obligatori de la B3.

## Qui fa què

- **Servidor (`identitat/`, `cmd/xen-id/`, `adapter/correu/smtp/`):** CTO, branca `claude/alta-curta`.
- **Pantalles (`web/xen/`) i les seves proves de navegador:** fil de l'Advisor, branca pròpia a sobre de `claude/alta-curta`.
- **Revisió:** el revisor independent, tot. El CTO revisa les pantalles.

## Contracte

Un compte sense TOTP entra amb la contrasenya i un codi de 6 xifres que arriba al correu. Un compte amb TOTP no canvia en res, i **mai** accepta un codi del correu.

| Ruta | Canvi |
|---|---|
| `POST /api/alta` | Cap |
| `POST /api/alta/codi` `{codi, contrasenya}` | Amb el codi bo **neix el compte**: posa la galeta de sessió i respon `{"ok":true}`. Ja no torna `totp`. Mateixos errors |
| `POST /api/alta/totp` | **Desapareix** |
| `POST /api/entrada` | Respon `{"repte":…, "segon":"totp"\|"correu"}`. Amb `correu`, ja ha enviat el codi. Un altre codi: es repeteix aquesta crida. Massa codis: `espera` |
| `POST /api/entrada/segon` `{repte, codi}` | Igual. El codi del correu val 10 minuts i 5 intents |
| `GET /api/estat` | Hi afegeix `"Segon":"totp"\|"correu"` |
| `POST /api/codi` `{}`, **nova**, amb sessió | Envia un codi al correu per confirmar un canvi: esborrar el compte, canviar la contrasenya, activar el TOTP. `{"ok":true}`; `espera` si n'hi ha hagut massa; `estat` si el compte té TOTP. El codi va al camp `codi` de sempre |
| `POST /api/restabliment/fi` | Sense TOTP, `codi` es deixa buit: l'enllaç del correu ja n'hi ha prou |
| `POST /api/recuperacio` | Sense TOTP, envia l'enllaç de contrasenya nova: no hi ha cap espera de 7 dies |
| `POST /api/totp`, `/api/totp/confirma` | Igual. Així s'activa el TOTP des de Compte |
| `POST /api/codis` | Només amb TOTP; sense, `estat` |

**Enllaç nou:** `/#contrasenya=TESTIMONI` és el restabliment sense segon codi. `/#restabliment=TESTIMONI` és el de sempre.

## Pantalles

1. **Alta, tres passos:** 1 correu i contrasenya (18 anys i política), 2 codi del correu, 3 repositoris. Fora l'app, el QR i els 10 codis. «Pas N de 3».
2. **Entrada en dues pantalles:** primer correu i contrasenya; després un sol camp, i la pantalla diu quin codi és: «Hem enviat un codi a nom@…» o «Codi de l'app d'autenticació». «Envia'n un altre» només amb `correu`. El codi de recuperació i «Has perdut el mòbil?» només amb `totp`.
3. **Esborrar el compte (D2):** amb `Segon` = `correu`, botó que crida `/api/codi` i el mateix camp.
4. **Contrasenya nova des de l'enllaç `#contrasenya=`:** només el camp de la contrasenya.
5. **Compte:** «Fes servir una app de codis» (opcional). Si fa anar tard la resta, queda per a després d'obrir.
6. **Altes tancades:** text clar, per exemple «Encara no s'hi pot apuntar ningú. Obrirem l'alta aviat.» en lloc de «una estona».

L'avís i la política de la beta parlen dels 10 codis i del mòbil: els textos nous són de Marca.
