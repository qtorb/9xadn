# Comparativa de Signals · Setmana 1 (21/12/2026) · Canviar de model

21/12/2026 · Advisor (Claude) · Estat: **esborrany**. No es publica enlloc fins que Albert digui «publica» (CMP6, SIG12). Regles: [08_signals_comparativa.md](../08_signals_comparativa.md).

## Text proposat per a Signals

**Comparativa de la setmana: canviar de model**

| | ARTEX (2026) | Letta | El teu Xen |
|---|---|---|---|
| **Què és** | Marc de codi obert d'agents d'IA per a proves de penetració autònomes. Publicat el juliol de 2026; l'autor el va retirar, però en circulen còpies i se n'ha documentat l'ús en atacs | Plataforma d'agents persistents amb memòria i eines | Un individu que viu fora del model: identitat, memòria i criteri en un registre que és del propietari |
| **Pot canviar de model?** | Sí. Es connecta a molts models i té una reserva de models de recanvi | Sí. La documentació diu que l'agent conserva la memòria i les eines quan canvies de model | **Prova prevista (dj 24/12).** A mig cicle es passa d'un proveïdor de model a un altre i després s'apaga el model. Passa si les troballes, l'agenda i les propostes són idèntiques i el registre dona el mateix hash que sense cap model |
| **Què es conserva** | No és l'objectiu: el marc serveix l'objectiu de qui l'opera | Memòria i eines | **Encara no provat.** Hipòtesi: tot el criteri, perquè el model només explica i no decideix |
| **Qui fixa els límits** | L'operador | Qui configura l'agent | Disseny: només lectura i pressupost al nucli, fora del model. **Encara no provat** davant d'un canvi de model |

**Què hem vist.** Canviar de model ja no és una diferència: ARTEX i Letta ho fan. ARTEX ho fa per servir qualsevol objectiu; Letta, per conservar l'agent.

**Què aprenem.** «El model és un recanvi» només val si el recanvi no pot moure res: ni el criteri ni els límits. Conservar la memòria no és el mateix que conservar el criteri.

**Què canvia a 9xADN.** Proposta per al CTO: la prova del 24/12 (F4) comprova també que, amb cada model i sense cap, els límits (només lectura, pressupost) són els mateixos, i el senyal de la prova publica el hash del registre de les tres passades. Si la prova falla, es publica igual (SIG6).

Fonts (consultades el 21/12/2026):
- ARTEX: [Sophos, «What is ARTEX»](https://www.sophos.com/en-us/cybersecurity-explained/what-is-artex) (actualitzat el 17/12/2026); [OODA Loop](https://oodaloop.com/briefs/technology/how-does-artex-the-agentic-ai-framework-threat-actors-abuse-work/) (sense data visible). Solidesa: mitjana, fonts secundàries de seguretat coincidents.
- Letta: [documentació, «Models»](https://docs.letta.com/v1-sdk/models/) («Agents keep their memory and tools when you change models»; la pàgina és a la secció *V1 SDK (legacy)*, sense data). Solidesa: documentació oficial del producte.
- Xen: [docs/tech/25_pla_v0.1_provadors.md](../../tech/25_pla_v0.1_provadors.md) (F4, E16) i [26_diari_v2_projectes.md](../../tech/26_diari_v2_projectes.md). E16 encara no és a `main` el 21/12.

## Notes per a Albert (no es publiquen)

1. **Una frase que he tret.** La reflexió interna diu que ARTEX canvia de model quan un model s'hi nega. Cap de les dues fonts que he llegit no ho diu: només parlen d'una «reserva de models». No surt al text públic fins que tinguem una font que ho digui (CMP3).
2. **Letta, matís.** La pàgina que ho diu és a la documentació marcada com a *legacy*. La frase és clara, però si Letta ho canvia, el senyal es corregeix (CMP4).
3. **Quan publicar.** Ara la columna del Xen és tota «prova prevista». Si prefereixes publicar-la amb el resultat, el moment natural és després del 24/12 (o amb les proves, el 28/12). Si dius «publica» abans, surt tal com és aquí.
4. **Res del cuc ni de la reflexió interna** surt al text (CMP2). Cap «naixement», cap mascota.
