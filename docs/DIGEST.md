# ADR 03 · Primer contraste con fuentes públicas

Objetivo experimental: descubrir bibliografía nueva para el propietario y reducir lecturas duplicadas. Separamos la selección humana de archivos del análisis local. La herramienta no descarga, programa consultas ni requiere cuentas. No modifica la PWA ni el laboratorio.

Guardar manualmente [cs.MA](https://rss.arxiv.org/rss/cs.MA) y [cs.AI](https://rss.arxiv.org/rss/cs.AI) como XML. Con Go 1.26.12 o posterior, ejecutar desde la raíz con rutas de archivos locales de confianza, sin comas:

```sh
go run ./cmd/digest -current ma.xml,ai.xml -out primera.html
go run ./cmd/digest -previous ma.xml,ai.xml -current ma2.xml,ai2.xml -out segona.html
```

Usar el mismo orden y cobertura en las dos capturas. Cada fichero requiere RSS de la categoría indicada, fecha RFC1123 con zona numérica, hasta 4 MiB y 2000 entradas con identificadores modernos. El informe no sobrescribe archivos. Se abre localmente y permite buscar por título, ID y tema. Sólo al pulsar un enlace se visita arxiv.org.

## Interpretación y límites

- Una incorporación significa ausencia en la referencia seleccionada. No equivale a publicación reciente. Si falta una categoría, hay huecos temporales o se invierte el orden cronológico pueden aparecer falsas novedades.
- La primera aparición del ID sin sufijo de versión aporta el título. Se conservan las categorías coincidentes. Los cambios detectables se limitan al título tras normalizar espacios. No se comparan abstracts ni PDF.
- El orden descendente usa el número de temas detectados mediante expresiones regulares inglesas del título. Los empates conservan el orden de entrada. Es una heurística que puede equivocarse y no mide calidad científica.
- No se autentica el XML. Se extraen metadatos como datos inertes, se construyen enlaces únicamente a partir de IDs restringidos y se muestran títulos con textContent. No se conservan autores ni resúmenes en el informe. No publicar los archivos de entrada en Git.
- El paso a consultas automáticas requeriría aprobar origen, cadencia, privacidad, límites de consumo y condiciones de uso. Licencia del proyecto pendiente.
