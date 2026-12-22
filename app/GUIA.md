# L'app al mòbil, pas a pas

Un doble clic, i desar tres coses a Proton Pass. No has d'escriure cap ordre ni entrar al panell d'OVHcloud.

**Abans cal:**
- fusionar la PR 133 a GitHub. Sense això, el programa s'atura abans de tocar res;
- l'E21a feta (el `1-INSTALLA` de l'altre paquet);
- que l'Advisor hagi creat el registre DNS d'`app.9xadn.com`. Si encara no hi és, el programa s'atura abans de canviar res, i ho pots tornar a provar més tard.

No ho facis entre les 3.15 i les 7.20 (hora de Madrid).

**Tingues a mà:** Proton Pass i, al mòbil, una app d'autenticació (la mateixa Proton Pass, Proton Authenticator, Google Authenticator…).

## 1 · Instal·lar (uns 10 minuts)

Descomprimeix `app.zip` (botó dret → *Extreure-ho tot*) i fes doble clic a **`1-APP`**. Et demanarà, per ordre:

1. **La clau de la còpia dels comptes.** Surt una línia que comença per `AGE-SECRET-KEY`. Desa-la a Proton Pass i escriu `FET`.
2. **El teu correu i una contrasenya nova** per entrar a l'app. Crea la contrasenya a Proton Pass (12 caràcters o més) i enganxa-la dues vegades. No es veu mentre l'enganxes.
3. **El codi QR.** Escaneja'l amb l'app d'autenticació del mòbil. A sota surten **10 codis de recuperació**: copia'ls a Proton Pass. Escriu `FET`.

Aquestes dades només surten una vegada. No les enganxis al fil.

La resta va sola: obre els ports de la web, demana el certificat, reinicia el VPS i ho comprova tot. Al final ha de sortir `TOT BÉ` i `APP FETA`.

## 2 · Obrir-la al mòbil

Obre `https://app.9xadn.com` i entra amb el correu, la contrasenya i el codi de 6 xifres.

**26 i 27/12:** no la facis servir. El Xen està en pausa per la prova de migració des de les 5.00 del dissabte fins que torni del portàtil.

## Si alguna cosa va malament

- Si surt `ATURAT` o `MAL`, copia l'última part de la finestra al fil, **sense** claus, codis ni el QR.
- Si falla quan ja ha obert els ports, els torna a tancar sol. Es pot repetir: el compte que hagis creat es conserva.
- **`2-COMPROVA`** mira que tot vagi bé. Fes-lo després de cada reinici del VPS.
- **`DESFES`** tanca l'app i els ports. El cicle diari continua.
- Mentre no hi hagi bústia d'avisos, **no pots recuperar la contrasenya per correu**. Per això és important desar-ho tot a Proton Pass.

## Què s'ha provat i què no

Provat el 22/12 en una màquina virtual amb Ubuntu 26.04 i dades sintètiques: la instal·lació sencera amb reinici, entrar amb un navegador que fa de mòbil, una adreça web que encara no existeix, una contrasenya massa curta, una fallada a mig fer i `DESFES`.

No s'ha pogut provar el PowerShell del Windows (s'ha fet servir la versió 7, en Linux), el VPS de veritat, un mòbil de veritat ni el certificat real de Let's Encrypt (s'ha fet servir un servidor de proves).
