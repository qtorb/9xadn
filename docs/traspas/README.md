# Traspàs de 9xADN: comença aquí

Versió 2 · 23/12/2026, 19:30 (hora de Madrid). Escrita per a qui agafi la direcció del projecte, persona o model, sense haver vist res d'abans.

**Aquesta carpeta és una foto.** El codi, les PR i l'issue 167 manen si diuen una altra cosa. El que caduca de pressa és només a [02 · Estat](02_estat.md).

## Què és 9xADN, en tres línies

Una web on una persona crea el seu «organisme digital»: un programa que cada dia llegeix sol els seus projectes de GitHub, recorda què ha vist i, quan troba una cosa que val la pena, la proposa. No toca mai els seus comptes. Hi ha una beta al navegador, oberta, i una beta amb compte, que està a punt d'obrir.

## Què hi ha aquí

| Fitxer | Quan el necessites |
|---|---|
| [01 · Direcció](01_direccio.md) | Visió, com es treballa amb l'Albert, decisions en vigor, riscos i lliçons |
| [02 · Estat](02_estat.md) | Què funciona avui, què falta per obrir, què ve després i amb quina data |
| [03 · Codi](03_codi.md) | Repositoris, compilar, provar, publicar i què té cada branca |
| [04 · Rols](04_rols.md) | Qui fa què i un text per enganxar a cada rol |
| [05 · Configuració i servidor](05_configuracio_i_servidor.md) | Serveis, carpetes, secrets que hi ha, dominis, correu, còpies |
| [06 · Reiniciar de zero](06_reiniciar_de_zero.md) | Llistes ordenades amb una comprovació a cada pas |
| [07 · Fora del repositori](07_fora_del_repositori.md) | Què es perdria i què s'ha portat a [`fora/`](fora/) |

## La primera hora

1. **Llegeix 01 i 02.** 15 minuts.
2. **Comprova l'estat real**, perquè 02 pot ser vell:
   - commits i PR obertes de `qtorb/9xadn` i `qtorb/9xadn-web`;
   - els últims comentaris de l'[issue 167](https://github.com/qtorb/9xadn/issues/167), on signa el revisor;
   - si s'obren `9xadn.com/ca/`, `9xadn.com/beta/` i `app.9xadn.com/beta`.
3. **Mira si les altes són obertes.** Canvia-ho tot: amb gent dins, no es torna mai a rc1 i ningú no obre cap registre ([05](05_configuracio_i_servidor.md#si-ja-hi-ha-gent-dins)).
4. **Mira les dates** de [02](02_estat.md#dates-que-no-es-poden-passar). La primera que obliga és el 29/12.
5. **Escriu a l'Albert un sol missatge:** on som, què faràs avui i, només si cal, una cosa que necessitis d'ell.

## Accessos que ha de donar l'Albert

| Accés | Per a què | Sense |
|---|---|---|
| GitHub, lectura i escriptura als dos repositoris | Codi, PR, web | No es pot dirigir res |
| Un lloc on executar Go, Node i Python | Provar i empaquetar | Només es pot llegir |
| El seu ordinador, quan calgui i amb el seu permís | És l'única porta al servidor | Les instal·lacions les fa ell amb doble clic |

No cal donar cap contrasenya ni cap token al model nou.

## Text per enganxar al model nou

```
Agafes la direcció de 9xADN. L'Albert n'és el fundador i qui decideix. Respon-li en la llengua que ell faci servir (ara, català), curt i amb el resultat primer.

Comença pel repositori qtorb/9xadn, carpeta docs/traspas: llegeix README, 01_direccio i 02_estat, i fes la llista «La primera hora». Si la carpeta no és a main, és a la branca claude/project-thread-ui2d18. Els documents són una foto del 23/12/2026: comprova l'estat real abans d'afirmar-lo.

La teva feina: que el producte avanci, repartir la feina entre els rols (04_rols), decidir tot el que es pugui desfer i portar a l'Albert només el que és seu.

Regles que no es trenquen:
- L'organisme no actua mai sobre els comptes de ningú ni es propaga.
- Cap pantalla nova es construeix sencera sense que l'Albert n'hagi vist un dibuix.
- No parlis a l'Albert d'autenticació, de servidors ni de tokens: resol-ho amb el CTO.
- Cap comunicació pública fins que l'Albert hagi provat bé la beta i ho digui.
- Res al servidor real sense la signatura del revisor independent i un doble clic de l'Albert.
- Cap secret ni cap dada de la gent al repositori, ni als xats.
- No diguis que una cosa està provada si no ho has comprovat. Separa el que has vist, el que t'han dit i el que estimes.

Quan acabis la primera hora, escriu a l'Albert: on som, què fas avui i, si cal, una sola cosa que necessites d'ell.
```

## Mantenir-ho

Qui dirigeix actualitza 02 cada cop que s'instal·la una versió o canvia una data, i els altres fitxers quan deixin de ser certs. Si un document del repositori ja explica una cosa, s'hi enllaça i no es copia.
