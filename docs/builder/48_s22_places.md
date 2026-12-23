# S22 · La plaça no depèn del compte

23/12/2026 · branca `claude/s22-places`. Encàrrec: missatge del CTO del 23/12 (troballa alta S22, issue 167) i revisió de la PR 201 (temps de la baixada al motor).

## El problema

La plaça d'una persona era un camp del seu compte. Una versió de `xen-id` d'abans de la beta no coneix el camp i l'esborra quan desa el compte: n'hi ha prou que la persona entri. En tornar a la versió nova, la plaça constava com a lliure i es podia donar a una altra persona, amb l'organisme de l'anterior encara a la carpeta.

## Què canvia

1. **Una taula pròpia, `places`** (plaça → compte), a la mateixa base. La plaça és clau única, i cada compte en té com a molt una. S'escriu a la mateixa transacció que el compte.
2. **Mana la taula.** En llegir un compte, la plaça que se li dona és la de la taula, digui el que digui el compte. Una versió antiga no toca la taula, i per tant no pot alliberar res.
3. **Les places ocupades es compten a la taula,** no llegint els comptes.
4. **Cap plaça s'allibera en aquesta PR.** No hi ha cap ordre ni cap camí que n'esborri una fila. Ho farà la B6, quan la carpeta sigui buida i comprovada.
5. **Una base d'abans de la taula** la rep en obrir-se, amb el que diuen els comptes. Si una fila ja diu una altra cosa, es queda la fila.

A més, **el motor dona 30 segons per escriure la baixada** (`exporta`), comptats des que la resposta és a punt. La resta d'ordres continuen amb 10. Des de la PR 201 `xen-api` passa la baixada a mesura que arriba, fins a 25 segons, i amb 10 al motor un mòbil lent l'hauria rebut tallada.

## El que no fa aquesta PR

- **La segona meitat de la correcció de la S22** (tornar enrere sense canviar `xen-id` un cop hi ha comptes amb plaça) és del desplegament, la B9.
- **L'ordre `xen-id placa` de la PR 197** ha de passar per `Desa`, que ja escriu la taula. Si el compte ja té una altra plaça, `Desa` torna `ErrPlaca`. Qualsevol altre magatzem que implementi `identitat.Comptes` ha d'afegir `Places()`.
- **La seqüència de la taula del CTO amb els dos binaris de veritat** (Anna, tornar enrere, reinstal·lar, Bernat) no s'ha executat: aquí l'escriptura de la versió antiga s'imita tal com la fa (el compte sense el camp, la taula sense tocar). Queda per a l'assaig.

## Decisions preses, pendents d'Albert

- **BUILDER400.** La plaça viu en una taula pròpia, escrita amb el compte en una sola transacció.
- **BUILDER401.** En llegir, mana la taula: un compte que diu una plaça que la taula dona a un altre es llegeix sense plaça.
- **BUILDER402.** Un compte té com a molt una plaça. Desar-lo amb una altra és un error, no un canvi.
- **BUILDER403.** Desar un compte sense plaça no allibera la que tenia.
- **BUILDER404.** En obrir una base d'abans de la taula, s'hi escriu el que diuen els comptes, sense trepitjar cap fila.
- **BUILDER405.** El motor dona 30 segons per escriure una baixada, i 10 per a tota la resta.
