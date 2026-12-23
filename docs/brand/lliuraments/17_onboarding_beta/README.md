# 9xADN · Lliurament 17 · Onboarding de la beta al navegador

23/12/2026 · Versió 0.2 (respostes del CTO a la secció 3; la secció 2 no canvia) · Claude (marca, UX i UI) · Estat: **proposat**, pendent de l'OK de l'Albert (MARCA54)

Objectiu: cap resultat de 9xadn.com/beta deixa la persona sense pas següent. L'encàrrec arriba de l'Advisor, que diu que l'Albert hi va dir que sí el 23/12 a les 12:01.

- [Pantalles](pantalles.html), en mòbil
- [Textos](textos.md) en català, castellà i anglès, amb la condició de cada frase

## 1. Què passa ara

| Situació | Què troba la persona | Etiqueta |
|---|---|---|
| Resultat buit | El camp desapareix i l'únic botó és «Esborra-ho tot i comença de nou» | Comprovat |
| Límit de GitHub | L'hora per tornar, i res més | Comprovat |
| Escriu només l'usuari | «Escriu-lo així: propietari/repositori.» | Comprovat |
| L'endemà, amb una PR encara aturada i resposta «No» | «Avui no hi ha res a proposar.» | Comprovat |
| 13 de 14 repositoris petits acaben sense res | — | Mesurat per GTM, mostra petita. No ho he repetit |

Les quatre primeres s'han reproduït el 23/12 amb el motor de `main` (ccb489a) a Chromium, a mida d'iPhone 13, amb un GitHub simulat.

**La quarta canvia els textos que proposava GTM.** «Res encallat en aquest projecte» seria fals el segon dia: el motor calla el que ja ha dit, però la PR continua aturada. També ho podrien ser «Cap fa 7 dies que no es mou» i «Cap parla d'un fitxer que hagi canviat després», perquè el motor només llegeix les 30 PR més noves, els issues moguts en 7 dies i els fitxers dels 5 últims commits. Per això cada frase de [textos.md](textos.md) porta la seva condició.

## 2. Primer: sense carrerons sense sortida

| Peça | Pantalla | Ja és a la PR 178? |
|---|---|---|
| Dir què s'ha comprovat | F1, F2, F3 | En part. Els textos canvien i surt només quan no hi ha troballes |
| Un altre projecte sense esborrar el primer | F6 | Sí |
| Esborrar només un projecte | F6 | No |
| Exemple real desat | F5 | No. La PR 178 posa tres botons que gasten peticions, i no servirien amb el límit |
| Sortida al límit i als errors | F4, F7, F8 | No |
| Llista d'espera | F1 a F3 | Sí, però com a bloc principal. Aquí passa a enllaç |

**L'exemple.** És la `vista` que torna el motor, desada com a fitxer JSON al mateix lloc. No gasta peticions de GitHub i no necessita baixar el motor (3,4 MB). No s'escriu al registre de la persona i no té «Sí» ni «No» ni «Fes el cicle d'avui».

**Quin projecte.** Desconegut: encara no s'ha generat, perquè des d'aquí no puc llegir altres repositoris per l'API. Proposo un projecte públic de l'Albert si algun té almenys una troballa el dia de publicar. GTM en va poder llegir 5 i cap no en tenia. Si continua així, un projecte gran i conegut: `gohugoio/hugo` i `caddyserver/caddy` ja s'han fet servir per provar la beta. Es diu el fet, la data i l'enllaç, sense cap judici.

**També entra ara, perquè és petit** (idees de GTM): «Copiat» al costat del botó, i «Fes el cicle d'avui» a dalt quan es torna.

## 3. Després: la resta de l'onboarding

| Ordre | Idea | Resposta | Falta |
|---|---|---|---|
| 1 | **Entrar amb l'usuari** (N1) | CTO: sí, amb un cost petit | Una ruta nova a `adapter/github`, que és camí sensible, i la pantalla per triar |
| 2 | **Camp a la portada** (N2) | Pendent de GTM i de l'Albert | Que N1 funcioni. Demanar «propietari/projecte» a la portada hi portaria el mateix entrebanc |
| 3 | **Del navegador al compte** (N3, N4) | CTO: sí per als noms, no per al registre | Que l'alta deixi triar repositoris |

Tot és **proposat** i res no està construït. Les respostes del CTO arriben per l'Advisor (23/12) i surten de llegir el codi, sense provar-ho.

**Entrar amb l'usuari**

- L'usuari s'escriu exacte. No hi ha cerca aproximada.
- La llista gasta 1 petició per pàgina de les 60 per hora. Un cicle en va gastar de 6 a 13 a les proves.
- Ordre: últim canvi primer. Les còpies (*forks*) i els arxivats, al final.
- **La llista no diu quins projectes tenen PR aturades**, com proposava GTM i com deia la v0.1. Aquesta dada demana una altra cerca a GitHub, que el CTO no ha valorat. No s'ha de prometre.
- No treu els resultats buits. El punt 2 continua fent falta.

**Del navegador al compte**

- El botó porta només els noms dels projectes, després del `#` de l'adreça. Obrir la pàgina no els envia al servidor.
- La persona els veu escrits al pas 4 i ho confirma. N'hi caben 3: si n'ha mirat més, s'escriuen els 3 últims.
- Si tanca a mig fer, els noms es poden perdre i els torna a escriure. No es desen enlloc per evitar-ho.
- Passar el registre sencer trencaria «el teu registre no ens arriba» i obligaria a refer l'avaluació d'impacte. Ara no.

## 4. Qui ho fa

- **Fil «Mejorar el onboarding de la beta»** (projecte de l'Advisor), perquè el Builder és a l'alta amb compte, segons l'Advisor: construeix el punt 2. Recomano partir de la PR 178, que ja té els registres separats i la migració del registre actual. Cal treure'n `web/colonia` i els canvis de `cmd/` i `deploy/`, que no són d'aquesta feina.
- **CTO:** revisa el registre per projecte i la CSP, i la ruta nova de N1.
- **Marca:** revisa les pantalles construïdes abans que l'Albert provi la beta.
- **GTM:** la portada, més endavant.
- **Albert:** aprova i dona l'ordre de publicar. El 23/12 a les 08:54 UTC va dir, segons la PR 178, de deixar la beta com estava. L'encàrrec d'avui és posterior, però publicar el canvi demana que ho digui ell.

## 5. Criteris d'acceptació

- Cap estat de la pàgina té com a única acció esborrar o esperar.
- Amb GitHub responent 403, l'exemple s'obre i no surt cap petició a `api.github.com`.
- Mirar un segon projecte no canvia ni un byte del registre del primer.
- El segon dia, una PR encara aturada surt a la línia de PR encara que no es torni a proposar.
- Amb 30 PR llegides, el text parla de «les 30 més noves».
- Si falla la lectura del CI, el títol diu que només n'ha revisat una part.
- Escriure `usuari` ensenya l'enllaç `https://github.com/usuari?tab=repositories`, només si el nom és vàlid.
- Les icones no porten informació sola: el text ho diu tot. Botons de 44 px o més. En canviar de resultat, el focus va al títol.
- Cap text diu «Xen».

Per a N1, N3 i N4, quan es construeixin:

- Els noms i les descripcions que arriben de GitHub entren només com a text (`textContent`).
- Obrir l'alta des de N3 no envia cap nom al servidor abans que la persona confirmi el pas 4.
- El pas 4 torna a comprovar cada nom que ve de l'adreça i descarta el que no sigui `propietari/projecte`.
- N3 només surt si l'alta és oberta. Si no, es queda l'enllaç a la llista d'espera.

## Tancament

- **Recomanació (MARCA54):** construir el punt 2 abans que l'Albert provi la beta, i fer després l'entrada amb l'usuari, el camp a la portada i el pas a l'alta, en aquest ordre.
- **Risc principal:** que una frase tranquil·litzadora sigui falsa. Per això les condicions són part dels textos i no un detall.
- **Evidència que falta:** l'exemple real, Safari i un mòbil de veritat, i cinc persones que ho provin sense ajuda. No sabem si, després d'un resultat buit, volen mirar un altre projecte.
- **Decisió concreta:** MARCA54, per a l'Albert.
