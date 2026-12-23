# 37 · B2 (tercera part) · Cua de correus

23/12/2026 · Builder · Encàrrec: [doc 33](../tech/33_encarrec_beta.md), B2: el que faltava de la troballa **S1** i la **S6** de l'[issue 167](https://github.com/qtorb/9xadn/issues/167). Surt de la branca de la [PR 174](https://github.com/qtorb/9xadn/pull/174) i en depèn.

## 1. Què fa

- **Cap petició espera el servidor de correu.** Amb `xen-id serveix --cua-dir D`, cada correu es desa en una carpeta i la petició torna de seguida. Un sol treballador els envia, d'un en un i el més vell primer.
- **Un enllaç d'un sol ús no queda mai en clar al disc.** Cada correu és un fitxer 0600 xifrat amb la clau del servidor (la `Caixa`) i lligat al seu nom: un fitxer copiat, canviat o xifrat amb una altra clau es descarta i no s'envia.
- **Els correus en espera sobreviuen a un reinici.**
- **Un correu que falla es torna a provar** amb esperes que creixen (5 s, 10 s… fins a 5 min) i no atura els que venen darrere.
- **La cua té final:** 500 correus. Per sobre, `Envia` falla i el servei ho tracta com un correu que no ha sortit.
- **Un correu que no ha pogut sortir en una hora es descarta.**
- **El temps de resposta ja no diu si una adreça té compte** (S6): demanar un restabliment o una recuperació costa el mateix amb compte que sense.
- **Els logs no porten mai cap adreça ni cap enllaç,** només el tipus de correu i el número d'intent.

## 2. Què no fa

- **Sense `--cua-dir`, tot va com fins ara** (el correu s'envia dins de la petició) i `xen-id` ho avisa en arrencar. Així la unitat de l'E21 que hi ha al VPS continua funcionant sense tocar-la. La unitat de la beta (B9) ha de portar l'opció.
- No hi ha cap ordre per veure o buidar la cua. Es veu comptant els fitxers de la carpeta.
- El topall de 60 correus d'alta per hora és de B3.
- No s'ha desplegat res.

## 3. Decisions del Builder

Pendents d'Albert. El CTO les pot revisar; no les aprova.

| Núm. | Decisió | Per què |
|---|---|---|
| BUILDER321 | La cua és un adaptador de `Correu` que embolcalla el de veritat; el domini no canvia | Cap regla de `identitat/` depèn de com surt el correu |
| BUILDER322 | Els correus en espera són fitxers en una carpeta 0700, no una taula de la base de comptes | No toca el port `Comptes` ni la còpia diària, i un correu pendent no ha d'entrar a cap còpia |
| BUILDER323 | Un correu no enviat en 1 hora es descarta | Un enllaç que arriba hores tard confon més que no ajuda. Queda anotat al log, sense adreça |
| BUILDER324 | Màxim de 500 correus en espera | OVHcloud n'admet uns 200 per hora; més enllà no sortirien a temps |
| BUILDER325 | `--cua-dir` és opcional | Fer-la obligatòria trencaria la unitat de l'E21, que no es pot tocar |
| BUILDER326 | Amb la cua, el registre de seguretat ja no pot dir «correu fallat» quan falla l'SMTP | El servei ja ha respost quan el correu surt. La fallada queda al log de `xen-id` |
