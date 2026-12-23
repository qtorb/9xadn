# 55 · Pantalles de l'alta curta

23/12/2026 · Fil de l'alta (Claude) · Contracte: [53](53_alta_curta.md)

## Què canvia

- **Alta, tres passos:** correu i contrasenya; codi del correu; repositoris. Fora l'app de codis, el QR i els 10 codis.
- **Sense avís ni casella dels 18 anys** (ordre d'Albert, 23/12 15:27 UTC). Just abans del botó hi ha la línia mínima del revisor, en lletra petita, amb l'enllaç a la política. Es treu amb una sola línia de codi (`legal()`).
- **Entrada en dues pantalles.** La segona només surt després d'una contrasenya bona i diu quin codi toca. Amb l'app no s'ofereix cap codi al correu. El missatge d'una contrasenya dolenta és el mateix hi hagi compte o no.
- **Els codis s'envien sols** amb les 6 xifres, escrites, enganxades o posades pel mòbil. «Envia'n un altre» s'encén al cap de 20 segons.
- **Si el mòbil torna a carregar la pàgina** mentre la persona mira el correu, l'adreça diu `#codi` i es demana la contrasenya un altre cop. No es desa res al navegador.
- **Contrasenya nova** des de `#contrasenya=`: un sol camp, i no obre sessió. **Esborrar el compte** en mode correu: només la contrasenya.
- **Altes tancades:** «Ara mateix no s'hi pot apuntar ningú. Obrirem l'alta aviat.»

## Què no hi ha

- Activar i treure l'app de codis des de Compte: després d'obrir.
- L'entrada i Compte només són en català, com abans.
- Els textos nous són proposta: Marca no els ha revisat.

## Proves

`alta_e2e.py`, `enllacos_e2e.py`, `esborrat_e2e.py` i `neix_e2e.py`, amb Chromium que emula un mòbil. Passades contra el servidor de `claude/project-thread-lvofj3`, amb `xen-id` de veritat i els correus de veritat, sense Caddy ni un motor. **No s'ha provat en cap mòbil real ni amb Safari.**
