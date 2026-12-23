# 04 · Si hi ha una bretxa de seguretat (una pàgina)

23/12/2026 · CTO (Claude) · **Esborrany per a la beta amb compte (objectiu 28/12).** No s'ha provat. Falta l'ordre marcada amb [PENDENT], que depèn de codi que encara no hi és, i un simulacre abans d'obrir-la. No és assessorament jurídic.

**Què és una bretxa:** algú ha vist, canviat, perdut o esborrat dades de les persones sense que tocés. També ho és perdre-les per una avaria. En cas de dubte, es tracta com si ho fos.

**Qui decideix:** Albert, com a responsable de les dades. Claude pot ajudar a investigar i a redactar, però no envia res a ningú.

## Primera hora

1. **Apunta l'hora** en què te n'has adonat. Des d'aquí compten 72 hores.
2. **Tanca les altes** amb l'interruptor. `xen-id altes tanca` [PENDENT: l'ordre és a l'encàrrec, doc 33, i encara no hi és]
3. **Si l'atac continua o no ho saps, tanca l'accés de fora:** `sudo systemctl stop caddy`. Els registres no es perden.
4. **No esborris res i no reinstal·lis.** Fes una instantània del VPS al panell d'OVHcloud, si el teu pla en té, abans de tocar res més.

## Primer dia

5. **Talla el que es pugui haver filtrat:** el token de GitHub de la beta (revoca'l a GitHub), la contrasenya de la bústia d'avisos, les claus SSH i les sessions de tothom.

   Per tancar totes les sessions (escrita a partir del codi i de la guia de l'E21; no l'he executada al VPS):

   ```
   sudo systemd-run --wait --pipe --quiet -p User=xenid -p Group=xenid-sock -p StateDirectory=xen-id -p StateDirectoryMode=0700 -p LoadCredentialEncrypted=clau:/etc/credstore.encrypted/xen-id-clau /bin/sh -c 'exec /usr/local/bin/xen-id tanca-sessions --db /var/lib/xen-id/comptes.db --clau "$CREDENTIALS_DIRECTORY/clau"'
   ```

   Ha de respondre «Sessions tancades: N, de M comptes.»
6. **Escriu què se sap:** què ha passat, des de quan, quines dades, quantes persones i què s'ha fet.

## Abans de 72 hores

7. **Avisa l'AEPD** amb el seu formulari ([pàgina de l'AEPD](https://www.aepd.es/derechos-y-deberes/cumple-tus-deberes/medidas-de-cumplimiento/brechas-de-datos-personales-notificacion); comprova abans d'obrir que hi pots entrar amb el teu certificat o Cl@ve), llevat que sigui improbable que perjudiqui ningú. Si encara no ho saps tot, avisa igualment i completa-ho després (art. 33 del RGPD).
8. **Avisa les persones afectades** sense esperar, si el risc per a elles és alt (art. 34). En paraules planes: què ha passat, quines dades, què hem fet, què poden fer i on escriure (hola@9xadn.com).

| Cas | AEPD | Persones |
|---|---|---|
| Algú ha entrat al servidor o a la base de comptes | Sí | Sí, si pot haver vist correus, IP o registres |
| Una persona ha vist el registre d'una altra | Sí, en general | Sí, a l'afectada |
| S'ha filtrat el token de la beta, que només llegeix repos públics | Normalment no | No |
| El servidor cau i no es perd res | No | No cal, però convé dir-ho |

La taula és una orientació meva. En cas de dubte, avisa.

## Després

9. **Anota-la sempre,** també si no s'avisa ningú, amb el motiu (art. 33.5). Al fitxer de bretxes d'Albert, fora del repo i sense dades de les persones.
10. **No tornis a obrir** fins que la causa estigui corregida i un Claude que no l'hagi escrit ho hagi revisat.

## Simulacre (abans d'obrir, 20 minuts)

Cas: «algú ha vist el registre d'una altra persona». Amb el compte de l'assaig, tanca les altes, atura Caddy, tanca les sessions, escriu l'esborrany de l'avís i torna a obrir. Apunta el temps i el que no hagi funcionat.
