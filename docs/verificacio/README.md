# Verificació, un fitxer per PR

Aprovat per Albert el 23/12/2026, a proposta del Builder ([PR 143](https://github.com/qtorb/9xadn/pull/143)). Motiu: el 22/12, tres PR van perdre l'etiqueta `seguretat-revisada` per conflictes al final de `VERIFICATION.md`, sense cap canvi de codi.

- Cada PR amb codi porta **un fitxer nou**: `AAAA-MM-DD_nom-de-la-branca.md`, sense el prefix `claude/`.
- A dins, la mateixa taula de sempre: estat (`passed`, `failed`, `blocked` o `not_run`), ordre o prova, i evidència. A dalt, el commit, la plataforma i les versions.
- Una PR no toca el fitxer d'una altra. Si una prova es repeteix més tard, va al fitxer de la PR nova.
- **No hi ha cap índex per mantenir:** seria un altre punt de conflicte. La llista de la carpeta ja va per data.
- Les PR que el 23/12 ja eren obertes poden acabar com van començar.
- L'històric és a [VERIFICATION.md](../../VERIFICATION.md).
