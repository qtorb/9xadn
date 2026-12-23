# Verificació · B6 · Pantalles per esborrar el compte i aturar-ho

23/12/2026 · branca `claude/project-thread-pozfh4` · Linux, Go 1.27.5, Chromium amb Playwright 1.62.0 (Python). Dades SINTÈTIQUES.

| Estat | Prova | Evidència |
|---|---|---|
| passed | D1 a D7: textos, dates del servidor, cada error, i sortir sense deixar la contrasenya | `web/xen/esborrat_e2e.py`, dins de `TestEnllacosAlNavegador` |
| passed | Amb un esborrat demanat no hi ha Avui, ni Agenda, ni Compte; tampoc si es demana des d'un altre lloc amb l'app oberta | La mateixa |
| passed | El dia 7 no s'ofereix ni baixar ni aturar | La mateixa |
| passed | L'enllaç del correu no demana res en obrir-se, i el testimoni no queda ni a la barra ni a la pàgina | La mateixa |
| passed | 9 canvis fets expressament a `xen.js`, un per un: la prova falla amb tots 9 | Executat en local |
| passed | Amb `xen-id` de la PR 223 (`27b80ea`) de veritat: demanar, tornar a entrar, aturar des de l'app i des del correu, un enllaç usat, aturar passat el dia 7 si la tasca encara no ha tancat el compte, i després de tancar-lo | Prova d'un sol ús, en local, que no és al repositori |
| not_run | El CI amb les rutes de veritat | L'API d'`esborrat_e2e.py` és un doble amb el contracte de la B6 |
| not_run | Tot junt amb `xen-api` i un motor de veritat | El bloqueig de `xen-api` és a la PR 223, amb les seves proves. És de l'assaig de la B9 |
| not_run | En un mòbil de debò, i amb Safari | Només Chromium emulat |
