# 9xADN_Brand_UX/UI · Registre de decisions

Document viu que manté la direcció del projecte a Claude. Una proposta passa a aprovada només quan l’Albert ho indica. Si una decisió canvia, conserva l’entrada antiga amb la referència de la nova. Els identificadors inicials resumeixen instruccions prèvies, sense inventar dates d’acord.

| ID | Estat | Criteri | Evidència o responsable |
|---|---|---|---|
| D01 | Directriu | Públic general, orientació a l’exterior, poca lectura i manipulació intuïtiva | Albert |
| D02 | Directriu | Evitar personatges i mecàniques de videojoc | Albert |
| D03 | Directriu | Mòbil primer, escriptori complementari, preparar compatibilitat futura amb dispositius portables | Albert |
| D04 | Directriu | Identitat portable, nucli determinista, IA voluntària i substituïble | Albert |
| D05 | Directriu | Wireframes revisats abans de detallar la UX/UI. Separar disseny i construcció | Albert |
| D06 v1 | Rebutjada (18/12/2026) | Proposta: vigilar una cosa pràctica que canvia. Substituïda per D06 v2 | Albert · [lliurament v0.1](lliuraments/01_enquadrament_v0.1.md) |
| D06 v2 | Aprovada (18/12/2026) | «Aprovo la D06 v2 com a orientació de descobriment, amb la curiositat oberta com a porta d’entrada i la trajectòria intel·lectual singular com a hipòtesi de permanència.» | Albert · [lliurament v0.2](lliuraments/01_enquadrament_v0.2.md) |
| D11 | Directriu (18/12/2026) | «Mantinc el nucli determinista sense IA generativa com a primera opció experimental.» Codex considera viable explorar relacions estructurades de Wikipedia i Wikidata, pendent de demostrar-ne la qualitat | Albert · viabilitat: Codex |
| D12 | Directriu (18/12/2026) | «Mantinguem separades la validació del valor de les descobertes i la validació de l’autonomia tecnològica.» El pla ha d’incloure comparativa cega entre procedències, observació de comportaments reals i experiment de divergència entre dos Xens | Albert · [pla de recerca](lliuraments/02_recerca/README.md) |
| D13 | Directriu (18/12/2026) | «Encara no avancem a la UI definitiva.» Els materials de prova són estímuls neutres, no proposta d’interfície | Albert |
| D15 | Directriu (18/12/2026) | «Vull veure primer el disseny de la marca.» S’avancen rutes exploratòries de marca abans dels wireframes i de l’estratègia de posicionament. Són territoris no finals: no aproven logotip, nom comercial (D07) ni sistema visual. Discrepància de Claude registrada: sense posicionament ni resultats de recerca, la tria visual pot condicionar decisions de producte; es proposa revisar la ruta triada després de la fase 1 | Albert · [rutes](lliuraments/03_marca/README.md) |
| D15.1 | Rebutjada (18/12/2026) | Rutes de marca v0.1 (Quadern de camp, Camins, Finestra). Literal: «no m’agrada cap», «ni símbols, ni colors... no les veig marques top». Substituïdes per la v0.2 (Monograma, Deriva, Refracció), pendent de decisió | Albert · [rutes](lliuraments/03_marca/README.md) |
| D15.2 | Orientació (18/12/2026) | Preferència per la ruta A · Monograma. Literal: «doncs m’agrada més la A... potser un punt menys bold», «tb afegiria més colors compatibles... i veuria si el vermell no genera confusió quan disseny el servei». Proposta v0.3: gruix 700, paleta ampliada i vermelló sense funció d’estat dins del producte. No és aprovació de logotip ni de sistema | Albert · [ruta A](lliuraments/03_marca/ruta_a.html) |
| D15.3 | Orientació (19/12/2026) | Gruix del monograma: 700. Literal: «ok gruix 700. el vermelló em segueix generant dubtes». Color de marca obert; proposta de Claude: turquesa #00A39A (cobalt descartat per proximitat al blau de RosmarOps #2346B8) | Albert · [colors](lliuraments/03_marca/ruta_a_color.html) |
| D15.4 | Orientació (19/12/2026) | Color de marca de la ruta A: turquesa #00A39A, amb text negre; cobalt descartat per proximitat a RosmarOps; superfície «Boira» #EEF0F2. Literal: «ok». Exploratori: no aprova logotip, nom comercial (D07) ni sistema final | Albert · [colors](lliuraments/03_marca/ruta_a_color.html) |
| MARCA1 | Directriu (19/12/2026) | «Endavant amb la ruta A a sistema, en baixa fidelitat.» Sistema de veu, terminologia, color funcional, tipografia, iconografia, imatge i estats del servei, sense UI final (D13) | Albert · [sistema](lliuraments/04_sistema/README.md) |
| CTO1 | Aprovada (19/12/2026) | Graf del motor d’exploració: Wikidata per decidir els salts, Wikipedia per mostrar la troballa i la font. Literal: «Aprovo CTO1 (graf Wikidata), CTO5 (core/ congelat) i l'encàrrec 01 del Builder, amb arquitectura hexagonal.» | Albert · proposta: CTO · [CTO1](../tech/03_decisions_proposades.md#cto1) |
| CTO5 | Aprovada (19/12/2026) | `core/` (Life v1) queda congelat i el motor `explore` conviu al costat; la PWA actual no es toca. Literal: mateix missatge que CTO1 | Albert · proposta: CTO · [CTO5](../tech/03_decisions_proposades.md#cto5) |
| CTO10 | Directriu (19/12/2026) | Arquitectura hexagonal: el nucli del Xen és el domini; Wikidata, Wikipedia, la IA opcional, l’emmagatzematge i la còpia .9x són adaptadors darrere de ports. Literal: «Albert vol arquitectura hexagonal (ports i adaptadors).» i, en aprovar l’encàrrec 01, «amb arquitectura hexagonal». El repartiment concret de ports és el de la proposta i s’aplica a l’encàrrec 01 | Albert · [06](../tech/06_arquitectura_hexagonal.md) · [CTO10](../tech/03_decisions_proposades.md#cto10) |
| CTO-E01 | Aprovat (19/12/2026) | Encàrrec 01 per al Builder: nucli `explore` sobre fixture sintètic, sense xarxa, criteris A1–A15. Literal: mateix missatge que CTO1 | Albert · [encàrrec](../tech/05_encarrec_builder_01.md) |
| CTO-E02 | Aprovat (19/12/2026) | Encàrrec 02 per al Builder: diari persistent i represa (B2), sense xarxa, criteris C1–C10. Literal: «aprovat». No aprova la CTO4 ni cap altra decisió; la part d’emmagatzematge de la CTO4 continua pendent i l’encàrrec en depèn | Albert · [encàrrec](../tech/07_encarrec_builder_02.md) |
| CTO3 | Aprovada (19/12/2026) | El Xen corre a l’ordinador d’Albert, sense VPS, durant l’sprint de 7 dies (opció A: CLI local `cmd/xen-run`). Literal: «On corre el Xen (CTO3): al meu ordinador, sense VPS. Registra-ho com a decisió meva.» | Albert · [CTO3](../tech/03_decisions_proposades.md#cto3) |
| CTO4 (emmagatzematge) | Aprovada (19/12/2026) | El diari (amb les observacions per hash, tal com el defineix l’encàrrec 02) es guarda en fitxers locals a l’ordinador d’Albert, en una carpeta configurable. Literal: «CTO4: el diari es guarda en fitxers locals al meu ordinador, en una carpeta configurable. Registra-la com a decisió meva i avisa el Builder que pot desbloquejar la part de disc.» El format de còpia `.9x` v2 (B6) no queda decidit | Albert · [CTO4](../tech/03_decisions_proposades.md#cto4) · [encàrrec 02](../tech/07_encarrec_builder_02.md) |
| D07 | Pendent | Grafia comercial, ús de Xen i revisió de disponibilitat | Decideix Albert amb assessorament especialitzat |
| D08 | Pendent | Promesa, modalitat inicial i límits de l’experiència pilot | Decideix Albert |
| D09 | Pendent | Prioritat de la primera vista i direcció de wireframes | Decideix Albert |
| D10 | Directriu (18/12/2026) | «Rebutjo l’enquadrament inicial. El monitoratge de canvis pràctics pot ser una capacitat futura, però no representa la hipòtesi central de 9xadn. Prioritzem la descoberta autònoma, la serendipitat i el desenvolupament d’una trajectòria intel·lectual singular. Volem investigar el valor que té per a una persona disposar d’una entitat digital que explora el món amb criteri propi, dins dels límits autoritzats, i que acumula coneixement al llarg del temps.» Mantenir una experiència mainstream, visual, intuïtiva i sense gamificació | Albert |
| D14 | Directriu (18/12/2026) | «Ja tenim CTO i 9xADN Builder.» Claude passa a ser el CTO en lloc de Qwen i el builder en lloc de Codex, en projectes separats perquè la revisió de PR no sigui una autoaprovació. Rols descrits a [CTO](../rols/CTO.md) i [Builder](../rols/Builder.md). Qwen i Codex queden com a antecedents | Albert

Nota de numeració (19/12/2026): les entrades D15 a D15.4 de marca es van registrar a la PR 9 com a D14 a D14.4. S’han renumerat sense canviar-ne el contingut perquè la D14 és la decisió de rols (CTO i builder).

## Plantilla per a decisions noves

- Identificador, versió i data
- Context i alternatives considerades
- Recomanació i motiu
- Evidència disponible i risc obert
- Decisió literal, estat i responsable
- Materials afectats i condició per revisar l’acord
