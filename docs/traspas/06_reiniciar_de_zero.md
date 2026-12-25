# 06 · Reiniciar de zero

23/12/2026. Tria el cas. Cada pas porta una comprovació: **si no surt, no passis al següent.**

| Què s'ha perdut | Cas |
|---|---|
| Res, però comença un equip o un model nou | A |
| Els xats i els projectes de claude.ai | A i B |
| L'ordinador de l'Albert | C |
| El servidor | D |
| La web | E |

Aquestes llistes surten dels runbooks. **Ningú no les ha executat senceres.** Cal assajar la D en una màquina virtual.

## A · Direcció nova

| | Pas | Comprovació |
|---|---|---|
| 1 | Accés a `qtorb/9xadn` i `qtorb/9xadn-web` | Es veu l'últim commit de `main` a tots dos |
| 2 | Enganxa el text del [README](README.md#text-per-enganxar-al-model-nou) | Sap dir què és 9xADN, què no fa i la pròxima data |
| 3 | Fa «La primera hora» | Diu què ha canviat des del 23/12 |
| 4 | Primer missatge a l'Albert | Curt, i amb una petició com a molt |

## B · Tornar a muntar els rols

| | Pas | Comprovació |
|---|---|---|
| 1 | Un projecte o xat per rol, amb el text del [04](04_rols.md) | Cada un diu què no pot fer |
| 2 | CTO: estat real i preguntes de [02](02_estat.md#pendent-que-contesti-el-cto) | Respostes escrites en aquesta carpeta |
| 3 | Revisor en un xat separat del CTO | No ha escrit res del codi que revisa |
| 4 | Marca i GTM, quan tinguin feina | Tenen un encàrrec, no només el rol |
| 5 | Branques i pegats orfes: [03](03_codi.md#branques-amb-coses-que-no-són-a-main) i [07](07_fora_del_repositori.md) | Cada un té propietari o està descartat |

## C · Ordinador nou de l'Albert

El servidor continua funcionant sol. **Sense la clau privada `age`, les còpies que hi ha no es poden obrir.**

| | Pas | Comprovació |
|---|---|---|
| 1 | Si l'han robat: és una possible bretxa. [ops/04](../ops/04_bretxes.md) | Primera hora feta |
| 2 | Entrar al servidor per la consola d'OVHcloud | Entra |
| 3 | Claus SSH noves i treure les velles ([ops/01 §0 i §1](../ops/01_vps_dia0.md)) | La nova entra i la vella no |
| 4 | Tornar a posar la còpia diària (ops/01 §7) | Hi ha un fitxer d'avui |
| 5 | App local, si la fa servir ([ops/03](../ops/03_app_al_portatil.md)) | S'obre |
| 6 | Descarregar l'última versió del paquet de doble clic | Les empremtes són les de l'issue 167 |

## D · Servidor nou

**Primer mira si n'hi ha prou amb la còpia d'OVHcloud.** És l'únic camí que torna la gent.

### D1 · Restaurar la còpia d'OVHcloud

Segueix [ops/06 §5](../ops/06_copies_beta.md) sencer, i en aquell ordre. El que no es pot oblidar:

1. Només si la còpia té 7 dies o menys, i és **posterior a la instal·lació de la beta**. La del 21/12 no serveix per tornar la gent.
2. El primer, quan respongui: tancar les altes i parar Caddy.
3. **No confirmar els esborrats pendents.** Cal l'ordre que els reprograma, prevista per al 29/12.
4. Tancar sessions, renovar el token i la contrasenya si havien canviat, i escriure a tothom abans d'obrir.

### D2 · De zero, sense cap còpia de la gent

Es perden els comptes i els organismes dels altres. És una bretxa: [ops/04](../ops/04_bretxes.md).

| | Pas | Guia | Comprovació |
|---|---|---|---|
| 1 | VPS nou, Ubuntu, i les dues claus | [ops/01 §0–§2](../ops/01_vps_dia0.md) | Entres amb clau |
| 2 | Usuari propi i SSH tancat | ops/01 §3–§4 | Amb contrasenya no s'hi entra. **No tanquis la primera sessió abans de provar-ho** |
| 3 | Tallafoc, fail2ban, actualitzacions, swap | ops/01 §5 i §8 | La comprovació del §8 surt bé |
| 4 | Compilar `xen-run` i instal·lar-lo | ops/01 §10 | L'empremta coincideix |
| 5 | Recuperar el Xen #1 de la còpia del portàtil. **No en facis néixer un de nou** | ops/01 §7.4 i §12.3 | `xen-run verify` acaba amb codi 0 |
| 6 | Token nou del Xen #1 | ops/01 §10 | Un cicle a mà acaba bé |
| 7 | Parar l'antic, si encara viu | — | No n'hi ha dos d'encesos |
| 8 | `app.9xadn.com` cap a la màquina nova | Panell d'OVHcloud | El DNS públic dona l'adreça nova |
| 9 | E21: `e21.env`, correu, comptes, Caddy | [ops/02 §1–§4](../ops/02_e21.md) | `app.9xadn.com` obre amb HTTPS i arriba un correu de prova |
| 10 | El compte de l'Albert, **de nou**. La còpia no serveix sola: la seva app de codis depèn d'una clau que només era al servidor vell | ops/02 §4 | Entra i hi veu el Xen #1 |
| 11 | Token de la beta i `beta-privats` | ops/05 §1 | El token no veu cap repositori privat |
| 12 | Paquet de l'última versió signada | ops/05 §2–§3 | Les empremtes són les de l'issue 167 |
| 13 | Comprovar, reiniciar i tornar a comprovar | ops/05 §4 | `systemctl --failed` buit, abans i després |
| 14 | Còpies en marxa | ops/01 §7, ops/02 §5 | N'hi ha una d'avui i s'obre |
| 15 | Prova al mòbil, amb una alta de veritat | ops/05 §4 | Arriba el codi i neix l'organisme |
| 16 | Obrir les altes, amb l'OK de l'Albert | ops/05 §5 | Surt `BETA OBERTA` |

Per als passos 5 i 10 no hi ha cap guia escrita de punta a punta. **Pendent del CTO:** escriure-la i assajar-la.

## E · La web

| | Pas | Comprovació |
|---|---|---|
| 1 | Generar-la i muntar la beta ([03](03_codi.md#publicar)) | S'obre en local, en tres llengües |
| 2 | Pujar-ho a `9xadn-web` amb el fitxer `CNAME` | A GitHub, Pages diu que està publicada |
| 3 | DNS de `9xadn.com` a GitHub Pages | Respon amb HTTPS |
| 4 | Mirar `/ca/`, `/es/`, `/en/`, `/beta/` i les tres polítiques de la beta | Totes responen. Sense la política, les altes no s'obren |
