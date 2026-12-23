# Avís per al provador

> **Substituït el 23/12/2026.** L'Albert canvia el pilot per una beta oberta el 4/1. Val el [lliurament 14](../14_privacitat_beta/README.md). Les dates d'aquí ja no serveixen.

23/12/2026 · Versió 0.5, text complet · Aprovat per l'Albert (MARCA39 i MARCA40), tret de les dates (MARCA41) i de la frase nova sobre les avaries, que demana el CTO · **Encara no es pot ensenyar a cap provador real.** Les condicions són al [README](README.md#3-què-ha-de-passar-abans-del-primer-provador).

**On surt:** en una pantalla sencera, abans que el provador creï el compte o doni cap dada. Després es pot tornar a llegir des de l'app.

---

## On viu el teu organisme durant el pilot

**El teu organisme de 9xADN viu al nostre servidor, i el podem llegir.**

**On viu**
Al servidor de 9xADN, a la Unió Europea. No viu al teu mòbil ni al teu ordinador.

**Qui el pot llegir**
Tu i nosaltres. L'organisme necessita el registre obert per fer el seu cicle de cada dia. El registre diu què ha mirat, què ha trobat i què li has respost. Una persona només l'obrirà si ens ho demanes o per arreglar una avaria. Cada vegada ho anotarem i t'avisarem. No hi connectis res que no vulguis que puguem llegir.

**Fins quan**
Fins al 14 de març de 2027, quan s'acaba el pilot. **[A1]** T'avisarem l'1 de març. El podràs baixar fins al 28 de març. El 13 d'abril, com a molt tard, ja no en quedarà cap còpia, i també haurem esborrat el teu compte. Fins que no l'esborrem, encara el podem llegir. 

**Com te l'emportes**
Des de l'app, el baixes en un fitxer quan vulguis, també si el tens en pausa. No cal que ens ho demanis. Baixar-lo no esborra el que hi ha al servidor. Baixa'l de tant en tant: si s'avaria el nostre servidor, es poden perdre fins a uns 7 dies de registre. **[A3]**

**Si perds l'accés**
Si perds la contrasenya, el mòbil i els codis, recuperes el compte en 7 dies. Mentrestant t'avisem per correu. Si no ho has demanat tu, ho pots aturar.

[ Ho he llegit, continua ]  [ Ara no ]

Responsable de les dades: Albert Garcia Pujadas, hola@9xadn.com · [Política de privacitat completa](politica_pilot.md)

---

## Versió curta, per al correu d'invitació

> Durant el pilot, el teu organisme de 9xADN viu al nostre servidor i el podem llegir. Això s'acaba amb el pilot, el 14 de març de 2027 **[A1]**. Te'l pots endur en un fitxer quan vulguis.

## D'on surt cada frase

| Frase | Font | Estat avui |
|---|---|---|
| Viu al servidor i el podem llegir | CTO30.2 | Decidit |
| A la Unió Europea | [Runbook del VPS](../../../ops/01_vps_dia0.md): OVHcloud, Estrasburg | Cert per al VPS actual |
| Què diu el registre | CTO65: lectures, propostes i respostes | Cert per al Xen dels projectes. S'ha de revisar si el provador fa servir unes altres fonts |
| Quan l'obre una persona, amb anotació i avís | MARCA40 | Decidit. **Falta construir** l'anotació i l'avís |
| Fins quan | CTO30.2, condició 1; MARCA41 | **Proposat.** Ho decideix l'Albert |
| El compte també s'esborra | V01-pilot (tanca la MARCA42) | Decidit el 23/12/2026. Encarregat |
| Avís, descàrrega i esborrat en 30 dies com a màxim | Albert, 22/12/2026 | Decidit. **Falta construir-ho**, i confirmar que les còpies de seguretat també caduquen en aquest termini |
| Responsable de les dades | Albert, 22/12/2026; el contacte és el de la [privacitat de la llista d'espera](../../../gtm/04_privacitat_llista_espera.md) | Decidit |
| Te l'emportes quan vulguis, també en pausa | CTO30.2, condició 2 | **Falta construir-ho** (BUILDER228 i BUILDER234) |
| Es poden perdre fins a uns 7 dies de registre | [Resposta del CTO](resposta_cto.md), C4 | Nova. L'ha de validar l'Albert, perquè canvia un text aprovat |
| Recuperes el compte en 7 dies | CTO31 | Construït (E18), amb dues excepcions que són a la [política](politica_pilot.md#si-perds-laccés-o-hi-ha-un-problema) |

Traduccions: [castellà](avis_es.html) i [anglès](avis_en.html), amb les mateixes dates proposades.

Les marques **[A1]** i **[A3]** són les de la [política](politica_pilot.md#punts-oberts) i es treuen abans d'ensenyar l'avís.
