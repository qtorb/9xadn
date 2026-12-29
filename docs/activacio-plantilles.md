# Activació de plantilles des de 9xadn.com (v0.06.2)

Contracte perquè el web obri el panell local amb una plantilla **preseleccionada**. El panell **no crea** res fins que la persona prem **Crear este organismo** / **Create this organism** / **Crea aquest organisme**.

## URL

```
http://127.0.0.1:18790/?activa=<template-id>
http://127.0.0.1:18790/?activa=<template-id>&lang=<en|ca|es>
```

- Només `http` i loopback `127.0.0.1`. El panell rebutja un `Host` que no sigui el seu.
- `activa` és l'únic paràmetre que tria plantilla. Qualsevol altre valor s'ignora i es mostra el selector normal.
- `lang` és opcional i només accepta `en`, `ca` o `es`. Qualsevol altre valor s'ignora. Si falta, el panell usa l'idioma ja desat (per defecte `en`).

## Identificadors permesos

| `activa` | Organisme |
|---|---|
| `multi-llm-context` | Memòria compartida per a les IA / Shared memory for your AIs |
| `personal` | Començar en blanc / Start blank |
| `integral-defense` | Defensa integral / Integral Defense |
| `seo-technical-guardian` | Guardià SEO tècnic / SEO Technical Guardian |
| `digital-defense-explorer` | Explorador de defensa digital / Digital Defense Explorer |
| `google-ads-performance` | Rendiment de Google Ads / Google Ads Performance |
| `geo-entity-authority` | Entitat i autoritat GEO / GEO Entity and Authority |

Un `activa` desconegut, buit o amb caràcters estranys es tracta com si no hi fos: selector normal, sense error.

## Què fa el panell

1. Un `GET /?activa=<id>` **només** mostra la pantalla de confirmació: què farà l'organisme, què llegeix, que les comprovacions són de només lectura i que l'exploració queda apagada fins que la persona l'engegui.
2. La creació és `POST /api/organismes` amb `{"plantilla_id":"<id>","idioma":"<en|ca|es>"}`. Aquest POST exigeix `Host` exacte, `Origin` del mateix panell, `Sec-Fetch-Site: same-origin` quan el navegador l'envia, i `Content-Type: application/json`.
3. Una navegació des de 9xadn.com **mai** crea un organisme. El web no ha de fer `fetch` ni `POST` al panell.

## Ports i testimoni

- El panell escolta `127.0.0.1:18790`. Si aquest port és ocupat, prova el següent lliure fins a 20 ports (`18790`–`18809`), saltant els reservats.
- El web **no** pot llegir `/api/*` des de 9xadn.com (`Sec-Fetch-Site` i `CORP`). Tampoc no necessita el testimoni d'instància: aquest testimoni només serveix per al relleu entre còpies de 9xADN, no per obrir el panell.
- Si `http://127.0.0.1:18790/?activa=<id>` no respon:
  1. El web pot provar `18791` … `18809` amb la mateixa query.
  2. Si cap no respon, ha de dir que cal **obrir 9xADN** en aquest ordinador. En obrir-lo, Inici mostra el selector de plantilles (primera vegada) o el panell habitual.
- `localhost` no és el contracte: el panell de l'aplicació es lliga a `127.0.0.1`. Un enllaç a `localhost` pot fallar el control de `Host`.

## Primera vegada

Sense organisme desat, Inici pregunta **¿Qué quieres que haga tu organismo?** amb cartes grans: memòria compartida, Defensa integral, Guardià SEO tècnic i **Ver todas las plantillas**. Un clic crea l'organisme i segueix el recorregut: connectar una IA, primera exploració, rèplica opcional.

## Textos del botó al web

El botó del web ha de dir **Activar** / **Activate** / **Activa** i obrir la URL d'aquest contracte. No ha de prometre que l'organisme ja està creat.
