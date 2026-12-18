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
| D07 | Pendent | Grafia comercial, ús de Xen i revisió de disponibilitat | Decideix Albert amb assessorament especialitzat |
| D08 | Pendent | Promesa, modalitat inicial i límits de l’experiència pilot | Decideix Albert |
| D09 | Pendent | Prioritat de la primera vista i direcció de wireframes | Decideix Albert |
| D10 | Directriu (18/12/2026) | «Rebutjo l’enquadrament inicial. El monitoratge de canvis pràctics pot ser una capacitat futura, però no representa la hipòtesi central de 9xadn. Prioritzem la descoberta autònoma, la serendipitat i el desenvolupament d’una trajectòria intel·lectual singular. Volem investigar el valor que té per a una persona disposar d’una entitat digital que explora el món amb criteri propi, dins dels límits autoritzats, i que acumula coneixement al llarg del temps.» Mantenir una experiència mainstream, visual, intuïtiva i sense gamificació | Albert |
| D14 | Proposta (18/12/2026) | Claude passa a ser el CTO i substitueix Qwen en el disseny tècnic, segons el [document de rol](../rols/CTO.md). El builder probablement també passa de Codex a Claude, però queda obert. Alternatives: mantenir Qwen com a CTO; Claude com a CTO i Codex com a builder; Claude en tots dos rols, en espais separats perquè la revisió no sigui autoaprovació. Recomanació: aprovar Claude com a CTO ara i decidir el builder quan hi hagi el primer encàrrec d'implementació. Si s'aprova, cal actualitzar AGENTS.md i CONTEXT_ADVISOR.md | Decideix Albert |

## Plantilla per a decisions noves

- Identificador, versió i data
- Context i alternatives considerades
- Recomanació i motiu
- Evidència disponible i risc obert
- Decisió literal, estat i responsable
- Materials afectats i condició per revisar l’acord
