# 9xadn

**Autonomous Agent Discovery Network** es el concepto de investigación que inspira 9xadn: un observatorio del ecosistema de agentes de IA basado en información aportada voluntariamente.

- Dominio del proyecto: **9xadn.com**.
- Estado: experimental · candidato v0.1.0-alpha en revisión.
- Proyecto independiente de RosmarOps.

## Propósito

Obtener conocimiento longitudinal sobre la diversidad, clasificación y evolución de los agentes de IA mediante inventarios explícitos, observaciones locales comparables y agregación de contribuciones revisadas por sus participantes.

## Primera versión — v0.1.0-alpha (especificación v0.2)

La v0.1 es un prototipo local sin red. Importa inventarios elegidos por el usuario, aplica una taxonomía determinista, conserva instantáneas y permite exportar contribuciones agregadas con confirmación expresa. Un observatorio local agrega las aportaciones que recibe voluntariamente.

No instala software en otros equipos, no explora dispositivos o redes, no se ejecuta en segundo plano y no transmite información automáticamente.

## Arquitectura y seguridad

Arquitectura hexagonal en Go, con dominio independiente de infraestructura, contratos versionados, desarrollo seguro y verificación reproducible. El alcance del ejecutable sigue siendo local, explícito y sin red; la aspiración de crecimiento poblacional de 9xadn no está demostrada por esta entrega.

## Documentación

- [Visión](docs/VISION.md)
- [Especificación técnica v0.2](docs/SPECIFICATION.md)
- [Arquitectura hexagonal](docs/ARCHITECTURE.md)
- [Modelo de amenazas](docs/THREAT_MODEL.md)
- [Política de seguridad](SECURITY.md)
- [Revisión técnica consolidada](docs/TECHNICAL_REVIEW.md)
- [Encargo de construcción a Codex](docs/BRIEF_CODEX.md)
- [Instrucciones para colaboradores y agentes](AGENTS.md)

## Construcción y demostración local

Desde la raíz, con Go 1.25, Make, Bash y Python 3. Use un directorio privado, local y nuevo que admita enlaces duros. Los ejecutables solo usan la biblioteca estándar de Go (licencia BSD de Go). La licencia de 9xadn está pendiente. No distribuir binarios.

```bash
make build vet
go test -race -count=1 ./...
bash scripts/check.sh
make e2e
bin/aadn version
ws=$(mktemp -d)
bin/aadn init --workspace "$ws"
bin/aadn observe --workspace "$ws" --inventory testdata/synthetic/inventory.json
bin/aadn observe --workspace "$ws" --inventory testdata/synthetic/inventory.json --save
bin/aadn history --workspace "$ws"
```

Para participar, sustituya el ejemplo por un inventario propio seleccionado expresamente. Use solo nombres comerciales y versiones, nunca rutas, cuentas, secretos o contenido personal. Revise la tabla antes de guardar. La cobertura refleja su declaración. Las capacidades omitidas significan desconocido y las importadas no se verifican. La categoría declarada se valida, la clasificación usa el nombre y la taxonomía incluida. Se puede indicar su ruta con `--taxonomy`.

Copie el valor de `snapshot_id` en ID. Las correcciones generan otra instantánea y afectan a todas las instancias de ese nombre. Sustituya `--category related_tool` por `--exclude` para excluir el producto. El informe local contiene detalles privados.

```bash
ID=ID_DE_LA_INSTANTANEA
snap="$ws/snapshots/$ID.json"
bin/aadn report --snapshot "$snap"
bin/aadn correct --workspace "$ws" --snapshot "$ID" --product Codex --category related_tool
bin/aadn compare --workspace "$ws" --a "$ID" --b ID_DE_LA_CORRECCION
bin/aadn contribute --snapshot "$snap" --environment desktop --exclude unknown --out "$ws/resumen.json"
```

Revise el JSON y escriba `EXPORTAR` solo si aprueba todos los campos. Otra respuesta cancela sin escribir. Omitir `--out` muestra una propuesta sin guardarla. Cada nueva invocación genera otro ID. Entregue únicamente la copia aprobada por el medio que decida. Para borrar una instantánea ejecute `bin/aadn delete --workspace "$ws" --snapshot "$ID"` y añada `--yes` tras revisarlo. Las copias compartidas permanecen.

## Operación del observatorio

Seleccione únicamente aportaciones recibidas con consentimiento. Este ejemplo usa la copia recién aprobada.

```bash
obs=$(mktemp -d)
bin/aadn-observatory import --workspace "$obs" "$ws/resumen.json"
bin/aadn-observatory report --workspace "$obs" --format json --out "$obs/informe.json"
bin/aadn-observatory report --workspace "$obs" --format html --out "$obs/informe.html"
bin/aadn-observatory exclude --workspace "$obs" --id ID_DE_APORTACION
```

Use destinos nuevos. La exclusión conserva el ID para detectar repeticiones y surte efecto en informes posteriores. Una importación admite varios archivos. Los rechazos se cuentan aunque haya otros válidos. Un fallo de acceso aborta todo el lote. Códigos de salida 0 éxito, 1 inesperado, 2 datos inválidos o conflicto, 3 acceso, 4 versión incompatible, 5 cancelación.

Consulte [contratos](schemas/), [ejemplos sintéticos](testdata/synthetic/), [decisiones y recuperación](docs/adr/001-integracion.md) y [verificación](VERIFICATION.md). El piloto real de tres equipos sigue pendiente.
