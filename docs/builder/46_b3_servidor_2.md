# B3, segona part del servidor · abans d'obrir les altes

23/12/2026 · branca `claude/b3-servidor-2` (surt de `claude/b3-alta`, PR 194). Encàrrec del CTO del 23/12: una PR curta amb el que la revisió independent (issue 167) demana abans d'obrir: S19, S11, S13, S15 i el ritme dels restabliments.

## Què canvia

- **S13.** El bloqueig del segon factor es mira després de comprovar la contrasenya. Amb una contrasenya dolenta, un compte bloquejat respon igual que una adreça sense compte.
- **S11.** De les 20 entrades que es poden estar calculant alhora, 5 queden per a xarxes des d'on algú ha entrat del tot (contrasenya i segon factor) en els últims 30 dies. Les altres xarxes n'omplen 15 com a màxim.
- **Restabliments.** 3 correus per hora fins a 6 en 24 hores; a partir d'aquí, un cada 2 hores.
- **S19.** Com a màxim 3 comptes nous per xarxa en 24 hores. I un correu a l'operador quan s'ocupa la meitat de les places i quan s'ocupen totes (25 i 50, amb 50 places).
- **S15.** `xen-api` passa la baixada del motor al navegador a trossos de 32 KiB i no la reté mai sencera. Desapareix el límit de dues baixades alhora, que ja no cal.

## Decisions preses, pendents d'Albert

- **BUILDER382.** Les xarxes «conegudes» de la S11 es guarden en memòria, amb un hash amb sal, 30 dies i 20.000 com a màxim. Un reinici les oblida: fins que algú torna a entrar, tothom comparteix les 15 entrades.
- **BUILDER383.** Qui ja té sessió i torna a escriure la contrasenya (canvis del compte) compta com a xarxa coneguda.
- **BUILDER384.** Una alta no fa coneguda una xarxa: només una entrada completa. Qui té un compte i hi entra sí que hi passa; la reserva protegeix dels desconeguts, no de qui ja té compte.
- **BUILDER385.** El límit de 3 comptes per xarxa es diu al segon pas (el del codi), abans de configurar el segon factor, i compta també les places que la xarxa té reservades. La resposta és «espera», amb l'hora.
- **BUILDER386.** El recompte de comptes nous per xarxa és en memòria: un reinici el posa a zero.
- **BUILDER387.** El correu de places ocupades va a l'adreça d'alertes, a la meitat i al total. El text és meu (correu intern, no de l'app).
- **BUILDER388.** Si una baixada es talla a mig camí (el motor mor, passa del límit o s'acaba el temps), `xen-api` trenca la connexió. La resposta ja ha començat amb un 200 i és l'única manera que el navegador no prengui un fitxer tallat per un de bo.
- **BUILDER389.** Una baixada té 25 segons des de l'ordre fins a l'últim byte. Qui no llegeix es talla llavors. Abans el límit era el del servidor, 30 segons.
- **BUILDER390.** Amb un compte bloquejat, una contrasenya dolenta ara compta com a intent fallat, com en qualsevol altre compte. Abans no es comptava perquè es responia «espera» abans de mirar-la.

## Fora d'aquesta PR

- `MemoryMax` a la unitat de `xen-api` i la S12 (`--cua-dir`): són de la B9, que fa un altre fil.
- S21 (el text de la pantalla del codi): va amb les pantalles de la B3.
