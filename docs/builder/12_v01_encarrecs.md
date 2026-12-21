# 12 · v0.1 sobre els projectes · lliurament del Builder (encàrrecs E11–E23)

20/12/2026 · Builder (Claude). L'encàrrec és el [doc 25 v2](../tech/25_pla_v0.1_provadors.md) (PR 74) §2 i §4, amb el calendari agressiu.

**Respostes d'Albert al Builder (20/12/2026), amb les quals es comença** (AGENTS.md: cal un abast escrit):
- CTO50, CTO51, CTO52, CTO53, CTO54 i CTO64: «Sí, CTO50–54 i CTO64». **No consten com a aprovades** fins que siguin al [registre de decisions](../brand/03_Registre_decisions.md), que és on es registren (petició del CTO, 20/12/2026). Aquest document només anota la resposta.
- L'E11 es fa ara, amb les recomanacions del CTO per a la CTO32: «Fes-la ara».

Les decisions del Builder comencen a la BUILDER130. Són d'Albert, i fusionar una PR no les aprova.

## E12 · Fora naixements i rituals (CTO64)

**Què fa:**
- `xen-run neix` passa a ser `xen-run crea`, amb les mateixes opcions i les mateixes garanties (CTO39). `neix` funciona fins al F1, però no surt a l'ajuda.
- Cap sortida de les ordres parla de néixer, de rituals ni de mascotes. El camp `Birth` del diari, que està congelat, es manté tal com és, però ja no es mostra.
- Al runbook, el pas 6 fa servir `crea`.

**Decisions:**

| Decisió | Què | Per què |
|---|---|---|
| BUILDER130 | `neix` és un àlies ocult de `crea` fins al F1: no surt a l'ajuda i fa exactament el mateix | Doc 25 §4, E12 |
| BUILDER131 | `show` i `show --experiencia` ja no mostren `Birth`. El diari el continua portant, amb els valors `laboratori` i `life` | CTO64: el camp es manté perquè no es mostra enlloc |
| BUILDER132 | `crea` mostra `ADN a l'atzar: a b c … · dia N`. La carpeta temporal de creació passa de `.neix` a `.crea`, i el missatge d'`exists` també en parla | Són textos i noms que veu la persona. Com que encara no hi ha cap Xen real, canviar el nom de la carpeta no deixa cap `.neix` antic |
| BUILDER133 | Els noms interns (`app.Neixer`, `files.Journal.Neix`, `explore.BirthLab`) no canvien | No es mostren enlloc, i canviar-los no aporta res a la persona |

**Proves:** `TestCrea` crea un Xen amb `crea` i un altre amb `neix` i comprova que l'ID i l'ADN són diferents. També comprova que ni la sortida de `crea`, ni `show`, ni `show --experiencia`, ni l'ajuda contenen «naix», «néix», «neix», «nascut», «ritual», «mascota» ni «laboratori». La resta de proves de la CTO39 continuen passant amb `crea`.
