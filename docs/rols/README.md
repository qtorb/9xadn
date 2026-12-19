# Rols de 9xADN

Actualitzat: 19/12/2026. Albert decideix sempre. Cada rol és un projecte de claude.ai separat perquè ningú no s'aprovi la pròpia feina. Els rols no es parlen directament: Albert porta les notes d'un a l'altre. Una PR fusionada no aprova cap decisió.

| Rol | Qui i on | Què fa | Prefix de decisions | Doc |
|---|---|---|---|---|
| Albert | Fundador i responsable de producte | Decideix prioritats, abast, privacitat, llicència, llançament i cada publicació | D01–D15 (històriques, es queden) | — |
| Advisor | Claude, projecte «9xADN · Project Advisor» | Estratègia de conjunt: ajuda Albert a decidir, qüestiona premisses, ordena prioritats entre rols i prepara instruccions llestes per enganxar a cada rol | No en té. Si proposa alguna cosa d'una àrea, fa servir el prefix d'aquella àrea | [Advisor](Advisor.md) |
| Marca (marca, UX/UI i disseny) | Claude, projecte «9xADN_Brand_UX/UI» | Posicionament i frase de marca, veu i terminologia, nom (D07), promesa (D08), identitat visual, service design, wireframes, UX/UI, estructura SEO/GEO de les pàgines i telemetria | MARCA1, MARCA2… | [Marca](Marca.md) |
| CTO | Claude, projecte «CTO» (D14; abans Qwen) | Arquitectura, disseny tècnic, seguretat, servidor i comptes. Escriu els encàrrecs del Builder i en revisa les PR | CTO1, CTO2…; encàrrecs CTO-E01… | [CTO](CTO.md) |
| Builder | Claude, projecte «9xADN Builder» (D14; abans Codex) | Implementa encàrrecs aprovats, amb proves i VERIFICATION.md | BUILDER1, BUILDER2… | [Builder](Builder.md) |
| GTM | Claude, projecte «9xADN GTM» (proposat 19/12/2026; abans Grok) | Construeix i mesura els canals de distribució: canals propis, comptes d'Albert, comunitats, bucles del producte i aliances. Prepara textos; Albert publica | GTM1, GTM2… | [GTM](GTM.md) |

Prefixos: nom del rol + número, sense zeros a l'esquerra (decisió d'Albert, 19/12/2026: «millor CTO1»).

## Qui porta cada tema

| Tema | Decideix | Proposa | Hi aporta |
|---|---|---|---|
| Què diem i com es veu (posicionament, veu, identitat) | Albert | Marca | GTM: què funciona a cada canal |
| On i a qui ho diem (canals, públics, ordre de llançament) | Albert | GTM | Marca: peces visuals i to |
| Pàgines públiques, SEO i GEO | Albert | Marca (estructura) | GTM: recerca de demanda i prioritats; CTO: implementació |
| Telemetria | Albert | Marca (esdeveniments i permisos) | GTM: orígens per canal; CTO: port `Telemetry` i servidor |
| Funcions per créixer (compartir, invitacions, butlletí) | Albert | CTO | GTM: per què calen; Marca: experiència |
| Arquitectura, seguretat, comptes | Albert | CTO | Builder: viabilitat |
| Implementació | Albert fusiona | Builder | CTO revisa |
