# 35 · B2 (primera part) · Índex de testimonis i fora `UnSolCompte`

23/12/2026 · Builder · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), B2, i la fila BUILDER212 de la [P5 del doc 31](../tech/31_encarrec_pilot.md). Surt de la branca de la [PR 162](https://github.com/qtorb/9xadn/pull/162) i en depèn.

B2 és gran i va en trossos petits. Aquest és el primer.

## 1. Què fa

- **Trobar el compte d'una sessió ja no llegeix tots els comptes.** Abans, cada petició de l'app recorria tots els comptes fins a trobar el testimoni. Ara el port `Comptes` té `PerTestimoni`, i l'adaptador SQLite hi respon amb un índex (`testimonis`: hash → compte).
- **L'índex canvia a la mateixa transacció que el compte.** Si `Desa` és refusat, l'índex no es toca.
- **L'índex diu de qui és un testimoni, no per a què serveix.** El servei ho torna a comprovar: un testimoni de sessió no val com a enllaç de restabliment, ni a l'inrevés.
- **Un mateix hash en dos comptes és un error,** i no es desa res. Una sessió no pot apuntar mai a dos comptes.
- **L'índex es torna a escriure cada vegada que s'obre la base de dades.** Una base d'abans d'aquest canvi (la del compte d'Albert) el rep sola, sense cap ordre de migració.
- **`UnSolCompte` surt del servei.** L'alta comprova només que l'adreça no tingui compte, llegint-ne un i no la llista de tots.

Hi entren tots els testimonis: sessions, el repte entre contrasenya i segon factor, l'enllaç de restabliment i els de la recuperació (aturar, confirmar i acabar).

## 2. Què no fa

- BUILDER213 (bloqueig per compte) i BUILDER214 (mateixa resposta amb compte o sense), ni les troballes S1–S9: són les PR següents de B2.
- `Avisos` (la tasca diària de les recuperacions) encara recorre tots els comptes. No ve de cap petició de fora.
- No s'ha desplegat res.

## 3. Decisions del Builder

Pendents d'Albert. El CTO les pot revisar; no les aprova.

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER312 | Un sol índex per a tots els testimonis, no només les sessions | Restablir, aturar i acabar una recuperació també buscaven recorrent tots els comptes |
| BUILDER313 | L'índex es reescriu sencer en obrir la base de dades | Amb 50 comptes són mil·lisegons, i així no cal migració ni fiar-se d'un índex d'una execució anterior |
| BUILDER314 | Un hash repetit entre dos comptes refusa el `Desa` (`ErrRegistre`) | Els testimonis són aleatoris de 256 bits: si es repeteix, la base és malmesa |
| BUILDER315 | L'adaptador de memòria (proves) busca recorrent els comptes | No es fa servir en producció |
