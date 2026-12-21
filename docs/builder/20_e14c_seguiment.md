# 20 · Seguiment de l'E14c (revisió del CTO a la PR 98)

21/12/2026 · Builder (Claude). L'encàrrec és el missatge del CTO del 21/12/2026, que revisa la PR 98. Són tres canvis petits, i han d'estar a `main` abans del 30/12.

Aquesta PR no toca el format del diari v2, ni els vectors, ni el sorteig. Totes les proves fan servir dades sintètiques.

## 1. Què canvia

| Punt del CTO | On | Què fa ara |
|---|---|---|
| 1 · `xen-export` | `docs/ops/01_vps_dia0.md` §12.3 | `xen-export` corre com a `root`, però llegeix la `.9x` amb els permisos de `xen`: `runuser -u xen -- cat "$STAGE" > "$tmp"`. Si el procés del Xen fos compromès i deixés un enllaç (simbòlic o dur) a un fitxer de `root` en lloc de `xen.9x`, `root` ja no el copiaria a `xen-latest.9x` (que el grup `copia` pot llegir) |
| 2 · `--mode` amb `--sorteig` | `modeFor`, `cmd/xen-run/projectes.go` | Dins dels 14 dies del sorteig, `cycle` i `tick` refusen `--mode` si hi ha `--sorteig`, sigui quin sigui el mode, amb `bad_flags` (BUILDER202). Fora dels 14 dies, igual que abans. El codi `mode_against_draw` desapareix |
| 3 · `show` | `showV2`, `cmd/xen-run/projectes.go` | `show` accepta `--sorteig` (i `--empremta`). Dins dels 14 dies, una font fallida surt només amb el codi (`#N font_fallida no_gravat`), sense el node (BUILDER203). Fora dels 14 dies, o sense `--sorteig`, igual que abans |

## 2. Decisions del Builder (les aprova Albert; fusionar no les aprova)

| # | Decisió | Per què |
|---|---|---|
| BUILDER202 | Dins dels 14 dies, `--mode` amb `--sorteig` dona sempre `bad_flags` (sortida 1), amb el mateix text per als dos modes. La comprovació es fa després de verificar l'empremta i abans de cap lectura ni cap pausa | Abans, el mode bo corria i el dolent donava `mode_against_draw`: amb dues proves se sabia el mode del dia. Ara la resposta només depèn de si el dia cau dins dels 14 dies, que no és secret (`Start` és el dia 1). Es manté la sortida 1, com els altres errors del sorteig; no és la sortida 2 d'ús perquè depèn del dia i del fitxer |
| BUILDER203 | `show` amaga el node de les fonts fallides només amb `--sorteig` i dins dels seus 14 dies. Sense `--sorteig`, `show` no sap quins són els 14 dies i continua donant el node | Igual que la BUILDER199 per a `verify`. Per això el runbook §12 diu que, durant la validació, `show` i `verify` sempre han de portar `--sorteig` |

## 3. Proves

- `TestDrawBlind` (ampliada):
  - Dins dels 14 dies, `show --sorteig` diu `font_fallida no_gravat` i cap `font_fallida gh:…`.
  - L'endemà de l'últim dia, `show --sorteig` torna a donar el node.
  - Dins dels 14 dies, `cycle` i `tick` amb `--mode agenda` i amb `--mode llista` donen `bad_flags`, sortida 1, res a la sortida estàndard, i el mateix error per als dos modes.
- `TestProjectesDraw` (E14b): l'antic cas «`--mode` diferent del sorteig» ara espera `bad_flags`.

## 4. Pendent

- **Prova al VPS real abans del 30/12** (la demana el CTO): `xen-export` amb `runuser` ha de deixar `xen-latest.9x` amb grup `copia` (`-rw-r-----`) i cap `.tar.gz`. El Builder no té accés al VPS: la farà Albert amb el runbook §12.3, i el resultat va a `VERIFICATION.md`.
- El doc 17 (E14b) encara parla de `mode_against_draw`. És un document d'un encàrrec tancat i no es toca; aquest el substitueix en aquest punt.
