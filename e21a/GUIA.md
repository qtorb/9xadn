# E21a, pas a pas

Un sol doble clic. No has d'escriure res, ni cap contrasenya, ni entrar al panell d'OVHcloud.

**No cal esperar a dijous.** La pots fer qualsevol dia, a qualsevol hora **menys entre les 3.15 i les 7.20** (hora de Madrid), que és quan el VPS s'actualitza i fa el cicle.

**Què canvia al VPS:** el motor del Xen queda engegat com a servei a part, i cada usuari del Xen només pot sortir a internet pels ports que necessita. No s'obre cap port i el cicle diari continua igual.

## 1 · Instal·lar (uns 5–10 minuts)

1. Descomprimeix `e21a.zip`: botó dret → *Extreure-ho tot*. Obre la carpeta.
2. Doble clic a **`1-INSTALLA`** i deixa la finestra oberta. Si el Windows avisa d'un fitxer desconegut: *Més informació* → *Executa igualment*.

Ho fa tot seguit: prepara els programes al teu ordinador, comprova que són idèntics als que ha provat el CTO, els puja, els instal·la, reinicia el VPS i comprova que tot torna sol.

Al final ha de sortir `TOT BÉ` i `E21a FETA`.

## 2 · Comprovar, l'endemà després de les 5.15

Doble clic a **`2-COMPROVA`**. Ha de sortir `aquest cicle ja s'ha fet amb l'E21a instal·lada` i `TOT BÉ`.

Repeteix-ho **després de cada reinici del VPS**.

## Mentre es fa la prova de migració (26 i 27/12)

Des del dissabte 26/12 a les 5.00 fins que el Xen torni del portàtil, diumenge 27, el Xen està en pausa. **No facis servir l'app aquells dos dies**: respondre una troballa escriu al registre encara que estigui en pausa, i «Reprèn» treu la pausa.

## Si alguna cosa va malament

- Si surt `ATURAT` o `MAL`, copia el text de la finestra i enganxa'l al fil. No hi surt cap contrasenya.
- Si la instal·lació falla a mig fer, el cicle diari torna sol a com estava. Es pot repetir.
- Per tornar enrere tu mateix, doble clic a **`DESFES`**.

## Avisos per correu: pendents

La instal·lació els deixa pendents perquè encara no hi ha bústia. Mentre no n'hi hagi, si el cicle falla no t'arriba cap correu: només es veu amb `2-COMPROVA`.

Quan hi hagi bústia, doble clic a **`CORREU`** i enganxa l'adreça que envia, l'adreça on els vols rebre, l'usuari SMTP si és Brevo (amb OVHcloud, prem només Intro) i la contrasenya o clau. Envia un correu de prova i ja està.

## Què s'ha provat i què no

Provat el 22/12 en una màquina virtual amb Ubuntu 26.04, dades sintètiques i `sudo` sense contrasenya: la instal·lació sencera amb reinici, la comprovació, una instal·lació que falla a mig fer, i `CORREU` amb una contrasenya bona i una de dolenta contra un servidor simulat.

No s'ha pogut provar el PowerShell del Windows (s'ha fet servir la versió 7, en Linux), ni el VPS de veritat, ni els servidors de correu reals.
