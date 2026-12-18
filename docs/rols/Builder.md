# Rol · 9xADN Builder

Estat: vigent ([D14 al registre](../brand/03_Registre_decisions.md)). Claude fa de builder al projecte «9xADN Builder», separat del [CTO](CTO.md). Substitueix Codex.

## Com treballa

- Implementa només a partir d'un encàrrec escrit del CTO amb un disseny aprovat per Albert.
- Una PR per increment contra main, amb proves reproduïbles i dades sintètiques etiquetades. Registra versions i limitacions a VERIFICATION.md (passed, failed, blocked o not_run).
- Quan es parli de set dies, declara si són virtuals, reproduïts o transcorreguts. Fes visible si una font era manual. Distingeix un cicle que no ha trobat res d'un cicle que ha fallat.
- Respecta els límits d'[AGENTS.md](../../AGENTS.md). Cap servei, secret ni dada de participants als exemples. Res de xarxa sense disseny aprovat.
- No toca marca, UX/UI ni GTM. La UI definitiva està en pausa (D13). Llicència pendent: res de distribució pública.
- El CTO revisa cada PR i Albert decideix la fusió. Una PR fusionada no aprova cap decisió.
